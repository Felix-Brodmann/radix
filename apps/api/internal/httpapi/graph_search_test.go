package httpapi

import (
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"testing"
)

func TestGraphCanonicalFocusPathsAndBudgets(t *testing.T) {
	a := openFamilyTestAPI(t)
	focus, left, right, shared := a.person("Fiktives Kind"), a.person("Fiktiv Links"), a.person("Fiktiv Rechts"), a.person("Fiktiver gemeinsamer Vorfahr")
	adoptive, social, alternative := a.person("Fiktiv Adoption"), a.person("Fiktiv Sozial"), a.person("Fiktive Hypothese")
	otherPartner := a.person("Fiktive weitere Partnerperson")
	read := func(id, options string) Graph {
		return parseResponse[Graph](t, a.call("GET", "/graph?focus="+id+options, "", 200), 200)
	}
	family, _ := a.family("Synthetischer Mehrfachverband",
		parentageFixture(existing(left), existing(focus), "biological", true, ""),
		parentageFixture(existing(right), existing(focus), "biological", true, ""),
		parentageFixture(existing(shared), existing(left), "biological", true, ""),
		parentageFixture(existing(shared), existing(right), "biological", true, ""),
		parentageFixture(existing(adoptive), existing(focus), "adoptive", true, ""),
		parentageFixture(existing(social), existing(focus), "social", true, ""),
		parentageFixture("", existing(right), "biological", true, `,"unknownOriginalText":"Nicht verzeichnet"`),
		episodeFixture("first", existing(left), existing(right)),
		episodeFixture("second", existing(left), existing(right)),
		episodeFixture("third", existing(left), existing(otherPartner)),
		episodeFixture("incomplete", existing(left)))
	var choice ParentageContext
	for _, claim := range a.parentages(family, false) {
		parent, _ := claim.Parent.AsKnownParent()
		if claim.ChildId == focus && parent.PersonId == right {
			choice = claim
		}
	}
	variant := createdKind(t, a.call("POST", "/questions/"+choice.QuestionId+"/assertions", fmt.Sprintf(
		`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}},"supersedesId":%q,"reason":"Synthetische Alternative"}`,
		alternative, choice.AssertionId), 201), 201, "assertion")
	alias := projectID(8100)
	a.fixture.exec(t, `INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id)
		SELECT ?,?,?,id FROM audit_log WHERE project_id=? AND revision=1`, a.project, alias, focus, a.project)
	graph := read(alias, "&direction=ancestors")
	if graph.Focus.Kind != "merged" || graph.Focus.RequestedPersonId != alias || graph.Focus.CanonicalPersonId != focus ||
		len(graph.Nodes) != 7 || len(graph.ParentEdges) != 6 || len(graph.PartnerEdges) != 3 || len(graph.Families) != 1 ||
		graph.Truncated || !graph.AncestorCountsComplete {
		t.Fatalf("Ahnenimplex und Episoden: %+v", graph)
	}
	index := map[string]GraphNode{}
	for _, node := range graph.Nodes {
		if _, duplicate := index[node.Person.Id]; duplicate {
			t.Fatalf("doppelter Personenknoten %s", node.Person.Id)
		}
		index[node.Person.Id] = node
	}
	if !index[shared].SharedAncestor || index[shared].Generation != -2 || index[otherPartner].Role != "partner" || index[alternative].Person.Id != "" {
		t.Fatalf("unerwartete Knoten: %+v", index)
	}
	if again := read(alias, "&direction=ancestors"); !reflect.DeepEqual(graph, again) {
		t.Fatal("Derselbe Snapshot ergab einen anderen Graphen")
	}
	depth := read(focus, "&direction=ancestors&depth=0&includePartners=false")
	if !depth.Truncated || !depth.AncestorCountsComplete || len(depth.Nodes) != 1 || len(depth.Frontier) != 1 || depth.Frontier[0].Reason != "depth" {
		t.Fatalf("Tiefe null: %+v", depth)
	}
	limit := read(focus, "&direction=ancestors&maxNodes=1")
	if !limit.Truncated || limit.AncestorCountsComplete || len(limit.Nodes) != 1 || len(limit.Frontier) != 1 || limit.Frontier[0].Reason != "node_limit" {
		t.Fatalf("Knotenlimit: %+v", limit)
	}
	childGraph := read(shared, "&direction=descendants&includePartners=false")
	if len(childGraph.Nodes) != 4 || len(childGraph.ParentEdges) != 4 || childGraph.Nodes[3].Generation != 2 || childGraph.Nodes[3].SharedAncestor {
		t.Fatalf("Nachfahrengraph: %+v", childGraph)
	}
	a.call("POST", "/preferences", preferenceFixture(choiceFixture(choice.QuestionId, variant)), 200)
	changed := read(focus, "&direction=ancestors&includePartners=false")
	if !slices.ContainsFunc(changed.ParentEdges, func(edge ParentageEdge) bool { return edge.AssertionId == variant }) ||
		slices.ContainsFunc(changed.ParentEdges, func(edge ParentageEdge) bool { return edge.AssertionId == choice.AssertionId }) ||
		slices.ContainsFunc(changed.Nodes, func(node GraphNode) bool { return node.SharedAncestor }) {
		t.Fatalf("Präferenzwechsel im Graph: %+v", changed)
	}
	checkProblem(t, a.call("GET", "/graph?focus="+focus+"&depth=9", "", 400), 400, ProblemCodeInvalidRequest)
	checkProblem(t, a.call("GET", "/graph?focus="+projectID(8101), "", 404), 404, ProblemCodeNotFound)
}

func TestProjectSearchTypesSnapshotsAndUnicode(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := createdKind(t, a.call("POST", "/persons", `{"names":[{"ref":"birth","kind":"birth","name":{"full":"Müller-Sand"}},
		{"ref":"married","kind":"married","name":{"full":"Müller"}},{"ref":"foreign","kind":"alias","name":{"full":"Łucja 仮名"}}],"displayNameRef":"birth"}`, 201), 201, "person")
	other := a.person("Müller-Fiktiv")
	a.call("POST", "/persons", `{"names":[]}`, 201)
	family, _ := a.family("Müller-Familienverband", episodeFixture("only", existing(person)))
	place := createdKind(t, a.call("POST", "/places", `{"names":[{"name":"Fiktivstadt","kind":"current"},{"name":"Müllerfeld","kind":"historical"}],"displayNameIndex":0}`, 201), 201, "place")
	source := createdKind(t, a.call("POST", "/sources", `{"title":"Müller-Register","kind":"register"}`, 201), 201, "source")
	note := createdKind(t, a.call("POST", "/notes", `{"title":"Müller-Notiz","body":"Fiktive Untersuchung","status":"open","links":[]}`, 201), 201, "note")
	event := createdKind(t, a.call("POST", "/events", fmt.Sprintf(`{"kind":"custom","title":"Müller-Ereignis","subject":{"kind":"person","id":%q},"occurred":true}`, person), 201), 201, "event")
	prefix := url.QueryEscape("Mu\u0308ller")
	page := func(path string) SearchPage {
		return parseResponse[SearchPage](t, a.call("GET", path, "", 200), 200)
	}
	all := page("/search?q=" + prefix)
	if len(all.Items) != 7 || all.NextCursor != nil {
		t.Fatalf("Suchseite: %+v", all)
	}
	want := []string{"person", "person", "family", "place", "source", "note", "event"}
	for i, hit := range all.Items {
		if kind, err := hit.Discriminator(); err != nil || kind != want[i] {
			t.Fatalf("Treffertyp %d: %s (%v)", i, kind, err)
		}
	}
	people := make(map[string]SearchPersonHit)
	for _, hit := range all.Items[:2] {
		item, _ := hit.AsSearchPersonHit()
		people[item.Item.Id] = item
	}
	familyHit, _ := all.Items[2].AsSearchFamilyHit()
	placeHit, _ := all.Items[3].AsSearchPlaceHit()
	sourceHit, _ := all.Items[4].AsSearchSourceHit()
	noteHit, _ := all.Items[5].AsSearchNoteHit()
	eventHit, _ := all.Items[6].AsSearchEventHit()
	if people[person].Item.DisplayName.Label != "Müller-Sand" || people[person].MatchedText != "Müller" || people[other].Item.Id != other ||
		familyHit.Item.Id != family[len("/families/"):] || placeHit.Item.Id != place || placeHit.Item.DisplayName != "Fiktivstadt" ||
		placeHit.MatchedText != "Müllerfeld" || sourceHit.Item.Id != source || noteHit.Item.Id != note || eventHit.Item.Id != event {
		t.Fatal("Suchwortlaut oder fachliche Projektion stimmt nicht")
	}
	if foreign := page("/search?kind=person&q=" + url.QueryEscape("ŁUCJA 仮")); len(foreign.Items) != 1 {
		t.Fatalf("internationaler Name: %+v", foreign)
	}
	first := page("/search?limit=3&q=" + prefix)
	if first.NextCursor == nil || len(first.Items) != 3 {
		t.Fatalf("Seitenanfang: %+v", first)
	}
	continuation := "/search?limit=4&q=Muller&cursor=" + url.QueryEscape(*first.NextCursor)
	second := page(continuation)
	if len(second.Items) != 4 || second.NextCursor != nil || !reflect.DeepEqual(second.Items, all.Items[3:]) {
		t.Fatalf("Fortsetzung über die Typgrenze: %+v", second)
	}
	checkProblem(t, a.call("GET", continuation+"&kind=place", "", 400), 400, ProblemCodeInvalidCursor)
	a.person("Weiterer fiktiver Datensatz")
	checkProblem(t, a.call("GET", continuation, "", 409), 409, ProblemCodeCursorStale)
	foreignProject, _ := createTestProject(t, a.handler, a.cookie, 9900, "Separater fiktiver Datenbestand")
	checkProblem(t, researchRequest(a.handler, a.cookie, "GET", foreignProject+"/graph?focus="+person, "", 0, 0), 404, ProblemCodeNotFound)
	foreign := parseResponse[SearchPage](t, researchRequest(a.handler, a.cookie, "GET", foreignProject+"/search?q=Muller", "", 0, 0), 200)
	if len(foreign.Items) != 0 {
		t.Fatal("Suche hat ein fremdes Projekt berücksichtigt")
	}
	checkProblem(t, a.call("GET", "/search?q=Muller&kind=media", "", 400), 400, ProblemCodeInvalidRequest)
}

func TestGraphSearchReflectPreferredDeathAndHistoricalPlace(t *testing.T) {
	a := openFamilyTestAPI(t)
	person := a.person("Synthetische Fenn")
	family, _ := a.family("Synthetischer Verband", memberFixture(existing(person), "adult", true, ""))
	place := createdKind(t, a.call("POST", "/places", `{"names":[{"name":"Fennhausen","kind":"current"},{"name":"Vennhusen","kind":"historical"}],"displayNameIndex":0}`, 201), 201, "place")
	event := createdKind(t, a.call("POST", "/events", fmt.Sprintf(`{"kind":"death","title":"Fenn Sterbeeintrag","subject":{"kind":"person","id":%q},"occurred":true,
		"date":{"kind":"single","qualifier":"unqualified","start":{"calendar":"gregorian","year":1910}},
		"place":{"placeId":%q,"originalText":"Vennhusen"}}`, person, place), 201), 201, "event")
	detail := parseResponse[EventDetail](t, a.call("GET", "/events/"+event, "", 200), 200)
	var question, newDate string
	for _, q := range detail.Questions {
		if kind, _ := q.Spec.Discriminator(); kind == "event_date" {
			question = q.Id
		}
	}
	newDate = createdKind(t, a.call("POST", "/questions/"+question+"/assertions", `{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"estimated","start":{"calendar":"gregorian","year":1911}}}}`, 201), 201, "assertion")
	a.call("POST", "/preferences", preferenceFixture(choiceFixture(question, newDate)), 200)
	places := parseResponse[PlaceNamePage](t, a.call("GET", "/places/"+place+"/names", "", 200), 200)
	for _, n := range places.Items {
		if n.Name == "Vennhusen" {
			a.call("PUT", "/places/"+place+"/display-name", fmt.Sprintf(`{"placeNameId":%q}`, n.Id), 200)
		}
	}
	profile := parseResponse[PersonDetail](t, a.call("GET", "/persons/"+person, "", 200), 200)
	list := parseResponse[PersonPage](t, a.call("GET", "/persons", "", 200), 200)
	members := parseResponse[FamilyMembershipPage](t, a.call("GET", family+"/memberships", "", 200), 200)
	search := parseResponse[SearchPage](t, a.call("GET", "/search?q=Synthetische&kind=person", "", 200), 200)
	graph := parseResponse[Graph](t, a.call("GET", "/graph?focus="+person, "", 200), 200)
	personHit, err := search.Items[0].AsSearchPersonHit()
	if err != nil {
		t.Fatal(err)
	}
	for _, summary := range []PersonSummary{list.Items[0], members.Items[0].Person, personHit.Item, graph.Nodes[0].Person} {
		if !reflect.DeepEqual(summary, profile.Person) {
			t.Fatalf("abweichende Personenprojektion: %+v", summary)
		}
	}
	timeline := parseResponse[TimelinePage](t, a.call("GET", "/persons/"+person+"/timeline", "", 200), 200)
	events := parseResponse[SearchPage](t, a.call("GET", "/search?q=Fenn&kind=event", "", 200), 200)
	eventHit, err := events.Items[0].AsSearchEventHit()
	death := profile.Person.Death
	if err != nil || death == nil || valueOr(death.DateAssertionId, "") != newDate || death.Place == nil ||
		!reflect.DeepEqual(death.Place, timeline.Items[0].Event.Place) || !reflect.DeepEqual(eventHit.Item, timeline.Items[0].Event) {
		t.Fatalf("Ereignis-, Orts- oder Datumsprojektion nach Präferenzwechsel: %+v (%v)", death, err)
	}
}
