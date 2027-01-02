package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestProductionSourceQueryPlans(t *testing.T) {
	sizes := []int{100}
	if os.Getenv("RADIX_SOURCE_BENCH") == "1" {
		sizes = []int{100, 5000, 50000}
	}
	queries := namedQueries(t)
	for _, size := range sizes {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			db, path := database(t)
			start := time.Now()
			project := seedSourceScale(t, db, size)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d bytes, fixture setup %s. Persons=%d sources=%d citations=%d transcriptions=%d evidence=%d reports=%d contexts=%d",
				info.Size(), time.Since(start).Round(time.Millisecond), size, size/25+1, 2*size, size, 4*size, size/10, size)
			target := scaleFamilyID(1000010)
			source := scaleFamilyID(2000000)
			ordinarySource := scaleFamilyID(2000001)
			hash := scaleFamilyID(3000010)
			popular := scaleFamilyID(3000001)
			assertion := scaleFamilyID(7000010)
			personEvidenceIDs := fmt.Sprintf(`[%q,%q,%q]`, popular, hash, scaleFamilyID(4000010))
			a := func(name string, value any) any { return sql.Named(name, value) }
			scope := a("project_id", project)
			cursor := []any{a("after_id", ""), a("page_size", 31)}
			probes := []struct {
				label, query string
				want         int
				args         []any
			}{
				{"source title keyset", "PageSourceCandidates", min(31, size/25+1), []any{scope, a("after_title", ""), a("after_id", ""), a("kind_filter", ""), a("page_size", 31)}},
				{"source prefix candidate batch", "PageSourceCandidates", min(256, size/25+1), []any{scope, a("after_title", ""), a("after_id", ""), a("kind_filter", "register"), a("page_size", 256)}},
				{"source summary batch", "SourceSummaries", 2, []any{scope, a("ids", fmt.Sprintf(`[%q,%q]`, source, ordinarySource))}},
				{"source detail counts", "SourceCounts", 1, []any{scope, a("source_id", source)}},
				{"ordinary source citations", "PageSourceCitationIDs", 19, append([]any{scope, a("source_id", ordinarySource)}, cursor...)},
				{"large source citations", "PageSourceCitationIDs", min(31, size+size/5), append([]any{scope, a("source_id", source)}, cursor...)},
				{"citation summary batch", "CitationSummaries", 3, []any{scope, a("ids", personEvidenceIDs)}},
				{"assertion evidence", "PageAssertionEvidence", 3, append([]any{scope, a("assertion_id", assertion)}, cursor...)},
				{"ordinary citation evidence", "PageCitationEvidence", 2, append([]any{scope, a("citation_id", hash)}, cursor...)},
				{"shared citation evidence", "PageCitationEvidence", 31, append([]any{scope, a("citation_id", popular)}, cursor...)},
				{"shared citation evidence end", "PageCitationEvidence", 1, []any{scope, a("citation_id", popular), a("after_id", scaleFamilyID(7000000+size)), a("page_size", 31)}},
				{"large source citations end", "PageSourceCitationIDs", 1, []any{scope, a("source_id", source), a("after_id", scaleFamilyID(4000000+size-1)), a("page_size", 31)}},
				{"citation transcription page", "PageTranscriptions", 1, append([]any{scope, a("citation_id", hash)}, cursor...)},
				{"citation context page", "PageCitationContext", 1, []any{scope, a("citation_id", hash), a("after_target", ":"), a("page_size", 31)}},
				{"person context filter", "PageContextCitationIDs", 1, append([]any{scope, a("target_kind", "person"), a("target_id", target), a("source_filter", "")}, cursor...)},
				{"person citation page", "PersonCitationSelection", 1, append([]any{scope, a("person_id", target)}, cursor...)},
				{"event research counts", "EventResearchCounts", 1, []any{scope, a("event_id", scaleFamilyID(6000010))}},
				{"source deletion blockers", "SourceDependencies", 51, []any{scope, a("source_id", source)}},
				{"citation deletion blockers", "CitationDependencies", 4, []any{scope, a("citation_id", hash)}},
				{"transcription deletion blockers", "TranscriptionDependencies", 3, []any{scope, a("citation_id", hash), a("transcription_id", scaleFamilyID(5000010))}},
				{"report membership blocker", "EvidenceReportDependencies", 1, []any{project, assertion, hash}},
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

func seedSourceScale(t *testing.T, db *sql.DB, size int) string {
	t.Helper()
	p := scaleFamilyID(1)
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	exec(t, tx, "INSERT INTO projects(id,name) VALUES (?,'Synthetische Quellenmessung')", p)
	exec(t, tx, `CREATE TEMP TABLE population AS
		WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<?)
		SELECT n, (n-1)/25+1 AS batch FROM seq`, size)
	for _, statement := range []string{
		`INSERT INTO persons(project_id,id) SELECT ?,uid(1000000+n) FROM population`,
		`INSERT INTO sources(project_id,id,title,kind) VALUES (?,uid(2000000),'Fiktives Projektregister','register')`,
		`INSERT INTO sources(project_id,id,title,kind)
			SELECT ?,uid(2000000+batch),printf('Örtliches Fiktivregister %05d',batch),'register' FROM population GROUP BY batch`,
		`INSERT INTO citations(project_id,id,source_id,locator)
			SELECT ?,uid(3000000+n),uid(2000000+CASE WHEN n%5=0 OR n=1 THEN 0 ELSE batch END),printf('Bl. %05d, Nr. 1',n) FROM population`,
		`INSERT INTO citations(project_id,id,source_id,locator)
			SELECT ?,uid(4000000+n),uid(2000000),printf('Bl. %05d, Nr. 2',n) FROM population`,
		`INSERT INTO transcriptions(project_id,id,citation_id,body)
			SELECT ?,uid(5000000+n),uid(3000000+n),printf('Synthetischer Eintrag %d\nmit historischer Schreibweise ſo.',n) FROM population`,
		`INSERT INTO events(project_id,id,kind,person_id) SELECT ?,uid(6000000+n),'birth',uid(1000000+n) FROM population`,
		`INSERT INTO questions(project_id,id,event_id,kind) SELECT ?,uid(6100000+n),uid(6000000+n),'event_date' FROM population`,
		`INSERT INTO questions(project_id,id,event_id,kind) SELECT ?,uid(6200000+n),uid(6000000+n),'event_place' FROM population`,
		`INSERT INTO historical_dates(project_id,id,form,start_calendar,start_year)
			SELECT ?,uid(6300000+n),'single','gregorian',1750+n%100 FROM population`,
		`INSERT INTO assertions(project_id,id,question_id,kind,date_id,is_preferred)
			SELECT ?,uid(7000000+n),uid(6100000+n),'event_date',uid(6300000+n),1 FROM population`,
		`INSERT INTO assertions(project_id,id,question_id,kind,place_text,is_preferred)
			SELECT ?,uid(8000000+n),uid(6200000+n),'event_place','zu Fiktivhain',1 FROM population`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,transcription_id,direction)
			SELECT ?,uid(7000000+n),uid(3000000+n),uid(5000000+n),'supports' FROM population`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,transcription_id,direction)
			SELECT ?,uid(8000000+n),uid(3000000+n),uid(5000000+n),'supports' FROM population`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,direction)
			SELECT ?,uid(7000000+n),uid(4000000+n),'contradicts' FROM population`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,direction)
			SELECT ?,uid(7000000+n),uid(3000001),'unassessed' FROM population WHERE n>1`,
		`INSERT INTO evidence(project_id,assertion_id,citation_id,direction)
			VALUES (?,uid(8000001),uid(4000001),'unassessed')`,
		`INSERT INTO report_groups(project_id,id,event_id,citation_id,transcription_id,locator)
			SELECT ?,uid(9000000+n),uid(6000000+n),uid(3000000+n),uid(5000000+n),'Gemeinsame fiktive Passage' FROM population WHERE n%10=0`,
		`INSERT INTO report_members(project_id,report_id,event_id,citation_id,question_id,assertion_id)
			SELECT ?,uid(9000000+n),uid(6000000+n),uid(3000000+n),uid(6100000+n),uid(7000000+n) FROM population WHERE n%10=0`,
		`INSERT INTO report_members(project_id,report_id,event_id,citation_id,question_id,assertion_id)
			SELECT ?,uid(9000000+n),uid(6000000+n),uid(3000000+n),uid(6200000+n),uid(8000000+n) FROM population WHERE n%10=0`,
		`INSERT INTO citation_context(project_id,id,context_citation_id,person_id)
			SELECT ?,uid(9500000+n),uid(3000000+n),uid(1000000+n) FROM population`,
	} {
		exec(t, tx, strings.ReplaceAll(statement, "uid(", "printf('018ed0aa-0000-7000-8000-%012x',"), p)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("RADIX_SOURCE_NO_ANALYZE") != "1" {
		exec(t, db, "ANALYZE")
	}
	checkpoint(t, db)
	return p
}
