package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func checkpoint(t *testing.T, db *sql.DB) {
	t.Helper()
	var busy, written, checkpointed int
	if err := db.QueryRow("PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &written, &checkpointed); err != nil || busy != 0 {
		t.Fatalf("checkpoint busy=%d written=%d checkpointed=%d: %v", busy, written, checkpointed, err)
	}
}

func fillSyntheticProject(t *testing.T, db *sql.DB, size int) string {
	t.Helper()
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	project := id(1)
	exec(t, tx, "INSERT INTO projects(id,name) VALUES (?,'Reproduzierbares Testprojekt')", project)
	exec(t, tx, "INSERT INTO users(id,display_name,local_actor) VALUES (?,'Synthetische Person',1)", id(2))
	exec(t, tx, "INSERT INTO project_members(project_id,user_id,role) VALUES (?, ?, 'owner')", project, id(2))
	exec(t, tx, "CREATE TEMP TABLE bench_people(n INTEGER PRIMARY KEY)")
	exec(t, tx, `INSERT INTO bench_people
		WITH RECURSIVE numbers(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM numbers WHERE n < ?)
		SELECT n FROM numbers`, size)
	// Every range reserves one million identities so that IDs remain distinct.
	// The first twenty prefixes differ in selectivity, with a second name on every fifth person.
	key := strings.NewReplacer(
		"$person", "printf('018ed0aa-0000-7000-8000-%012x', 1000000+n)",
		"$name_q", "printf('018ed0aa-0000-7000-8000-%012x', 2000000+n)",
		"$name_a", "printf('018ed0aa-0000-7000-8000-%012x', 3000000+n)",
		"$alias_q", "printf('018ed0aa-0000-7000-8000-%012x', 4000000+n)",
		"$alias_a", "printf('018ed0aa-0000-7000-8000-%012x', 5000000+n)",
		"$event", "printf('018ed0aa-0000-7000-8000-%012x', 6000000+n)",
		"$date_q", "printf('018ed0aa-0000-7000-8000-%012x', 7000000+n)",
		"$date_a", "printf('018ed0aa-0000-7000-8000-%012x', 8000000+n)",
		"$alternate", "printf('018ed0aa-0000-7000-8000-%012x', 9000000+n)",
		"$date2", "printf('018ed0aa-0000-7000-8000-%012x', 11000000+n)",
		"$date", "printf('018ed0aa-0000-7000-8000-%012x', 10000000+n)",
		"$edge_q", "printf('018ed0aa-0000-7000-8000-%012x', 12000000+n)",
		"$edge_a", "printf('018ed0aa-0000-7000-8000-%012x', 13000000+n)",
		"$edge2_q", "printf('018ed0aa-0000-7000-8000-%012x', 14000000+n)",
		"$edge2_a", "printf('018ed0aa-0000-7000-8000-%012x', 15000000+n)",
		"$parent2", "printf('018ed0aa-0000-7000-8000-%012x', 1000000+(n-1)/2)",
		"$parent", "printf('018ed0aa-0000-7000-8000-%012x', 1000000+n/2)",
		"$source", "printf('018ed0aa-0000-7000-8000-%012x', 16000000+10*((n-1)/10)+1)",
		"$citation", "printf('018ed0aa-0000-7000-8000-%012x', 17000000+n)",
		"$note", "printf('018ed0aa-0000-7000-8000-%012x', 18000000+n)",
		"$link", "printf('018ed0aa-0000-7000-8000-%012x', 19000000+n)",
		"$family", "printf('018ed0aa-0000-7000-8000-%012x', 20000000+n)",
		"$episode", "printf('018ed0aa-0000-7000-8000-%012x', 21000000+n)",
		"$membership_q", "printf('018ed0aa-0000-7000-8000-%012x', 22000000+n)",
		"$membership_a", "printf('018ed0aa-0000-7000-8000-%012x', 23000000+n)",
		"$partners_q", "printf('018ed0aa-0000-7000-8000-%012x', 24000000+n)",
		"$partners_a", "printf('018ed0aa-0000-7000-8000-%012x', 25000000+n)",
		"$report", "printf('018ed0aa-0000-7000-8000-%012x', 26000000+n)",
	)
	for _, statement := range []string{
		`INSERT INTO persons(project_id,id) SELECT ?, $person FROM bench_people`,
		`INSERT INTO questions(project_id,id,kind,person_id,category) SELECT ?, $name_q, 'name', $person, 'birth' FROM bench_people`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,is_display_name,is_preferred,name_full,search_key)
		 SELECT ?, $name_a, $name_q, 'name', $person, 'birth', 1, 1, printf('Muster%02d Person %06d',n%20,n), printf('muster%02d person %06d',n%20,n) FROM bench_people`,
		`INSERT INTO questions(project_id,id,kind,person_id,category) SELECT ?, $alias_q, 'name', $person, 'alias' FROM bench_people WHERE n%5=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key)
		 SELECT ?, $alias_a, $alias_q, 'name', $person, 'alias', printf('Fiktive Variante %06d',n), printf('fiktive variante %06d',n) FROM bench_people WHERE n%5=0`,
		`INSERT INTO events(project_id,id,kind,person_id) SELECT ?, $event, 'birth', $person FROM bench_people`,
		`INSERT INTO questions(project_id,id,kind,event_id) SELECT ?, $date_q, 'event_date', $event FROM bench_people`,
		`INSERT INTO historical_dates(project_id,id,form,start_calendar,start_year,original_text,sort_day,projection_version)
		 SELECT ?, $date, 'single', 'gregorian', 1600+n%350, printf('%04d',1600+n%350),
		 CAST(julianday(printf('%04d-01-01',1600+n%350))-2440587.5 AS INTEGER), 1 FROM bench_people`,
		`INSERT INTO historical_dates(project_id,id,form,original_text) SELECT ?, $date2, 'text', 'Synthetische Lesart' FROM bench_people WHERE n%5=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,date_id,is_preferred)
		 SELECT ?, $date_a, $date_q, 'event_date', $date, 1 FROM bench_people`,
		`INSERT INTO assertions(project_id,id,question_id,kind,date_id)
		 SELECT ?, $alternate, $date_q, 'event_date', $date2 FROM bench_people WHERE n%5=0`,
		`INSERT INTO questions(project_id,id,kind,person_id,category)
		 SELECT ?, $edge_q, 'parentage', $person, 'biological' FROM bench_people WHERE n>1`,
		`INSERT INTO questions(project_id,id,kind,person_id,category,slot)
		 SELECT ?, $edge2_q, 'parentage', $person, 'biological', 'second' FROM bench_people WHERE n>=4 AND n%2=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id,is_preferred)
		 SELECT ?, $edge_a, $edge_q, 'parentage', $person, 'biological', $parent, 1 FROM bench_people WHERE n>1 ORDER BY n`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id,is_preferred)
		 SELECT ?, $edge2_a, $edge2_q, 'parentage', $person, 'biological', $parent2, 1 FROM bench_people WHERE n>=4 AND n%2=0 ORDER BY n`,
		`INSERT INTO sources(project_id,id,title,kind) SELECT ?, $source, printf('Fiktives Register %06d',n), 'civil' FROM bench_people WHERE n%10=1`,
		`INSERT INTO citations(project_id,id,source_id,locator) SELECT ?, $citation, $source, 'Eintrag '||n FROM bench_people`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,direction) SELECT ?, $date_a, $citation, 'supports' FROM bench_people`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,direction) SELECT ?, $alternate, $citation, 'contradicts' FROM bench_people WHERE n%5=0`,
		`INSERT INTO notes(project_id,id,title,body,created_at,updated_at)
		 SELECT ?, $note, 'Synthetische Notiz '||n, 'Fiktive Forschungsfrage.',1700000000000+n,1700000000000+n FROM bench_people WHERE n%10=0`,
		`INSERT INTO note_links(project_id,id,linked_note_id,person_id) SELECT ?, $link, $note, $person FROM bench_people WHERE n%10=0`,
		`INSERT INTO families(project_id,id,label) SELECT ?, $family, 'Synthetischer Verband '||n FROM bench_people WHERE n%10=0`,
		`INSERT INTO partnership_episodes(project_id,id,family_id) SELECT ?, $episode, $family FROM bench_people WHERE n%10=0`,
		`INSERT INTO questions(project_id,id,kind,person_id,category)
		 SELECT ?, $membership_q, 'membership', $person, 'child' FROM bench_people WHERE n%10=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,family_value_id,flag_value,is_preferred)
		 SELECT ?, $membership_a, $membership_q, 'membership', $family, 1, 1 FROM bench_people WHERE n%10=0`,
		`INSERT INTO questions(project_id,id,kind,episode_id)
		 SELECT ?, $partners_q, 'partners', $episode FROM bench_people WHERE n%10=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,person_value_id,second_person_id,is_preferred)
		 SELECT ?, $partners_a, $partners_q, 'partners', $parent, $person, 1 FROM bench_people WHERE n%10=0`,
		`INSERT INTO report_groups(project_id,id,event_id,citation_id,locator)
		 SELECT ?, $report, $event, $citation, 'Fiktiver Auszug' FROM bench_people WHERE n%10=0`,
		`INSERT INTO report_members(project_id,report_id,event_id,citation_id,question_id,assertion_id)
		 SELECT ?, $report, $event, $citation, $date_q, $date_a FROM bench_people WHERE n%10=0`,
		`INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state)
		 SELECT ?, printf('018ed0aa-0000-7000-8000-%012x', 27000000+n), 'portrait.jpg', 'image/jpeg', 1024,
		 'media/' || ? || '/' || printf('018ed0aa-0000-7000-8000-%012x', 27000000+n), 'available'
		 FROM bench_people WHERE n = (SELECT max(n) FROM bench_people)`,
		`INSERT INTO media_links(project_id,id,linked_media_id,person_id)
		 SELECT ?, printf('018ed0aa-0000-7000-8000-%012x', 28000000+n),
		 printf('018ed0aa-0000-7000-8000-%012x', 27000000+n), $person
		 FROM bench_people WHERE n = (SELECT max(n) FROM bench_people)`,
		`INSERT INTO audit_log(project_id,id,revision,action,operation_id,affected_ids)
		 VALUES (?, '018ed0aa-0000-7000-8000-000000000090', 1, 'tree.create', '018ed0aa-0000-7000-8000-000000000091', '[]')`,
	} {
		start := time.Now()
		stmt := key.Replace(statement)
		if strings.Count(stmt, "?") == 2 {
			exec(t, tx, stmt, project, project)
		} else {
			exec(t, tx, stmt, project)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Logf("synthetic seed step %.90s: %s", statement, elapsed.Round(time.Millisecond))
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	exec(t, db, "ANALYZE")
	checkpoint(t, db)
	return project
}

type probe struct {
	name string
	args []any
}

func queryProbes(project string, size int) []probe {
	last := id(1000000 + size)
	p := sql.Named("project_id", project)
	person := sql.Named("person_id", last)
	limit := sql.Named("page_size", 50)
	depth := sql.Named("max_depth", 12)
	budget := sql.Named("state_budget", 513)
	return []probe{
		{"ListPersons", []any{p, sql.Named("after_id", ""), limit}},
		{"SearchPersons", []any{p, sql.Named("prefix_start", "muster04"), sql.Named("prefix_end", "muster05"), limit}},
		{"PreferredLifeFacts", []any{p, person}},
		{"ListQuestionAssertions", []any{p, sql.Named("question_id", id(7000000+size))}},
		{"ResolvePerson", []any{p, person}},
		{"ResolvePersonPortrait", []any{p, person}},
		{"ListFamilies", []any{p, sql.Named("after_id", ""), limit}},
		{"ListFamilyMembers", []any{p, sql.Named("family_id", id(20000000+size))}},
		{"ListPartnershipEpisodes", []any{p, sql.Named("family_id", id(20000000+size))}},
		{"ListParents", []any{p, person}},
		{"ListChildren", []any{p, sql.Named("person_id", id(1000002))}},
		{"ListBiologicalSiblings", []any{p, person}},
		{"ListAncestors", []any{p, person, depth, budget}},
		{"ListDescendants", []any{p, sql.Named("person_id", id(1000001)), depth, budget}},
		{"ListAssertionEvidence", []any{p, sql.Named("assertion_id", id(8000000+size))}},
		{"ListEventReports", []any{p, sql.Named("event_id", id(6000000+size))}},
		{"ListPersonTimeline", []any{p, person, limit}},
		{"ListSources", []any{p, sql.Named("after_title", ""), sql.Named("after_id", ""), limit}},
		{"ListResearchNotes", []any{p, limit}},
		{"ListPersonResearchNotes", []any{p, person, limit}},
		{"FindAuditByOperationId", []any{sql.Named("operation_id", "018ed0aa-0000-7000-8000-000000000091")}},
		{"ActiveUser", []any{id(2)}},
		{"ProjectAccess", []any{p, sql.Named("actor_id", id(2))}},
		{"FindLocalActor", nil},
		{"ListAccessibleProjects", []any{sql.Named("actor_id", id(2)), sql.Named("after_id", ""), limit}},
		{"ProjectDetails", []any{p}},
		{"RecentProjectChanges", []any{p}},
		{"ProjectFocusExists", []any{p, person}},
		{"ProjectFileReferences", []any{p}},
	}
}

func drain(t testing.TB, db *sql.DB, statement string, args ...any) int {
	t.Helper()
	rows, err := db.Query(statement, args...)
	if err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	values, pointers := make([]any, len(columns)), make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	count := 0
	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			t.Fatal(err)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return count
}

func showPlan(t *testing.T, db *sql.DB, statement string, args ...any) {
	t.Helper()
	rows, err := db.Query("EXPLAIN QUERY PLAN "+statement, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		t.Logf("  %s", detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func medianQuery(t *testing.T, db *sql.DB, statement string, args ...any) (int, time.Duration) {
	t.Helper()
	count := drain(t, db, statement, args...)
	samples := make([]time.Duration, 21)
	for i := range samples {
		start := time.Now()
		if got := drain(t, db, statement, args...); got != count {
			t.Fatalf("row count changed from %d to %d", count, got)
		}
		samples[i] = time.Since(start)
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	return count, samples[len(samples)/2]
}

func TestQueryPlansAndSyntheticScale(t *testing.T) {
	sizes := []int{100}
	if os.Getenv("RADIX_SCHEMA_BENCH") == "1" {
		sizes = []int{100, 5000, 50000}
	}
	queries := namedQueries(t)
	t.Logf("Go %s %s/%s; 21 warm executions per query, median includes row scans", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	for _, size := range sizes {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			db, path := database(t)
			start := time.Now()
			project := fillSyntheticProject(t, db, size)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			var version string
			var counts [5]int
			query := `SELECT sqlite_version(), (SELECT count(*) FROM assertions), (SELECT count(*) FROM preferred_parent_edges),
				(SELECT count(*) FROM citations), (SELECT count(*) FROM evidence), (SELECT count(*) FROM notes)`
			if err := db.QueryRow(query).Scan(&version, &counts[0], &counts[1], &counts[2], &counts[3], &counts[4]); err != nil {
				t.Fatal(err)
			}
			t.Logf("SQLite %s; %d bytes; seeded+analyzed in %s; assertions=%d edges=%d citations=%d evidence=%d notes=%d",
				version, info.Size(), time.Since(start).Round(time.Millisecond), counts[0], counts[1], counts[2], counts[3], counts[4])
			probes := queryProbes(project, size)
			if len(probes) != len(queries) {
				t.Fatalf("got %d probes for %d queries", len(probes), len(queries))
			}
			for _, probe := range probes {
				statement := queries[probe.name]
				if statement == "" {
					t.Fatalf("missing query %s", probe.name)
				}
				count, median := medianQuery(t, db, statement, probe.args...)
				if count == 0 {
					t.Fatalf("%s unexpectedly returned zero rows", probe.name)
				}
				t.Logf("%s: %d rows, median %s", probe.name, count, median.Round(time.Microsecond))
				if size == sizes[len(sizes)-1] {
					switch probe.name {
					case "ListPersons", "SearchPersons", "PreferredLifeFacts", "ListParents", "ListChildren",
						"ListAncestors", "ListDescendants", "ListBiologicalSiblings", "ListAssertionEvidence", "ListEventReports", "ListPersonTimeline", "ListSources":
						showPlan(t, db, statement, probe.args...)
					}
				}
			}
			integrity(t, db)
		})
	}
}

func TestUUIDStorageComparison(t *testing.T) {
	if os.Getenv("RADIX_SCHEMA_BENCH") != "1" {
		t.Skip("set RADIX_SCHEMA_BENCH=1 for the 50,000-key experiment")
	}
	for _, format := range []string{"TEXT", "BLOB"} {
		t.Run(format, func(t *testing.T) {
			db, _ := openDatabase(t)
			exec(t, db, "CREATE TABLE keys(project_id "+format+" NOT NULL, id "+format+
				" PRIMARY KEY NOT NULL, name TEXT NOT NULL, UNIQUE(project_id,id)) STRICT")
			project, key := "?", "printf('018ed0aa-0000-7000-8000-%012x',n)"
			param := "?"
			if format == "BLOB" {
				project = "unhex(replace(?,'-',''))"
				key = "unhex(replace(" + key + ",'-',''))"
				param = project
			}
			exec(t, db, "CREATE INDEX keys_name ON keys(project_id, name, id)")
			exec(t, db, `WITH RECURSIVE src(n) AS (VALUES (1) UNION ALL SELECT n+1 FROM src WHERE n<50000)
				INSERT INTO keys SELECT `+project+", "+key+", printf('muster %06d',n) FROM src", id(0))
			checkpoint(t, db)
			rows, err := db.Query(`SELECT name, sum(pgsize) FROM dbstat GROUP BY name ORDER BY name`)
			if err != nil {
				t.Fatal(err)
			}
			for rows.Next() {
				var name string
				var bytes int
				if err := rows.Scan(&name, &bytes); err != nil {
					t.Fatal(err)
				}
				t.Logf("%s %d bytes", name, bytes)
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			rows.Close()
			_, median := medianQuery(t, db, "SELECT name FROM keys WHERE project_id="+param+" AND id="+param, id(0), id(33101))
			t.Logf("hot composite key lookup median %s", median.Round(time.Microsecond))
		})
	}
}
