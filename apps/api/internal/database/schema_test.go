package database_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"modernc.org/sqlite"
)

const migrationDir = "migrations"

var ctx = context.Background()

func id(n int) string {
	return fmt.Sprintf("018ed0aa-0000-7000-8000-%012x", n)
}

type runner interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func openDatabase(t testing.TB) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "synthetic.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(500)&_pragma=synchronous(FULL)&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	expect(t, db, "wal", "PRAGMA journal_mode = WAL")
	return db, path
}

func migrator(t testing.TB, db *sql.DB) *goose.Provider {
	t.Helper()
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, os.DirFS(migrationDir))
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func database(t testing.TB) (*sql.DB, string) {
	t.Helper()
	db, path := openDatabase(t)
	if _, err := migrator(t, db).Up(ctx); err != nil {
		t.Fatal(err)
	}
	return db, path
}

func exec(t testing.TB, db runner, statement string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(ctx, statement, args...); err != nil {
		t.Fatalf("%s %v: %v", statement, args, err)
	}
}

func reject(t testing.TB, db runner, constraint string, statement string, args ...any) {
	t.Helper()
	_, err := db.ExecContext(ctx, statement, args...)
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code()&255 != 19 || !strings.Contains(err.Error(), constraint) {
		t.Fatalf("expected SQLite constraint %q for %s, got %v", constraint, statement, err)
	}
}

func expect[T comparable](t testing.TB, db runner, want T, query string, args ...any) {
	t.Helper()
	var got T
	if err := db.QueryRowContext(ctx, query, args...).Scan(&got); err != nil || got != want {
		t.Fatalf("%s %v: want %v, got %v (%v)", query, args, want, got, err)
	}
}

func integrity(t testing.TB, db *sql.DB) {
	t.Helper()
	expect(t, db, "ok", "PRAGMA integrity_check")
	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() || rows.Err() != nil {
		t.Fatalf("foreign_key_check: violations or error %v", rows.Err())
	}
}

func person(t testing.TB, db runner, project, person string) {
	t.Helper()
	exec(t, db, "INSERT INTO persons(project_id,id) VALUES (?,?)", project, person)
}

func parentage(t testing.TB, db runner, project string, n int, child string, parent any, kind string, preferred int) {
	t.Helper()
	exec(t, db, "INSERT INTO questions(project_id,id,kind,person_id,category,slot) VALUES (?,?,'parentage',?,?,?)",
		project, id(n), child, kind, fmt.Sprint(n))
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id,is_preferred)
		VALUES (?,?,?,'parentage',?,?,?,?)`, project, id(n+1), id(n), child, kind, parent, preferred)
}

func TestMigrationAndConnectionSettings(t *testing.T) {
	db, _ := openDatabase(t)
	p := migrator(t, db)
	up, err := p.UpTo(ctx, 3)
	if err != nil || len(up) != 3 || up[0].Source.Version != 1 || up[1].Source.Version != 2 || up[2].Source.Version != 3 {
		t.Fatalf("Goose initial Up: %v (%v)", up, err)
	}
	if again, err := p.UpTo(ctx, 3); err != nil || len(again) != 0 {
		t.Fatalf("Goose repeat Up: %v (%v)", again, err)
	}
	var version string
	if err := db.QueryRow("SELECT sqlite_version()").Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Logf("SQLite %s; STRICT, WAL, foreign keys, busy timeout, FULL sync; schema v3", version)
	expect(t, db, 0, "SELECT count(*) FROM pragma_table_list WHERE schema = 'main' AND type = 'table' AND strict = 0 AND name NOT LIKE 'sqlite_%' AND name <> 'goose_db_version'")
	first, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, conn := range []*sql.Conn{first, second} {
		expect(t, conn, 1, "PRAGMA foreign_keys")
		expect(t, conn, 500, "PRAGMA busy_timeout")
		expect(t, conn, 2, "PRAGMA synchronous")
		expect(t, conn, "wal", "PRAGMA journal_mode")
		reject(t, conn, "FOREIGN KEY", "INSERT INTO persons(project_id,id) VALUES (?,?)", id(1), id(2))
	}
	exec(t, first, "INSERT INTO projects(id,name) VALUES (?,'Synthetisches Testprojekt')", id(1))
	if _, err := p.Down(ctx); err != nil {
		t.Fatalf("Goose Down v3->v2 in test database: %v", err)
	}
	if _, err := p.Down(ctx); err == nil || !strings.Contains(err.Error(), "CHECK constraint") {
		t.Fatalf("Down v2 should refuse data: %v", err)
	}
	// Verify foreign_keys remains ON and no dangling transaction after rejected v2 Down.
	expect(t, first, 1, "PRAGMA foreign_keys")
	expect(t, first, 1, "SELECT count(*) FROM projects")
	exec(t, first, "DELETE FROM projects")
	if _, err := p.Down(ctx); err != nil {
		t.Fatalf("Goose Down v2->v1 in empty test database: %v", err)
	}
	expect(t, first, 1, "PRAGMA foreign_keys")
	if _, err := p.Down(ctx); err != nil {
		t.Fatalf("Goose Down v1->v0 in empty test database: %v", err)
	}
	expect(t, first, 0, "SELECT count(*) FROM sqlite_schema WHERE name = 'persons'")
	if _, err := p.UpTo(ctx, 3); err != nil {
		t.Fatalf("Goose Up after Down: %v", err)
	}
	integrity(t, db)
}

func TestStage40AuditRefinements(t *testing.T) {
	// 1. Upgrade path from schema v1 with existing data -> schema v2 preserves rows and integrity.
	upgradeDB, _ := openDatabase(t)
	upProv := migrator(t, upgradeDB)
	if _, err := upProv.UpTo(ctx, 1); err != nil {
		t.Fatalf("UpTo(1): %v", err)
	}
	projA, projB := id(400), id(401)
	pA, pB := id(402), id(403)
	q1, q2, qB := id(404), id(405), id(406)
	a1, a2, a3, aOtherQ, aOtherProj := id(410), id(411), id(412), id(413), id(414)
	exec(t, upgradeDB, "INSERT INTO projects(id,name) VALUES (?,'Upgrade A'),(?,'Upgrade B')", projA, projB)
	person(t, upgradeDB, projA, pA)
	person(t, upgradeDB, projB, pB)
	exec(t, upgradeDB, "INSERT INTO questions(project_id,id,kind,person_id,category) VALUES (?,?,'name',?,'birth'),(?,?,'name',?,'alias')",
		projA, q1, pA, projA, q2, pA)
	exec(t, upgradeDB, "INSERT INTO questions(project_id,id,kind,person_id,category) VALUES (?,?,'name',?,'birth')", projB, qB, pB)
	exec(t, upgradeDB, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key)
		VALUES (?,?,?,'name',?,'birth','Anna Alt','anna alt')`, projA, a1, q1, pA)
	if _, err := upProv.UpTo(ctx, 2); err != nil {
		t.Fatalf("UpTo(2) with existing data: %v", err)
	}
	expect(t, upgradeDB, 1, "PRAGMA foreign_keys")
	expect(t, upgradeDB, 1, "SELECT count(*) FROM assertions WHERE id=? AND supersedes_id IS NULL", a1)
	integrity(t, upgradeDB)

	// 2. F-01: assertions.supersedes_id (project boundary, question boundary, self-ref, cycles, delete protection, merge move).
	exec(t, upgradeDB, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,supersedes_id,name_full,search_key)
		VALUES (?,?,?,'name',?,'birth',?,'Anna Neu','anna neu')`, projA, a2, q1, pA, a1)
	exec(t, upgradeDB, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,supersedes_id,name_full,search_key)
		VALUES (?,?,?,'name',?,'birth',?,'Anna Korrigiert','anna korrigiert')`, projA, a3, q1, pA, a2)
	exec(t, upgradeDB, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key)
		VALUES (?,?,?,'name',?,'alias','Änne','anne')`, projA, aOtherQ, q2, pA)
	exec(t, upgradeDB, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key)
		VALUES (?,?,?,'name',?,'birth','Berta','berta')`, projB, aOtherProj, qB, pB)

	// Self-reference rejected by CHECK.
	reject(t, upgradeDB, "CHECK", "UPDATE assertions SET supersedes_id=? WHERE id=?", a1, a1)
	// Cross-question supersession rejected by composite FK.
	reject(t, upgradeDB, "FOREIGN KEY", "UPDATE assertions SET supersedes_id=? WHERE id=?", aOtherQ, a1)
	// Cross-project supersession rejected by composite FK.
	reject(t, upgradeDB, "FOREIGN KEY", "UPDATE assertions SET supersedes_id=? WHERE id=?", aOtherProj, a1)
	// Cyclic supersession chain (A1 -> A3 -> A2 -> A1 and A1 -> A2 -> A1) rejected by trigger.
	reject(t, upgradeDB, "assertion supersedes cycle", "UPDATE assertions SET supersedes_id=? WHERE id=?", a3, a1)
	reject(t, upgradeDB, "assertion supersedes cycle", "UPDATE assertions SET supersedes_id=? WHERE id=?", a2, a1)
	// Delete protection while referenced by successor.
	reject(t, upgradeDB, "FOREIGN KEY", "DELETE FROM assertions WHERE id=?", a1)
	// Single-statement question consolidation (as during person merge) preserves valid chain.
	qTarget := id(407)
	exec(t, upgradeDB, "INSERT INTO questions(project_id,id,kind,person_id,category,slot) VALUES (?,?,'name',?,'birth','merged')", projA, qTarget, pA)
	exec(t, upgradeDB, "UPDATE assertions SET question_id=? WHERE project_id=? AND question_id=?", qTarget, projA, q1)
	expect(t, upgradeDB, a2, "SELECT supersedes_id FROM assertions WHERE id=?", a3)
	// Leaf-first deletion succeeds.
	exec(t, upgradeDB, "DELETE FROM assertions WHERE id=?", a3)
	exec(t, upgradeDB, "DELETE FROM assertions WHERE id=?", a2)
	exec(t, upgradeDB, "DELETE FROM assertions WHERE id=?", a1)

	// 3. F-04: Installation-wide unique operation_id index + append-only guard + redundant questions autoindex removed.
	op1, op2 := id(420), id(421)
	exec(t, upgradeDB, "INSERT INTO audit_log(project_id,id,revision,action,operation_id,affected_ids) VALUES (?,?,1,'tree.create',?,'[]')", projA, id(422), op1)
	// Same operation_id in another project MUST be rejected (installation-wide uniqueness).
	reject(t, upgradeDB, "audit is append-only", "INSERT INTO audit_log(project_id,id,revision,action,operation_id,affected_ids) VALUES (?,?,1,'tree.create',?,'[]')", projB, id(423), op1)
	reject(t, upgradeDB, "audit is append-only", "INSERT OR REPLACE INTO audit_log(project_id,id,revision,action,operation_id,affected_ids) VALUES (?,?,1,'tree.create',?,'[]')", projB, id(424), op1)
	// Multiple NULL operation_ids across projects remain valid.
	exec(t, upgradeDB, "INSERT INTO audit_log(project_id,id,revision,action,operation_id,affected_ids) VALUES (?,?,1,'system.init',NULL,'[]')", projB, id(425))
	exec(t, upgradeDB, "INSERT INTO audit_log(project_id,id,revision,action,operation_id,affected_ids) VALUES (?,?,2,'system.init',NULL,'[]')", projA, id(426))
	exec(t, upgradeDB, "INSERT INTO audit_log(project_id,id,revision,action,operation_id,affected_ids) VALUES (?,?,2,'person.create',?,'[]')", projB, id(427), op2)
	// Verify FindAuditByOperationId uses index audit_by_operation_id (no full table scan).
	findAudit := namedQueries(t)["FindAuditByOperationId"]
	var planDetail string
	rows, err := upgradeDB.QueryContext(ctx, "EXPLAIN QUERY PLAN "+findAudit, sql.Named("operation_id", op1))
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var i1, i2, i3 int
		var d string
		if err := rows.Scan(&i1, &i2, &i3, &d); err != nil {
			t.Fatal(err)
		}
		planDetail += d + "\n"
	}
	rows.Close()
	if !strings.Contains(planDetail, "audit_by_operation_id") {
		t.Fatalf("expected FindAuditByOperationId to use audit_by_operation_id, got: %s", planDetail)
	}
	// Verify redundant UNIQUE(project_id, id) autoindex on questions is gone (only 4 autoindexes remain: pk + 3 composite FK targets).
	expect(t, upgradeDB, 4, "SELECT count(*) FROM pragma_index_list('questions') WHERE origin IN ('pk','u')")

	// 4. F-05: Deleting focus person after clearing focus_person_id = NULL succeeds cleanly.
	pFocus := id(430)
	person(t, upgradeDB, projA, pFocus)
	exec(t, upgradeDB, "UPDATE projects SET focus_person_id=? WHERE id=?", pFocus, projA)
	reject(t, upgradeDB, "FOREIGN KEY", "DELETE FROM persons WHERE id=?", pFocus)
	tx, err := upgradeDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, tx, "UPDATE projects SET focus_person_id=NULL WHERE id=? AND focus_person_id=?", projA, pFocus)
	exec(t, tx, "DELETE FROM persons WHERE project_id=? AND id=?", projA, pFocus)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	expect(t, upgradeDB, 0, "SELECT count(*) FROM persons WHERE id=?", pFocus)

	// 5. F-06 & S-04: Portrait projection (available image MIME only, project-scoped, primary portrait then lowest media UUID).
	if _, err := upProv.Up(ctx); err != nil {
		t.Fatalf("Up() to latest schema: %v", err)
	}
	mForeign, mPending, mPDF, mFirstImg, mSecondImg := id(440), id(441), id(442), id(443), id(444)
	exec(t, upgradeDB, `INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state) VALUES
		(?,?,'foreign.jpg','image/jpeg',100,?,'available')`, projB, mForeign, "media/"+projB+"/"+mForeign)
	exec(t, upgradeDB, `INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state) VALUES
		(?,?,'pending.png','image/png',100,?,'pending'),
		(?,?,'doc.pdf','application/pdf',200,?,'available'),
		(?,?,'portrait1.jpg','image/jpeg',300,?,'available'),
		(?,?,'portrait2.webp','image/webp',400,?,'available')`,
		projA, mPending, "media/"+projA+"/"+mPending,
		projA, mPDF, "media/"+projA+"/"+mPDF,
		projA, mFirstImg, "media/"+projA+"/"+mFirstImg,
		projA, mSecondImg, "media/"+projA+"/"+mSecondImg)
	exec(t, upgradeDB, `INSERT INTO media_links(project_id,id,linked_media_id,person_id) VALUES
		(?,?,?,?),(?,?,?,?),(?,?,?,?),(?,?,?,?)`,
		projA, id(450), mPending, pA,
		projA, id(451), mPDF, pA,
		projA, id(452), mSecondImg, pA,
		projA, id(453), mFirstImg, pA)
	exec(t, upgradeDB, "INSERT INTO media_links(project_id,id,linked_media_id,person_id) VALUES (?,?,?,?)",
		projB, id(454), mForeign, pB)
	portrait := namedQueries(t)["ResolvePersonPortrait"]
	expect(t, upgradeDB, mFirstImg, portrait, sql.Named("project_id", projA), sql.Named("person_id", pA))
	expect(t, upgradeDB, mForeign, portrait, sql.Named("project_id", projB), sql.Named("person_id", pB))

	// Full project deletion still cascades cleanly with supersession chains, media, audit_log, etc.
	exec(t, upgradeDB, "DELETE FROM projects WHERE id=?", projA)
	assertProjectRemoved(t, upgradeDB, projA)
	integrity(t, upgradeDB)
}

func TestResearchAndProjectIsolation(t *testing.T) {
	db, _ := database(t)
	a, b := id(1), id(2)
	p, other := id(10), id(11)
	exec(t, db, "INSERT INTO projects(id,name) VALUES (?,'Fiktives Ufer'),(?,'Fiktiver Wald')", a, b)
	expect(t, db, 0, "SELECT count(*) FROM persons WHERE project_id = ?", a)
	exec(t, db, "INSERT INTO users(id,display_name) VALUES (?,'Synthetischer Akteur')", id(3))
	exec(t, db, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'owner'),(?,?,'viewer')", a, id(3), b, id(3))
	reject(t, db, "CHECK", "UPDATE project_members SET role='admin' WHERE project_id=?", a)
	reject(t, db, "CHECK", "INSERT INTO persons(project_id,id) VALUES (?,'018ed0aa-0000-4000-8000-000000000003')", a)
	reject(t, db, "CHECK", "INSERT INTO persons(project_id,id) VALUES (?,?)", a, id(303)+"\x00")
	person(t, db, a, p)
	person(t, db, b, other)
	exec(t, db, "UPDATE projects SET focus_person_id = ? WHERE id = ?", p, a)
	reject(t, db, "FOREIGN KEY", "UPDATE projects SET focus_person_id = ? WHERE id = ?", other, a)
	exec(t, db, `INSERT INTO questions(project_id,id,kind,person_id,category)
		VALUES (?,?,'name',?,'birth'),(?,?,'name',?,'married')`, a, id(12), p, a, id(13), p)
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,is_display_name,name_full,search_key)
		VALUES (?,?,?,'name',?,'birth',1,'Ida Fiktiv','ida fiktiv'),(?,?,?,'name',?,'married',0,'Ida Modell','ida modell')`,
		a, id(14), id(12), p, a, id(15), id(13), p)
	expect(t, db, 2, "SELECT count(*) FROM assertions WHERE subject_person_id=? AND kind='name'", p)
	reject(t, db, "UNIQUE", "UPDATE assertions SET is_display_name=1 WHERE id=?", id(15))
	reject(t, db, "FOREIGN KEY", "UPDATE assertions SET question_id=? WHERE id=?", id(13), id(14))
	reject(t, db, "CHECK", "UPDATE assertions SET flag_value=1 WHERE id=?", id(14))

	birth, dateQuestion, placeQuestion := id(20), id(22), id(23)
	firstDate, secondDate, birthPlace := id(27), id(28), id(29)
	exec(t, db, "INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'birth',?)", a, birth, p)
	reject(t, db, "UNIQUE", "INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'birth',?)", a, id(21), p)
	exec(t, db, `INSERT INTO questions(project_id,id,kind,event_id)
		VALUES (?,?,'event_date',?),(?,?,'event_place',?),(?,?,'occurrence',?)`,
		a, dateQuestion, birth, a, placeQuestion, birth, a, id(24), birth)
	exec(t, db, `INSERT INTO historical_dates(project_id,id,form,original_text,start_calendar,start_year,start_month,start_day,lower_day,upper_day,sort_day,projection_version)
		VALUES (?,?,'single',' 29. Februarii 1700 alten Stils ','julian',1700,2,29,-98546,-98545,-98546,1),
		       (?,?,'single','1701','gregorian',1701,NULL,NULL,NULL,NULL,NULL,NULL)`, a, id(25), a, id(26))
	expect(t, db, " 29. Februarii 1700 alten Stils ", "SELECT original_text FROM historical_dates WHERE id=?", id(25))
	reject(t, db, "CHECK", "UPDATE historical_dates SET start_month=NULL WHERE id=?", id(25))
	reject(t, db, "CHECK", "UPDATE historical_dates SET upper_day=lower_day WHERE id=?", id(25))
	exec(t, db, `INSERT INTO historical_dates(project_id,id,form,original_text,start_calendar,start_month)
		VALUES (?,?,'period','seit Adar II','hebrew',13)`, a, id(30))
	exec(t, db, `INSERT INTO historical_dates(project_id,id,form,original_text,end_calendar,end_year,upper_day,projection_version)
		VALUES (?,?,'before','vor 1881','gregorian',1881,-32506,1)`, a, id(31))
	exec(t, db, `INSERT INTO historical_dates(project_id,id,form,original_text,start_calendar,start_year,lower_day,projection_version)
		VALUES (?,?,'after','nach 1880','gregorian',1880,-32506,1)`, a, id(32))
	exec(t, db, "INSERT INTO places(project_id,id) VALUES (?,?),(?,?),(?,?)", a, id(33), a, id(34), a, id(35))
	exec(t, db, `INSERT INTO place_names(project_id,id,place_id,name,search_key,kind,date_id)
		VALUES (?,?,?,'Uferfeldt','uferfeldt','historical',?)`, a, id(36), id(33), id(31))
	exec(t, db, `INSERT INTO place_hierarchies(project_id,id,child_id,parent_id,kind,date_id,state)
		VALUES (?,?,?,?,'civil',?,'confirmed'),(?,?,?,?,'civil',?,'confirmed')`,
		a, id(37), id(33), id(34), id(31), a, id(38), id(33), id(35), id(32))
	for _, sample := range []struct {
		day    int
		parent string
	}{{-33000, id(34)}, {-32000, id(35)}} {
		expect(t, db, sample.parent, `SELECT h.parent_id FROM place_hierarchies h JOIN historical_dates d
			ON d.project_id=h.project_id AND d.id=h.date_id WHERE h.project_id=? AND h.child_id=? AND h.kind='civil'
			AND (d.lower_day IS NULL OR d.lower_day<=?) AND (d.upper_day IS NULL OR d.upper_day>?)`,
			a, id(33), sample.day, sample.day)
	}
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,date_id,is_preferred)
		VALUES (?,?,?,'event_date',?,1),(?,?,?,'event_date',?,0)`, a, firstDate, dateQuestion, id(25), a, secondDate, dateQuestion, id(26))
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,place_text,is_preferred)
		VALUES (?,?,?,'event_place','Uferfeldt bey der Mühle',1)`, a, birthPlace, placeQuestion)
	exec(t, db, "INSERT INTO assertions(project_id,id,question_id,kind,flag_value,is_preferred) VALUES (?,?,?,'occurrence',1,1)", a, id(39), id(24))
	reject(t, db, "FOREIGN KEY", "UPDATE assertions SET question_id=?,is_preferred=0 WHERE id=?", placeQuestion, firstDate)
	reject(t, db, "UNIQUE", "UPDATE assertions SET is_preferred=1 WHERE id=?", secondDate)
	reject(t, db, "CHECK", "UPDATE assertions SET state='withdrawn' WHERE id=?", firstDate)

	source, first, second, report := id(40), id(41), id(42), id(45)
	exec(t, db, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetisches Register','civil'),(?,?,'Zweitquelle','civil')", a, source, a, id(48))
	exec(t, db, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Anderes Projekt','civil')", b, id(43))
	exec(t, db, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1'),(?,?,?,'2'),(?,?,?,'3')",
		a, first, source, a, second, id(48), b, id(44), id(43))
	exec(t, db, "INSERT INTO repositories(project_id,id,name) VALUES (?,?,'Fiktives Archiv')", a, id(49))
	exec(t, db, "INSERT INTO holdings(project_id,id,source_id,repository_id) VALUES (?,?,?,?)", a, id(50), source, id(49))
	exec(t, db, "UPDATE citations SET holding_id=? WHERE id=?", id(50), first)
	reject(t, db, "FOREIGN KEY", "UPDATE citations SET holding_id=? WHERE id=?", id(50), second)
	exec(t, db, "INSERT INTO transcriptions(project_id,id,citation_id,body) VALUES (?,?,?,'Fiktive Lesart 1'),(?,?,?,'Fiktive Lesart 2')",
		a, id(46), first, a, id(47), second)
	exec(t, db, `INSERT INTO evidence(project_id,assertion_id,citation_id,direction,transcription_id) VALUES
		(?,?,?,'supports',?),(?,?,?,'supports',?),(?,?,?,'contradicts',?),(?,?,?,'supports',?)`,
		a, firstDate, first, id(46), a, secondDate, second, id(47), a, firstDate, second, id(47), a, birthPlace, first, id(46))
	reject(t, db, "FOREIGN KEY", "UPDATE evidence SET transcription_id=? WHERE assertion_id=? AND citation_id=?", id(47), firstDate, first)
	reject(t, db, "FOREIGN KEY", "INSERT INTO evidence(project_id,assertion_id,citation_id) VALUES (?,?,?)", a, secondDate, id(44))
	reject(t, db, "FOREIGN KEY", "INSERT INTO evidence(project_id,assertion_id,citation_id) VALUES (?,?,?)", b, secondDate, id(44))
	exec(t, db, "INSERT INTO report_groups(project_id,id,event_id,citation_id,transcription_id,locator) VALUES (?,?,?,?,?,'Absatz A')",
		a, report, birth, first, id(46))
	exec(t, db, `INSERT INTO report_members(project_id,report_id,event_id,citation_id,question_id,assertion_id)
		VALUES (?,?,?,?,?,?),(?,?,?,?,?,?)`, a, report, birth, first, dateQuestion, firstDate, a, report, birth, first, placeQuestion, birthPlace)
	exec(t, db, `INSERT INTO report_groups(project_id,id,event_id,citation_id,locator) VALUES (?,?,?,?,'Absatz B')`, a, id(51), birth, first)
	reject(t, db, "FOREIGN KEY", "INSERT INTO report_members VALUES (?,?,?,?,?,?)", a, id(51), birth, first, dateQuestion, secondDate)
	reject(t, db, "FOREIGN KEY", "INSERT INTO report_members VALUES (?,?,?,?,?,?)", a, id(51), birth, first, placeQuestion, firstDate)
	exec(t, db, "INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'baptism',?)", a, id(52), p)
	exec(t, db, "INSERT INTO report_groups(project_id,id,event_id,citation_id,locator) VALUES (?,?,?,?,'Absatz C')", a, id(53), id(52), first)
	reject(t, db, "FOREIGN KEY", "INSERT INTO report_members VALUES (?,?,?,?,?,?)", a, id(53), id(52), first, dateQuestion, firstDate)
	expect(t, db, 2, "SELECT count(*) FROM report_members WHERE report_id=?", report)
	expect(t, db, 2, "SELECT count(*) FROM evidence WHERE citation_id=?", first)
	expect(t, db, " 29. Februarii 1700 alten Stils ", "SELECT date_text FROM event_facts WHERE id=?", birth)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec(t, tx, "UPDATE assertions SET is_preferred=0 WHERE id=?", firstDate)
	exec(t, tx, "UPDATE assertions SET is_preferred=1 WHERE id=?", secondDate)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	expect(t, db, "1701", "SELECT date_text FROM event_facts WHERE id=?", birth)
	expect(t, db, 4, "SELECT count(*) FROM evidence")
	reject(t, db, "FOREIGN KEY", "DELETE FROM assertions WHERE id=?", firstDate)
	reject(t, db, "FOREIGN KEY", "DELETE FROM citations WHERE id=?", first)
	reject(t, db, "FOREIGN KEY", "DELETE FROM sources WHERE id=?", source)
	reject(t, db, "FOREIGN KEY", "DELETE FROM persons WHERE id=?", p)
	reject(t, db, "FOREIGN KEY", "DELETE FROM evidence WHERE assertion_id=? AND citation_id=?", firstDate, first)

	exec(t, db, "INSERT INTO media(project_id,id,original_filename,mime_type,storage_path) VALUES (?,?,'probe.pdf','application/pdf',?)",
		a, id(54), "media/"+a+"/"+id(54))
	reject(t, db, "CHECK", "UPDATE media SET storage_path='../test' WHERE id=?", id(54))
	exec(t, db, "INSERT INTO media_links(project_id,id,linked_media_id,citation_id,segment) VALUES (?,?,?,?,'p. 1'),(?,?,?,?,'p. 2')",
		a, id(55), id(54), first, a, id(56), id(54), first)
	reject(t, db, "FOREIGN KEY", "DELETE FROM media WHERE id=?", id(54))
	exec(t, db, "INSERT INTO notes(project_id,id,title,body) VALUES (?,?,'Fiktive Frage','Text')", a, id(57))
	reject(t, db, "CHECK", "INSERT INTO note_links(project_id,id,linked_note_id,person_id,source_id) VALUES (?,?,?,?,?)",
		a, id(58), id(57), p, source)
	reject(t, db, "FOREIGN KEY", "INSERT INTO note_links(project_id,id,linked_note_id,person_id) VALUES (?,?,?,?)",
		a, id(58), id(57), other)
	exec(t, db, "INSERT INTO note_links(project_id,id,linked_note_id,assertion_id) VALUES (?,?,?,?)", a, id(58), id(57), firstDate)
	exec(t, db, "INSERT INTO citation_context(project_id,id,context_citation_id,person_id,original_text) VALUES (?,?,?,?,'Register nennt diese Person')",
		a, id(59), first, p)
	exec(t, db, "INSERT INTO import_runs(project_id,id,format,format_version) VALUES (?,?,'gedcom','7.0'),(?,?,'gedcom','5.5.1')", a, id(60), b, id(61))
	for _, record := range []struct{ project, run, person, mapping string }{{a, id(60), p, id(62)}, {b, id(61), other, id(63)}} {
		exec(t, db, "INSERT INTO external_identifiers(project_id,id,import_id,namespace,external_value,kind,person_id) VALUES (?,?,?,'gedcom','@I17@','xref',?)",
			record.project, record.mapping, record.run, record.person)
	}
	reject(t, db, "UNIQUE", "INSERT INTO external_identifiers(project_id,id,import_id,namespace,external_value,kind,person_id) VALUES (?,?,?,'gedcom','@I17@','xref',?)",
		a, id(64), id(60), p)
	integrity(t, db)
	exec(t, db, "DELETE FROM projects WHERE id=?", a)
	assertProjectRemoved(t, db, a)
	expect(t, db, 1, "SELECT count(*) FROM projects WHERE id=?", b)
	expect(t, db, 1, "SELECT count(*) FROM persons WHERE project_id=?", b)
	expect(t, db, 1, "SELECT count(*) FROM external_identifiers WHERE project_id=?", b)
	expect(t, db, 1, "SELECT count(*) FROM project_members WHERE project_id=?", b)
	expect(t, db, 1, "SELECT count(*) FROM citations WHERE project_id=?", b)
	expect(t, db, 1, "SELECT count(*) FROM users")
	integrity(t, db)
}

func assertProjectRemoved(t *testing.T, db *sql.DB, project string) {
	t.Helper()
	rows, err := db.Query(`SELECT t.name FROM pragma_table_list t
		WHERE t.schema='main' AND EXISTS (SELECT 1 FROM pragma_table_info(t.name) WHERE name='project_id')
		AND t.type='table'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		expect(t, db, 0, "SELECT count(*) FROM "+table+" WHERE project_id=?", project)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestPreferredFamilyGraph(t *testing.T) {
	db, _ := database(t)
	project, foreign := id(100), id(101)
	gerda, anna, ben, ole, lia, tim, mara := id(102), id(103), id(104), id(105), id(106), id(107), id(108)
	adopter, outsider := id(109), id(110)
	exec(t, db, "INSERT INTO projects(id,name) VALUES (?,'Familie Modell'),(?,'Anderes Testprojekt')", project, foreign)
	for _, p := range []string{gerda, anna, ben, ole, lia, tim, mara, adopter} {
		person(t, db, project, p)
	}
	person(t, db, foreign, outsider)
	parentage(t, db, project, 120, ben, gerda, "biological", 1)
	parentage(t, db, project, 122, ole, gerda, "biological", 1)
	parentage(t, db, project, 124, lia, anna, "biological", 1)
	parentage(t, db, project, 126, lia, ben, "biological", 1)
	parentage(t, db, project, 128, tim, anna, "biological", 1)
	parentage(t, db, project, 130, tim, ole, "biological", 1)
	parentage(t, db, project, 132, mara, lia, "biological", 1)
	parentage(t, db, project, 134, mara, tim, "biological", 1)
	parentage(t, db, project, 136, lia, adopter, "adoptive", 1)
	parentage(t, db, project, 138, lia, ben, "social", 1)
	parentage(t, db, project, 140, gerda, adopter, "social", 1)
	parentage(t, db, project, 142, gerda, mara, "social", 0)
	parentage(t, db, project, 144, lia, ben, "biological", 0)
	parentage(t, db, project, 146, adopter, nil, "unclassified", 1)
	reject(t, db, "UNIQUE", "UPDATE assertions SET is_preferred=1 WHERE id=?", id(145))
	reject(t, db, "CHECK", "UPDATE assertions SET person_value_id=? WHERE id=?", gerda, id(143))
	reject(t, db, "FOREIGN KEY", "UPDATE assertions SET person_value_id=? WHERE id=?", outsider, id(143))
	reject(t, db, "preferred ancestry cycle", "UPDATE assertions SET is_preferred=1 WHERE id=?", id(143))
	reject(t, db, "preferred ancestry cycle", "UPDATE assertions SET person_value_id=? WHERE id=?", mara, id(141))
	exec(t, db, "DELETE FROM assertions WHERE id=?", id(143))
	reject(t, db, "preferred ancestry cycle", `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id,is_preferred)
		VALUES (?,?,?,'parentage',?,'social',?,1)`, project, id(143), id(142), gerda, mara)
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id)
		VALUES (?,?,?,'parentage',?,'social',?)`, project, id(143), id(142), gerda, mara)
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,person_value_id)
		VALUES (?,?,?,'parentage',?,'biological',?)`, project, id(148), id(126), lia, ole)
	expect(t, db, ben, "SELECT parent_id FROM preferred_parent_edges WHERE assertion_id=?", id(127))
	expect(t, db, 0, "SELECT count(*) FROM preferred_parent_edges WHERE assertion_id IN (?,?)", id(143), id(147))

	family := id(150)
	exec(t, db, "INSERT INTO families(project_id,id,label) VALUES (?,?,'Fiktiver Verband')", project, family)
	exec(t, db, "INSERT INTO partnership_episodes(project_id,id,family_id) VALUES (?,?,?),(?,?,?)",
		project, id(151), family, project, id(152), family)
	exec(t, db, "INSERT INTO questions(project_id,id,kind,episode_id) VALUES (?,?,'partners',?),(?,?,'partners',?)",
		project, id(153), id(151), project, id(154), id(152))
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,person_value_id,second_person_id,is_preferred)
		VALUES (?,?,?,'partners',?,?,1),(?,?,?,'partners',?,?,1)`,
		project, id(155), id(153), anna, ben, project, id(156), id(154), anna, ben)
	reject(t, db, "CHECK", "UPDATE assertions SET second_person_id=person_value_id WHERE id=?", id(156))
	exec(t, db, "INSERT INTO events(project_id,id,kind,episode_id) VALUES (?,?,'marriage',?),(?,?,'divorce',?),(?,?,'marriage',?)",
		project, id(157), id(151), project, id(158), id(151), project, id(159), id(152))
	exec(t, db, "INSERT INTO questions(project_id,id,kind,person_id,category) VALUES (?,?,'membership',?,'child')",
		project, id(160), lia)
	exec(t, db, "INSERT INTO assertions(project_id,id,question_id,kind,family_value_id,flag_value,is_preferred) VALUES (?,?,?,'membership',?,1,1)",
		project, id(161), id(160), family)
	exec(t, db, "INSERT INTO parentage_family_context(project_id,assertion_id,family_id) VALUES (?,?,?)", project, id(127), family)
	reject(t, db, "FOREIGN KEY", "INSERT INTO parentage_family_context(project_id,assertion_id,family_id) VALUES (?,?,?)", project, id(161), family)
	expect(t, db, 2, "SELECT count(*) FROM partnership_episodes WHERE family_id=?", family)

	for i, child := range []string{lia, tim} {
		q, a := id(170+i*2), id(171+i*2)
		exec(t, db, "INSERT INTO questions(project_id,id,kind,person_id) VALUES (?,?,'bio_coverage',?)", project, q, child)
		exec(t, db, "INSERT INTO assertions(project_id,id,question_id,kind,flag_value,is_preferred) VALUES (?,?,?,'bio_coverage',1,1)", project, a, q)
	}
	siblings := namedQueries(t)["ListBiologicalSiblings"]
	expect(t, db, "half", "SELECT relationship FROM ("+siblings+") WHERE child_id=@sibling_for_test",
		sql.Named("project_id", project), sql.Named("person_id", lia), sql.Named("sibling_for_test", tim))
	// The production graph query deduplicates states, but this tiny fixture counts paths
	// to prove that the same identity is reached along two biological routes.
	expect(t, db, 2, `WITH RECURSIVE paths(person_id) AS (
		VALUES (?) UNION ALL
		SELECT e.parent_id FROM paths p JOIN preferred_parent_edges e
		ON e.project_id=? AND e.child_id=p.person_id AND e.kind='biological'
	) SELECT count(*) FROM paths WHERE person_id=?`, mara, project, gerda)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec(t, tx, "UPDATE assertions SET is_preferred=0 WHERE id=?", id(127))
	exec(t, tx, "UPDATE assertions SET is_preferred=1 WHERE id=?", id(148))
	expect(t, tx, ole, "SELECT parent_id FROM preferred_parent_edges WHERE assertion_id=?", id(148))
	reject(t, tx, "preferred ancestry cycle", "UPDATE assertions SET is_preferred=1 WHERE id=?", id(143))
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	expect(t, db, ben, "SELECT parent_id FROM preferred_parent_edges WHERE assertion_id=?", id(127))
	integrity(t, db)
}

func namedQueries(t testing.TB) map[string]string {
	t.Helper()
	files, err := filepath.Glob("queries/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	queries := make(map[string]string)
	arg := regexp.MustCompile(`sqlc\.n?arg\(([a-z_]+)\)`)
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range strings.Split(string(raw), "-- name: ")[1:] {
			line, statement, _ := strings.Cut(part, "\n")
			fields := strings.Fields(line)
			if fields[1] != ":one" && fields[1] != ":many" {
				continue
			}
			name := fields[0]
			queries[name] = strings.TrimSuffix(strings.TrimSpace(arg.ReplaceAllString(statement, "@${1}")), ";")
		}
	}
	return queries
}

func TestPersonMergeRelationalOperations(t *testing.T) {
	db, _ := database(t)
	a, b := id(200), id(201)
	target, duplicate, priorAlias, third := id(202), id(203), id(204), id(205)
	exec(t, db, "INSERT INTO projects(id,name) VALUES (?,'Synthetischer Merge'),(?,'Getrennt')", a, b)
	for _, p := range []string{target, duplicate} {
		person(t, db, a, p)
	}
	person(t, db, b, third)
	parent := id(207)
	person(t, db, a, parent)
	parentage(t, db, a, 242, duplicate, parent, "biological", 1)
	exec(t, db, "INSERT INTO questions(project_id,id,kind,person_id,category) VALUES (?,?,'name',?,'birth')",
		a, id(244), duplicate)
	exec(t, db, `INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key,is_display_name)
		VALUES (?,?,?,'name',?,'birth','Greta Muster','greta muster',1)`, a, id(245), id(244), duplicate)
	exec(t, db, "UPDATE projects SET focus_person_id=? WHERE id=?", duplicate, a)
	exec(t, db, "INSERT INTO audit_log(project_id,id,revision,action,affected_ids) VALUES (?,?,1,'person.merge',json_array(?,?))",
		a, id(210), priorAlias, duplicate)
	exec(t, db, "UPDATE projects SET revision=1 WHERE id=?", a)
	exec(t, db, "INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id) VALUES (?,?,?,?)", a, priorAlias, duplicate, id(210))
	reject(t, db, "FOREIGN KEY", "UPDATE person_redirects SET target_person_id=? WHERE old_person_id=?", third, priorAlias)
	reject(t, db, "FOREIGN KEY", "UPDATE person_redirects SET target_person_id=? WHERE old_person_id=?", id(299), priorAlias)
	reject(t, db, "FOREIGN KEY", "INSERT INTO person_redirects VALUES (?,?,?,?)", a, id(206), priorAlias, id(210))
	reject(t, db, "CHECK", "UPDATE person_redirects SET target_person_id=? WHERE old_person_id=?", priorAlias, priorAlias)
	reject(t, db, "active person", "INSERT INTO person_redirects VALUES (?,?,?,?)", a, target, duplicate, id(210))
	reject(t, db, "reserved", "INSERT INTO persons(project_id,id) VALUES (?,?)", a, priorAlias)
	reject(t, db, "retained", "DELETE FROM audit_log WHERE id=?", id(210))
	reject(t, db, "append-only", "UPDATE audit_log SET action='rewrite' WHERE id=?", id(210))
	reject(t, db, "append-only", "INSERT OR REPLACE INTO audit_log(project_id,id,revision,action,affected_ids) VALUES (?,?,1,'rewrite','[]')", a, id(231))
	reject(t, db, "reserved", "INSERT OR REPLACE INTO person_redirects VALUES (?,?,?,?)", a, priorAlias, target, id(210))

	exec(t, db, "INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'birth',?),(?,?,'birth',?)", a, id(211), target, a, id(212), duplicate)
	exec(t, db, "INSERT INTO questions(project_id,id,kind,event_id) VALUES (?,?,'event_date',?),(?,?,'event_date',?)", a, id(213), id(211), a, id(214), id(212))
	exec(t, db, "INSERT INTO historical_dates(project_id,id,form,original_text) VALUES (?,?,'text','Alt'),(?,?,'text','Alternativ')",
		a, id(215), a, id(216))
	exec(t, db, "INSERT INTO assertions(project_id,id,question_id,kind,date_id,is_preferred) VALUES (?,?,?,'event_date',?,1),(?,?,?,'event_date',?,1)",
		a, id(217), id(213), id(215), a, id(218), id(214), id(216))
	exec(t, db, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Testquelle','register')", a, id(219))
	exec(t, db, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'1')", a, id(220), id(219))
	exec(t, db, "INSERT INTO evidence(project_id,assertion_id,citation_id,direction) VALUES (?,?,?,'supports')", a, id(218), id(220))
	exec(t, db, "INSERT INTO notes(project_id,id,title,body) VALUES (?,?,'Testnotiz','Redaktion')", a, id(221))
	exec(t, db, "INSERT INTO note_links(project_id,id,linked_note_id,person_id) VALUES (?,?,?,?)", a, id(222), id(221), duplicate)
	exec(t, db, "INSERT INTO import_runs(project_id,id,format,format_version) VALUES (?,?,'gedcom','7.0')", a, id(223))
	exec(t, db, "INSERT INTO external_identifiers(project_id,id,import_id,namespace,external_value,kind,person_id) VALUES (?,?,?,'gedcom','@I2@','xref',?)",
		a, id(224), id(223), duplicate)
	exec(t, db, "INSERT INTO report_groups(project_id,id,event_id,citation_id,locator) VALUES (?,?,?,?,'Datierung')", a, id(225), id(212), id(220))
	exec(t, db, "INSERT INTO report_members VALUES (?,?,?,?,?,?)", a, id(225), id(212), id(220), id(214), id(218))
	reject(t, db, "FOREIGN KEY", "DELETE FROM persons WHERE id=?", duplicate)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	// The application preview has explicitly kept the surviving selection.
	exec(t, tx, "UPDATE assertions SET is_preferred=0 WHERE id=?", id(243))
	exec(t, tx, "UPDATE questions SET person_id=? WHERE id IN (?,?)", target, id(242), id(244))
	expect(t, tx, target, "SELECT subject_person_id FROM assertions WHERE id=?", id(243))
	expect(t, tx, target, "SELECT subject_person_id FROM assertions WHERE id=?", id(245))
	exec(t, tx, "UPDATE assertions SET is_preferred=1 WHERE id=?", id(243))
	exec(t, tx, "DELETE FROM report_members WHERE report_id=?", id(225))
	exec(t, tx, "UPDATE assertions SET question_id=?,is_preferred=0 WHERE id=?", id(213), id(218))
	exec(t, tx, "UPDATE report_groups SET event_id=? WHERE id=?", id(211), id(225))
	exec(t, tx, "INSERT INTO report_members VALUES (?,?,?,?,?,?)", a, id(225), id(211), id(220), id(213), id(218))
	exec(t, tx, "DELETE FROM questions WHERE id=?", id(214))
	exec(t, tx, "DELETE FROM events WHERE id=?", id(212))
	exec(t, tx, "UPDATE note_links SET person_id=? WHERE id=?", target, id(222))
	exec(t, tx, "UPDATE external_identifiers SET person_id=? WHERE id=?", target, id(224))
	exec(t, tx, "UPDATE projects SET focus_person_id=?,revision=2 WHERE id=?", target, a)
	exec(t, tx, "UPDATE person_redirects SET target_person_id=? WHERE target_person_id=? AND project_id=?", target, duplicate, a)
	exec(t, tx, "DELETE FROM persons WHERE id=? AND project_id=?", duplicate, a)
	exec(t, tx, "INSERT INTO audit_log(project_id,id,revision,action,reason,affected_ids,change_json) VALUES (?,?,2,'person.merge','Fiktive Dublette',json_array(?,?,?,?),json_object('birth_choice',?))", a, id(230), duplicate, target, id(212), id(218), id(217))
	exec(t, tx, "INSERT INTO person_redirects VALUES (?,?,?,?)", a, duplicate, target, id(230))
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	resolve := namedQueries(t)["ResolvePerson"]
	for _, p := range []string{target, duplicate, priorAlias} {
		expect(t, db, target, resolve, sql.Named("project_id", a), sql.Named("person_id", p))
	}
	expect(t, db, 2, "SELECT count(*) FROM assertions WHERE question_id=?", id(213))
	expect(t, db, 1, "SELECT count(*) FROM evidence WHERE assertion_id=?", id(218))
	expect(t, db, id(218), "SELECT assertion_id FROM report_members WHERE report_id=?", id(225))
	expect(t, db, target, "SELECT person_id FROM external_identifiers WHERE id=?", id(224))
	expect(t, db, target, "SELECT person_id FROM note_links WHERE id=?", id(222))
	expect(t, db, target, "SELECT child_id FROM preferred_parent_edges WHERE assertion_id=?", id(243))
	expect(t, db, target, "SELECT subject_person_id FROM assertions WHERE id=? AND is_display_name=1", id(245))
	reject(t, db, "FOREIGN KEY", "UPDATE assertions SET subject_person_id=? WHERE id=?", parent, id(245))
	expect(t, db, target, "SELECT person_id FROM questions WHERE id=?", id(244))
	reject(t, db, "FOREIGN KEY", "DELETE FROM persons WHERE id=?", target)
	reject(t, db, "retained", "DELETE FROM person_redirects WHERE old_person_id=?", duplicate)
	integrity(t, db)
	exec(t, db, "DELETE FROM projects WHERE id=?", a)
	assertProjectRemoved(t, db, a)
	expect(t, db, 1, "SELECT count(*) FROM persons WHERE project_id=?", b)
	integrity(t, db)
}

func TestWALConcurrentReaderAndWriter(t *testing.T) {
	db, _ := database(t)
	db.SetMaxOpenConns(3)
	writer, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Rollback()
	exec(t, writer, "INSERT INTO projects(id,name) VALUES (?,'Schreibtransaktion')", id(300))
	reader, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	expect(t, reader, 0, "SELECT count(*) FROM projects")
	_, err = reader.ExecContext(ctx, "BEGIN IMMEDIATE")
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code()&255 != 5 {
		t.Fatalf("expected SQLITE_BUSY for a second writer, got %v", err)
	}
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	expect(t, reader, 1, "SELECT count(*) FROM projects")
}

func TestFTS5Probe(t *testing.T) {
	db, _ := database(t)
	exec(t, db, "CREATE VIRTUAL TABLE temp.search_probe USING fts5(name, tokenize='unicode61 remove_diacritics 2')")
	exec(t, db, "INSERT INTO search_probe(name) VALUES ('Änne Fiktiv'),('Müller Modell'),('Straße Beispiel')")
	expect(t, db, 1, "SELECT count(*) FROM search_probe WHERE search_probe MATCH 'anne*'")
	expect(t, db, 1, "SELECT count(*) FROM search_probe WHERE search_probe MATCH 'muller'")
	expect(t, db, 0, "SELECT count(*) FROM search_probe WHERE search_probe MATCH 'strasse'")
}
