package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/routers/legacy"
)

func researchRequest(handler http.Handler, cookie *http.Cookie, method, path, body string, op int, revision int64) *httptest.ResponseRecorder {
	if op == 0 {
		return testRequest(handler, method, path, nil, nil, cookie)
	}
	h := headersForOperation(op, fmt.Sprint(revision))
	if body == "" {
		return testRequest(handler, method, path, nil, h, cookie)
	}
	return testRequest(handler, method, path, strings.NewReader(body), h, cookie)
}

func TestPersonResearchWorkflow(t *testing.T) {
	f := openProjectFixture(t)
	handler, cookie := f.authenticated(t, f.actor)
	tree, _ := createTestProject(t, handler, cookie, 1, "Fiktive Namens- und Datumsforschung")
	treeID := strings.TrimPrefix(tree, projectCollection+"/")
	contract, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string, op int, rev int64, status int) *httptest.ResponseRecorder {
		t.Helper()
		out := researchRequest(handler, cookie, method, path, body, op, rev)
		if out.Code != status {
			t.Fatalf("%s %s: %d statt %d: %s", method, path, out.Code, status, out.Body)
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = testHost
		input := requestInput(t, contract, req)
		validateResponse(t, input, status, out.Header(), out.Body.Bytes())
		return out
	}
	page := parseResponse[PersonPage](t, call("GET", tree+"/persons", "", 0, 0, 200), 200)
	if page.Items == nil || len(page.Items) != 0 {
		t.Fatal("initiale Personenliste ist nicht leer")
	}
	body := `{"names":[{"ref":"birth","kind":"birth","name":{"full":"Éloïse 王","given":"Éloïse","language":"fr"}},{"ref":"alias","kind":"alias","name":{"full":"王逸","script":"Hani"}}],"displayNameRef":"birth"}`
	created := call("POST", tree+"/persons", body, 2, 1, 201)
	person := created.Header().Get("Location")
	personID := strings.TrimPrefix(person, tree+"/persons/")
	receipt := parseResponse[WriteReceipt](t, created, 201)
	names := map[string]string{}
	for _, r := range receipt.Created {
		if r.Ref != nil {
			names[*r.Ref] = r.Id
		}
	}
	if len(names) != 2 {
		t.Fatalf("Initialnamen fehlen: %+v", receipt)
	}
	if replay := call("POST", tree+"/persons", body, 2, 1, 201); replay.Body.String() != created.Body.String() {
		t.Fatal("Replay hat andere Quittung")
	}
	call("POST", tree+"/persons", `{"names":[]}`, 3, 2, 201)
	page = parseResponse[PersonPage](t, call("GET", tree+"/persons?sort=name&limit=1", "", 0, 0, 200), 200)
	if len(page.Items) != 1 || page.Items[0].Id != personID || page.NextCursor == nil {
		t.Fatalf("erste Namensseite: %+v", page)
	}
	last := parseResponse[PersonPage](t, call("GET", tree+"/persons?sort=name&limit=1&cursor="+url.QueryEscape(*page.NextCursor), "", 0, 0, 200), 200)
	if len(last.Items) != 1 || last.Items[0].DisplayName.Selection != "unnamed" {
		t.Fatalf("zweite Namensseite: %+v", last)
	}
	found := parseResponse[PersonPage](t, call("GET", tree+"/persons?q="+url.QueryEscape("éLO"), "", 0, 0, 200), 200)
	if len(found.Items) != 1 || found.Items[0].Id != personID {
		t.Fatalf("Unicode-Präfix: %+v", found)
	}
	call("PUT", person+"/display-name", fmt.Sprintf(`{"assertionId":%q,"reason":"Fiktive Variante sichten"}`, names["alias"]), 4, 3, 200)
	checkProblem(t, call("GET", tree+"/persons?sort=name&cursor="+url.QueryEscape(*page.NextCursor), "", 0, 0, 409), 409, ProblemCodeCursorStale)
	checkProblem(t, call("GET", tree+"/persons?cursor=manipuliert", "", 0, 0, 400), 400, ProblemCodeInvalidCursor)
	profile := parseResponse[PersonDetail](t, call("GET", person, "", 0, 0, 200), 200)
	if profile.Person.DisplayName.Label != "王逸" || profile.NameQuestionCount != 2 || profile.Person.Birth != nil {
		t.Fatalf("Profil: %+v", profile)
	}
	call("PUT", person+"/display-name", `{"assertionId":null,"reason":"Anzeigenamenswahl lösen"}`, 5, 4, 200)
	profile = parseResponse[PersonDetail](t, call("GET", person, "", 0, 0, 200), 200)
	if profile.Person.DisplayName.Label != "Éloïse 王" || profile.Person.DisplayName.Selection != "suggested" {
		t.Fatalf("Namensfallback: %+v", profile)
	}
	call("POST", person+"/changes", `{"reason":"Fiktiver Geburtsnachweis","changes":[{"kind":"record_life","eventKind":"birth","date":{"kind":"single","qualifier":"estimated","start":{"calendar":"gregorian","year":1791}}},{"kind":"display_new","ref":"married"},{"kind":"add_name","ref":"married","nameKind":"married","name":{"full":"Éloïse Fiktiv"},"prefer":true}]}`, 6, 5, 200)
	profile = parseResponse[PersonDetail](t, call("GET", person, "", 0, 0, 200), 200)
	birth := profile.Person.Birth
	if birth == nil || birth.Occurrence != "open" || birth.Date == nil || birth.DateAssertionId == nil || profile.Person.DisplayName.Label != "Éloïse Fiktiv" || len(profile.RecentEvents) != 1 {
		t.Fatalf("Geburtsprojektion: %+v", profile)
	}
	eventID := birth.EventId
	firstAssertion := *birth.DateAssertionId
	questions := parseResponse[QuestionPage](t, call("GET", tree+"/questions?subjectKind=event&subjectId="+eventID, "", 0, 0, 200), 200)
	if len(questions.Items) != 1 {
		t.Fatalf("Datumsfrage: %+v", questions)
	}
	question := tree + "/questions/" + questions.Items[0].Id
	f.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetische Quelle','register')", treeID, projectID(101))
	f.exec(t, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'Fiktiver Eintrag')", treeID, projectID(102), projectID(101))
	f.exec(t, "INSERT INTO evidence(project_id,assertion_id,citation_id,direction) VALUES (?,?,?,'supports')", treeID, firstAssertion, projectID(102))
	lifeValue := `{"kind":"event_date","date":{"kind":"single","qualifier":"unqualified","start":{"calendar":"gregorian","year":1792}}}`
	a2 := call("POST", question+"/assertions", fmt.Sprintf(`{"value":%s,"reason":"Zweite fiktive Quelle","supersedesId":%q}`, lifeValue, firstAssertion), 7, 6, 201)
	newAssertion := strings.TrimPrefix(a2.Header().Get("Location"), tree+"/assertions/")
	list := parseResponse[AssertionPage](t, call("GET", question+"/assertions?limit=1", "", 0, 0, 200), 200)
	if len(list.Items) != 1 || list.Items[0].Id != firstAssertion || list.Items[0].EvidenceCount != 1 || list.NextCursor == nil {
		t.Fatalf("Varianten: %+v", list)
	}
	next := parseResponse[AssertionPage](t, call("GET", question+"/assertions?cursor="+url.QueryEscape(*list.NextCursor), "", 0, 0, 200), 200)
	if len(next.Items) != 1 || next.Items[0].Id != newAssertion || valueOr(next.Items[0].SupersedesId, "") != firstAssertion {
		t.Fatalf("Nachfolge: %+v", next)
	}
	pref := func(value string) string {
		return fmt.Sprintf(`{"choices":[{"questionId":%q,"assertionId":%s}],"reason":"Forschungsentscheidung"}`, questions.Items[0].Id, value)
	}
	call("POST", tree+"/preferences", pref(fmt.Sprintf("%q", newAssertion)), 8, 7, 200)
	profile = parseResponse[PersonDetail](t, call("GET", person, "", 0, 0, 200), 200)
	if profile.Person.Birth == nil || valueOr(profile.Person.Birth.DateAssertionId, "") != newAssertion || profile.RecentEvents[0].Alternatives[0].EvidenceCount != 1 {
		t.Fatalf("Präferenzprojektion: %+v", profile)
	}
	call("POST", tree+"/preferences", pref("null"), 9, 8, 200)
	current := parseResponse[Question](t, call("GET", question, "", 0, 0, 200), 200)
	if !current.PreferredAssertionId.IsNull() || current.AssertionCount != 2 {
		t.Fatalf("aufgehobene Präferenz: %+v", current)
	}
	assertionPath := tree + "/assertions/" + firstAssertion
	first := parseResponse[Assertion](t, call("GET", assertionPath, "", 0, 0, 200), 200)
	if first.EvidenceCount != 1 {
		t.Fatalf("Beleg nach Präferenzwechsel verloren: %+v", first)
	}
	checkProblem(t, call("PUT", assertionPath, fmt.Sprintf(`{"value":%s,"state":"active","researchStatus":"reviewed","reason":"Inhalt austauschen"}`, lifeValue), 10, 9, 409), 409, ProblemCodeAssertionLocked)
	checkProblem(t, call("DELETE", assertionPath, "", 11, 9, 409), 409, ProblemCodeDeleteBlocked)
	checkProblem(t, call("DELETE", question, "", 12, 9, 409), 409, ProblemCodeDeleteBlocked)
	checkProblem(t, call("DELETE", person, "", 13, 9, 409), 409, ProblemCodeDeleteBlocked)
	checkProblem(t, call("POST", question+"/assertions", `{"value":{"kind":"occurrence","occurred":false}}`, 14, 9, 422), 422, ProblemCodeValidationFailed)
	checkProblem(t, call("POST", question+"/assertions", fmt.Sprintf(`{"value":%s,"reason":"Falscher Vorgänger","supersedesId":%q}`, lifeValue, names["birth"]), 15, 9, 409), 409, ProblemCodeReferenceConflict)
	checkProblem(t, call("POST", tree+"/questions", fmt.Sprintf(`{"spec":{"kind":"event_date","eventId":%q}}`, eventID), 16, 9, 409), 409, ProblemCodeDuplicateQuestion)
	q2 := call("POST", tree+"/questions", fmt.Sprintf(`{"spec":{"kind":"property","personId":%q,"category":"custom","label":"Aussagekontext"}}`, personID), 17, 9, 201).Header().Get("Location")
	a3 := call("POST", q2+"/assertions", `{"value":{"kind":"property","text":"Fiktiver Eintrag"}}`, 18, 10, 201).Header().Get("Location")
	call("PUT", a3, `{"value":{"kind":"property","text":"Korrigierter fiktiver Eintrag"},"state":"withdrawn","researchStatus":"provisional","reason":"Lesefehler"}`, 19, 11, 200)
	open := parseResponse[AssertionPage](t, call("GET", q2+"/assertions", "", 0, 0, 200), 200)
	withdrawn := parseResponse[AssertionPage](t, call("GET", q2+"/assertions?includeWithdrawn=true", "", 0, 0, 200), 200)
	if len(open.Items) != 0 || len(withdrawn.Items) != 1 || withdrawn.Items[0].State != "withdrawn" {
		t.Fatalf("Rückzug: %+v %+v", open, withdrawn)
	}
	call("DELETE", a3, "", 20, 12, 200)
	call("DELETE", q2, "", 21, 13, 200)
	f.count(t, 1, "SELECT count(*) FROM evidence WHERE assertion_id=?", firstAssertion)
	f.count(t, 14, "SELECT revision FROM projects WHERE id=?", treeID)
	f.count(t, 14, "SELECT count(*) FROM audit_log WHERE project_id=?", treeID)
	f.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
}

func TestPersonDeleteIsolationAndRollback(t *testing.T) {
	f := openProjectFixture(t)
	h, c := f.authenticated(t, f.actor)
	tree, _ := createTestProject(t, h, c, 1, "Fiktiver Bestand")
	other, _ := createTestProject(t, h, c, 2, "Separater Bestand")
	treeID := strings.TrimPrefix(tree, projectCollection+"/")
	makePerson := func(tree string, op int, rev int64) (string, string) {
		t.Helper()
		res := researchRequest(h, c, "POST", tree+"/persons", `{"names":[]}`, op, rev)
		item := parseResponse[WriteReceipt](t, res, 201)
		return res.Header().Get("Location"), item.Created[0].Id
	}
	focus, focusID := makePerson(tree, 3, 1)
	target, targetID := makePerson(tree, 4, 2)
	external, foreignID := makePerson(other, 5, 1)
	f.exec(t, "UPDATE projects SET focus_person_id=? WHERE id=?", focusID, treeID)
	parseResponse[WriteReceipt](t, researchRequest(h, c, "DELETE", focus, "", 6, 3), 200)
	f.count(t, 1, "SELECT count(*) FROM projects WHERE id=? AND focus_person_id IS NULL", treeID)
	f.count(t, 0, "SELECT count(*) FROM persons WHERE id=?", focusID)
	f.count(t, 1, "SELECT count(*) FROM persons WHERE id=?", foreignID)
	alias := projectID(100)
	f.exec(t, "INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id) SELECT ?,?,?,id FROM audit_log WHERE project_id=? AND revision=4", treeID, alias, targetID, treeID)
	aliasPath := tree + "/persons/" + alias
	resolved := parseResponse[PersonDetail](t, researchRequest(h, c, "GET", aliasPath, "", 0, 0), 200)
	if resolved.Resolution.Kind != "merged" || resolved.Resolution.CanonicalPersonId != targetID {
		t.Fatalf("Alias: %+v", resolved)
	}
	parseResponse[QuestionPage](t, researchRequest(h, c, "GET", tree+"/questions?subjectKind=person&subjectId="+alias, "", 0, 0), 200)
	checkProblem(t, researchRequest(h, c, "DELETE", aliasPath, "", 7, 4), 409, ProblemCodePersonMerged)
	blocked := parseResponse[Problem](t, researchRequest(h, c, "DELETE", target, "", 8, 4), 409)
	if blocked.Code != ProblemCodeDeleteBlocked {
		t.Fatalf("Löschcode: %+v", blocked)
	}
	if blocked.Blockers == nil || len(*blocked.Blockers) != 1 || (*blocked.Blockers)[0].Kind != "person_redirect" {
		t.Fatalf("Weiterleitungsschutz: %+v", blocked)
	}
	checkProblem(t, researchRequest(h, c, "GET", other+"/persons/"+alias, "", 0, 0), 404, ProblemCodeNotFound)
	checkProblem(t, researchRequest(h, c, "GET", tree+"/persons/"+foreignID, "", 0, 0), 404, ProblemCodeNotFound)
	checkProblem(t, researchRequest(h, c, "GET", tree+"/persons/"+alias+"/resolution", "", 0, 0), 503, ProblemCodeTemporarilyUnavailable)
	checkProblem(t, researchRequest(h, c, "GET", tree+"/persons/unknown/fiction", "", 0, 0), 404, ProblemCodeNotFound)
	checkProblem(t, researchRequest(h, nil, "GET", external, "", 0, 0), 401, ProblemCodeSessionRequired)
	f.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Fiktiver Viewer'),(?,'Fiktiver Editor'),(?,'Fiktiver Außenstehender')", projectID(110), projectID(111), projectID(112))
	f.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'viewer'),(?,?,'editor')", treeID, projectID(110), treeID, projectID(111))
	viewer, vc := f.authenticated(t, projectID(110))
	editor, ec := f.authenticated(t, projectID(111))
	outsider, oc := f.authenticated(t, projectID(112))
	parseResponse[PersonDetail](t, researchRequest(viewer, vc, "GET", target, "", 0, 0), 200)
	checkProblem(t, researchRequest(viewer, vc, "DELETE", target, "", 9, 4), 403, ProblemCodePermissionDenied)
	checkProblem(t, researchRequest(outsider, oc, "GET", target, "", 0, 0), 404, ProblemCodeNotFound)
	checkProblem(t, researchRequest(editor, ec, "POST", tree+"/persons", `{"names":[]}`, 4, 2), 409, ProblemCodeOperationIdReused)
	f.exec(t, `CREATE TRIGGER test_fail_person_audit BEFORE INSERT ON audit_log WHEN NEW.action='createPerson'
		BEGIN SELECT RAISE(ABORT,'fiktiver Testfehler'); END`)
	checkProblem(t, researchRequest(editor, ec, "POST", tree+"/persons", `{"names":[]}`, 10, 4), 500, ProblemCodeInternalError)
	f.count(t, 1, "SELECT count(*) FROM persons WHERE project_id=?", treeID)
	f.count(t, 4, "SELECT revision FROM projects WHERE id=?", treeID)
	f.exec(t, "DROP TRIGGER test_fail_person_audit")

	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for _, n := range []int{10, 11} {
		wg.Go(func() { statuses <- researchRequest(editor, ec, "POST", tree+"/persons", `{"names":[]}`, n, 4).Code })
	}
	wg.Wait()
	close(statuses)
	results := make(map[int]int)
	for status := range statuses {
		results[status]++
	}
	if results[201] != 1 || results[412] != 1 {
		t.Fatalf("Konkurrierende Vorrevision: %v", results)
	}
	f.count(t, 5, "SELECT revision FROM projects WHERE id=?", treeID)
	f.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
}

func TestPersonProjectionsWithSyntheticRelations(t *testing.T) {
	f := openProjectFixture(t)
	h, cookie := f.authenticated(t, f.actor)
	tree, _ := createTestProject(t, h, cookie, 1, "Fiktive Projektionsdaten")
	treeID := strings.TrimPrefix(tree, projectCollection+"/")
	res := researchRequest(h, cookie, "POST", tree+"/persons", `{"names":[{"ref":"primary","kind":"given","name":{"full":"山田こはる"}}]}`, 2, 1)
	person := res.Header().Get("Location")
	personID := parseResponse[WriteReceipt](t, res, 201).Created[0].Id
	place := projectID(201)
	f.exec(t, "INSERT INTO places(project_id,id) VALUES (?,?)", treeID, place)
	f.exec(t, "INSERT INTO place_names(project_id,id,place_id,name,search_key,is_display) VALUES (?,?,?,'Fiktiver Hof','fiktiver hof',1)", treeID, projectID(202), place)
	denied := fmt.Sprintf(`{"reason":"Fiktive Angabe verneint","changes":[{"kind":"record_life","eventKind":"birth","occurred":false,"date":{"kind":"unknown","qualifier":"unqualified"},"place":{"placeId":%q,"originalText":"Hoff Fiktiv"}}]}`, place)
	parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", person+"/changes", denied, 3, 2), 200)
	getProfile := func() PersonDetail {
		t.Helper()
		return parseResponse[PersonDetail](t, researchRequest(h, cookie, "GET", person, "", 0, 0), 200)
	}
	getPeople := func(query string) PersonPage {
		t.Helper()
		return parseResponse[PersonPage](t, researchRequest(h, cookie, "GET", tree+"/persons?"+query, "", 0, 0), 200)
	}
	profile := getProfile()
	if profile.Person.Birth.Occurrence != "denied" || profile.Person.Birth.Date != nil || profile.Person.Birth.Place != nil || len(profile.RecentEvents) != 0 {
		t.Fatalf("Verneintes Vorkommen: %+v", profile)
	}
	if len(getPeople("birthPlaceId="+place).Items) != 0 || len(getPeople("missingBirthDate=true").Items) != 1 {
		t.Fatal("Ein verneintes Vorkommen ging in die Filterprojektion ein")
	}
	parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", person+"/changes",
		`{"reason":"Fiktive Geburtsangabe bestätigt","changes":[{"kind":"record_life","eventKind":"birth","occurred":true}]}`, 4, 3), 200)
	profile = getProfile()
	if profile.Person.Birth.Occurrence != "affirmed" || profile.Person.Birth.Date == nil ||
		valueOr(profile.Person.Birth.Place.DisplayName, "") != "Fiktiver Hof" {
		t.Fatalf("Bestätigtes Vorkommen mit unbekanntem Datum: %+v", profile)
	}
	if len(getPeople("missingBirthDate=true&birthPlaceId="+place+"&q="+url.QueryEscape("山田")).Items) != 1 {
		t.Fatal("Ortsfilter und explizit unbekanntes Datum liefern keine konsistente Seite")
	}
	parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", person+"/changes",
		`{"reason":"Fiktive Datierung","changes":[{"kind":"record_life","eventKind":"birth","date":{"kind":"single","qualifier":"calculated","start":{"calendar":"julian","year":1700,"month":2,"day":29}}}]}`, 5, 4), 200)
	profile = getProfile()
	if len(getPeople("missingBirthDate=false&birthPlaceId="+place+"&sort=name").Items) != 1 || valueOr(profile.Person.Birth.Place.Value.OriginalText, "") != "Hoff Fiktiv" {
		t.Fatal("Ein Datumswechsel hat die Ortsvariante verändert")
	}
	e := profile.RecentEvents[0].Event
	f.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetisches Register','register')", treeID, projectID(203))
	for i, claim := range []string{*e.DateAssertionId, *e.PlaceAssertionId} {
		citation, group := projectID(210+i), projectID(220+i)
		f.exec(t, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", treeID, citation, projectID(203))
		f.exec(t, "INSERT INTO evidence(project_id,assertion_id,citation_id) VALUES (?,?,?)", treeID, claim, citation)
		f.exec(t, "INSERT INTO report_groups(project_id,id,event_id,citation_id,locator) VALUES (?,?,?,?,'1')", treeID, group, e.Id, citation)
		f.exec(t, "INSERT INTO report_members SELECT project_id,?,?,?,question_id,id FROM assertions WHERE project_id=? AND id=?", group, e.Id, citation, treeID, claim)
	}
	for i, mime := range []string{"application/pdf", "image/png", "image/webp"} {
		id := projectID(230 + i)
		f.exec(t, "INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state) VALUES (?,?,'synthetisch',?,1,?,'available')",
			treeID, id, mime, "media/"+treeID+"/"+id)
		f.exec(t, "INSERT INTO media_links(project_id,id,linked_media_id,person_id) VALUES (?,?,?,?)", treeID, projectID(240+i), id, personID)
	}
	f.exec(t, "INSERT INTO notes(project_id,id,title,body) VALUES (?,?,'Fiktive Notiz','Fiktiver Text')", treeID, projectID(250))
	f.exec(t, "INSERT INTO note_links(project_id,id,linked_note_id,person_id) VALUES (?,?,?,?)", treeID, projectID(251), projectID(250), personID)
	f.exec(t, "INSERT INTO citation_context(project_id,id,context_citation_id,person_id) VALUES (?,?,?,?)", treeID, projectID(252), projectID(210), personID)
	family := projectID(253)
	f.exec(t, "INSERT INTO families(project_id,id,label) VALUES (?,?,'Fiktiver Verband')", treeID, family)
	f.exec(t, "INSERT INTO questions(project_id,id,kind,person_id,category,slot) VALUES (?,?,'membership',?,'child',?)", treeID, projectID(254), personID, projectID(254))
	f.exec(t, "INSERT INTO assertions(project_id,id,question_id,kind,family_value_id,flag_value,is_preferred) VALUES (?,?,?,'membership',?,1,1)", treeID, projectID(255), projectID(254), family)
	f.exec(t, "UPDATE families SET label=NULL WHERE id=?", family)
	f.exec(t, "INSERT INTO questions(project_id,id,kind,person_id,category,slot) VALUES (?,?,'membership',?,'adult',?)", treeID, projectID(256), personID, projectID(256))
	f.exec(t, "INSERT INTO assertions(project_id,id,question_id,kind,family_value_id,flag_value,is_preferred) VALUES (?,?,?,'membership',?,1,1)", treeID, projectID(257), projectID(256), family)
	profile = getProfile()
	e = profile.RecentEvents[0].Event
	if !e.MixedReportOrigins || e.DateOrigins == nil || e.PlaceOrigins == nil || valueOr(profile.Person.PortraitMediaId, "") != projectID(231) ||
		profile.NoteCount != 1 || profile.CitationCount != 2 || profile.FamilyCount != 1 || profile.Families[0].ChildCount != 1 || profile.Families[0].AdultCount != 1 || profile.Families[0].Label != "山田こはる" {
		t.Fatalf("Befund-, Porträt- oder Kontextprojektion: %+v / %+v", profile, e)
	}
	result := parseResponse[Problem](t, researchRequest(h, cookie, "DELETE", person, "", 6, 5), 409)
	kinds := map[ObjectKind]bool{}
	for _, ref := range *result.Blockers {
		kinds[ref.Kind] = true
	}
	for _, kind := range []ObjectKind{"event", "question", "note", "citation", "media"} {
		if !kinds[kind] {
			t.Errorf("Löschblocker %s fehlt: %+v", kind, result)
		}
	}
	f.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
}

func TestResearchValidationAndCursorIsolation(t *testing.T) {
	f := openProjectFixture(t)
	h, cookie := f.authenticated(t, f.actor)
	tree, _ := createTestProject(t, h, cookie, 1, "Fiktive Cursorprüfung")
	other, _ := createTestProject(t, h, cookie, 2, "Fremder synthetischer Bestand")
	treeID := strings.TrimPrefix(tree, projectCollection+"/")
	for _, body := range []string{
		`{}`, `{"names":null}`, `{"names":[],"names":[]}`, `{"names":[],"actorId":"client"}`,
		`{"names":[{"ref":"a","kind":"alias","name":{"full":"Fiktiv","script":null}}]}`,
	} {
		checkProblem(t, researchRequest(h, cookie, "POST", tree+"/persons", body, 3, 1), 400, ProblemCodeInvalidRequest)
	}
	created := parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", tree+"/persons", `{"names":[{"ref":"a","kind":"alias","name":{"full":"Fiktive A"}}]}`, 3, 1), 201)
	parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", tree+"/persons", `{"names":[]}`, 4, 2), 201)
	otherPerson := parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", other+"/persons", `{"names":[]}`, 5, 1), 201)
	page := parseResponse[PersonPage](t, researchRequest(h, cookie, "GET", tree+"/persons?limit=1", "", 0, 0), 200)
	path := tree + "/persons?cursor=" + url.QueryEscape(*page.NextCursor)
	checkProblem(t, researchRequest(h, cookie, "GET", path+"&q=fi", "", 0, 0), 400, ProblemCodeInvalidCursor)
	checkProblem(t, researchRequest(h, cookie, "GET", strings.Replace(path, tree, other, 1), "", 0, 0), 400, ProblemCodeInvalidCursor)
	f.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Synthetischer zweiter Editor')", projectID(301))
	f.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'editor')", treeID, projectID(301))
	h2, cookie2 := f.authenticated(t, projectID(301))
	checkProblem(t, researchRequest(h2, cookie2, "GET", path, "", 0, 0), 400, ProblemCodeInvalidCursor)
	personID := created.Created[0].Id
	q := researchRequest(h, cookie, "POST", tree+"/questions",
		fmt.Sprintf(`{"spec":{"kind":"parentage","personId":%q,"category":"biological"}}`, personID), 6, 3)
	parseResponse[WriteReceipt](t, q, 201)
	qPath := q.Header().Get("Location")
	for _, foreign := range []string{otherPerson.Created[0].Id, projectID(999)} {
		checkProblem(t, researchRequest(h, cookie, "POST", qPath+"/assertions", fmt.Sprintf(`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}}}`, foreign), 7, 4), 409, ProblemCodeReferenceConflict)
	}
	checkProblem(t, researchRequest(h, cookie, "POST", qPath+"/assertions", fmt.Sprintf(`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}}}`, personID), 7, 4), 422, ProblemCodeSelfRelationship)
	unknown := researchRequest(h, cookie, "POST", qPath+"/assertions", `{"value":{"kind":"parentage","parent":{"kind":"unknown","originalText":"Nicht verzeichnet"}}}`, 7, 4)
	parseResponse[WriteReceipt](t, unknown, 201)
	claim := parseResponse[Assertion](t, researchRequest(h, cookie, "GET", unknown.Header().Get("Location"), "", 0, 0), 200)
	parentage, err := claim.Value.AsParentageValueRead()
	if err != nil {
		t.Fatal(err)
	}
	parent, err := parentage.Parent.AsUnknownParent()
	if err != nil || valueOr(parent.OriginalText, "") != "Nicht verzeichnet" {
		t.Fatalf("unbekannter Elternteil: %+v %v", parent, err)
	}
	checkProblem(t, researchRequest(h, cookie, "POST", tree+"/preferences", fmt.Sprintf(`{"choices":[{"questionId":%q}],"reason":"Fiktiver Versuch"}`, claim.QuestionId), 8, 5), 400, ProblemCodeInvalidRequest)
}

func TestPersonNameCursorBoundsForUnicode(t *testing.T) {
	f := openProjectFixture(t)
	h, cookie := f.authenticated(t, f.actor)
	tree, _ := createTestProject(t, h, cookie, 1, "Synthetische Unicode-Namenssortierung")
	long := strings.Repeat("﷽", 250)
	body := fmt.Sprintf(`{"names":[{"ref":"primary","kind":"given","name":{"full":%q}}]}`, long)
	parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", tree+"/persons", body, 2, 1), 201)
	parseResponse[WriteReceipt](t, researchRequest(h, cookie, "POST", tree+"/persons", `{"names":[]}`, 3, 2), 201)
	path := tree + "/persons?sort=name&limit=1"
	first := parseResponse[PersonPage](t, researchRequest(h, cookie, "GET", path, "", 0, 0), 200)
	if len(first.Items) != 1 || first.Items[0].DisplayName.Label != long || first.NextCursor == nil || len(*first.NextCursor) > 512 {
		t.Fatalf("unicode name did not fit the person cursor: %d items", len(first.Items))
	}
	last := parseResponse[PersonPage](t, researchRequest(h, cookie, "GET", path+"&cursor="+url.QueryEscape(*first.NextCursor), "", 0, 0), 200)
	if len(last.Items) != 1 || last.Items[0].DisplayName.Selection != "unnamed" || last.NextCursor != nil {
		t.Fatalf("invalid second page: %+v", last)
	}
}
