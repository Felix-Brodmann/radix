package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
)

type familyTestAPI struct {
	t        *testing.T
	fixture  projectFixture
	router   routers.Router
	handler  http.Handler
	cookie   *http.Cookie
	tree     string
	project  string
	revision int64
	op       int
}

func openFamilyTestAPI(t *testing.T) *familyTestAPI {
	t.Helper()
	f := openProjectFixture(t)
	h, cookie := f.authenticated(t, f.actor)
	tree, _ := createTestProject(t, h, cookie, 1, "Synthetische Familienforschung")
	router, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}
	return &familyTestAPI{t: t, fixture: f, router: router, handler: h, cookie: cookie,
		tree: tree, project: strings.TrimPrefix(tree, projectCollection+"/"), revision: 1, op: 1}
}

func (a *familyTestAPI) call(method, suffix, body string, status int) *httptest.ResponseRecorder {
	a.t.Helper()
	if method != "GET" {
		a.op++
	}
	op := a.op
	if method == "GET" {
		op = 0
	}
	out := researchRequest(a.handler, a.cookie, method, a.tree+suffix, body, op, a.revision)
	if out.Code != status {
		a.t.Fatalf("%s %s: %d statt %d: %s", method, suffix, out.Code, status, out.Body)
	}
	req := httptest.NewRequest(method, a.tree+suffix, strings.NewReader(body))
	validateResponse(a.t, requestInput(a.t, a.router, req), status, out.Header(), out.Body.Bytes())
	if method != "GET" && status < 300 {
		a.revision++
		a.fixture.count(a.t, int(a.revision), "SELECT revision FROM projects WHERE id=?", a.project)
		a.fixture.count(a.t, int(a.revision), "SELECT count(*) FROM audit_log WHERE project_id=?", a.project)
	}
	if method != "GET" {
		a.checkDAG()
	}
	return out
}

func (a *familyTestAPI) checkDAG() {
	a.t.Helper()
	a.fixture.count(a.t, 0, `WITH RECURSIVE paths(origin,node) AS (
		SELECT parent_id,child_id FROM preferred_parent_edges WHERE project_id=?1
		UNION SELECT p.origin,e.child_id FROM paths p JOIN preferred_parent_edges e
		ON e.project_id=?1 AND e.parent_id=p.node
	) SELECT count(*) FROM paths WHERE origin=node`, a.project)
	a.fixture.count(a.t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
}

func (a *familyTestAPI) person(name string) string {
	a.t.Helper()
	return createdKind(a.t, a.call("POST", "/persons", personFixture(name), 201), 201, "person")
}

func createdKind(t *testing.T, out *httptest.ResponseRecorder, status int, kind ObjectKind) string {
	t.Helper()
	receipt := parseResponse[WriteReceipt](t, out, status)
	for _, item := range receipt.Created {
		if item.Kind == kind {
			return item.Id
		}
	}
	t.Fatalf("fehlende %s-ID in %+v", kind, receipt)
	return ""
}

func personFixture(name string) string {
	return fmt.Sprintf(`{"names":[{"ref":"name","kind":"birth","name":{"full":%q}}],"displayNameRef":"name"}`, name)
}

func existing(id string) string { return fmt.Sprintf(`{"kind":"existing","personId":%q}`, id) }
func inline(ref string) string  { return fmt.Sprintf(`{"kind":"new","ref":%q}`, ref) }

func familyBundleJSON(changes ...string) string {
	return fmt.Sprintf(`{"reason":"Synthetische Familienforschung","changes":[%s]}`, strings.Join(changes, ","))
}

func memberFixture(person, role string, prefer bool, extra string) string {
	return fmt.Sprintf(`{"kind":"add_membership","person":%s,"role":%q,"belongs":true,"prefer":%t%s}`, person, role, prefer, extra)
}

func episodeFixture(ref string, people ...string) string {
	return fmt.Sprintf(`{"kind":"add_episode","ref":%q,"partners":[%s]}`, ref, strings.Join(people, ","))
}

func parentageFixture(parent, child, kind string, prefer bool, extra string) string {
	if parent != "" {
		extra += `,"parent":` + parent
	}
	return fmt.Sprintf(`{"kind":"add_parentage","child":%s,"parentageKind":%q,"prefer":%t%s}`, child, kind, prefer, extra)
}

func preferenceFixture(choices ...string) string {
	return fmt.Sprintf(`{"reason":"Synthetische Präferenzprüfung","choices":[%s]}`, strings.Join(choices, ","))
}

func choiceFixture(question, assertion string) string {
	value := "null"
	if assertion != "" {
		value = fmt.Sprintf("%q", assertion)
	}
	return fmt.Sprintf(`{"questionId":%q,"assertionId":%s}`, question, value)
}

func (a *familyTestAPI) family(label string, changes ...string) (string, *httptest.ResponseRecorder) {
	a.t.Helper()
	if label == "" {
		f := a.call("POST", "/families", `{"changes":`+familyBundleJSON(changes...)+`}`, 201)
		return strings.TrimPrefix(f.Header().Get("Location"), a.tree), f
	}
	f := a.call("POST", "/families", fmt.Sprintf(`{"label":%q,"changes":%s}`, label, familyBundleJSON(changes...)), 201)
	return strings.TrimPrefix(f.Header().Get("Location"), a.tree), f
}

func (a *familyTestAPI) parentages(family string, all bool) []ParentageContext {
	a.t.Helper()
	return parseResponse[FamilyParentagePage](a.t, a.call("GET", fmt.Sprintf("%s/parentages?includeAlternatives=%t", family, all), "", 200), 200).Items
}

func (a *familyTestAPI) coverage(child string, prefer bool, status int) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.call("POST", "/questions", fmt.Sprintf(`{"spec":{"kind":"bio_coverage","personId":%q},"initialAssertion":{"kind":"bio_coverage","complete":true},"preferInitial":%t}`, child, prefer), status)
}

func (a *familyTestAPI) siblings(child string) map[string]SiblingRelationship {
	a.t.Helper()
	page := parseResponse[SiblingPage](a.t, a.call("GET", "/persons/"+child+"/siblings", "", 200), 200)
	results := make(map[string]SiblingRelationship)
	for _, item := range page.Items {
		results[item.Person.Id] = item.Relationship
	}
	if len(results) != len(page.Items) {
		a.t.Fatal("doppelte Geschwister")
	}
	return results
}

func TestFamilyRouterCRUDAndEpisodes(t *testing.T) {
	a := openFamilyTestAPI(t)
	anna, ben := a.person("Änna Fiktiv"), a.person("Ben Fiktiv")
	fam, _ := a.family("", memberFixture(existing(anna), "adult", true, ""), episodeFixture("erste", existing(anna), existing(ben)),
		episodeFixture("zweite", existing(anna), existing(ben)), episodeFixture("offen", existing(anna)))
	detail := parseResponse[FamilyDetail](t, a.call("GET", fam, "", 200), 200)
	if detail.Family.AdultCount != 1 || detail.Family.ChildCount != 0 || !strings.Contains(detail.Family.Label, "Änna Fiktiv") ||
		len(detail.Episodes) != 3 || len(detail.Memberships) != 1 || len(detail.RecentEvents) != 0 {
		t.Fatalf("kinderloser Verband mit Wiederheirat: %+v", detail)
	}
	ep1, ep2 := detail.Episodes[0], detail.Episodes[1]
	if ep1.Id == ep2.Id || len(ep1.PartnerIds) != 2 || len(ep2.PartnerIds) != 2 || len(detail.Episodes[2].PartnerIds) != 1 {
		t.Fatalf("Episoden wurden vermischt: %+v", detail.Episodes)
	}
	familyID := strings.TrimPrefix(fam, "/families/")
	for i, occurrence := range []int{1, 0} {
		episode := detail.Episodes[i].Id
		event, question, claim := projectID(810+i), projectID(820+i), projectID(830+i)
		a.fixture.exec(t, "INSERT INTO events(project_id,id,kind,episode_id) VALUES (?,?,'marriage',?)", a.project, event, episode)
		a.fixture.exec(t, "INSERT INTO questions(project_id,id,kind,event_id) VALUES (?,?,'occurrence',?)", a.project, question, event)
		a.fixture.exec(t, "INSERT INTO assertions(project_id,id,question_id,kind,flag_value,is_preferred) VALUES (?,?,?,'occurrence',?,1)", a.project, claim, question, occurrence)
	}
	// The first episode has a synthetic source, event finding and linked
	// document metadata. Families and episodes cannot collect these by cascade.
	event, question, claim := projectID(810), projectID(820), projectID(830)
	source, citation, group, media := projectID(850), projectID(851), projectID(852), projectID(853)
	a.fixture.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetisches Register','register')", a.project, source)
	a.fixture.exec(t, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", a.project, citation, source)
	a.fixture.exec(t, "INSERT INTO evidence(project_id,assertion_id,citation_id,direction) VALUES (?,?,?,'supports')", a.project, claim, citation)
	a.fixture.exec(t, "INSERT INTO report_groups(project_id,id,event_id,citation_id,locator) VALUES (?,?,?,?,'1')", a.project, group, event, citation)
	a.fixture.exec(t, "INSERT INTO report_members(project_id,report_id,event_id,citation_id,question_id,assertion_id) VALUES (?,?,?,?,?,?)",
		a.project, group, event, citation, question, claim)
	a.fixture.exec(t, "INSERT INTO citation_context(project_id,id,context_citation_id,family_id) VALUES (?,?,?,?)", a.project, projectID(854), citation, familyID)
	a.fixture.exec(t, "INSERT INTO media(project_id,id,original_filename,mime_type,storage_path) VALUES (?,?,'fiktiv.pdf','application/pdf',?)", a.project, media, "media/"+a.project+"/"+media)
	a.fixture.exec(t, "INSERT INTO media_links(project_id,id,linked_media_id,citation_id) VALUES (?,?,?,?)", a.project, projectID(855), media, citation)
	detail = parseResponse[FamilyDetail](t, a.call("GET", fam, "", 200), 200)
	if detail.EventCount != 2 || len(detail.RecentEvents) != 1 || detail.Episodes[0].MarriageStatus != "affirmed" ||
		detail.Episodes[1].MarriageStatus != "denied" || detail.Episodes[2].MarriageStatus != "open" ||
		detail.RecentEvents[0].Event.OccurrenceOrigins == nil || len(detail.RecentEvents[0].Event.OccurrenceOrigins.GroupIds) != 1 {
		t.Fatalf("Episoden-/Ereignisprojektion: %+v", detail)
	}
	for _, query := range []string{"q=%C3%A4nn", "marriageStatus=denied", "marriageStatus=affirmed", "marriageStatus=open"} {
		page := parseResponse[FamilyPage](t, a.call("GET", "/families?"+query, "", 200), 200)
		if len(page.Items) != 1 || page.Items[0].Id != familyID {
			t.Fatalf("Filter %s: %+v", query, page)
		}
	}
	a.call("PUT", fam, `{"label":"Épisode Fiktiv"}`, 200)
	if p := parseResponse[FamilyPage](t, a.call("GET", "/families?q=episode", "", 200), 200); len(p.Items) != 1 {
		t.Fatal("Unicode-Familienlabel nicht gefunden")
	}
	a.call("PUT", fam, `{}`, 200)
	newEpisode := a.call("POST", fam+"/episodes", `{"label":"Synthetischer Entwurf"}`, 201)
	epPath := strings.TrimPrefix(newEpisode.Header().Get("Location"), a.tree)
	episode := parseResponse[PartnershipEpisode](t, a.call("GET", epPath, "", 200), 200)
	if len(episode.PartnerIds) != 0 || episode.PartnerQuestionId != nil || episode.MarriageStatus != "open" {
		t.Fatalf("unbekannte Partner: %+v", episode)
	}
	a.call("PUT", epPath, `{"label":"Neues synthetisches Label"}`, 200)
	if after := parseResponse[PartnershipEpisode](t, a.call("GET", epPath, "", 200), 200); valueOr(after.Label, "") != "Neues synthetisches Label" {
		t.Fatalf("Episodenlabel: %+v", after)
	}
	page := parseResponse[PartnershipEpisodePage](t, a.call("GET", fam+"/episodes?limit=1", "", 200), 200)
	if len(page.Items) != 1 || page.NextCursor == nil {
		t.Fatal("Episoden-Keyset fehlt")
	}
	next := parseResponse[PartnershipEpisodePage](t, a.call("GET", fam+"/episodes?cursor="+url.QueryEscape(*page.NextCursor), "", 200), 200)
	if len(next.Items) != 3 {
		t.Fatalf("Episoden-Folgeseite: %+v", next)
	}
	a.call("DELETE", epPath, "", 200)
	a.call("GET", epPath, "", 404)
	checkProblem(t, a.call("DELETE", fam+"/episodes/"+ep1.Id, "", 409), 409, ProblemCodeDeleteBlocked)
	checkProblem(t, a.call("DELETE", fam, "", 409), 409, ProblemCodeDeleteBlocked)
	a.fixture.count(t, 1, "SELECT count(*) FROM report_members WHERE report_id=?", group)
	a.fixture.count(t, 1, "SELECT count(*) FROM evidence WHERE assertion_id=?", claim)
	a.fixture.count(t, 1, "SELECT count(*) FROM media_links WHERE linked_media_id=?", media)

	empty, _ := a.family("Unbekannte Partnerschaft", episodeFixture("entwurf"))
	emptyEpisodes := parseResponse[PartnershipEpisodePage](t, a.call("GET", empty+"/episodes", "", 200), 200)
	checkProblem(t, a.call("DELETE", empty+"/episodes/"+emptyEpisodes.Items[0].Id, "", 409), 409, ProblemCodeInvalidFamilyChange)
	a.call("GET", empty+"/episodes/"+ep2.Id, "", 404)
	a.call("DELETE", empty, "", 200)
	a.call("GET", empty, "", 404)
	checkProblem(t, a.call("DELETE", "/persons/"+ben, "", 409), 409, ProblemCodeDeleteBlocked)

	p := parseResponse[FamilyPage](t, a.call("GET", "/persons/"+ben+"/families", "", 200), 200)
	if len(p.Items) != 1 || p.Items[0].Id != familyID {
		t.Fatalf("Personenverbände trotz mehrerer Episoden: %+v", p)
	}
}

func TestFamilyParentageSelectionAndSiblingProjection(t *testing.T) {
	a := openFamilyTestAPI(t)
	anna, ben, carl := a.person("Anna"), a.person("Ben"), a.person("Carl")
	lia, tim, mia, nia := a.person("Lia"), a.person("Tim"), a.person("Mia"), a.person("Nia")
	uncertain := parentageFixture("", existing(nia), "biological", true, `,"unknownOriginalText":"Nicht verzeichnet"`)
	fam, _ := a.family("Synthetische Mehrkindfamilie",
		parentageFixture(existing(anna), existing(lia), "biological", true, ""),
		parentageFixture(existing(ben), existing(lia), "biological", true, ""),
		parentageFixture(existing(anna), existing(tim), "biological", true, ""),
		parentageFixture(existing(carl), existing(tim), "biological", true, ""),
		parentageFixture(existing(anna), existing(mia), "biological", true, ""),
		parentageFixture(existing(ben), existing(mia), "biological", true, ""),
		parentageFixture(existing(anna), existing(nia), "biological", true, ""), uncertain,
		parentageFixture(existing(anna), existing(lia), "adoptive", true, ""),
		parentageFixture(existing(carl), existing(lia), "social", true, ""),
		parentageFixture(existing(carl), existing(nia), "unclassified", true, ""),
		memberFixture(existing(nia), "child", true, ""), memberFixture(existing(tim), "child", true, ""), memberFixture(existing(anna), "other", true, ""))
	a.fixture.count(t, 7, "SELECT count(*) FROM persons WHERE project_id=?", a.project)
	claims := a.parentages(fam, false)
	if len(claims) != 11 {
		t.Fatalf("bevorzugte Kontextaussagen: %+v", claims)
	}
	pg := parseResponse[FamilyParentagePage](t, a.call("GET", fam+"/parentages?limit=1", "", 200), 200)
	if pg.NextCursor == nil {
		t.Fatal("Elternschafts-Keyset fehlt")
	}
	checkProblem(t, a.call("GET", fam+"/parentages?includeAlternatives=true&cursor="+url.QueryEscape(*pg.NextCursor), "", 400), 400, ProblemCodeInvalidCursor)
	if siblings := a.siblings(lia); siblings[tim] != "shared_parent" || siblings[mia] != "shared_parent" {
		t.Fatalf("Klassifikation vor Vollständigkeit: %v", siblings)
	}
	checkProblem(t, a.coverage(nia, true, 422), 422, ProblemCodeInvalidSelection)
	cov := a.coverage(lia, true, 201)
	covID := createdKind(t, cov, 201, "question")
	a.coverage(tim, true, 201)
	a.coverage(mia, true, 201)
	if siblings := a.siblings(lia); siblings[tim] != "half" || siblings[mia] != "full" || siblings[nia] != "shared_parent" || len(siblings) != 3 {
		t.Fatalf("biologische Klassifikation: %v", siblings)
	}
	sibPage := parseResponse[SiblingPage](t, a.call("GET", "/persons/"+lia+"/siblings?limit=1", "", 200), 200)
	if len(sibPage.Items) != 1 || sibPage.NextCursor == nil {
		t.Fatalf("Geschwisterseiten: %+v", sibPage)
	}
	var old ParentageContext
	for _, c := range claims {
		p, _ := c.Parent.AsKnownParent()
		if c.ChildId == lia && c.Kind == "biological" && p.PersonId == ben {
			old = c
		}
	}
	secondFamily, _ := a.family("", fmt.Sprintf(`{"kind":"attach_parentage","assertionId":%q}`, old.AssertionId))
	if len(a.siblings(lia)) != 3 {
		t.Fatal("Mehrfachkontext vervielfacht Geschwister")
	}
	value := fmt.Sprintf(`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}},"supersedesId":%q,"reason":"Synthetischer Gegenbefund"}`, carl, old.AssertionId)
	alt := createdKind(t, a.call("POST", "/questions/"+old.QuestionId+"/assertions", value, 201), 201, "assertion")
	a.call("POST", fam+"/changes", familyBundleJSON(fmt.Sprintf(`{"kind":"select","choice":%s}`, choiceFixture(old.QuestionId, alt)),
		fmt.Sprintf(`{"kind":"attach_parentage","assertionId":%q}`, alt)), 200)
	covered := parseResponse[Question](t, a.call("GET", "/questions/"+covID, "", 200), 200)
	if !covered.PreferredAssertionId.IsNull() || a.siblings(lia)[tim] != "shared_parent" {
		t.Fatal("alter Erfassungsstand wurde nicht geöffnet")
	}
	if len(a.parentages(fam, true)) != 12 || len(a.parentages(fam, false)) != 11 || len(a.parentages(secondFamily, false)) != 0 {
		t.Fatal("Kontextprojektionen sind nach Präferenzwechsel inkonsistent")
	}
	next := parseResponse[Assertion](t, a.call("GET", "/assertions/"+alt, "", 200), 200)
	if valueOr(next.SupersedesId, "") != old.AssertionId {
		t.Fatal("Nachfolgebezug fehlt")
	}
	a.call("POST", "/preferences", preferenceFixture(choiceFixture(old.QuestionId, "")), 200)
	checkProblem(t, a.call("DELETE", "/assertions/"+alt, "", 409), 409, ProblemCodeDeleteBlocked)
	checkProblem(t, a.call("POST", secondFamily+"/changes", familyBundleJSON(fmt.Sprintf(`{"kind":"detach_parentage","assertionId":%q}`, old.AssertionId)), 409), 409, ProblemCodeInvalidFamilyChange)
	a.call("POST", secondFamily+"/changes", familyBundleJSON(fmt.Sprintf(`{"kind":"detach_parentage","assertionId":%q}`, old.AssertionId), episodeFixture("offen")), 200)
	a.call("DELETE", secondFamily, "", 200)
	a.call("GET", "/assertions/"+old.AssertionId, "", 200)
}
