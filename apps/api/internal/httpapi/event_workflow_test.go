package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const yearOnlyBirth = `{"kind":"single","qualifier":"unqualified","originalText":"  im Jahre 1900  ","start":{"calendar":"gregorian","year":1900}}`

func eventBody(kind, subjectKind, id, fields string) string {
	return fmt.Sprintf(`{"kind":%q,"subject":{"kind":%q,"id":%q}%s}`, kind, subjectKind, id, fields)
}

func selectedEventQuestion(t *testing.T, event EventDetail, kind string) Question {
	t.Helper()
	for _, question := range event.Questions {
		if key, _ := question.Spec.Discriminator(); key == kind {
			return question
		}
	}
	t.Fatalf("fehlende Fachfrage %s", kind)
	return Question{}
}

func TestEventRouterResearchAndTimeline(t *testing.T) {
	a := openFamilyTestAPI(t)
	person, partner := a.person("Fiktive Ada"), a.person("Fiktiver Emil")
	family, _ := a.family("Fiktiver Verband", memberFixture(existing(person), "adult", true, ""), episodeFixture("erste", existing(person), existing(partner)))
	fd := parseResponse[FamilyDetail](t, a.call("GET", family, "", 200), 200)
	episode := fd.Episodes[0].Id
	place := createdKind(t, a.call("POST", "/places", `{"names":[{"name":"Falkenfeld","kind":"current"}]}`, 201), 201, "place")

	createEvent := func(kind, subject, id, fields string) string {
		t.Helper()
		return createdKind(t, a.call("POST", "/events", eventBody(kind, subject, id, fields), 201), 201, "event")
	}
	getEvent := func(id string) EventDetail {
		return parseResponse[EventDetail](t, a.call("GET", "/events/"+id, "", 200), 200)
	}
	withPlace := fmt.Sprintf(`,"place":{"placeId":%q,"originalText":"  zu Valckenfelt  "}`, place)
	body := eventBody("birth", "person", person, `,"occurred":true,"date":`+yearOnlyBirth+withPlace)
	startRev := a.revision
	created := a.call("POST", "/events", body, 201)
	birth := createdKind(t, created, 201, "event")
	replay := researchRequest(a.handler, a.cookie, "POST", a.tree+"/events", body, a.op, startRev)
	if replay.Code != 201 || replay.Header().Get("Location") != created.Header().Get("Location") || replay.Body.String() != created.Body.String() {
		t.Fatalf("Replay: %d %s", replay.Code, replay.Body)
	}
	if p := parseResponse[Problem](t, a.call("POST", "/events", body, 409), 409); p.Code != ProblemCodeDuplicateEvent {
		t.Fatalf("Geburtsanker: %+v", p)
	}
	marriage := createEvent("marriage", "episode", episode, `,"occurred":true,"date":{"kind":"single","qualifier":"unqualified","start":{"calendar":"julian","year":1700,"month":2,"day":29}}`+withPlace)
	familyEvent := createEvent("adoption", "family", strings.TrimPrefix(family, "/families/"), `,"occurred":true`)
	openEvent := createEvent("residence", "person", person, `,"place":{"parts":["bei Fiktivhain","unbekanntes Kirchspiel"]}`)
	another := createEvent("residence", "person", person, `,"date":{"kind":"text","qualifier":"unqualified","originalText":"  am Fest der Fiktiven  "}`)
	denied := createEvent("death", "person", person, `,"occurred":false,"date":`+yearOnlyBirth)
	createEvent("occupation", "person", partner, `,"date":{"kind":"unknown","qualifier":"unqualified"}`)

	b := getEvent(birth)
	if b.Entry.Event.Date == nil || b.Entry.Event.Date.Projection == nil ||
		*b.Entry.Event.Date.Projection.UpperDayExclusive-*b.Entry.Event.Date.Projection.LowerDay != 365 {
		t.Fatalf("Jahrespräzision verloren: %+v", b)
	}
	dateQuestion := selectedEventQuestion(t, b, "event_date")
	placeQuestion := selectedEventQuestion(t, b, "event_place")
	originalDate, _ := dateQuestion.PreferredAssertionId.Get()
	originalPlace, _ := placeQuestion.PreferredAssertionId.Get()
	altPayload := `{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"estimated","originalText":"wohl 1901","start":{"calendar":"gregorian","year":1901}}},"reason":"Synthetische Lesart","supersedesId":` + fmt.Sprintf("%q", originalDate) + `}`
	alternative := createdKind(t, a.call("POST", "/questions/"+dateQuestion.Id+"/assertions", altPayload, 201), 201, "assertion")
	unresolved := createdKind(t, a.call("POST", "/questions/"+placeQuestion.Id+"/assertions",
		`{"value":{"kind":"event_place","place":{"originalText":"bei der Fiktivmühle","parts":["Fiktivmühle"]}}}`, 201), 201, "assertion")

	// Future research resources are synthetic SQL fixtures. The API reads them
	// through existing relations and preserves their IDs on selection change.
	source, firstCitation, secondCitation := projectID(910), projectID(911), projectID(912)
	firstGroup, secondGroup := projectID(913), projectID(914)
	a.fixture.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetisches Register','register')", a.project, source)
	addReport := func(group, citation string, assertions ...string) {
		t.Helper()
		a.fixture.exec(t, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", a.project, citation, source)
		a.fixture.exec(t, "INSERT INTO report_groups(project_id,id,event_id,citation_id,locator) VALUES (?,?,?,?,'1')", a.project, group, birth, citation)
		for _, id := range assertions {
			a.fixture.exec(t, "INSERT INTO evidence(project_id,assertion_id,citation_id,direction) VALUES (?,?,?,'supports')", a.project, id, citation)
			a.fixture.exec(t, "INSERT INTO report_members SELECT project_id,?,?,?,question_id,id FROM assertions WHERE project_id=? AND id=?",
				group, birth, citation, a.project, id)
		}
	}
	addReport(firstGroup, firstCitation, originalDate, originalPlace)
	addReport(secondGroup, secondCitation, alternative)
	a.fixture.exec(t, "INSERT INTO notes(project_id,id,title,body) VALUES (?,?,'Fiktive Notiz','Fiktiver Text')", a.project, projectID(915))
	a.fixture.exec(t, "INSERT INTO note_links(project_id,id,linked_note_id,event_id) VALUES (?,?,?,?)", a.project, projectID(916), projectID(915), birth)
	a.call("PUT", "/assertions/"+originalDate, `{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"unqualified","start":{"calendar":"gregorian","year":1905}}},"state":"active","researchStatus":"open","reason":"Fiktive Korrektur"}`, 409)
	a.call("POST", "/preferences", preferenceFixture(choiceFixture(dateQuestion.Id, alternative)), 200)
	b = getEvent(birth)
	if !b.Entry.Event.MixedReportOrigins || b.CitationCount != 2 || b.ReportGroupCount != 2 ||
		b.Entry.Event.DateOrigins == nil || !slices.Equal(b.Entry.Event.DateOrigins.GroupIds, []string{secondGroup}) ||
		b.Entry.Event.PlaceOrigins == nil || !slices.Equal(b.Entry.Event.PlaceOrigins.GroupIds, []string{firstGroup}) ||
		len(b.Entry.Alternatives) != 2 || b.Entry.Alternatives[0].AssertionId != originalDate ||
		b.Entry.Alternatives[0].EvidenceCount != 1 {
		t.Fatalf("Befundprojektion: %+v", b)
	}
	page := parseResponse[AssertionPage](t, a.call("GET", "/questions/"+dateQuestion.Id+"/assertions", "", 200), 200)
	if page.Items[0].SupersedesId == nil || *page.Items[0].SupersedesId != originalDate {
		t.Fatalf("Nachfolge fehlt: %+v", page)
	}

	// Explicit participation gives episode and family anchors visibility on a
	// person's timeline. The same personal anchor is also linked and deduped.
	for _, id := range []string{marriage, familyEvent, openEvent} {
		a.call("POST", "/questions", fmt.Sprintf(`{"spec":{"kind":"participant","eventId":%q,"category":"witness"},"initialAssertion":{"kind":"participant","personId":%q},"preferInitial":true}`, id, person), 201)
	}
	timeline := func(query string) TimelinePage {
		return parseResponse[TimelinePage](t, a.call("GET", "/persons/"+person+"/timeline"+query, "", 200), 200)
	}
	var order []string
	query := "?limit=1"
	for range 6 {
		p := timeline(query)
		if len(p.Items) != 1 {
			t.Fatalf("Zeitleistenseite leer: %+v", p)
		}
		order = append(order, p.Items[0].Event.Id)
		if p.NextCursor == nil {
			break
		}
		query = "?limit=1&cursor=" + url.QueryEscape(*p.NextCursor)
	}
	if !slices.Equal(order, []string{marriage, birth, familyEvent, openEvent, another}) {
		t.Fatalf("chronologische Reihenfolge: %v", order)
	}
	if p := timeline("?includeDenied=true"); len(p.Items) != 6 || !slices.ContainsFunc(p.Items, func(item TimelineEntry) bool {
		return item.Event.Id == denied && item.Event.Occurrence == "denied"
	}) {
		t.Fatalf("Vorkommensfilter: %+v", p)
	}
	ordinary := timeline("?limit=1").NextCursor
	if ordinary == nil {
		t.Fatal("Cursor fehlt")
	}

	assertConsistency := func(wantDate, wantPlace string) {
		t.Helper()
		profile := parseResponse[PersonDetail](t, a.call("GET", "/persons/"+person, "", 200), 200)
		list := parseResponse[PersonPage](t, a.call("GET", "/persons?q=fiktive+ada", "", 200), 200)
		fd := parseResponse[FamilyDetail](t, a.call("GET", family, "", 200), 200)
		if len(list.Items) != 1 || !reflect.DeepEqual(profile.Person.Birth, list.Items[0].Birth) ||
			profile.Person.Death == nil || profile.Person.Death.Date != nil {
			t.Fatalf("Lebensdatenprojektionen unterscheiden sich: %+v %+v", profile, list)
		}
		got := profile.Person.Birth
		if got == nil || valueOr(got.DateAssertionId, "") != wantDate || valueOr(got.PlaceAssertionId, "") != wantPlace {
			t.Fatalf("Lebensdatenpräferenz: %+v", got)
		}
		for _, items := range [][]TimelineEntry{profile.RecentEvents, timeline("").Items} {
			for _, e := range items {
				if e.Event.Id == birth && (!reflect.DeepEqual(e.Event.Date, got.Date) || !reflect.DeepEqual(e.Event.Place, got.Place)) {
					t.Fatalf("Ereignis-/Lebensdatenprojektion: %+v %+v", e, got)
				}
			}
		}
		if len(fd.RecentEvents) != 2 || fd.Episodes[0].MarriageStatus != "affirmed" {
			t.Fatalf("Familienereignisse/Heiratsstatus: %+v", fd)
		}
		for _, member := range fd.Memberships {
			if member.Person.Id == person && !reflect.DeepEqual(member.Person.Birth, got) {
				t.Fatalf("Lebensdaten im Familienprofil: %+v", member)
			}
		}
	}
	assertConsistency(alternative, originalPlace)
	a.call("POST", "/preferences", preferenceFixture(choiceFixture(dateQuestion.Id, ""), choiceFixture(placeQuestion.Id, unresolved)), 200)
	assertConsistency("", unresolved)
	a.call("GET", "/persons/"+person+"/timeline?cursor="+url.QueryEscape(*ordinary), "", 409)
	a.fixture.count(t, 3, "SELECT count(*) FROM report_members WHERE project_id=?", a.project)
	if p := parseResponse[EventPage](t, a.call("GET", "/events?subjectKind=episode&subjectId="+episode+"&kind=marriage", "", 200), 200); len(p.Items) != 1 || p.Items[0].Id != marriage {
		t.Fatalf("Episodenfilter: %+v", p)
	}
	a.call("PUT", "/events/"+birth, `{"title":"Redaktioneller Titel","detail":"Fiktiver Zusatz"}`, 200)
	if got := getEvent(birth); got.Detail == nil || got.Entry.Event.Kind != "birth" || got.Entry.Event.Subject.Id != person {
		t.Fatalf("Metadatenersatz: %+v", got)
	}
	blocked := parseResponse[Problem](t, a.call("DELETE", "/events/"+birth, "", 409), 409)
	for _, kind := range []ObjectKind{"question", "report_group", "note"} {
		if blocked.Code != ProblemCodeDeleteBlocked || blocked.Blockers == nil ||
			!slices.ContainsFunc(*blocked.Blockers, func(r ResourceRef) bool { return r.Kind == kind }) {
			t.Fatalf("fehlender Löschblocker %s: %+v", kind, blocked)
		}
	}
	a.call("DELETE", "/persons/"+person, "", 409)
	a.call("DELETE", family, "", 409)
	empty := createEvent("custom", "person", person, `,"title":"Fiktives Vorkommnis"`)
	a.call("DELETE", "/events/"+empty, "", 200)
	a.call("GET", "/events/"+empty, "", 404)
}

func TestPlaceRouterCRUDAndIsolation(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := a.person("Fiktive Person")
	const initial = `{"coordinates":{"latitude":-90,"longitude":180,"accuracyMeters":0},"displayNameIndex":1,"names":[{"name":"Falkenfeld","kind":"current"},{"name":"Välckenfelt","kind":"historical","validity":{"kind":"before","qualifier":"unqualified","end":{"calendar":"gregorian","year":1801}}},{"name":"Falcken-Feld","kind":"variant"}]}`
	mainPlace := createdKind(t, a.call("POST", "/places", initial, 201), 201, "place")
	second := createdKind(t, a.call("POST", "/places", `{"names":[{"name":"Falkenfeld","kind":"current"}]}`, 201), 201, "place")
	path := "/places/" + mainPlace
	detail := parseResponse[PlaceDetail](t, a.call("GET", path, "", 200), 200)
	if detail.Place.DisplayName != "Välckenfelt" || detail.NameCount != 3 || detail.Place.Coordinates == nil ||
		detail.Place.Coordinates.Latitude != -90 || detail.Place.Coordinates.Longitude != 180 {
		t.Fatalf("Ortsdetails: %+v", detail)
	}
	page := parseResponse[PlacePage](t, a.call("GET", "/places?q=falken&limit=1", "", 200), 200)
	if len(page.Items) != 1 || page.Items[0].Id != mainPlace || page.NextCursor == nil {
		t.Fatalf("gleichnamige Orte verloren: %+v", page)
	}
	page = parseResponse[PlacePage](t, a.call("GET", "/places?q=falken&cursor="+url.QueryEscape(*page.NextCursor), "", 200), 200)
	if len(page.Items) != 1 || page.Items[0].Id != second {
		t.Fatalf("Ortscursor: %+v", page)
	}
	historical := parseResponse[PlacePage](t, a.call("GET", "/places?q=VALCK", "", 200), 200)
	if len(historical.Items) != 1 || historical.Items[0].Id != mainPlace {
		t.Fatalf("historische Namenssuche: %+v", historical)
	}
	names := parseResponse[PlaceNamePage](t, a.call("GET", path+"/names?limit=2", "", 200), 200)
	if len(names.Items) != 2 || names.NextCursor == nil || names.Items[1].Validity == nil || !names.Items[1].IsDisplay {
		t.Fatalf("Namensseite: %+v", names)
	}
	nameID := names.Items[1].Id
	name := parseResponse[PlaceName](t, a.call("GET", path+"/names/"+nameID, "", 200), 200)
	if !reflect.DeepEqual(name, names.Items[1]) {
		t.Fatal("Abweichende Namensdarstellung im Detail")
	}
	a.call("GET", "/places/"+second+"/names/"+nameID, "", 404)
	a.call("PUT", "/places/"+second+"/display-name", fmt.Sprintf(`{"placeNameId":%q}`, nameID), 409)
	a.call("PUT", path, `{"kind":"fiktive Siedlung","coordinates":{"latitude":91,"longitude":0}}`, 400)
	a.call("PUT", path, `{"kind":"fiktive Siedlung"}`, 200)
	a.call("POST", "/places", `{"names":[{"name":"Fiktiv","kind":"variant"}],"displayNameIndex":2}`, 422)
	newName := createdKind(t, a.call("POST", path+"/names", `{"name":"Falk-Feld","kind":"variant"}`, 201), 201, "place_name")
	a.call("PUT", path+"/names/"+newName, `{"name":"Falkfeld","kind":"variant","language":"de"}`, 200)
	a.call("DELETE", path+"/names/"+nameID, "", 409)
	a.call("PUT", path+"/display-name", `{"placeNameId":null}`, 200)
	a.call("DELETE", path+"/names/"+nameID, "", 200)
	a.call("DELETE", path+"/names/"+newName, "", 200)
	a.call("GET", path+"/hierarchies", "", 503)
	if r := researchRequest(a.handler, a.cookie, "GET", a.tree+path+"/fehlt", "", 0, a.revision); r.Code != 404 {
		t.Fatalf("Unbekannte Route: %d", r.Code)
	}

	otherTree, _ := createTestProject(t, a.handler, a.cookie, 7000, "Fiktives Fremdprojekt")
	foreign := researchRequest(a.handler, a.cookie, "POST", otherTree+"/places", `{"names":[{"name":"Fremdort","kind":"current"}]}`, 7001, 1)
	foreignID := createdKind(t, foreign, 201, "place")
	a.call("GET", "/places/"+foreignID, "", 404)
	failedBody := eventBody("residence", "person", person, `,"occurred":true,"date":`+yearOnlyBirth+fmt.Sprintf(`,"place":{"placeId":%q}`, foreignID))
	revision := a.revision
	rejected := parseResponse[Problem](t, a.call("POST", "/events", failedBody, 409), 409)
	if rejected.Code != ProblemCodeReferenceConflict {
		t.Fatalf("Fremdort: %+v", rejected)
	}
	a.fixture.count(t, 0, "SELECT count(*) FROM events WHERE project_id=?", a.project)
	a.fixture.count(t, 0, "SELECT count(*) FROM historical_dates WHERE project_id=?", a.project)
	okBody := eventBody("residence", "person", person, fmt.Sprintf(`,"place":{"placeId":%q,"originalText":"zu Valckenfelt"}`, mainPlace))
	stale := researchRequest(a.handler, a.cookie, "POST", a.tree+"/events", okBody, a.op, revision-1)
	if stale.Code != 412 {
		t.Fatalf("Vorrevision: %d %s", stale.Code, stale.Body)
	}
	event := createdKind(t, a.call("POST", "/events", okBody, 201), 201, "event")
	viewer := projectID(7002)
	a.fixture.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Fiktiver Viewer')", viewer)
	a.fixture.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'viewer')", a.project, viewer)
	h, cookie := a.fixture.authenticated(t, viewer)
	read := researchRequest(h, cookie, "GET", a.tree+"/events/"+event, "", 0, a.revision)
	block := researchRequest(h, cookie, "POST", a.tree+"/events", okBody, 7003, a.revision)
	if read.Code != 200 || block.Code != 403 {
		t.Fatalf("Viewer read/write: %d/%d", read.Code, block.Code)
	}
	deletion := parseResponse[Problem](t, a.call("DELETE", path, "", 409), 409)
	if deletion.Blockers == nil || !slices.ContainsFunc(*deletion.Blockers, func(r ResourceRef) bool { return r.Kind == "assertion" }) {
		t.Fatalf("Ortsverwendung fehlt: %+v", deletion)
	}
	otherNames := parseResponse[PlaceNamePage](t, a.call("GET", "/places/"+second+"/names", "", 200), 200)
	a.call("DELETE", "/places/"+second+"/names/"+otherNames.Items[0].Id, "", 200)
	a.call("DELETE", "/places/"+second, "", 200)

	headers := headersForOperation(0, fmt.Sprint(a.revision))
	headers.Set("Confirm-Project-Deletion", "delete")
	out := testRequest(a.handler, http.MethodDelete, a.tree, nil, headers, a.cookie)
	if out.Code != 204 {
		t.Fatalf("Projektlöschung mit Ereignis- und Ortsdaten: %d %s", out.Code, out.Body)
	}
	a.fixture.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
}

func TestInvalidHistoricalEventDateRollsBack(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := a.person("Fiktive Person")
	for _, date := range []string{
		`{"kind":"single","qualifier":"unqualified","start":{"calendar":"gregorian","year":1700,"month":2,"day":29}}`,
		`{"kind":"between","qualifier":"unqualified","start":{"calendar":"gregorian","year":1902},"end":{"calendar":"gregorian","year":1901}}`,
		`{"kind":"single","qualifier":"unqualified","start":{"calendar":"julian","year":1901,"day":2}}`,
		`{"kind":"text","qualifier":"unqualified","originalText":"   "}`,
	} {
		result := parseResponse[Problem](t, a.call("POST", "/events", eventBody("birth", "person", person, `,"occurred":true,"date":`+date), 422), 422)
		if result.Code != ProblemCodeInvalidHistoricalDate {
			t.Fatalf("Datumsfehler: %+v", result)
		}
	}
	a.fixture.count(t, 0, "SELECT count(*) FROM events WHERE project_id=?", a.project)
	a.fixture.count(t, 0, "SELECT count(*) FROM historical_dates WHERE project_id=?", a.project)
}

func TestEventKeysetTiesAndPlaceCitationProtection(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := a.person("Fiktiver Zeuge")
	first := createdKind(t, a.call("POST", "/events", eventBody("baptism", "person", person, `,"date":`+yearOnlyBirth), 201), 201, "event")
	second := createdKind(t, a.call("POST", "/events", eventBody("burial", "person", person, `,"date":`+yearOnlyBirth), 201), 201, "event")
	undated := createdKind(t, a.call("POST", "/events", eventBody("education", "person", person, ""), 201), 201, "event")
	page := parseResponse[EventPage](t, a.call("GET", "/events?limit=1", "", 200), 200)
	if len(page.Items) != 1 || page.Items[0].Id != first || page.NextCursor == nil {
		t.Fatalf("erste Seite: %+v", page)
	}
	a.call("GET", "/events?kind=baptism&cursor="+url.QueryEscape(*page.NextCursor), "", 400)
	page = parseResponse[EventPage](t, a.call("GET", "/events?limit=2&cursor="+url.QueryEscape(*page.NextCursor), "", 200), 200)
	if len(page.Items) != 2 || page.Items[0].Id != second || page.Items[1].Id != undated || page.NextCursor != nil {
		t.Fatalf("Seite über den Sortiergleichstand: %+v", page)
	}
	create := func(name string) string {
		t.Helper()
		return createdKind(t, a.call("POST", "/places", fmt.Sprintf(`{"names":[{"name":%q,"kind":"historical"}]}`, name), 201), 201, "place")
	}
	child, parent := create("Fiktivhain"), create("Fiktivkreis")
	path := "/places/" + child
	names := parseResponse[PlaceNamePage](t, a.call("GET", path+"/names", "", 200), 200)
	name := names.Items[0].Id
	source, citation, link, hierarchy := projectID(7500), projectID(7501), projectID(7502), projectID(7503)
	a.fixture.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetisches Register','register')", a.project, source)
	a.fixture.exec(t, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", a.project, citation, source)
	a.fixture.exec(t, "INSERT INTO citation_context(project_id,id,context_citation_id,place_name_id) VALUES (?,?,?,?)", a.project, link, citation, name)
	a.fixture.exec(t, "INSERT INTO place_hierarchies(project_id,id,child_id,parent_id,kind) VALUES (?,?,?,?,'fiktive Verwaltung')", a.project, hierarchy, child, parent)
	obstacle := func(suffix string, kind ObjectKind, id string) {
		t.Helper()
		p := parseResponse[Problem](t, a.call("DELETE", suffix, "", 409), 409)
		if p.Blockers == nil || !slices.Contains(*p.Blockers, ResourceRef{Kind: kind, Id: id}) {
			t.Fatalf("Löschblocker %s: %+v", kind, p)
		}
	}
	obstacle(path+"/names/"+name, "citation", citation)
	obstacle(path, "place_hierarchy", hierarchy)
	obstacle("/places/"+parent, "place_hierarchy", hierarchy)
	detail := parseResponse[PlaceDetail](t, a.call("GET", path, "", 200), 200)
	if detail.HierarchyCount != 1 {
		t.Fatalf("Ortszugehörigkeit fehlt: %+v", detail)
	}
}

func TestHistoricalDateContractExamplesOnRouter(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := a.person("Fiktiver Kalenderfall")
	event := createdKind(t, a.call("POST", "/events", eventBody("baptism", "person", person, ""), 201), 201, "event")
	question := createdKind(t, a.call("POST", "/questions",
		fmt.Sprintf(`{"spec":{"kind":"event_date","eventId":%q}}`, event), 201), 201, "question")
	run := 0
	for _, example := range loadExamples(t) {
		var body []byte
		switch example.Name {
		case "Julianische und gregorianische Werte als eigenes Intervall":
			body = example.Request.Body
		case "Hebräisches Monatsfragment bleibt ohne absolute Projektion":
			var expected Assertion
			if err := json.Unmarshal(example.Response.Body, &expected); err != nil {
				t.Fatal(err)
			}
			value, err := expected.Value.AsEventDateValueRead()
			if err != nil {
				t.Fatal(err)
			}
			body, err = json.Marshal(map[string]any{"value": EventDateValue{Kind: "event_date", Date: value.Date.Value}})
			if err != nil {
				t.Fatal(err)
			}
		default:
			continue
		}
		var payload AssertionCreate
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		expected, err := payload.Value.AsEventDateValue()
		if err != nil {
			t.Fatal(err)
		}
		id := createdKind(t, a.call("POST", "/questions/"+question+"/assertions", string(body), 201), 201, "assertion")
		claim := parseResponse[Assertion](t, a.call("GET", "/assertions/"+id, "", 200), 200)
		actual, err := claim.Value.AsEventDateValueRead()
		if err != nil {
			t.Fatal(err)
		}
		wantJSON, _ := expected.Date.MarshalJSON()
		gotJSON, _ := actual.Date.Value.MarshalJSON()
		var want, got any
		if json.Unmarshal(wantJSON, &want) != nil || json.Unmarshal(gotJSON, &got) != nil || !reflect.DeepEqual(want, got) {
			t.Fatalf("Vertragswortlaut abweichend: %s statt %s", gotJSON, wantJSON)
		}
		if example.OperationID == "getAssertion" && actual.Date.Projection != nil {
			t.Fatal("Hebräisches Fragment hat eine absolute Projektion")
		}
		run++
	}
	if run != 2 {
		t.Fatalf("%d statt 2 Kalenderbeispiele", run)
	}
}
