package httpapi

import (
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func (a *familyTestAPI) source(title, kind string) string {
	a.t.Helper()
	out := a.call("POST", "/sources", fmt.Sprintf(`{"title":%q,"kind":%q}`, title, kind), 201)
	return createdKind(a.t, out, 201, "source")
}

func (a *familyTestAPI) newCitation(source, locator string) string {
	a.t.Helper()
	out := a.call("POST", "/citations", fmt.Sprintf(`{"sourceId":%q,"locator":%q}`, source, locator), 201)
	return createdKind(a.t, out, 201, "citation")
}

func (a *familyTestAPI) transcription(citation, body string) string {
	a.t.Helper()
	out := a.call("POST", "/citations/"+citation+"/transcriptions", fmt.Sprintf(`{"kind":"transcription","body":%q,"language":"de"}`, body), 201)
	return createdKind(a.t, out, 201, "transcription")
}

func TestSourceCitationAndTranscriptionRouter(t *testing.T) {
	a := openFamilyTestAPI(t)
	source := createdKind(t, a.call("POST", "/sources",
		`{"title":"Älteres Fiktivregister","kind":"church","author":"Fiktive Redaktion","description":"Synthetische Edition, 1910","url":"https://fiktiv.invalid/register","period":{"kind":"single","qualifier":"approximate","originalText":"umb 1900","start":{"calendar":"gregorian","year":1900}}}`, 201), 201, "source")
	secondSource := a.source("Älteres Fiktivregister", "church")
	a.source("Altes Fiktivblatt", "newspaper")
	path := "/sources/" + source
	detail := parseResponse[SourceDetail](t, a.call("GET", path, "", 200), 200)
	if detail.Period == nil || detail.Period.Projection == nil || valueOr(detail.Source.Author, "") != "Fiktive Redaktion" ||
		valueOr(detail.Url, "") != "https://fiktiv.invalid/register" {
		t.Fatalf("Quellendetail: %+v", detail)
	}

	list := func(query string) SourcePage {
		return parseResponse[SourcePage](t, a.call("GET", "/sources"+query, "", 200), 200)
	}
	first := list("?q=aelteres&kind=church")
	if len(first.Items) != 0 {
		t.Fatalf("Suchpräfix wurde über Unicode-Normalisierung hinaus verändert: %+v", first)
	}
	first = list("?q=%C3%84lter&kind=church&limit=1")
	if len(first.Items) != 1 || first.Items[0].Id != source || first.NextCursor == nil {
		t.Fatalf("Quellenpagination: %+v", first)
	}
	cursor := url.QueryEscape(*first.NextCursor)
	second := list("?q=alter&kind=church&cursor=" + cursor)
	if len(second.Items) != 1 || second.Items[0].Id != secondSource || second.NextCursor != nil {
		t.Fatalf("Zweite Quellenseite: %+v", second)
	}
	a.call("GET", "/sources?q=ander&kind=church&cursor="+cursor, "", 400)
	a.call("GET", "/sources?q=x", "", 422)
	a.call("GET", "/sources?kind=Not_valid", "", 400)
	a.call("PUT", path, `{"title":"Älteres Fiktivregister, revidiert","kind":"church","description":"Korrigierte Editionsangabe"}`, 200)
	a.call("GET", "/sources?q=alter&kind=church&cursor="+cursor, "", 409)
	a.fixture.count(t, 0, "SELECT count(*) FROM historical_dates WHERE project_id=?", a.project)
	if detail := parseResponse[SourceDetail](t, a.call("GET", path, "", 200), 200); detail.Period != nil || detail.Source.Author != nil || detail.Url != nil {
		t.Fatalf("PUT hat optionale Felder erhalten: %+v", detail)
	}

	repository, holding := projectID(4701), projectID(4702)
	a.fixture.exec(t, "INSERT INTO repositories(project_id,id,name) VALUES (?,?,'Synthetisches Archiv')", a.project, repository)
	a.fixture.exec(t, "INSERT INTO holdings(project_id,id,source_id,repository_id,signature,collection) VALUES (?,?,?,?,'A 15','Fiktivbestand')",
		a.project, holding, source, repository)
	withHolding := fmt.Sprintf(`{"sourceId":%q,"locator":"Bl. 5, Nr. 12","holdingId":%q,"accessNote":"Synthetischer Hinweis"}`, source, holding)
	a.call("POST", "/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Bl. 5, Nr. 12","holdingId":%q}`, secondSource, holding), 409)
	one := createdKind(t, a.call("POST", "/citations", withHolding, 201), 201, "citation")
	two := a.newCitation(source, "Bl. 5, Nr. 12")
	citationPath := "/citations/" + one
	replacement := fmt.Sprintf(`{"locator":"Bl. 5,  Nr. 12","holdingId":%q,"accessNote":"Ergänzung"}`, holding)
	a.call("PUT", citationPath, replacement, 200)
	pagePath := "/citations?sourceId=" + source + "&limit=1"
	citations := parseResponse[CitationPage](t, a.call("GET", pagePath, "", 200), 200)
	if len(citations.Items) != 1 || citations.Items[0].Id != one || citations.NextCursor == nil ||
		valueOr(citations.Items[0].HoldingId, "") != holding {
		t.Fatalf("Fundstellen mit und ohne Aufbewahrung: %+v", citations)
	}
	if next := parseResponse[CitationPage](t, a.call("GET", pagePath+"&cursor="+url.QueryEscape(*citations.NextCursor), "", 200), 200); len(next.Items) != 1 || next.Items[0].Id != two {
		t.Fatalf("Zweite Fundstellenseite: %+v", next)
	}
	detail = parseResponse[SourceDetail](t, a.call("GET", path, "", 200), 200)
	if detail.Source.CitationCount != 2 || detail.HoldingCount != 1 {
		t.Fatalf("Quellenzähler: %+v", detail)
	}

	const text = "  Ännchen daß ſie hieß\r\nZweyte Zeile, e\u0301.\n\n"
	tx1, tx2 := a.transcription(one, text), a.transcription(one, text)
	otherText := a.transcription(two, text)
	textPath := citationPath + "/transcriptions"
	page := parseResponse[TranscriptionPage](t, a.call("GET", textPath+"?limit=1", "", 200), 200)
	if len(page.Items) != 1 || page.Items[0].Body != text || page.NextCursor == nil {
		t.Fatalf("Transkriptionsseite: %+v", page)
	}
	next := parseResponse[TranscriptionPage](t, a.call("GET", textPath+"?limit=1&cursor="+url.QueryEscape(*page.NextCursor), "", 200), 200)
	if len(next.Items) != 1 || next.Items[0].Id != tx2 || next.Items[0].Body != text {
		t.Fatalf("Identische Texte wurden zusammengeführt: %+v", next)
	}
	a.call("GET", textPath+"/"+otherText, "", 404)
	a.call("PUT", textPath+"/"+tx1, `{"kind":"translation","body":"Synthetische Übersetzung","label":"Zweite Deutung"}`, 200)
	if tx := parseResponse[Transcription](t, a.call("GET", textPath+"/"+tx1, "", 200), 200); tx.Body != "Synthetische Übersetzung" || tx.Kind != "translation" || tx.Language != nil {
		t.Fatalf("Editierte Fassung: %+v", tx)
	}
	a.call("DELETE", textPath+"/"+tx1, "", 200)
	a.call("DELETE", "/citations/"+two, "", 200)
	a.fixture.count(t, 0, "SELECT count(*) FROM transcriptions WHERE project_id=? AND citation_id=?", a.project, two)
	assertSourceBlocker(t, a, path, "holding", holding)
	assertSourceBlocker(t, a, path, "citation", one)
	a.call("DELETE", "/sources/"+secondSource, "", 200)
	a.call("GET", "/sources/"+secondSource, "", 404)
	a.call("GET", path+"/holdings", "", 503)
	a.call("GET", "/repositories", "", 503)
	checkProblem(t, researchRequest(a.handler, a.cookie, "GET", a.tree+"/unbekannte-forschungsroute", "", 0, 0), 404, ProblemCodeNotFound)
}

func assertSourceBlocker(t *testing.T, a *familyTestAPI, path string, kind ObjectKind, id string) {
	t.Helper()
	p := parseResponse[Problem](t, a.call("DELETE", path, "", 409), 409)
	if p.Code != ProblemCodeDeleteBlocked || p.Blockers == nil || !slices.Contains(*p.Blockers, ResourceRef{Kind: kind, Id: id}) {
		t.Fatalf("%s ohne erwarteten Blocker %s: %+v", path, kind, p)
	}
}

func TestEvidencePreservesConflictingResearchAndReportMembers(t *testing.T) {
	a := openFamilyTestAPI(t)
	child, parent := a.person("Fiktive Ilse"), a.person("Fiktiver Finn")
	family, fam := a.family("Fiktiver Verband", parentageFixture(existing(parent), existing(child), "biological", true, ""))
	parentage := createdKind(t, fam, 201, "assertion")
	firstSource, secondSource := a.source("Fiktivregister", "civil"), a.source("Fiktivchronik", "book")
	c1, c2 := a.newCitation(firstSource, "Blatt 4, Nr. 11"), a.newCitation(secondSource, "Seite 4")
	t1, t2 := a.transcription(c1, "Anno 1900\nzu Fiktivhain"), a.transcription(c2, "Anno 1901\nSchreibfehler möglich")

	birth := createdKind(t, a.call("POST", "/events", eventBody("birth", "person", child,
		`,"occurred":true,"date":`+yearOnlyBirth+`,"place":{"originalText":"zu Fiktivhain"}`), 201), 201, "event")
	birthPath := "/events/" + birth
	detail := parseResponse[EventDetail](t, a.call("GET", birthPath, "", 200), 200)
	dateQuestion, placeQuestion := selectedEventQuestion(t, detail, "event_date"), selectedEventQuestion(t, detail, "event_place")
	original, _ := dateQuestion.PreferredAssertionId.Get()
	place, _ := placeQuestion.PreferredAssertionId.Get()

	ev := func(assertion, citation string) string { return "/assertions/" + assertion + "/evidence/" + citation }
	a.call("PUT", ev(original, c1), fmt.Sprintf(`{"direction":"supports","quality":"high","transcriptionId":%q}`, t1), 200)
	a.call("PUT", ev(place, c1), fmt.Sprintf(`{"direction":"supports","transcriptionId":%q}`, t1), 200)
	a.call("PUT", ev(parentage, c1), `{"direction":"unassessed"}`, 200)

	altBody := fmt.Sprintf(`{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"estimated","start":{"calendar":"gregorian","year":1901}}},
		"researchStatus":"provisional","supersedesId":%q,"reason":"Synthetische Gegenüberlieferung",
		"evidence":[{"kind":"existing","citationId":%q,"assessment":{"direction":"supports","transcriptionId":%q}},
		            {"kind":"existing","citationId":%q,"assessment":{"direction":"contradicts"}}]}`, original, c2, t2, c1)
	alt := createdKind(t, a.call("POST", "/questions/"+dateQuestion.Id+"/assertions", altBody, 201), 201, "assertion")
	a.call("PUT", ev(original, c2), `{"direction":"mixed"}`, 422)
	a.call("PUT", ev(original, c2), `{"direction":"mixed","reason":"   "}`, 422)
	a.call("PUT", ev(original, c2), fmt.Sprintf(`{"direction":"contradicts","transcriptionId":%q}`, t1), 409)
	a.call("PUT", ev(original, c2), `{"direction":"contradicts","quality":"low","reason":"Abweichende Jahreszahl"}`, 200)

	type reportFixture struct {
		id, citation, text string
		assertions         []string
	}
	r1, r2 := projectID(4711), projectID(4712)
	for _, report := range []reportFixture{{r1, c1, t1, []string{original, place}}, {r2, c2, t2, []string{alt}}} {
		a.fixture.exec(t, "INSERT INTO report_groups(project_id,id,event_id,citation_id,locator,transcription_id) VALUES (?,?,?,?,'Synthetische Passage',?)",
			a.project, report.id, birth, report.citation, report.text)
		for _, id := range report.assertions {
			a.fixture.exec(t, "INSERT INTO report_members SELECT project_id,?,?,?,question_id,id FROM assertions WHERE project_id=? AND id=?",
				report.id, birth, report.citation, a.project, id)
		}
	}
	assess := fmt.Sprintf(`{"direction":"mixed","quality":"medium","reason":"Randnotiz weicht ab","transcriptionId":%q,"excerptLocator":"Zeile 2"}`, t1)
	revision := a.revision
	updated := a.call("PUT", ev(original, c1), assess, 200)
	replayed := researchRequest(a.handler, a.cookie, "PUT", a.tree+ev(original, c1), assess, a.op, revision)
	if replayed.Code != 200 || updated.Body.String() != replayed.Body.String() {
		t.Fatalf("Belegreplay: %d %s", replayed.Code, replayed.Body)
	}
	if p := parseResponse[EventDetail](t, a.call("GET", birthPath, "", 200), 200); valueOr(p.Entry.Event.DateAssertionId, "") != original {
		t.Fatalf("Belegbewertung änderte die Präferenz: %+v", p.Entry.Event)
	}
	a.call("POST", "/preferences", preferenceFixture(choiceFixture(dateQuestion.Id, alt)), 200)

	contextPath := "/citations/" + c1 + "/context"
	a.call("PUT", contextPath+"/person/"+child, `{"originalText":"Synthetischer Kontext"}`, 200)
	a.call("PUT", contextPath+"/person/"+child, `{"originalText":"Fiktiver historischer Bezug"}`, 200)
	a.call("PUT", contextPath+"/family/"+strings.TrimPrefix(family, "/families/"), `{}`, 200)
	a.call("PUT", contextPath+"/event/"+birth, `{}`, 200)
	contextPage := parseResponse[CitationContextPage](t, a.call("GET", contextPath+"?limit=2", "", 200), 200)
	if len(contextPage.Items) != 2 || contextPage.Items[0].Target.Kind != "event" || contextPage.Items[1].Target.Kind != "family" || contextPage.NextCursor == nil {
		t.Fatalf("Kontextseite: %+v", contextPage)
	}
	ct := parseResponse[CitationContextPage](t, a.call("GET", contextPath+"?cursor="+url.QueryEscape(*contextPage.NextCursor), "", 200), 200)
	if len(ct.Items) != 1 || ct.Items[0].Target.Id != child || valueOr(ct.Items[0].OriginalText, "") != "Fiktiver historischer Bezug" {
		t.Fatalf("Kontextersetzung: %+v", ct)
	}
	filtered := parseResponse[CitationPage](t, a.call("GET", "/citations?targetKind=person&targetId="+child+"&sourceId="+firstSource, "", 200), 200)
	if len(filtered.Items) != 1 || filtered.Items[0].Id != c1 || filtered.Items[0].ContextCount != 3 {
		t.Fatalf("Kombinierter Kontextfilter: %+v", filtered)
	}
	a.call("GET", "/citations?targetKind=person", "", 400)

	personPath := "/persons/" + child
	profile := parseResponse[PersonDetail](t, a.call("GET", personPath, "", 200), 200)
	timeline := parseResponse[TimelinePage](t, a.call("GET", personPath+"/timeline", "", 200), 200)
	personCitations := parseResponse[CitationPage](t, a.call("GET", personPath+"/citations?limit=1", "", 200), 200)
	detail = parseResponse[EventDetail](t, a.call("GET", birthPath, "", 200), 200)
	if profile.CitationCount != 2 || len(personCitations.Items) != 1 || personCitations.NextCursor == nil ||
		personCitations.Items[0].Id != c1 || len(timeline.Items) != 1 ||
		valueOr(profile.Person.Birth.DateAssertionId, "") != alt || !reflect.DeepEqual(profile.Person.Birth.Date, timeline.Items[0].Event.Date) ||
		detail.ReportGroupCount != 2 || !detail.Entry.Event.MixedReportOrigins || detail.Entry.Event.DateOrigins == nil ||
		!slices.Equal(detail.Entry.Event.DateOrigins.GroupIds, []string{r2}) || !slices.Equal(detail.Entry.Event.PlaceOrigins.GroupIds, []string{r1}) {
		t.Fatalf("Profil, Zeitleiste und Befundherkunft: %+v %+v", profile, detail)
	}
	page2 := parseResponse[CitationPage](t, a.call("GET", personPath+"/citations?cursor="+url.QueryEscape(*personCitations.NextCursor), "", 200), 200)
	if len(page2.Items) != 1 || page2.Items[0].Id != c2 || page2.NextCursor != nil {
		t.Fatalf("Deduplizierte Personenfundstellen: %+v", page2)
	}
	for pair, want := range map[string]EvidenceDirection{original: "mixed", alt: "contradicts", parentage: "unassessed", place: "supports"} {
		evidence := parseResponse[EvidencePage](t, a.call("GET", "/assertions/"+pair+"/evidence", "", 200), 200)
		if len(evidence.Items) == 0 || evidence.Items[0].CitationId != c1 || evidence.Items[0].Direction != want {
			t.Fatalf("Gerichtete Zuordnung %s: %+v", pair, evidence)
		}
	}
	statementEvidence := parseResponse[EvidencePage](t, a.call("GET", "/assertions/"+original+"/evidence?limit=1", "", 200), 200)
	statementEvidence2 := parseResponse[EvidencePage](t, a.call("GET", "/assertions/"+original+"/evidence?cursor="+url.QueryEscape(valueOr(statementEvidence.NextCursor, "")), "", 200), 200)
	if len(statementEvidence2.Items) != 1 || statementEvidence2.Items[0].Direction != "contradicts" {
		t.Fatalf("Mehrere Belege zur Aussage: %+v", statementEvidence2)
	}
	linked := parseResponse[EvidencePage](t, a.call("GET", "/citations/"+c1+"/evidence?limit=2", "", 200), 200)
	follow := parseResponse[EvidencePage](t, a.call("GET", "/citations/"+c1+"/evidence?cursor="+url.QueryEscape(valueOr(linked.NextCursor, "")), "", 200), 200)
	if len(linked.Items) != 2 || len(follow.Items) != 2 || linked.Items[1].AssertionId >= follow.Items[0].AssertionId {
		t.Fatalf("Inverse Belegpagination: %+v %+v", linked, follow)
	}

	assertSourceBlocker(t, a, ev(original, c1), "report_group", r1)
	assertSourceBlocker(t, a, "/citations/"+c1, "report_group", r1)
	assertSourceBlocker(t, a, "/citations/"+c1+"/transcriptions/"+t1, "report_group", r1)
	assertSourceBlocker(t, a, personPath, "event", birth)
	assertSourceBlocker(t, a, family, "citation", c1)
	assertSourceBlocker(t, a, birthPath, "report_group", r1)
	checkProblem(t, a.call("PUT", "/citations/"+c1, `{"locator":"Anderes Registerblatt"}`, 409), 409, ProblemCodeCitationLocked)
	checkProblem(t, a.call("PUT", "/citations/"+c1+"/transcriptions/"+t1, `{"kind":"transcription","body":"Eine neue Lesart"}`, 409), 409, ProblemCodeTranscriptionLocked)
	a.call("PUT", "/citations/"+c1, `{"locator":"Blatt 4,  Nr. 11","accessNote":"Synthetischer Suchhinweis"}`, 200)
	a.call("PUT", "/citations/"+c1+"/transcriptions/"+t1, `{"kind":"transcription","body":"Anno 1900\nzu Fiktivhain","language":"de","label":"Erste Fassung"}`, 200)
	a.call("DELETE", contextPath+"/person/"+child, "", 200)
	a.call("DELETE", contextPath+"/person/"+child, "", 404)
	a.call("DELETE", ev(alt, c1), "", 200)
	a.fixture.count(t, 3, "SELECT count(*) FROM report_members WHERE project_id=?", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM evidence WHERE project_id=? AND assertion_id=? AND citation_id=? AND direction='mixed'", a.project, original, c1)
	a.call("GET", birthPath+"/report-groups", "", 503)

	familyID := strings.TrimPrefix(family, "/families/")
	familyEvent := createdKind(t, a.call("POST", "/events", eventBody("residence", "family", familyID,
		`,"date":`+yearOnlyBirth), 201), 201, "event")
	familyEventPath := "/events/" + familyEvent
	familyDate := selectedEventQuestion(t, parseResponse[EventDetail](t, a.call("GET", familyEventPath, "", 200), 200), "event_date")
	familyAlternative := createdKind(t, a.call("POST", "/questions/"+familyDate.Id+"/assertions", altBodyForFamily(c2), 201), 201, "assertion")
	familyView := parseResponse[FamilyDetail](t, a.call("GET", family, "", 200), 200)
	if len(familyView.RecentEvents) != 1 || familyView.RecentEvents[0].Event.Id != familyEvent ||
		len(familyView.RecentEvents[0].Alternatives) != 1 ||
		familyView.RecentEvents[0].Alternatives[0].AssertionId != familyAlternative ||
		familyView.RecentEvents[0].Alternatives[0].EvidenceCount != 1 {
		t.Fatalf("Familienprojektion mit Belegen: %+v", familyView.RecentEvents)
	}

	deletion := headersForOperation(0, fmt.Sprint(a.revision))
	deletion.Set("Confirm-Project-Deletion", "delete")
	if r := testRequest(a.handler, "DELETE", a.tree, nil, deletion, a.cookie); r.Code != 204 {
		t.Fatalf("Projektlöschung mit Quellen und Gruppen: %d %s", r.Code, r.Body)
	}
	for _, table := range []string{"sources", "citations", "transcriptions", "citation_context", "evidence", "report_groups", "report_members", "audit_log"} {
		a.fixture.count(t, 0, "SELECT count(*) FROM "+table+" WHERE project_id=?", a.project)
	}
	a.fixture.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
}

func altBodyForFamily(citation string) string {
	return fmt.Sprintf(`{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"estimated","start":{"calendar":"gregorian","year":1901}}},
		"evidence":[{"kind":"existing","citationId":%q,"assessment":{"direction":"supports"}}]}`, citation)
}

func TestEvidenceAtomicityIsolationAndPermanentAssertionLock(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := a.person("Fiktive Noëmi")
	profile := parseResponse[PersonDetail](t, a.call("GET", "/persons/"+person, "", 200), 200)
	question := "/questions/" + profile.NameQuestions[0].Id + "/assertions"
	source := a.source("Synthetische Taufrolle", "church")
	citation := a.newCitation(source, "Nr. 7")
	local := "/citations/" + citation
	transcription := a.transcription(citation, "Fiktiver Originaltext")
	foreignTree, foreignReceipt := createTestProject(t, a.handler, a.cookie, 4800, "Fiktives Zweitprojekt")
	foreignProject := foreignReceipt.Created[0].Id
	foreignSource := createdKind(t, researchRequest(a.handler, a.cookie, "POST", foreignTree+"/sources",
		`{"title":"Zweites synthetisches Register","kind":"other"}`, 4801, 1), 201, "source")
	foreignCitation := createdKind(t, researchRequest(a.handler, a.cookie, "POST", foreignTree+"/citations",
		fmt.Sprintf(`{"sourceId":%q,"locator":"Eintrag 2"}`, foreignSource), 4802, 2), 201, "citation")
	foreignText := createdKind(t, researchRequest(a.handler, a.cookie, "POST", foreignTree+"/citations/"+foreignCitation+"/transcriptions",
		`{"kind":"transcription","body":"Privater synthetischer Zweittext"}`, 4803, 3), 201, "transcription")
	for _, path := range []string{"/sources/" + foreignSource, "/citations/" + foreignCitation, "/citations/" + foreignCitation + "/transcriptions", local + "/transcriptions/" + foreignText} {
		a.call("GET", path, "", 404)
	}
	for _, path := range []string{"/citations?sourceId=" + foreignSource, "/citations?targetKind=source&targetId=" + foreignSource} {
		a.call("GET", path, "", 404)
	}
	checkProblem(t, a.call("PUT", local+"/context/source/"+foreignSource, `{}`, 409), 409, ProblemCodeReferenceConflict)
	checkProblem(t, a.call("POST", "/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Synthetisch"}`, foreignSource), 409), 409, ProblemCodeReferenceConflict)
	refusedReplay := researchRequest(a.handler, a.cookie, "POST", a.tree+"/sources", `{"title":"Zweites synthetisches Register","kind":"other"}`, 4801, a.revision)
	checkProblem(t, refusedReplay, 409, ProblemCodeOperationIdReused)
	if strings.Contains(refusedReplay.Body.String(), foreignSource) || refusedReplay.Header().Get("Location") != "" {
		t.Fatal("Projektübergreifender Replay gab fremde Identität preis")
	}

	assertionBody := `{"value":{"kind":"name","name":{"full":"Noëmi, fiktive Lesart"}},"researchStatus":"provisional","evidence":[%s]}`
	newCitation := fmt.Sprintf(`{"kind":"new","citation":{"sourceId":%q,"locator":"Nr. 8"},"assessment":{"direction":"supports"}}`, source)
	existingCitation := func(id string) string {
		return fmt.Sprintf(`{"kind":"existing","citationId":%q,"assessment":{"direction":"unassessed"}}`, id)
	}
	bad := fmt.Sprintf(assertionBody, newCitation+","+existingCitation(foreignCitation))
	revision := a.revision
	checkProblem(t, a.call("POST", question, bad, 409), 409, ProblemCodeReferenceConflict)
	retry := a.op
	a.fixture.count(t, int(revision), "SELECT revision FROM projects WHERE id=?", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM assertions WHERE project_id=?", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM citations WHERE project_id=?", a.project)
	a.fixture.count(t, 0, "SELECT count(*) FROM evidence WHERE project_id=?", a.project)
	a.fixture.count(t, 0, "SELECT count(*) FROM audit_log WHERE operation_id=?", projectID(retry))

	valid := fmt.Sprintf(assertionBody, newCitation+","+existingCitation(citation))
	a.op--
	result := a.call("POST", question, valid, 201)
	assertion := createdKind(t, result, 201, "assertion")
	newID := createdKind(t, result, 201, "citation")
	if r := researchRequest(a.handler, a.cookie, "POST", a.tree+question, valid, retry, revision); r.Code != 201 ||
		r.Header().Get("Location") != result.Header().Get("Location") || r.Body.String() != result.Body.String() {
		t.Fatalf("Zusammengesetzter Replay: %d %s", r.Code, r.Body)
	}
	duplicate := fmt.Sprintf(assertionBody, existingCitation(citation)+","+existingCitation(citation))
	checkProblem(t, a.call("POST", question, duplicate, 409), 409, ProblemCodeReferenceConflict)
	a.fixture.count(t, 2, "SELECT count(*) FROM assertions WHERE project_id=?", a.project)
	a.fixture.count(t, 2, "SELECT count(*) FROM evidence WHERE project_id=?", a.project)
	ev := "/assertions/" + assertion + "/evidence/"
	checkProblem(t, a.call("PUT", ev+citation, fmt.Sprintf(`{"direction":"supports","transcriptionId":%q}`, foreignText), 409), 409, ProblemCodeReferenceConflict)
	checkProblem(t, researchRequest(a.handler, a.cookie, "PUT", a.tree+ev+citation, `{"direction":"supports"}`, 4804, revision), 412, ProblemCodeRevisionConflict)

	viewer, editor := projectID(4810), projectID(4811)
	for id, role := range map[string]string{viewer: "viewer", editor: "editor"} {
		a.fixture.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Fiktiver Benutzer')", id)
		a.fixture.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,?)", a.project, id, role)
	}
	viewerHandler, viewerCookie := a.fixture.authenticated(t, viewer)
	editorHandler, editorCookie := a.fixture.authenticated(t, editor)
	parseResponse[Transcription](t, researchRequest(viewerHandler, viewerCookie, "GET", a.tree+local+"/transcriptions/"+transcription, "", 0, 0), 200)
	checkProblem(t, researchRequest(viewerHandler, viewerCookie, "DELETE", a.tree+ev+citation, "", 4812, a.revision), 403, ProblemCodePermissionDenied)
	checkProblem(t, researchRequest(viewerHandler, viewerCookie, "GET", foreignTree+"/citations/"+foreignCitation+"/transcriptions/"+foreignText, "", 0, 0), 404, ProblemCodeNotFound)
	parseResponse[WriteReceipt](t, researchRequest(editorHandler, editorCookie, "PUT", a.tree+ev+citation,
		fmt.Sprintf(`{"direction":"supports","transcriptionId":%q}`, transcription), 4813, a.revision), 200)
	a.revision++
	checkProblem(t, researchRequest(viewerHandler, viewerCookie, "PUT", a.tree+ev+citation,
		fmt.Sprintf(`{"direction":"supports","transcriptionId":%q}`, transcription), 4813, a.revision-1), 403, ProblemCodePermissionDenied)

	a.call("DELETE", ev+citation, "", 200)
	a.call("DELETE", ev+newID, "", 200)
	checkProblem(t, a.call("PUT", "/assertions/"+assertion,
		`{"value":{"kind":"name","name":{"full":"Fiktiv überschrieben"}},"state":"active","researchStatus":"open","reason":"Inhalt geändert"}`, 409), 409, ProblemCodeAssertionLocked)
	a.fixture.count(t, 1, "SELECT content_locked FROM assertions WHERE project_id=? AND id=?", a.project, assertion)
	a.fixture.count(t, 0, "SELECT count(*) FROM evidence WHERE project_id=?", a.project)
	a.fixture.count(t, 2, "SELECT count(*) FROM audit_log WHERE project_id=? AND action='removeEvidence' AND json_array_length(json_extract(change_json, '$.references'))>=1", a.project)
	a.fixture.count(t, 0, "SELECT count(*) FROM audit_log WHERE project_id=? AND change_json LIKE '%Fiktiver Originaltext%'", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM transcriptions WHERE project_id=?", foreignProject)
}

func TestSourceCitationDeletionProtectsNotesMediaAndContext(t *testing.T) {
	a := openFamilyTestAPI(t)
	source := a.source("Fiktives Quellenkonvolut", "other")
	citation := a.newCitation(source, "Nr. 12")
	citationPath, sourcePath := "/citations/"+citation, "/sources/"+source
	otherSource := a.source("Zitierte Fiktivquelle", "other")
	context := citationPath + "/context/source/" + otherSource
	a.call("PUT", context, `{}`, 200)
	assertSourceBlocker(t, a, "/sources/"+otherSource, "citation", citation)
	assertSourceBlocker(t, a, citationPath, "source", otherSource)
	a.call("DELETE", context, "", 200)
	a.call("DELETE", "/sources/"+otherSource, "", 200)
	note, media := projectID(4820), projectID(4821)
	a.fixture.exec(t, "INSERT INTO notes(project_id,id,title,body) VALUES (?,?,'Synthetische Notiz','Fiktiver Forschungsinhalt')", a.project, note)
	a.fixture.exec(t, "INSERT INTO note_links(project_id,id,linked_note_id,source_id) VALUES (?,?,?,?)", a.project, projectID(4822), note, source)
	a.fixture.exec(t, "INSERT INTO note_links(project_id,id,linked_note_id,citation_id) VALUES (?,?,?,?)", a.project, projectID(4823), note, citation)
	a.fixture.exec(t, "INSERT INTO media(project_id,id,original_filename,mime_type,storage_path) VALUES (?,?,'synthetisch.png','image/png',?)",
		a.project, media, "media/"+a.project+"/"+media)
	a.fixture.exec(t, "INSERT INTO media_links(project_id,id,linked_media_id,source_id) VALUES (?,?,?,?)", a.project, projectID(4824), media, source)
	a.fixture.exec(t, "INSERT INTO media_links(project_id,id,linked_media_id,citation_id,segment) VALUES (?,?,?,?,?)",
		a.project, projectID(4825), media, citation, "Bereich 1")
	a.fixture.exec(t, "INSERT INTO media_links(project_id,id,linked_media_id,citation_id,segment) VALUES (?,?,?,?,?)",
		a.project, projectID(4826), media, citation, "Bereich 2")
	for _, path := range []string{sourcePath, citationPath} {
		assertSourceBlocker(t, a, path, "note", note)
		assertSourceBlocker(t, a, path, "media", media)
	}
	if detail := parseResponse[Citation](t, a.call("GET", citationPath, "", 200), 200); detail.MediaCount != 1 {
		t.Fatalf("Ein Medium mit mehreren Segmenten: %+v", detail)
	}
	deletion := headersForOperation(0, fmt.Sprint(a.revision))
	deletion.Set("Confirm-Project-Deletion", "delete")
	if out := testRequest(a.handler, "DELETE", a.tree, nil, deletion, a.cookie); out.Code != 204 {
		t.Fatalf("journal-backed project deletion expected 204, got %d: %s", out.Code, out.Body)
	}
	a.fixture.count(t, 0, "SELECT count(*) FROM citations WHERE project_id=?", a.project)
	a.fixture.count(t, 0, "SELECT count(*) FROM media WHERE project_id=?", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM file_journal WHERE project_id=? AND op='delete_prefix' AND state='done'", a.project)
}
