package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func (a *familyTestAPI) note(body string) string {
	a.t.Helper()
	out := a.call("POST", "/notes", body, 201)
	return createdKind(a.t, out, 201, "note")
}

func TestNoteCRUDLinksFiltersAndPaginationRouter(t *testing.T) {
	a := openFamilyTestAPI(t)

	// Create synthetic targets across all 8 supported NoteTargetKind types.
	person := a.person("Fiktive Clara")
	partner := a.person("Fiktiver Johann")
	famOut := a.call("POST", "/families", fmt.Sprintf(`{"label":"Fiktiver Verband","changes":{"reason":"Synthetisch","changes":[
		{"kind":"add_episode","ref":"ep","label":"Ehe 1","partners":[{"kind":"existing","personId":%q},{"kind":"existing","personId":%q}]}]}}`, person, partner), 201)
	famReceipt := parseResponse[WriteReceipt](t, famOut, 201)
	var family, episode, assertion string
	for _, ref := range famReceipt.Created {
		switch ref.Kind {
		case "family":
			family = ref.Id
		case "episode":
			episode = ref.Id
		case "assertion":
			assertion = ref.Id
		}
	}
	place := createdKind(t, a.call("POST", "/places", `{"names":[{"name":"Fiktivdorf","kind":"current"}]}`, 201), 201, "place")
	event := createdKind(t, a.call("POST", "/events", fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true}`, person), 201), 201, "event")
	source := a.source("Fiktives Taufbuch", "church")
	citation := a.newCitation(source, "Fol. 12v, Nr. 3")

	// 1. Create multi-line Unicode note linked to all 8 target kinds (deliberately unsorted input).
	const noteBody = "  Erste Zeile mit Umlauten: ÄÖÜß\nZweite Zeile mit Kombi-Zeichen: A\u0308 und <script>kein HTML</script>\n"
	allLinksPayload := fmt.Sprintf(`{"title":"Übersicht Kirchenbuch 1911","body":%q,"status":"open","links":[
		{"kind":"source","id":%q},
		{"kind":"person","id":%q},
		{"kind":"place","id":%q},
		{"kind":"family","id":%q},
		{"kind":"event","id":%q},
		{"kind":"episode","id":%q},
		{"kind":"citation","id":%q},
		{"kind":"assertion","id":%q}
	]}`, noteBody, source, person, place, family, event, episode, citation, assertion)
	firstNote := a.note(allLinksPayload)

	detail := parseResponse[Note](t, a.call("GET", "/notes/"+firstNote, "", 200), 200)
	if detail.Title != "Übersicht Kirchenbuch 1911" || detail.Body != noteBody || detail.Status != NoteStatusOpen ||
		detail.CreatedAt == nil || detail.UpdatedAt == nil || detail.LegacyDate != nil {
		t.Fatalf("Unerwartetes Notizdetail: %+v", detail)
	}
	// Deterministic sorting by (targetKind, targetId).
	wantOrder := []NoteTarget{
		{Kind: "assertion", Id: assertion},
		{Kind: "citation", Id: citation},
		{Kind: "episode", Id: episode},
		{Kind: "event", Id: event},
		{Kind: "family", Id: family},
		{Kind: "person", Id: person},
		{Kind: "place", Id: place},
		{Kind: "source", Id: source},
	}
	if !reflect.DeepEqual(detail.Links, wantOrder) {
		t.Fatalf("Links nicht deterministisch sortiert: got %+v, want %+v", detail.Links, wantOrder)
	}

	// Verify openNotes counter in project overview and noteCount in person profile.
	overview := parseResponse[TreeOverview](t, a.call("GET", "", "", 200), 200)
	if overview.Counts.OpenNotes != 1 {
		t.Fatalf("openNotes = %d, erwartet 1", overview.Counts.OpenNotes)
	}
	profile := parseResponse[PersonDetail](t, a.call("GET", "/persons/"+person, "", 200), 200)
	if profile.NoteCount != 1 {
		t.Fatalf("person.noteCount = %d, erwartet 1", profile.NoteCount)
	}

	// Filter by each of the 8 target kinds.
	for _, target := range wantOrder {
		page := parseResponse[NotePage](t, a.call("GET", fmt.Sprintf("/notes?targetKind=%s&targetId=%s", target.Kind, target.Id), "", 200), 200)
		if len(page.Items) != 1 || page.Items[0].Id != firstNote {
			t.Fatalf("Filter %s:%s lieferte %+v", target.Kind, target.Id, page)
		}
	}

	// 2. Second note without links (in_progress), plus seeded legacy note with NULL updated_at.
	secondNote := a.note(`{"title":"Überprüfung Schreibweise","body":"Offene Frage zur Schreibweise","status":"in_progress","links":[]}`)
	secondDetail := parseResponse[Note](t, a.call("GET", "/notes/"+secondNote, "", 200), 200)
	if secondDetail.Links == nil || len(secondDetail.Links) != 0 {
		t.Fatalf("Leere Links müssen [] sein: %+v", secondDetail)
	}

	legacyNote := projectID(4821)
	a.fixture.exec(t, "INSERT INTO notes(project_id,id,title,body,state,legacy_date,created_at,updated_at) VALUES (?,?,?,?,?,?,NULL,NULL)",
		a.project, legacyNote, "Uralte Altdatennotiz", "Übernommen ohne Zeitstempel", "open", "Vor etwa drei Wochen")
	legacyDetail := parseResponse[Note](t, a.call("GET", "/notes/"+legacyNote, "", 200), 200)
	if legacyDetail.CreatedAt != nil || legacyDetail.UpdatedAt != nil || valueOr(legacyDetail.LegacyDate, "") != "Vor etwa drei Wochen" {
		t.Fatalf("Legacy-Notiz verfälscht: %+v", legacyDetail)
	}

	// Ensure distinct updated_at ordering: secondNote > firstNote > legacyNote (NULL last).
	a.fixture.exec(t, "UPDATE notes SET created_at=1700000001000, updated_at=1700000001000 WHERE project_id=? AND id=?", a.project, firstNote)
	a.fixture.exec(t, "UPDATE notes SET created_at=1700000002000, updated_at=1700000002000 WHERE project_id=? AND id=?", a.project, secondNote)

	// Paginate across all 3 notes with limit=1 (covers non-NULL -> non-NULL -> NULL updated_at transition).
	p1 := parseResponse[NotePage](t, a.call("GET", "/notes?limit=1", "", 200), 200)
	if len(p1.Items) != 1 || p1.Items[0].Id != secondNote || p1.NextCursor == nil {
		t.Fatalf("Seite 1: %+v", p1)
	}
	c1 := url.QueryEscape(*p1.NextCursor)
	p2 := parseResponse[NotePage](t, a.call("GET", "/notes?limit=1&cursor="+c1, "", 200), 200)
	if len(p2.Items) != 1 || p2.Items[0].Id != firstNote || p2.NextCursor == nil {
		t.Fatalf("Seite 2: %+v", p2)
	}
	c2 := url.QueryEscape(*p2.NextCursor)
	p3 := parseResponse[NotePage](t, a.call("GET", "/notes?limit=1&cursor="+c2, "", 200), 200)
	if len(p3.Items) != 1 || p3.Items[0].Id != legacyNote || p3.NextCursor != nil ||
		p3.Items[0].UpdatedAt != nil || valueOr(p3.Items[0].LegacyDate, "") != "Vor etwa drei Wochen" {
		t.Fatalf("Seite 3 (NULL updated_at): %+v", p3)
	}

	// Filter by normalized Unicode prefix (q=ub matches "Übersicht" and "Überprüfung") and status.
	qPage := parseResponse[NotePage](t, a.call("GET", "/notes?q=ub", "", 200), 200)
	if len(qPage.Items) != 2 || qPage.Items[0].Id != secondNote || qPage.Items[1].Id != firstNote {
		t.Fatalf("Präfixsuche q=ub: %+v", qPage)
	}
	statusPage := parseResponse[NotePage](t, a.call("GET", "/notes?q=ub&status=in_progress", "", 200), 200)
	if len(statusPage.Items) != 1 || statusPage.Items[0].Id != secondNote {
		t.Fatalf("Status+Präfix: %+v", statusPage)
	}

	// Invalid queries & filter mismatch with cursor.
	a.call("GET", "/notes?q=x", "", 422)
	a.call("GET", "/notes?targetKind=person", "", 400)
	a.call("GET", "/notes?targetId="+person, "", 400)
	a.call("GET", "/notes?status=unknown", "", 400)
	a.call("GET", "/notes?status=open&cursor="+c1, "", 400)
	a.call("GET", "/notes?cursor=not-a-valid-cursor", "", 400)

	// 3. Linked entities are delete-blocked while note links exist.
	for _, path := range []string{"/persons/" + person, "/sources/" + source, "/citations/" + citation, "/places/" + place, "/events/" + event} {
		blocked := parseResponse[Problem](t, a.call("DELETE", path, "", 409), 409)
		if blocked.Code != ProblemCodeDeleteBlocked || blocked.Blockers == nil {
			t.Fatalf("Löschschutz für %s fehlte: %+v", path, blocked)
		}
		foundNoteBlocker := false
		for _, b := range *blocked.Blockers {
			if b.Kind == "note" && b.Id == firstNote {
				foundNoteBlocker = true
			}
		}
		if !foundNoteBlocker {
			t.Fatalf("Notiz-Blocker für %s fehlte: %+v", path, *blocked.Blockers)
		}
	}

	// 4. Update note: replace links with [] and mark closed; stale cursor now returns 409 cursor_stale.
	a.call("PUT", "/notes/"+firstNote, `{"title":"Übersicht Kirchenbuch 1911 (abgeschlossen)","body":"Geprüft und abgeschlossen.","status":"closed","links":[]}`, 200)
	stale := parseResponse[Problem](t, a.call("GET", "/notes?limit=1&cursor="+c1, "", 409), 409)
	if stale.Code != ProblemCodeCursorStale {
		t.Fatalf("Erwartete cursor_stale, bekam %+v", stale)
	}
	updated := parseResponse[Note](t, a.call("GET", "/notes/"+firstNote, "", 200), 200)
	if updated.Status != NoteStatusClosed || len(updated.Links) != 0 || updated.CreatedAt == nil || updated.UpdatedAt == nil {
		t.Fatalf("Aktualisierte Notiz unerwartet: %+v", updated)
	}
	// After unlinking, deleting the previously linked citation succeeds.
	a.call("DELETE", "/citations/"+citation, "", 200)

	// 5. Note protected by external_identifier cannot be deleted; unreferenced note can be deleted.
	importRun, extID := projectID(4822), projectID(4823)
	a.fixture.exec(t, "INSERT INTO import_runs(project_id,id,format,format_version) VALUES (?,?,'gedcom','7.0')", a.project, importRun)
	a.fixture.exec(t, "INSERT INTO external_identifiers(project_id,id,import_id,namespace,external_value,kind,note_id) VALUES (?,?,?,'gedcom','@N1@','xref',?)",
		a.project, extID, importRun, secondNote)
	blockedNote := parseResponse[Problem](t, a.call("DELETE", "/notes/"+secondNote, "", 409), 409)
	if blockedNote.Code != ProblemCodeDeleteBlocked || blockedNote.Blockers == nil || len(*blockedNote.Blockers) != 1 || (*blockedNote.Blockers)[0].Kind != "external_identifier" {
		t.Fatalf("Erwartete delete_blocked für referenzierte Notiz: %+v", blockedNote)
	}
	a.call("DELETE", "/notes/"+firstNote, "", 200)
	a.call("GET", "/notes/"+firstNote, "", 404)
	a.fixture.count(t, 0, "SELECT count(*) FROM note_links WHERE project_id=? AND linked_note_id=?", a.project, firstNote)
}

func TestNoteAliasesIsolationPermissionsReplayAndRollback(t *testing.T) {
	a := openFamilyTestAPI(t)

	// Seed a second project with its own person & note for strict project isolation tests.
	otherProject := projectID(4831)
	otherPerson := projectID(4832)
	otherNote := projectID(4833)
	a.fixture.exec(t, "INSERT INTO projects(id,name,revision) VALUES (?,'Fremdes Projekt',1)", otherProject)
	a.fixture.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'owner')", otherProject, a.fixture.actor)
	a.fixture.exec(t, "INSERT INTO persons(project_id,id) VALUES (?,?)", otherProject, otherPerson)
	a.fixture.exec(t, "INSERT INTO notes(project_id,id,title,body,state) VALUES (?,?,'Fremde Notiz','Vertraulich','open')", otherProject, otherNote)

	activePerson := a.person("Fiktiver Zielmensch")
	// Seed a merged person alias pointing to activePerson.
	oldPerson := projectID(4834)
	mergeAudit := projectID(4835)
	a.fixture.exec(t, "INSERT INTO audit_log(project_id,id,revision,actor_user_id,action,affected_ids) VALUES (?,?,999,?,'mergePersons','[]')",
		a.project, mergeAudit, a.fixture.actor)
	a.fixture.exec(t, "INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id) VALUES (?,?,?,?)",
		a.project, oldPerson, activePerson, mergeAudit)

	// 1. Validation & reference errors.
	a.call("POST", "/notes", `{"title":"   ","body":"Inhalt","status":"open","links":[]}`, 422)
	a.call("POST", "/notes", `{"title":"Titel","body":" \n\t ","status":"open","links":[]}`, 422)
	// Cross-project person reference => 409 reference_conflict (no existence leak).
	crossRef := parseResponse[Problem](t, a.call("POST", "/notes", fmt.Sprintf(`{"title":"Fremdlink","body":"Test","status":"open","links":[{"kind":"person","id":%q}]}`, otherPerson), 409), 409)
	if crossRef.Code != ProblemCodeReferenceConflict {
		t.Fatalf("Erwartete reference_conflict für fremde Person, bekam %+v", crossRef)
	}
	// Unknown target UUID => 409 reference_conflict.
	missingRef := parseResponse[Problem](t, a.call("POST", "/notes", fmt.Sprintf(`{"title":"Fehlziel","body":"Test","status":"open","links":[{"kind":"source","id":%q}]}`, projectID(4839)), 409), 409)
	if missingRef.Code != ProblemCodeReferenceConflict {
		t.Fatalf("Erwartete reference_conflict für fehlende Quelle, bekam %+v", missingRef)
	}
	// Foreign noteId => 404 not_found.
	a.call("GET", "/notes/"+otherNote, "", 404)
	a.call("PUT", "/notes/"+otherNote, `{"title":"A","body":"B","status":"open","links":[]}`, 404)
	a.call("DELETE", "/notes/"+otherNote, "", 404)

	// 2. Historical person alias: write => 409 person_merged, read filter => resolves to canonical person.
	mergedErr := parseResponse[Problem](t, a.call("POST", "/notes", fmt.Sprintf(`{"title":"Alt-ID","body":"Test","status":"open","links":[{"kind":"person","id":%q}]}`, oldPerson), 409), 409)
	if mergedErr.Code != ProblemCodePersonMerged || valueOr(mergedErr.RequestedPersonId, "") != oldPerson || valueOr(mergedErr.CanonicalPersonId, "") != activePerson {
		t.Fatalf("Erwartete person_merged mit Ziel-ID, bekam %+v", mergedErr)
	}

	// Create valid note linked to activePerson, then filter via oldPerson alias!
	createPayload := fmt.Sprintf(`{"title":"Alias-Testnotiz","body":"Verknüpft mit aktiver Person","status":"open","links":[{"kind":"person","id":%q}]}`, activePerson)
	createOp := 4840
	createRev := a.revision
	createRes := researchRequest(a.handler, a.cookie, "POST", a.tree+"/notes", createPayload, createOp, createRev)
	if createRes.Code != http.StatusCreated {
		t.Fatalf("CreateNote fehlgeschlagen: %d %s", createRes.Code, createRes.Body.String())
	}
	a.revision++
	createReceipt := parseResponse[WriteReceipt](t, createRes, 201)
	noteID := createReceipt.Created[0].Id
	createLoc := createRes.Header().Get("Location")

	// Read via oldPerson alias finds the note!
	aliasPage := parseResponse[NotePage](t, a.call("GET", "/notes?targetKind=person&targetId="+oldPerson, "", 200), 200)
	if len(aliasPage.Items) != 1 || aliasPage.Items[0].Id != noteID {
		t.Fatalf("Alt-ID-Lesefilter fand Notiz nicht: %+v", aliasPage)
	}
	// Update with oldPerson alias => 409 person_merged.
	updMerged := parseResponse[Problem](t, a.call("PUT", "/notes/"+noteID, fmt.Sprintf(`{"title":"Alt","body":"Test","status":"open","links":[{"kind":"person","id":%q}]}`, oldPerson), 409), 409)
	if updMerged.Code != ProblemCodePersonMerged {
		t.Fatalf("UpdateNote mit Alt-ID: %+v", updMerged)
	}

	// 3. Operation-Id Replay (identical vs divergent) and Revision conflicts (412 / 428).
	replayRes := researchRequest(a.handler, a.cookie, "POST", a.tree+"/notes", createPayload, createOp, createRev)
	if replayRes.Code != http.StatusCreated || replayRes.Header().Get("Location") != createLoc ||
		!reflect.DeepEqual(parseResponse[WriteReceipt](t, replayRes, 201), createReceipt) {
		t.Fatalf("Identischer Replay wich ab: %d %s", replayRes.Code, replayRes.Body.String())
	}
	divergent := researchRequest(a.handler, a.cookie, "POST", a.tree+"/notes", `{"title":"Anderer Titel","body":"Abweichend","status":"open","links":[]}`, createOp, createRev)
	if got := parseResponse[Problem](t, divergent, 409); got.Code != ProblemCodeOperationIdReused {
		t.Fatalf("Erwartete operation_id_reused, bekam %+v", got)
	}
	staleWrite := researchRequest(a.handler, a.cookie, "PUT", a.tree+"/notes/"+noteID, `{"title":"Alt","body":"Neu","status":"open","links":[]}`, 4841, 1)
	if got := parseResponse[Problem](t, staleWrite, 412); got.Code != ProblemCodeRevisionConflict || got.CurrentRevision == nil || *got.CurrentRevision != a.revision {
		t.Fatalf("Erwartete 412 revision_conflict, bekam %+v", got)
	}
	noRevReq := httptest.NewRequest("PUT", a.tree+"/notes/"+noteID, strings.NewReader(`{"title":"Alt","body":"Neu","status":"open","links":[]}`))
	noRevReq.Host = testHost
	noRevReq.Header.Set("Origin", "http://"+testHost)
	noRevReq.Header.Set("Content-Type", "application/json")
	noRevReq.Header.Set("Operation-Id", projectID(4842))
	noRevReq.AddCookie(a.cookie)
	noRev := httptest.NewRecorder()
	a.handler.ServeHTTP(noRev, noRevReq)
	if got := parseResponse[Problem](t, noRev, 428); got.Code != ProblemCodeRevisionRequired {
		t.Fatalf("Erwartete 428 revision_required, bekam %+v", got)
	}

	// 4. Viewer role can read, cannot write (403 permission_denied).
	a.fixture.exec(t, "UPDATE project_members SET role='viewer' WHERE project_id=? AND user_id=?", a.project, a.fixture.actor)
	a.call("GET", "/notes", "", 200)
	a.call("GET", "/notes/"+noteID, "", 200)
	for _, attempt := range []struct{ method, path, body string }{
		{"POST", "/notes", `{"title":"Viewer","body":"Verboten","status":"open","links":[]}`},
		{"PUT", "/notes/" + noteID, `{"title":"Viewer","body":"Verboten","status":"open","links":[]}`},
		{"DELETE", "/notes/" + noteID, ""},
	} {
		denied := parseResponse[Problem](t, a.call(attempt.method, attempt.path, attempt.body, 403), 403)
		if denied.Code != ProblemCodePermissionDenied {
			t.Fatalf("Viewer %s %s: %+v", attempt.method, attempt.path, denied)
		}
	}
	a.fixture.exec(t, "UPDATE project_members SET role='owner' WHERE project_id=? AND user_id=?", a.project, a.fixture.actor)

	// 5. Rollback on failed audit: trigger aborts audit insert; note, links and revision remain unchanged.
	a.fixture.exec(t, `CREATE TRIGGER fail_note_audit BEFORE INSERT ON audit_log WHEN NEW.action = 'createNote' BEGIN SELECT RAISE(ABORT, 'simulated audit failure'); END;`)
	revBefore := a.revision
	a.fixture.count(t, 1, "SELECT count(*) FROM notes WHERE project_id=?", a.project)
	failRes := researchRequest(a.handler, a.cookie, "POST", a.tree+"/notes", fmt.Sprintf(`{"title":"Rollback-Test","body":"Darf nicht bleiben","status":"open","links":[{"kind":"person","id":%q}]}`, activePerson), 4843, revBefore)
	if failRes.Code != http.StatusInternalServerError {
		t.Fatalf("Erwartete 500 bei Auditfehler, bekam %d %s", failRes.Code, failRes.Body.String())
	}
	a.fixture.exec(t, "DROP TRIGGER fail_note_audit")
	a.fixture.count(t, 1, "SELECT count(*) FROM notes WHERE project_id=?", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM note_links WHERE project_id=?", a.project)
	a.fixture.count(t, int(revBefore), "SELECT revision FROM projects WHERE id=?", a.project)
}
