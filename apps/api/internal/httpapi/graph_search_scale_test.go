package httpapi

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestGraphSearchScale(t *testing.T) {
	if os.Getenv("RADIX_GRAPH_SEARCH_BENCH") != "1" {
		t.Skip("run the uninstrumented scale suite with RADIX_GRAPH_SEARCH_BENCH=1")
	}
	for _, size := range []int{100, 5000, 50000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			a := openFamilyTestAPI(t)
			tx, err := a.fixture.sql.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			exec := func(statement string, args ...any) {
				if _, err := tx.ExecContext(t.Context(), statement, args...); err != nil {
					t.Fatal(err)
				}
			}
			exec(`CREATE TEMP TABLE population AS WITH RECURSIVE seq(n) AS (VALUES(0) UNION ALL SELECT n+1 FROM seq WHERE n+1<?)
				SELECT n,printf('01939cc9-0800-7001-8000-%012x',n) AS person,
				printf('01939cc9-0800-7002-8000-%012x',n) AS question,
				printf('01939cc9-0800-7003-8000-%012x',n) AS assertion FROM seq`, size)
			exec(`INSERT INTO persons(project_id,id) SELECT ?,person FROM population`, a.project)
			exec(`INSERT INTO questions(project_id,id,person_id,kind,category,slot)
				SELECT ?,question,person,'name','alias',question FROM population`, a.project)
			exec(`INSERT INTO assertions(project_id,id,question_id,subject_person_id,subject_category,kind,is_display_name,is_preferred,name_full,search_key)
				SELECT ?,assertion,question,person,'alias','name',1,1,
				printf('Fiktiv Gruppe %02d %06d',n%10,n),printf('fiktiv gruppe %02d %06d',n%10,n) FROM population`, a.project)
			width := min(45, (size-24)/4)
			children := min(7000, size-14-3*width)
			exec(`CREATE TEMP TABLE relationships AS
				SELECT p.person AS parent, c.person AS child FROM population c JOIN population p ON p.n=c.n-1 WHERE c.n BETWEEN 2 AND 11
				UNION ALL SELECT p.person, c.person FROM population c CROSS JOIN population p WHERE p.n=0 AND c.n>=13+3*? AND c.n<13+3*?+?
				UNION ALL SELECT p.person, c.person FROM population c CROSS JOIN population p WHERE p.n=12 AND c.n>=13 AND c.n<13+?
				UNION ALL SELECT p.person, c.person FROM population c CROSS JOIN population p
				  WHERE p.n>=13 AND p.n<13+2*? AND c.n>=13+? AND c.n<13+3*? AND (c.n-13)/?=(p.n-13)/?+1`,
				width, width, children, width, width, width, width, width, width)
			exec(`INSERT INTO questions(project_id,id,person_id,kind,category,slot)
				SELECT ?,printf('01939cc9-0800-7004-8000-%012x',rowid),child,'parentage','biological',printf('%d',rowid) FROM relationships`, a.project)
			exec(`INSERT INTO assertions(project_id,id,question_id,subject_person_id,subject_category,person_value_id,kind,is_preferred)
				SELECT ?,printf('01939cc9-0800-7005-8000-%012x',rowid),printf('01939cc9-0800-7004-8000-%012x',rowid),
				child,'biological',parent,'parentage',1 FROM relationships`, a.project)
			fixtureFamily := projectID(8103)
			exec(`INSERT INTO families(project_id,id,label) VALUES (?,?,'Synthetische Episoden')`, a.project, fixtureFamily)
			for i, other := range []int{11, 11, 12, 0} {
				episode, question, assertion := projectID(8110+i), projectID(8120+i), projectID(8130+i)
				exec(`INSERT INTO partnership_episodes(project_id,id,family_id) VALUES (?,?,?)`, a.project, episode, fixtureFamily)
				exec(`INSERT INTO questions(project_id,id,kind,episode_id) VALUES (?,?,'partners',?)`, a.project, question, episode)
				var second any
				first := min(10, other)
				if other != 0 { // The last episode records a single known partner.
					second = fmt.Sprintf("01939cc9-0800-7001-8000-%012x", max(10, other))
				} else {
					first = 10
				}
				exec(`INSERT INTO assertions(project_id,id,question_id,person_value_id,second_person_id,kind,is_preferred)
					VALUES (?,?,?,?,?,'partners',1)`, a.project, assertion, question, fmt.Sprintf("01939cc9-0800-7001-8000-%012x", first), second)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			person := func(i int) string { return fmt.Sprintf("01939cc9-0800-7001-8000-%012x", i) }
			for _, tc := range []struct{ label, path string }{
				{"deep", "/graph?focus=" + person(11) + "&direction=ancestors&depth=8&includePartners=false"},
				{"wide", "/graph?focus=" + person(0) + "&direction=descendants&maxNodes=500"},
				{"dense", "/graph?focus=" + person(12) + "&direction=descendants&depth=4&maxNodes=500&includePartners=false"},
				{"partner episodes", "/graph?focus=" + person(10) + "&depth=0"},
				{"profile", "/persons/" + person(11)},
				{"global search", "/search?q=fiktiv+gruppe+02&limit=30"},
			} {
				warm := researchRequest(a.handler, a.cookie, "GET", a.tree+tc.path, "", 0, 0)
				if warm.Code != 200 {
					t.Fatalf("%s: %d %s", tc.label, warm.Code, warm.Body)
				}
				if tc.label == "partner episodes" {
					graph := parseResponse[Graph](t, warm, 200)
					if len(graph.Nodes) != 3 || len(graph.PartnerEdges) != 3 || len(graph.Families) != 1 {
						t.Fatalf("partnership episodes: %+v", graph)
					}
				} else if tc.label == "wide" || tc.label == "dense" || tc.label == "deep" {
					graph := parseResponse[Graph](t, warm, 200)
					if tc.label == "deep" && (len(graph.Nodes) != 9 || !graph.Truncated || graph.Frontier[0].Reason != "depth") ||
						tc.label == "wide" && children >= 500 && (len(graph.Nodes) != 500 || !graph.Truncated || graph.Frontier[0].Reason != "node_limit") ||
						tc.label == "dense" && width == 45 && (len(graph.ParentEdges) != graphEdgeLimit || !graph.Truncated) {
						t.Fatalf("%s: nodes=%d edges=%d frontier=%+v", tc.label, len(graph.Nodes), len(graph.ParentEdges), graph.Frontier)
					}
					reachable := map[string]bool{graph.Focus.CanonicalPersonId: true}
					for range graph.Depth {
						for _, edge := range graph.ParentEdges {
							if reachable[edge.ParentId] || reachable[edge.ChildId] {
								reachable[edge.ParentId], reachable[edge.ChildId] = true, true
							}
						}
					}
					if len(graph.Nodes) != len(reachable) {
						t.Fatalf("%s: %d ausgelieferte, %d zusammenhängende Knoten", tc.label, len(graph.Nodes), len(reachable))
					}
				}
				var elapsed []time.Duration
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				for range 7 {
					start := time.Now()
					result := researchRequest(a.handler, a.cookie, "GET", a.tree+tc.path, "", 0, 0)
					elapsed = append(elapsed, time.Since(start))
					if result.Code != 200 || result.Body.Len() != warm.Body.Len() {
						t.Fatalf("%s: status=%d bytes=%d", tc.label, result.Code, result.Body.Len())
					}
				}
				runtime.ReadMemStats(&after)
				slices.Sort(elapsed)
				t.Logf("%s: median %s, max %s, %d response bytes, ~%d Go allocation bytes/request",
					tc.label, elapsed[len(elapsed)/2].Round(time.Microsecond), elapsed[len(elapsed)-1].Round(time.Microsecond), warm.Body.Len(), (after.TotalAlloc-before.TotalAlloc)/uint64(len(elapsed)))
			}
			if size == 50000 {
				a.fixture.exec(t, `INSERT INTO assertions(project_id,id,question_id,subject_person_id,subject_category,kind,name_full,search_key)
					VALUES (?,?,'01939cc9-0800-7002-8000-000000000000',?,'alias','name','Fiktive Variante','fiktive variante')`,
					a.project, projectID(8102), person(0))
				checkProblem(t, a.call("GET", "/search?kind=person&q=fiktiv", "", 422), 422, ProblemCodeSearchTooBroad)
			}
			a.fixture.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
		})
	}
}
