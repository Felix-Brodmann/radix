package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"radix.local/api/internal/database/schemagen"
)

func TestProductionFamilyQueryPlans(t *testing.T) {
	sizes := []int{100}
	if os.Getenv("RADIX_FAMILY_BENCH") == "1" {
		sizes = []int{100, 5000, 50000}
	}
	queries := namedQueries(t)
	for _, size := range sizes {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			db, path := database(t)
			start := time.Now()
			project := seedFamilyScale(t, db, size)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d bytes, seed and ANALYZE %s", info.Size(), time.Since(start).Round(time.Millisecond))
			arg := func(name string, value any) any { return sql.Named(name, value) }
			family, child, parent := scaleFamilyID(8000010), scaleFamilyID(1000010), scaleFamilyID(1000008)
			projectArg, familyArg := arg("project_id", project), arg("family_id", family)
			personArg, after, sizeArg := arg("person_id", child), arg("after_id", ""), arg("page_size", 31)
			groupDepth := min(100, size/10)
			probes := []struct {
				label, query string
				want         int
				args         []any
			}{
				{"family page", "PageFamilyIDs", 31, []any{projectArg, after, sizeArg, arg("prefix", ""), arg("prefix_end", nil), arg("marriage_status", "")}},
				{"family names, middle page", "PageFamilyIDs", min(31, size/5), []any{projectArg, arg("after_id", scaleFamilyID(8000000+size/2)), sizeArg, arg("prefix", "gruppe"), arg("prefix_end", "gruppf"), arg("marriage_status", "open")}},
				{"family name, sparse", "PageFamilyIDs", min(256, size*4/10), []any{projectArg, after, arg("page_size", 256), arg("prefix", "nicht zugeordnet"), arg("prefix_end", "nicht zugeordneu"), arg("marriage_status", "")}},
				{"person families", "PagePersonFamilyIDs", 1, []any{projectArg, personArg, after, sizeArg}},
				{"members", "PageFamilyMemberships", 4, []any{projectArg, familyArg, after, sizeArg, arg("after_role", ""), arg("after_person", ""), arg("alternatives", 0)}},
				{"parentage contexts", "PageFamilyParentages", 5, []any{projectArg, familyArg, after, sizeArg, arg("alternatives", 1)}},
				{"episodes", "PageFamilyEpisodes", 2, []any{projectArg, familyArg, after, sizeArg, arg("episode_id", "")}},
				{"parents", "ListParents", 2, []any{projectArg, personArg}},
				{"children", "ListChildren", 2, []any{projectArg, arg("person_id", parent)}},
				{"graph parent batch", "GraphParents", 2, []any{projectArg, arg("ids", fmt.Sprintf("[%q]", child)), arg("edge_budget", 50001)}},
				{"graph child batch", "GraphChildren", 2, []any{projectArg, arg("ids", fmt.Sprintf("[%q]", parent)), arg("edge_budget", 50001)}},
				{"siblings", "PageBiologicalSiblings", 1, []any{projectArg, personArg, after, sizeArg}},
				{"DAG reached", "", 1, []any{project, scaleFamilyID(1000001), scaleFamilyID(1000000 + groupDepth*10)}},
				{"DAG no cycle", "", 1, []any{project, scaleFamilyID(1000001), scaleFamilyID(1000002)}},
				{"diagnosis frontier", "DescendantFrontier", 4, []any{projectArg, arg("ids", fmt.Sprintf("[%q,%q]", scaleFamilyID(1000001), scaleFamilyID(1000002)))}},
			}
			for _, probe := range probes {
				statement := queries[probe.query]
				if probe.query == "" {
					statement = schemagen.DescendantReachabilitySQL
				}
				count, median := medianQuery(t, db, statement, probe.args...)
				if count != probe.want {
					t.Fatalf("%s: %d rows, expected %d", probe.label, count, probe.want)
				}
				t.Logf("%s: %d rows, median %s", probe.label, count, median.Round(time.Microsecond))
				if size == sizes[len(sizes)-1] {
					showPlan(t, db, statement, probe.args...)
				}
			}
			q := schemagen.New(db)
			for _, target := range []struct {
				id        string
				reachable bool
			}{{scaleFamilyID(1000000 + groupDepth*10), true}, {scaleFamilyID(1000002), false}} {
				got, err := q.DescendantReachable(t.Context(), project, scaleFamilyID(1000001), target.id)
				if err != nil || got != target.reachable {
					t.Fatalf("Abstammungsreichweite = %t, %v, erwartet %t", got, err, target.reachable)
				}
			}
			integrity(t, db)
		})
	}
}

func scaleFamilyID(n int) string { return fmt.Sprintf("018ed0aa-0000-7000-8000-%012x", n) }

func seedFamilyScale(t *testing.T, db *sql.DB, size int) string {
	t.Helper()
	p := scaleFamilyID(1)
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec(t, tx, "INSERT INTO projects(id,name) VALUES (?,'Synthetische Familienmessung')", p)
	exec(t, tx, `CREATE TEMP TABLE population AS
		WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<?)
		SELECT n, (n-1)/10 AS clan, (n-1)%10+1 AS generation_slot FROM seq`, size)
	exec(t, tx, `CREATE TEMP TABLE pedigree AS
		WITH branches(child,parent,family,kind) AS (VALUES
			(3,1,3,'biological'),(3,2,3,'biological'),(4,1,3,'biological'),(4,2,3,'biological'),
			(7,3,7,'biological'),(7,5,7,'biological'),(8,4,8,'biological'),(8,6,8,'biological'),
			(9,7,10,'biological'),(9,8,10,'biological'),(10,7,10,'biological'),(10,8,10,'biological'),
			(9,5,10,'adoptive'))
		SELECT pop.n AS child,pop.clan*10+b.parent AS parent,pop.clan*10+b.family AS family,b.kind
		FROM population pop JOIN branches b ON b.child=pop.generation_slot
		UNION ALL SELECT n,n-1,((clan-1)*10)+10,'social' FROM population
		WHERE generation_slot=1 AND clan%100<>0`)
	exec(t, tx, `CREATE TEMP TABLE family_roles AS
		SELECT DISTINCT family,parent AS person,'adult' AS role FROM pedigree WHERE kind='biological'
		UNION SELECT DISTINCT family,child,'child' FROM pedigree WHERE kind='biological'`)
	for _, statement := range []string{
		`INSERT INTO persons(project_id,id) SELECT ?,uid(1000000+n) FROM population`,
		`INSERT INTO questions(project_id,id,kind,person_id,category,slot)
			SELECT ?,uid(2000000+n),'name',uid(1000000+n),'birth',uid(2000000+n) FROM population`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key,is_preferred)
			SELECT ?,uid(3000000+n),uid(2000000+n),'name',uid(1000000+n),'birth',printf('Gruppe %d',n),printf('gruppe %d',n),1 FROM population`,
		`INSERT INTO families(project_id,id,label)
			SELECT ?,uid(8000000+n),printf('Synthetischer Verband %d',n) FROM population WHERE generation_slot IN (3,7,8,10)`,
		`INSERT INTO partnership_episodes(project_id,id,family_id)
			SELECT ?,uid(9000000+n),uid(8000000+n) FROM population WHERE generation_slot IN (3,7,8,10)`,
		`INSERT INTO partnership_episodes(project_id,id,family_id)
			SELECT ?,uid(10000000+n),uid(8000000+n) FROM population WHERE generation_slot=10`,
		`INSERT INTO questions(project_id,id,kind,person_id,category,slot)
			SELECT ?,uid(11000000+rowid),'membership',uid(1000000+person),role,uid(11000000+rowid) FROM family_roles`,
		`INSERT INTO assertions(project_id,id,question_id,kind,family_value_id,flag_value,is_preferred)
			SELECT ?,uid(12000000+rowid),uid(11000000+rowid),'membership',uid(8000000+family),1,1 FROM family_roles`,
		`INSERT INTO questions(project_id,id,kind,person_id,category,slot)
			SELECT ?,uid(13000000+rowid),'parentage',uid(1000000+child),kind,uid(13000000+rowid) FROM pedigree`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id,is_preferred)
			SELECT ?,uid(14000000+rowid),uid(13000000+rowid),'parentage',uid(1000000+child),kind,uid(1000000+parent),1
			FROM pedigree ORDER BY child`,
		`INSERT INTO parentage_family_context(project_id,assertion_id,family_id)
			SELECT ?,uid(14000000+rowid),uid(8000000+family) FROM pedigree WHERE kind<>'social'`,
		`INSERT INTO questions(project_id,id,kind,person_id)
			SELECT ?,uid(15000000+n),'bio_coverage',uid(1000000+n) FROM population WHERE generation_slot IN (3,4,7,8,9,10)`,
		`INSERT INTO assertions(project_id,id,question_id,kind,flag_value,is_preferred)
			SELECT ?,uid(16000000+n),uid(15000000+n),'bio_coverage',1,1 FROM population WHERE generation_slot IN (3,4,7,8,9,10)`,
		`INSERT INTO questions(project_id,id,kind,episode_id)
			SELECT ?,uid(17000000+n),'partners',uid(9000000+n) FROM population WHERE generation_slot=10`,
		`INSERT INTO assertions(project_id,id,question_id,kind,person_value_id,second_person_id,is_preferred)
			SELECT ?,uid(18000000+n),uid(17000000+n),'partners',uid(1000000+n-3),uid(1000000+n-2),1
			FROM population WHERE generation_slot=10`,
	} {
		// All synthetic numeric IDs use the same UUIDv7-shaped fixture prefix.
		statement = strings.ReplaceAll(statement, "uid(", "printf('018ed0aa-0000-7000-8000-%012x',")
		exec(t, tx, statement, p)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	exec(t, db, "ANALYZE")
	checkpoint(t, db)
	return p
}
