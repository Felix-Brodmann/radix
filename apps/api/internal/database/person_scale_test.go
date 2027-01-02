package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestAssertionValueHistoryMigration(t *testing.T) {
	db, _ := openDatabase(t)
	provider := migrator(t, db)
	if _, err := provider.UpTo(ctx, 3); err != nil {
		t.Fatal(err)
	}
	project, personID, question, first, second := id(3000), id(3001), id(3002), id(3003), id(3004)
	exec(t, db, "INSERT INTO projects(id,name) VALUES (?,'Synthetische Migration')", project)
	person(t, db, project, personID)
	exec(t, db, "INSERT INTO questions(project_id,id,kind,person_id,category) VALUES (?,?,'name',?,'birth')", project, question, personID)
	for _, row := range []struct {
		id   string
		pref int
	}{{first, 1}, {second, 0}} {
		exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key,is_preferred)
			VALUES (?,?,?,'name',?,'birth','Fiktiver Name','fiktiver name',?)`, project, row.id, question, personID, row.pref)
	}
	for i := 0; i < 2; i++ {
		if _, err := provider.Up(ctx); err != nil {
			t.Fatal(err)
		}
	}
	expect(t, db, 1, "SELECT content_locked FROM assertions WHERE id=?", first)
	expect(t, db, 0, "SELECT content_locked FROM assertions WHERE id=?", second)
	exec(t, db, "UPDATE assertions SET is_preferred=0 WHERE id=?", first)
	exec(t, db, "UPDATE assertions SET is_display_name=1 WHERE id=?", second)
	exec(t, db, "UPDATE assertions SET is_display_name=0 WHERE id=?", second)
	expect(t, db, 2, "SELECT count(*) FROM assertions WHERE content_locked=1")
	exec(t, db, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetische Quelle','register')", project, id(3007))
	exec(t, db, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", project, id(3008), id(3007))
	for _, next := range []string{id(3005), id(3006)} {
		exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key)
			VALUES (?,?,?,'name',?,'birth','Fiktiver Nachname','fiktiver nachname')`, project, next, question, personID)
	}
	exec(t, db, "UPDATE assertions SET research_status='reviewed' WHERE id=?", id(3005))
	exec(t, db, "UPDATE assertions SET research_status='open' WHERE id=?", id(3005))
	exec(t, db, "INSERT INTO evidence(project_id,assertion_id,citation_id) VALUES (?,?,?)", project, id(3006), id(3008))
	exec(t, db, "DELETE FROM evidence WHERE assertion_id=?", id(3006))
	expect(t, db, 4, "SELECT count(*) FROM assertions WHERE content_locked=1")

	integrity(t, db)
}

func TestProductionPersonQueryPlans(t *testing.T) {
	sizes := []int{100}
	if os.Getenv("RADIX_PEOPLE_BENCH") == "1" {
		sizes = []int{100, 5000, 50000}
	}
	statements := namedQueries(t)
	for _, size := range sizes {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			db, path := database(t)
			seedStart := time.Now()
			project, place := seedPersonPages(t, db, size)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d bytes, seed and ANALYZE %s, no extra indexes", info.Size(), time.Since(seedStart).Round(time.Millisecond))
			probes := []struct {
				name                      string
				sort                      int
				after, prefix, end, place string
				missing                   int
			}{
				{"id", 0, "", "", "", "", -1},
				{"id second", 0, id(1000050), "", "", "", -1},
				{"name", 1, "", "", "", "", -1},
				{"prefix+name", 1, "", "gruppe 04", "gruppe 05", "", -1},
				{"birth place", 0, "", "", "", place, -1},
				{"missing date", 0, "", "", "", "", 1},
				{"name+birth+missing", 1, "", "", "", place, 1},
			}
			for _, p := range probes {
				args := []any{sql.Named("project_id", project), sql.Named("after_id", p.after),
					sql.Named("prefix_start", p.prefix), sql.Named("prefix_end", p.end), sql.Named("birth_place", p.place),
					sql.Named("missing_date", p.missing), sql.Named("page_size", 51)}
				name := "PagePersonIdentitiesByID"
				if p.sort == 1 {
					name = "PagePersonIdentities"
					args = append(args, sql.Named("after_unnamed", -1), sql.Named("after_name", ""))
				}
				count, median := medianQuery(t, db, statements[name], args...)
				if count == 0 || count > 51 {
					t.Fatalf("%s: Seitenlänge %d", p.name, count)
				}
				t.Logf("%s: %d rows, median %s", p.name, count, median.Round(time.Microsecond))
				if size == sizes[len(sizes)-1] {
					showPlan(t, db, statements[name], args...)
				}
			}
			args := []any{sql.Named("project_id", project), sql.Named("prefix", "gruppe 04"), sql.Named("prefix_end", "gruppe 05"),
				sql.Named("after_id", ""), sql.Named("page_size", 31)}
			count, median := medianQuery(t, db, statements["SearchPersonNames"], args...)
			if count != min(31, size/20) {
				t.Fatalf("global name candidates: %d rows", count)
			}
			t.Logf("global name candidates: %d rows, median %s", count, median.Round(time.Microsecond))
			if size == sizes[len(sizes)-1] {
				showPlan(t, db, statements["SearchPersonNames"], args...)
			}
			integrity(t, db)
		})
	}
}

func seedPersonPages(t *testing.T, db *sql.DB, n int) (string, string) {
	t.Helper()
	p, place := id(1), id(2)
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec(t, tx, "INSERT INTO projects(id,name) VALUES (?,'Synthetische Personenliste')", p)
	exec(t, tx, "INSERT INTO places(project_id,id) VALUES (?,?)", p, place)
	exec(t, tx, `CREATE TEMP TABLE population AS WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<?)
		SELECT n,printf('018ed0aa-0000-7000-8000-%012x',1000000+n) AS person,
		printf('018ed0aa-0000-7000-8000-%012x',2000000+n) AS nameq,
		printf('018ed0aa-0000-7000-8000-%012x',3000000+n) AS namea,
		printf('018ed0aa-0000-7000-8000-%012x',4000000+n) AS birth,
		printf('018ed0aa-0000-7000-8000-%012x',5000000+n) AS placeq,
		printf('018ed0aa-0000-7000-8000-%012x',6000000+n) AS placea,
		printf('018ed0aa-0000-7000-8000-%012x',7000000+n) AS dateq,
		printf('018ed0aa-0000-7000-8000-%012x',8000000+n) AS datea,
		printf('018ed0aa-0000-7000-8000-%012x',9000000+n) AS day FROM seq`, n)
	for _, statement := range []string{
		`INSERT INTO persons(project_id,id) SELECT ?,person FROM population`,
		`INSERT INTO questions(project_id,id,kind,person_id,category,slot) SELECT ?,nameq,'name',person,'alias',nameq FROM population WHERE n%10<>0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,is_preferred,name_full,search_key)
			SELECT ?,namea,nameq,'name',person,'alias',1,printf('Gruppe %02d %06d',n%20,n),printf('gruppe %02d %06d',n%20,n) FROM population WHERE n%10<>0`,
		`INSERT INTO events(project_id,id,kind,person_id) SELECT ?,birth,'birth',person FROM population WHERE n%2=0`,
		`INSERT INTO questions(project_id,id,kind,event_id) SELECT ?,placeq,'event_place',birth FROM population WHERE n%4=0`,
		`INSERT INTO historical_dates(project_id,id,form,start_calendar,start_year) SELECT ?,day,
			CASE WHEN n%8=0 THEN 'unknown' ELSE 'single' END,CASE WHEN n%8<>0 THEN 'gregorian' END,
			CASE WHEN n%8<>0 THEN 1800+n%100 END FROM population WHERE n%4=0`,
		`INSERT INTO questions(project_id,id,kind,event_id) SELECT ?,dateq,'event_date',birth FROM population WHERE n%4=0`,
		`INSERT INTO assertions(project_id,id,question_id,kind,is_preferred,date_id) SELECT ?,datea,dateq,'event_date',1,day FROM population WHERE n%4=0`,
	} {
		exec(t, tx, statement, p)
	}
	exec(t, tx, `INSERT INTO assertions(project_id,id,question_id,kind,is_preferred,place_id)
		SELECT ?,placea,placeq,'event_place',1,? FROM population WHERE n%4=0`, p, place)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	exec(t, db, "ANALYZE")
	checkpoint(t, db)
	return p, place
}
