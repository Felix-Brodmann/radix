package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestProductionEventQueryPlans(t *testing.T) {
	sizes := []int{100}
	if os.Getenv("RADIX_EVENT_BENCH") == "1" {
		sizes = []int{100, 5000, 50000}
	}
	queries := namedQueries(t)
	for _, size := range sizes {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			db, path := database(t)
			start := time.Now()
			project := seedEventScale(t, db, size)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d bytes, seed and ANALYZE %s", info.Size(), time.Since(start).Round(time.Millisecond))
			arg := func(name string, value any) any { return sql.Named(name, value) }
			scope := arg("project_id", project)
			cursor := []any{arg("after_id", ""), arg("after_null", nil), arg("after_day", nil), arg("page_size", 31), arg("include_denied", 0)}
			eventArgs := func(kind, subject string, id any) []any {
				return append([]any{scope, arg("event_kind", kind), arg("subject_kind", subject), arg("subject_id", id)}, cursor...)
			}
			sparse := fmt.Sprintf("alt-fiktiv %05d", (size-1)/5*5+1)
			probes := []struct {
				label, query string
				want         int
				args         []any
			}{
				{"project chronological page", "PageEvents", 31, eventArgs("", "", nil)},
				{"project filtered by kind", "PageEvents", 31, eventArgs("birth", "", nil)},
				{"family chronological page", "PageEvents", 1, eventArgs("", "family", scaleFamilyID(8000010))},
				{"episode chronological page", "PageEvents", 1, eventArgs("marriage", "episode", scaleFamilyID(8100010))},
				{"person timeline", "PagePersonTimeline", 31, append([]any{scope, arg("person_id", scaleFamilyID(1000010))}, cursor...)},
				{"family event preview", "FamilyEventPreview", 2, []any{scope, arg("family_id", scaleFamilyID(8000010))}},
				{"historical name prefix", "SearchPlaces", min(31, size/5), []any{scope, arg("prefix", "alt-fiktiv"), arg("prefix_end", "alt-fiktiw"), arg("after_id", ""), arg("page_size", 31)}},
				{"rare historical name prefix", "SearchPlaces", 1, []any{scope, arg("prefix", sparse), arg("prefix_end", sparse+"z"), arg("after_id", ""), arg("page_size", 31)}},
				{"place name page", "PagePlaceNames", 3, []any{scope, arg("place_id", scaleFamilyID(2000006)), arg("after_id", ""), arg("page_size", 31)}},
				{"unfiltered place page", "PagePlaces", min(31, size/5), []any{scope, arg("after_id", ""), arg("page_size", 31)}},
				{"place labels", "ResearchPlaceLabel", 2, []any{scope, arg("ids", fmt.Sprintf("[%q,%q]", scaleFamilyID(2000001), scaleFamilyID(2000006)))}},
				{"birth-place deletion", "PlaceDependencies", 23, []any{scope, arg("place_id", scaleFamilyID(2000006))}},
				{"birth event deletion", "EventDependencies", 2, []any{scope, arg("event_id", scaleFamilyID(3000010))}},
				{"preferred life data", "PersonLifePage", 2, []any{scope, arg("ids", fmt.Sprintf("[%q,%q]", scaleFamilyID(1000001), scaleFamilyID(1000010)))}},
			}
			for _, probe := range probes {
				statement := queries[probe.query]
				if statement == "" {
					t.Fatalf("Missing SQL query %s", probe.query)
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
			integrity(t, db)
		})
	}
}

func seedEventScale(t *testing.T, db *sql.DB, size int) string {
	t.Helper()
	p := scaleFamilyID(1)
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec(t, tx, "INSERT INTO projects(id,name) VALUES (?,'Synthetische Ereignismessung')", p)
	exec(t, tx, `CREATE TEMP TABLE population AS
		WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<?)
		SELECT n, (n-1)/5*5+1 AS place, 1750+(n%200) AS year FROM seq`, size)
	for _, statement := range []string{
		`INSERT INTO persons(project_id,id) SELECT ?,uid(1000000+n) FROM population`,
		`INSERT INTO places(project_id,id,kind) SELECT ?,uid(2000000+n),'fiktive Siedlung' FROM population WHERE place=n`,
		`INSERT INTO place_names(project_id,id,place_id,name,search_key,kind,is_display)
			SELECT ?,uid(2100000+n),uid(2000000+n),printf('Fiktiv %05d',n),printf('fiktiv %05d',n),'current',1 FROM population WHERE place=n`,
		`INSERT INTO place_names(project_id,id,place_id,name,search_key,kind)
			SELECT ?,uid(2200000+n),uid(2000000+n),printf('Alt-Fiktiv %05d',n),printf('alt-fiktiv %05d',n),'historical' FROM population WHERE place=n`,
		`INSERT INTO place_names(project_id,id,place_id,name,search_key,kind)
			SELECT ?,uid(2300000+n),uid(2000000+n),printf('Alt-Fiktiv %05d A',n),printf('alt-fiktiv %05d a',n),'variant' FROM population WHERE place=n`,
		`INSERT INTO families(project_id,id,label) SELECT ?,uid(8000000+n),printf('Fiktive Gruppe %05d',n) FROM population WHERE n%10=0`,
		`INSERT INTO partnership_episodes(project_id,id,family_id) SELECT ?,uid(8100000+n),uid(8000000+n) FROM population WHERE n%10=0`,
		`INSERT INTO events(project_id,id,kind,person_id) SELECT ?,uid(3000000+n),'birth',uid(1000000+n) FROM population`,
		`INSERT INTO events(project_id,id,kind,person_id) SELECT ?,uid(3100000+n),'residence',uid(1000000+n) FROM population WHERE n%4=0`,
		`INSERT INTO events(project_id,id,kind,family_id) SELECT ?,uid(3200000+n),'migration',uid(8000000+n) FROM population WHERE n%10=0`,
		`INSERT INTO events(project_id,id,kind,episode_id) SELECT ?,uid(3300000+n),'marriage',uid(8100000+n) FROM population WHERE n%10=0`,
		`INSERT INTO events(project_id,id,kind,person_id) SELECT ?,uid(3400000+n),'residence',uid(1000010) FROM population WHERE n<=40`,
		`INSERT INTO questions(project_id,id,event_id,kind) SELECT ?,uid(4000000+n),uid(3000000+n),'event_date' FROM population WHERE n%10<>1`,
		`INSERT INTO questions(project_id,id,event_id,kind) SELECT ?,uid(4100000+n),uid(3000000+n),'event_place' FROM population`,
		`INSERT INTO historical_dates(project_id,id,form,start_calendar,start_year,lower_day,upper_day,sort_day,projection_version)
			SELECT ?,uid(5000000+n),'single','gregorian',year,
				CAST(julianday(printf('%04d-01-01',year))-2440587.5 AS INTEGER),
				CAST(julianday(printf('%04d-01-01',year+1))-2440587.5 AS INTEGER),
				CAST(julianday(printf('%04d-07-01',year))-2440587.5 AS INTEGER),1 FROM population WHERE n%10<>1`,
		`INSERT INTO assertions(project_id,id,question_id,kind,date_id,is_preferred)
			SELECT ?,uid(6000000+n),uid(4000000+n),'event_date',uid(5000000+n),1 FROM population WHERE n%10<>1`,
		`INSERT INTO assertions(project_id,id,question_id,kind,place_id,place_text,is_preferred)
			SELECT ?,uid(6100000+n),uid(4100000+n),'event_place',uid(2000000+place),'Fiktiver Originalwortlaut',1 FROM population`,
		`INSERT INTO questions(project_id,id,event_id,kind,category,slot)
			SELECT ?,uid(4300000+n),uid(3300000+n),'participant','partner',uid(4300000+n) FROM population WHERE n%10=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,person_value_id,is_preferred)
			SELECT ?,uid(6300000+n),uid(4300000+n),'participant',uid(1000000+n),1 FROM population WHERE n%10=0`,
	} {
		exec(t, tx, strings.ReplaceAll(statement, "uid(", "printf('018ed0aa-0000-7000-8000-%012x',"), p)
	}
	// Repeated historical residence at one shared place stresses the inverse
	// relation without inventing a separate place identity per statement.
	for _, statement := range []string{
		`INSERT INTO questions(project_id,id,event_id,kind) SELECT ?,uid(4400000+n),uid(3400000+n),'event_place' FROM population WHERE n<=20`,
		`INSERT INTO assertions(project_id,id,question_id,kind,place_id,place_text,is_preferred)
			SELECT ?,uid(6400000+n),uid(4400000+n),'event_place',uid(2000006),'bei Fiktiv',1 FROM population WHERE n<=15`,
	} {
		exec(t, tx, strings.ReplaceAll(statement, "uid(", "printf('018ed0aa-0000-7000-8000-%012x',"), p)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	exec(t, db, "ANALYZE")
	exec(t, db, "PRAGMA wal_checkpoint(TRUNCATE)")
	return p
}
