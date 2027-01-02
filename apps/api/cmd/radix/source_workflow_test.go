package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/httpapi"
)

func TestSourceWorkflowAcrossProcessRestart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal lifecycle")
	}
	dir := filepath.Join(t.TempDir(), "data")
	start := func() (*exec.Cmd, *url.URL) {
		t.Helper()
		if binary := os.Getenv("RADIX_RELEASE_BINARY"); binary != "" {
			app, launch, _ := awaitProcess(t, exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser"))
			t.Log("CGO-freies Release-Binary gestartet")
			return app, launch
		}
		app, launch, _ := startProcess(t, dir)
		return app, launch
	}
	app, launch := start()
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	cookie := getLocalCookie(t, client, launch)
	const collection = "/api/v1/trees"
	var revision int64
	var operation int
	call := func(method, path, body string, status int) *http.Response {
		t.Helper()
		id, rev := "", ""
		if method != "GET" {
			operation++
			id = workflowOperation(operation)
			if path != collection {
				rev = fmt.Sprint(revision)
			}
		}
		out := sendProjectRequest(t, client, launch, cookie, method, path, body, id, rev)
		if out.StatusCode == status && status < 300 && method != "GET" {
			revision++
			if got := out.Header.Get("Project-Revision"); got != fmt.Sprint(revision) {
				t.Fatalf("Revision %s statt %d", got, revision)
			}
		}
		return out
	}
	create := func(path, body string, kind httpapi.ObjectKind) (string, string, httpapi.WriteReceipt) {
		t.Helper()
		res := call("POST", path, body, 201)
		location := res.Header.Get("Location")
		receipt := decodeProjectResponse[httpapi.WriteReceipt](t, res, 201)
		for _, ref := range receipt.Created {
			if ref.Kind == kind {
				return ref.Id, location, receipt
			}
		}
		t.Fatalf("Quittung ohne %s: %+v", kind, receipt)
		return "", "", receipt
	}

	_, tree, _ := create(collection, `{"name":"Fiktive Quellenforschung im Release"}`, "project")
	child, childPath, _ := create(tree+"/persons", `{"names":[{"ref":"name","kind":"birth","name":{"full":"Fiktive Annelie"}}],"displayNameRef":"name"}`, "person")
	parent, _, _ := create(tree+"/persons", `{"names":[{"ref":"name","kind":"birth","name":{"full":"Fiktiver Jannes"}}]}`, "person")
	_, familyPath, familyReceipt := create(tree+"/families", fmt.Sprintf(`{"label":"Fiktive Familie","changes":{"reason":"Fiktiver Stammbaum","changes":[
		{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true}]}}`, child, parent), "family")
	var parentage string
	for _, ref := range familyReceipt.Created {
		if ref.Kind == "assertion" {
			parentage = ref.Id
		}
	}
	_, eventPath, _ := create(tree+"/events", fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true,
		"date":{"kind":"single","qualifier":"unqualified","originalText":"Anno 1794","start":{"calendar":"gregorian","year":1794}},
		"place":{"originalText":"zu Fiktivwiese"}}`, child), "event")
	event := func() httpapi.EventDetail {
		return decodeProjectResponse[httpapi.EventDetail](t, call("GET", eventPath, "", 200), 200)
	}
	firstEvent := event()
	firstDate, firstPlace := *firstEvent.Entry.Event.DateAssertionId, *firstEvent.Entry.Event.PlaceAssertionId
	var question string
	for _, q := range firstEvent.Questions {
		if kind, _ := q.Spec.Discriminator(); kind == "event_date" {
			question = q.Id
		}
	}
	firstSource, firstSourcePath, _ := create(tree+"/sources", `{"title":"Fiktives Kirchenregister","kind":"church","author":"Fiktive Gemeinde"}`, "source")
	secondSource, secondSourcePath, _ := create(tree+"/sources", `{"title":"Fiktive Ortschronik","kind":"chronicle"}`, "source")
	firstCitation, c1, _ := create(tree+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Blatt 4, Nr. 17"}`, firstSource), "citation")
	secondCitation, c2, _ := create(tree+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"S. 18"}`, secondSource), "citation")
	const firstText = "  Ännchen zur Fiktivwiese\nAnno 1794, Zwölfter Eintrag.\n"
	const secondText = "Überliefert: wohl 1795.\nName: Ännchen"
	firstTranscription, t1, _ := create(c1+"/transcriptions", fmt.Sprintf(`{"kind":"transcription","body":%q,"language":"de"}`, firstText), "transcription")
	secondTranscription, t2, _ := create(c2+"/transcriptions", fmt.Sprintf(`{"kind":"transcription","body":%q,"language":"de"}`, secondText), "transcription")
	evidence := func(assertion, citation, body string) {
		t.Helper()
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree+"/assertions/"+assertion+"/evidence/"+citation, body, 200), 200)
	}
	firstAssessment := fmt.Sprintf(`{"direction":"supports","quality":"high","transcriptionId":%q}`, firstTranscription)
	evidence(firstDate, firstCitation, firstAssessment)
	evidence(firstPlace, firstCitation, firstAssessment)
	evidence(parentage, firstCitation, `{"direction":"unassessed"}`)
	alternativeBody := fmt.Sprintf(`{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"estimated","originalText":"wohl 1795","start":{"calendar":"gregorian","year":1795}}},
		"researchStatus":"provisional","supersedesId":%q,"reason":"Fiktive Gegenüberlieferung",
		"evidence":[{"kind":"existing","citationId":%q,"assessment":{"direction":"supports","transcriptionId":%q}}]}`, firstDate, secondCitation, secondTranscription)
	questionPath := tree + "/questions/" + question + "/assertions"
	replayRevision := fmt.Sprint(revision)
	secondDate, secondDatePath, secondDateReceipt := create(questionPath, alternativeBody, "assertion")
	replayID := workflowOperation(operation)
	evidence(secondDate, firstCitation, `{"direction":"contradicts","reason":"Abweichende Jahreszahl"}`)
	if p := event(); p.Entry.Event.DateAssertionId == nil || *p.Entry.Event.DateAssertionId != firstDate {
		t.Fatalf("Bewertung änderte die bevorzugte Datierung: %+v", p.Entry.Event)
	}
	decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/preferences",
		fmt.Sprintf(`{"reason":"Explizite fiktive Auswertungsentscheidung","choices":[{"questionId":%q,"assertionId":%q}]}`, question, secondDate), 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", c1+"/context/person/"+child, `{"originalText":"Fiktiver Namensindex"}`, 200), 200)

	snapshot := func() []any {
		t.Helper()
		profile := decodeProjectResponse[httpapi.PersonDetail](t, call("GET", childPath, "", 200), 200)
		timeline := decodeProjectResponse[httpapi.TimelinePage](t, call("GET", childPath+"/timeline", "", 200), 200)
		family := decodeProjectResponse[httpapi.FamilyDetail](t, call("GET", familyPath, "", 200), 200)
		variants := decodeProjectResponse[httpapi.AssertionPage](t, call("GET", questionPath, "", 200), 200)
		personCitations := decodeProjectResponse[httpapi.CitationPage](t, call("GET", childPath+"/citations", "", 200), 200)
		citationEvidence := decodeProjectResponse[httpapi.EvidencePage](t, call("GET", c1+"/evidence", "", 200), 200)
		dateEvidence := decodeProjectResponse[httpapi.EvidencePage](t, call("GET", secondDatePath+"/evidence", "", 200), 200)
		tx1 := decodeProjectResponse[httpapi.Transcription](t, call("GET", t1, "", 200), 200)
		tx2 := decodeProjectResponse[httpapi.Transcription](t, call("GET", t2, "", 200), 200)
		s1 := decodeProjectResponse[httpapi.SourceDetail](t, call("GET", firstSourcePath, "", 200), 200)
		s2 := decodeProjectResponse[httpapi.SourceDetail](t, call("GET", secondSourcePath, "", 200), 200)
		ctx := decodeProjectResponse[httpapi.CitationContextPage](t, call("GET", c1+"/context", "", 200), 200)
		detail := event()
		birth := profile.Person.Birth
		if birth == nil || birth.DateAssertionId == nil || *birth.DateAssertionId != secondDate ||
			len(timeline.Items) != 1 || !reflect.DeepEqual(birth.Date, timeline.Items[0].Event.Date) ||
			len(variants.Items) != 2 || variants.Items[0].Id != secondDate || variants.Items[1].Id != firstDate ||
			variants.Items[0].SupersedesId == nil || *variants.Items[0].SupersedesId != firstDate ||
			len(detail.Entry.Alternatives) != 1 || detail.Entry.Alternatives[0].EvidenceCount != 1 ||
			profile.CitationCount != 2 || len(personCitations.Items) != 2 || len(citationEvidence.Items) != 4 ||
			len(dateEvidence.Items) != 2 || dateEvidence.Items[0].Direction != "contradicts" || dateEvidence.Items[1].Direction != "supports" ||
			tx1.Body != firstText || tx2.Body != secondText || s1.Source.CitationCount != 1 || s2.Source.CitationCount != 1 || len(ctx.Items) != 1 {
			t.Fatalf("Quellenworkflow unvollständig: Profil %+v, Varianten %+v, Belege %+v", profile, variants, dateEvidence)
		}
		return []any{profile, timeline, family, variants, personCitations, citationEvidence, dateEvidence, tx1, tx2, s1, s2, ctx, detail}
	}
	before := snapshot()
	blocked := decodeProjectResponse[httpapi.Problem](t, call("DELETE", c1, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked || blocked.Blockers == nil {
		t.Fatalf("Fundstellenlöschschutz: %+v", blocked)
	}
	stopProcess(t, app, syscall.SIGTERM)
	app, launch = start()
	cookie = getLocalCookie(t, client, launch)
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatal("Quellenprojektionen änderten sich nach dem Neustart")
	}
	replay := sendProjectRequest(t, client, launch, cookie, "POST", questionPath, alternativeBody, replayID, replayRevision)
	if replay.Header.Get("Location") != secondDatePath || !reflect.DeepEqual(decodeProjectResponse[httpapi.WriteReceipt](t, replay, 201), secondDateReceipt) {
		t.Fatal("Initialbeleg-Replay wich von der ursprünglichen Quittung ab")
	}
	stopProcess(t, app, syscall.SIGTERM)

	file := url.URL{Scheme: "file", Path: filepath.Join(dir, database.Filename), RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", file.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var integrity string
	if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("SQLite-Integrität %q: %v", integrity, err)
	}
	for query, want := range map[string]int64{
		"SELECT count(*) FROM pragma_foreign_key_check":                                0,
		"SELECT count(*) FROM audit_log":                                               revision,
		"SELECT count(*) FROM sources":                                                 2,
		"SELECT count(*) FROM citations":                                               2,
		"SELECT count(*) FROM transcriptions":                                          2,
		"SELECT count(*) FROM evidence":                                                5,
		"SELECT count(*) FROM assertions WHERE kind='event_date' AND content_locked=1": 2,
	} {
		var got int64
		if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s = %d, erwartet %d: %v", query, got, want, err)
		}
	}
	t.Logf("Zwei Datierungen, zwei Quellen, zwei historische Wortlaute, fünf Belege, Wechsel der Präferenz, Löschschutz, Neustart, Replay und SQLite geprüft. Revision %d.", revision)
}
