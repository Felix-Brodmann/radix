package httpapi

import (
	"fmt"
	"net/url"

	"strings"
	"sync"
	"testing"
)

func TestFamilyDAGAlternativesAndAtomicReplacement(t *testing.T) {
	a := openFamilyTestAPI(t)
	root, left, right, child := a.person("Fiktive Wurzel"), a.person("Fiktiver Zweig A"), a.person("Fiktiver Zweig B"), a.person("Fiktives Enkelkind")
	fam, _ := a.family("Synthetischer Ahnenimplex",
		parentageFixture(existing(root), existing(left), "biological", true, ""),
		parentageFixture(existing(root), existing(right), "biological", true, ""),
		parentageFixture(existing(left), existing(child), "biological", true, ""),
		parentageFixture(existing(right), existing(child), "biological", true, ""))
	a.fixture.count(t, 2, `SELECT count(*) FROM preferred_parent_edges a JOIN preferred_parent_edges b
		ON a.project_id=b.project_id AND a.child_id=b.parent_id
		WHERE a.project_id=? AND a.parent_id=? AND b.child_id=?`, a.project, root, child)
	family := fam + "/changes"
	checkProblem(t, a.call("POST", family, familyBundleJSON(parentageFixture(existing(root), existing(root), "biological", false, "")), 422), 422, ProblemCodeSelfRelationship)
	checkProblem(t, a.call("POST", family, familyBundleJSON(parentageFixture(existing(root), existing(left), "biological", true, "")), 409), 409, ProblemCodeDuplicateRelationship)
	direct := parseResponse[Problem](t, a.call("POST", family, familyBundleJSON(parentageFixture(existing(left), existing(root), "adoptive", true, "")), 409), 409)
	if direct.Code != ProblemCodePreferenceCycle || direct.Cycle == nil || len(*direct.Cycle) != 2 {
		t.Fatalf("direkter Zyklus: %+v", direct)
	}

	q := createdKind(t, a.call("POST", "/questions", fmt.Sprintf(`{"spec":{"kind":"parentage","personId":%q,"category":"social"}}`, root), 201), 201, "question")
	body := fmt.Sprintf(`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}}}`, child)
	alt := createdKind(t, a.call("POST", "/questions/"+q+"/assertions", body, 201), 201, "assertion")
	a.call("POST", family, familyBundleJSON(fmt.Sprintf(`{"kind":"attach_parentage","assertionId":%q}`, alt)), 200)
	source, citation := projectID(901), projectID(902)
	a.fixture.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetische Lesart','register')", a.project, source)
	a.fixture.exec(t, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", a.project, citation, source)
	a.fixture.exec(t, "INSERT INTO evidence(project_id,assertion_id,citation_id,direction) VALUES (?,?,?,'supports')", a.project, alt, citation)
	result := parseResponse[Problem](t, a.call("POST", "/preferences", preferenceFixture(choiceFixture(q, alt)), 409), 409)
	if result.Code != ProblemCodePreferenceCycle || result.Cycle == nil || len(*result.Cycle) != 3 {
		t.Fatalf("generationsübergreifender Zyklus: %+v", result)
	}
	for i, edge := range *result.Cycle {
		next := (*result.Cycle)[(i+1)%len(*result.Cycle)]
		if edge.ChildId != next.ParentId {
			t.Fatalf("Diagnose ist kein gerichteter Pfad: %+v", *result.Cycle)
		}
	}
	claim := parseResponse[Assertion](t, a.call("GET", "/assertions/"+alt, "", 200), 200)
	if claim.Id != alt || claim.EvidenceCount != 1 || len(a.parentages(fam, true)) != 5 {
		t.Fatal("abgewiesene Auswahl veränderte die Forschungsdaten")
	}
	checkProblem(t, a.call("PUT", "/assertions/"+alt, fmt.Sprintf(`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}},"state":"active","researchStatus":"open","reason":"Andere Lesart"}`, left), 409), 409, ProblemCodeAssertionLocked)

	// A single bundle removes both old branches even though the inverse
	// preference is listed first and would close a cycle on its own.
	changes := []string{fmt.Sprintf(`{"kind":"select","choice":%s}`, choiceFixture(q, alt))}
	var withdrawn string
	for _, c := range a.parentages(fam, false) {
		if c.ChildId == child {
			changes = append(changes, fmt.Sprintf(`{"kind":"select","choice":%s}`, choiceFixture(c.QuestionId, "")))
			withdrawn = c.AssertionId
		}
	}
	changes = append([]string{fmt.Sprintf(`{"kind":"withdraw","assertionId":%q}`, withdrawn)}, changes...)
	a.call("POST", family, familyBundleJSON(changes...), 200)
	after := parseResponse[Assertion](t, a.call("GET", "/assertions/"+withdrawn, "", 200), 200)
	if after.State != "withdrawn" || len(a.parentages(fam, false)) != 3 {
		t.Fatalf("atomarer Austausch: %+v", after)
	}
	a.fixture.count(t, 1, "SELECT count(*) FROM evidence WHERE assertion_id=?", alt)
}

func TestFamilyInlineRollbackReplayAndIsolation(t *testing.T) {
	a := openFamilyTestAPI(t)
	parent := a.person("Élise Fiktiv")
	other, _ := createTestProject(t, a.handler, a.cookie, 999, "Synthetischer Fremdverband")
	foreign := createdKind(t, researchRequest(a.handler, a.cookie, "POST", other+"/persons", personFixture("Fremde Testperson"), 998, 1), 201, "person")
	draft := fmt.Sprintf(`"newPersons":[{"ref":"kind","person":%s}]`, personFixture("Synthetisches Kind"))
	body := func(parentRef string) string {
		return fmt.Sprintf(`{"changes":{%s,"reason":"Synthetische Anlage","changes":[%s,%s]}}`, draft,
			memberFixture(inline("kind"), "child", true, ""), parentageFixture(parentRef, inline("kind"), "biological", true, ""))
	}
	checkProblem(t, a.call("POST", "/families", body(inline("kind")), 422), 422, ProblemCodeSelfRelationship)
	checkProblem(t, a.call("POST", "/families", body(existing(foreign)), 409), 409, ProblemCodeReferenceConflict)
	a.fixture.count(t, 0, "SELECT count(*) FROM families WHERE project_id=?", a.project)
	a.fixture.count(t, 1, "SELECT count(*) FROM persons WHERE project_id=?", a.project)
	before := a.revision
	created := a.call("POST", "/families", body(existing(parent)), 201)
	createdOp := a.op
	fam := strings.TrimPrefix(created.Header().Get("Location"), a.tree)
	familyID := strings.TrimPrefix(fam, "/families/")
	if replay := researchRequest(a.handler, a.cookie, "POST", a.tree+"/families", body(existing(parent)), a.op, before); replay.Body.String() != created.Body.String() || replay.Code != 201 {
		t.Fatalf("Replay: %d %s", replay.Code, replay.Body)
	}
	checkProblem(t, researchRequest(a.handler, a.cookie, "POST", other+"/families", body(existing(parent)), a.op, 2), 409, ProblemCodeOperationIdReused)
	detail := parseResponse[FamilyDetail](t, a.call("GET", fam, "", 200), 200)
	if len(detail.Memberships) != 1 || detail.Memberships[0].Person.DisplayName.Label != "Synthetisches Kind" ||
		detail.ContextParentageCount != 1 || detail.Family.ChildCount != 1 || detail.Family.AdultCount != 0 {
		t.Fatalf("ein bekannter Elternteil mit Inline-Kind: %+v", detail)
	}
	checkProblem(t, researchRequest(a.handler, a.cookie, "GET", other+fam, "", 0, 0), 404, ProblemCodeNotFound)
	checkProblem(t, a.call("POST", fam+"/changes", familyBundleJSON(episodeFixture("fremd", existing(parent), existing(foreign))), 409), 409, ProblemCodeReferenceConflict)
	checkProblem(t, a.call("POST", fam+"/changes", familyBundleJSON(episodeFixture("doppelt", existing(parent), existing(parent))), 400), 400, ProblemCodeInvalidRequest)
	checkProblem(t, a.call("POST", "/families", `{"changes":`+familyBundleJSON(memberFixture(existing(parent), "adult", false, ""))+`}`, 409), 409, ProblemCodeInvalidFamilyChange)
	a.fixture.exec(t, "INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id) VALUES (?,?,?,?)", a.project, projectID(903), parent, parseResponse[WriteReceipt](t, created, 201).AuditId)
	alias := parseResponse[FamilyPage](t, a.call("GET", "/persons/"+projectID(903)+"/families", "", 200), 200)
	if len(alias.Items) != 1 || alias.Items[0].Id != familyID {
		t.Fatalf("Alt-ID in Unterliste: %+v", alias)
	}
	checkProblem(t, a.call("POST", fam+"/changes", familyBundleJSON(episodeFixture("alt", existing(projectID(903)))), 409), 409, ProblemCodePersonMerged)
	a.fixture.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Synthetischer Viewer')", projectID(904))
	a.fixture.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'viewer')", a.project, projectID(904))
	view, vc := a.fixture.authenticated(t, projectID(904))
	parseResponse[FamilyDetail](t, researchRequest(view, vc, "GET", a.tree+fam, "", 0, 0), 200)
	checkProblem(t, researchRequest(view, vc, "POST", a.tree+fam+"/episodes", `{}`, 906, a.revision), 403, ProblemCodePermissionDenied)
	checkProblem(t, researchRequest(view, vc, "POST", a.tree+"/families", body(existing(parent)), createdOp, before), 403, ProblemCodePermissionDenied)
	a.fixture.exec(t, "UPDATE project_members SET role='editor' WHERE project_id=? AND user_id=?", a.project, projectID(904))
	parseResponse[WriteReceipt](t, researchRequest(view, vc, "POST", a.tree+fam+"/episodes", `{}`, 906, a.revision), 201)
	a.revision++
	a.fixture.count(t, int(a.revision), "SELECT revision FROM projects WHERE id=?", a.project)
	a.fixture.exec(t, `CREATE TRIGGER test_fail_family_audit BEFORE INSERT ON audit_log WHEN NEW.action='createFamily'
		BEGIN SELECT RAISE(ABORT,'synthetischer Testfehler'); END`)
	checkProblem(t, a.call("POST", "/families", body(existing(parent)), 500), 500, ProblemCodeInternalError)
	a.fixture.count(t, 1, "SELECT count(*) FROM families WHERE project_id=?", a.project)
	a.fixture.count(t, 2, "SELECT count(*) FROM persons WHERE project_id=?", a.project)
	a.fixture.exec(t, "DROP TRIGGER test_fail_family_audit")

	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for _, id := range []int{910, 911} {
		wg.Go(func() {
			statuses <- researchRequest(a.handler, a.cookie, "POST", a.tree+"/families", body(existing(parent)), id, a.revision).Code
		})
	}
	wg.Wait()
	close(statuses)
	n := make(map[int]int)
	for status := range statuses {
		n[status]++
	}
	if n[201] != 1 || n[412] != 1 {
		t.Fatalf("gleichzeitige Vorrevisionen: %v", n)
	}
	a.checkDAG()
	a.fixture.count(t, 2, "SELECT count(*) FROM families WHERE project_id=?", a.project)
	a.fixture.count(t, 3, "SELECT count(*) FROM persons WHERE project_id=?", a.project)
}

func TestFamilyMembershipEndStateAndDeleteReferences(t *testing.T) {
	a := openFamilyTestAPI(t)
	p := a.person("Fiktive Person")
	m := func(year int, prefer bool) string {
		return memberFixture(existing(p), "adult", prefer, fmt.Sprintf(`,"validity":{"kind":"single","qualifier":"unqualified","start":{"calendar":"gregorian","year":%d}}`, year))
	}
	fam, _ := a.family("Fiktive Zeitphasen", m(1802, true))
	path := fam + "/changes"
	checkProblem(t, a.call("POST", path, familyBundleJSON(m(1802, true)), 409), 409, ProblemCodeDuplicateRelationship)
	a.call("POST", path, familyBundleJSON(m(1810, true), m(1820, false)), 200)
	members := parseResponse[FamilyMembershipPage](t, a.call("GET", fam+"/memberships?includeAlternatives=true", "", 200), 200)
	if len(members.Items) != 3 || members.Items[0].Validity == nil {
		t.Fatalf("Mitgliedschaftsphasen und Alternative: %+v", members)
	}
	page := parseResponse[FamilyMembershipPage](t, a.call("GET", fam+"/memberships?limit=1", "", 200), 200)
	if len(page.Items) != 1 || page.NextCursor == nil {
		t.Fatal("Mitgliedschafts-Keyset fehlt")
	}
	pg := parseResponse[FamilyMembershipPage](t, a.call("GET", fam+"/memberships?cursor="+url.QueryEscape(*page.NextCursor), "", 200), 200)
	if len(pg.Items) != 1 {
		t.Fatal("zweite Mitgliedschaftsseite fehlt")
	}
	checkProblem(t, a.call("POST", "/preferences", preferenceFixture(choiceFixture(members.Items[0].QuestionId, ""), choiceFixture(members.Items[1].QuestionId, "")), 409), 409, ProblemCodeInvalidFamilyChange)
	addReplacement := m(1802, true)
	a.call("POST", path, familyBundleJSON(addReplacement, fmt.Sprintf(`{"kind":"select","choice":%s}`, choiceFixture(members.Items[0].QuestionId, ""))), 200)
	checkProblem(t, a.call("GET", fam+"/memberships?cursor="+url.QueryEscape(*page.NextCursor), "", 409), 409, ProblemCodeCursorStale)
	a.call("DELETE", "/assertions/"+members.Items[2].AssertionId, "", 200)

	empty, _ := a.family("", episodeFixture("erste"), episodeFixture("zweite"))
	family := strings.TrimPrefix(empty, "/families/")
	episodes := parseResponse[PartnershipEpisodePage](t, a.call("GET", empty+"/episodes", "", 200), 200).Items
	note := projectID(940)
	a.fixture.exec(t, "INSERT INTO notes(project_id,id,title,body) VALUES (?,?,'Synthetische Notiz','Fiktiver Text')", a.project, note)
	a.fixture.exec(t, "INSERT INTO note_links(project_id,id,linked_note_id,family_id) VALUES (?,?,?,?)", a.project, projectID(941), note, family)
	a.fixture.exec(t, "INSERT INTO note_links(project_id,id,linked_note_id,episode_id) VALUES (?,?,?,?)", a.project, projectID(942), note, episodes[0].Id)
	blocked := parseResponse[Problem](t, a.call("DELETE", empty, "", 409), 409)
	if blocked.Code != ProblemCodeDeleteBlocked || blocked.Blockers == nil || len(*blocked.Blockers) != 2 {
		t.Fatalf("historische Familienreferenzen: %+v", blocked)
	}
	blocked = parseResponse[Problem](t, a.call("DELETE", empty+"/episodes/"+episodes[0].Id, "", 409), 409)
	if blocked.Blockers == nil || len(*blocked.Blockers) != 1 || (*blocked.Blockers)[0].Kind != "note" {
		t.Fatalf("historische Episodenreferenz: %+v", blocked)
	}
	a.call("DELETE", empty+"/episodes/"+episodes[1].Id, "", 200)
	a.fixture.count(t, 2, "SELECT count(*) FROM note_links WHERE project_id=?", a.project)
}

func TestFamilyCyclePathLimit(t *testing.T) {
	a := openFamilyTestAPI(t)
	const size = 205
	idFormat := "01939cc9-0800-7000-8000-%012x"
	a.fixture.exec(t, `WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<?)
		INSERT INTO persons(project_id,id) SELECT ?,printf(?,1000+n) FROM seq`, size, a.project, idFormat)
	a.fixture.exec(t, `WITH RECURSIVE seq(n) AS (VALUES(2) UNION ALL SELECT n+1 FROM seq WHERE n<?1)
		INSERT INTO questions(project_id,id,kind,person_id,category,slot)
		SELECT ?2,printf(?3,2000+n),'parentage',printf(?3,1000+n),'biological',printf(?3,2000+n) FROM seq`, size, a.project, idFormat)
	a.fixture.exec(t, `WITH RECURSIVE seq(n) AS (VALUES(2) UNION ALL SELECT n+1 FROM seq WHERE n<?1)
		INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id,is_preferred)
		SELECT ?2,printf(?3,3000+n),printf(?3,2000+n),'parentage',printf(?3,1000+n),'biological',printf(?3,999+n),1 FROM seq`, size, a.project, idFormat)
	fam, _ := a.family("Synthetische lange Abstammungskette", episodeFixture("kontext"))
	out := a.call("POST", fam+"/changes", familyBundleJSON(parentageFixture(existing(projectID(1000+size)), existing(projectID(1001)), "adoptive", true, "")), 409)
	problem := parseResponse[Problem](t, out, 409)
	if problem.Code != ProblemCodePreferenceCycle || problem.Cycle == nil || len(*problem.Cycle) != 200 {
		t.Fatalf("Pfadgrenze: %+v", problem)
	}
	for i, edge := range *problem.Cycle {
		if i == 0 {
			if edge.ParentId != projectID(1000+size) || edge.ChildId != projectID(1001) {
				t.Fatalf("Pfadanfang: %+v", edge)
			}
			continue
		}
		if edge.ParentId != projectID(1000+i) || edge.ChildId != projectID(1001+i) {
			t.Fatalf("Pfadstück %d: %+v", i, edge)
		}
	}
	a.fixture.count(t, size-1, "SELECT count(*) FROM preferred_parent_edges WHERE project_id=?", a.project)
}

func TestFamilyConcurrentOpposingPreferences(t *testing.T) {
	a := openFamilyTestAPI(t)
	left, right := a.person("Synthetische Person links"), a.person("Synthetische Person rechts")
	fam, _ := a.family("", parentageFixture(existing(left), existing(right), "social", false, ""),
		parentageFixture(existing(right), existing(left), "adoptive", false, ""))
	claims := a.parentages(fam, true)
	if len(claims) != 2 {
		t.Fatalf("zwei offene Hypothesen erwartet: %+v", claims)
	}
	type result struct {
		idx, status int
	}
	var wg sync.WaitGroup
	results := make(chan result, len(claims))
	for i, c := range claims {
		wg.Go(func() {
			body := preferenceFixture(choiceFixture(c.QuestionId, c.AssertionId))
			r := researchRequest(a.handler, a.cookie, "POST", a.tree+"/preferences", body, 930+i, a.revision)
			results <- result{i, r.Code}
		})
	}
	wg.Wait()
	close(results)
	count, rejected := 0, -1
	for r := range results {
		switch r.status {
		case 200:
			count++
		case 412:
			rejected = r.idx
		default:
			t.Fatalf("gleichzeitige Präferenzen: HTTP %d", r.status)
		}
	}
	if count != 1 || rejected == -1 {
		t.Fatalf("erfolgreiche Präferenzen %d, veralteter Index %d", count, rejected)
	}
	a.revision++
	c := claims[rejected]
	checkProblem(t, a.call("POST", "/preferences", preferenceFixture(choiceFixture(c.QuestionId, c.AssertionId)), 409), 409, ProblemCodePreferenceCycle)
	if len(a.parentages(fam, true)) != 2 || len(a.parentages(fam, false)) != 1 {
		t.Fatal("konkurrierende Auswahl änderte Alternativen oder DAG")
	}
}
