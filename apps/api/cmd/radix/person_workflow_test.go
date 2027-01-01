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
	"strings"
	"syscall"
	"testing"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/httpapi"
)

func TestPersonWorkflowAcrossProcessRestart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal lifecycle")
	}
	dir := filepath.Join(t.TempDir(), "data")
	start := func() (*exec.Cmd, *url.URL) {
		t.Helper()
		if binary := os.Getenv("RADIX_RELEASE_BINARY"); binary != "" {
			app, launch, _ := awaitProcess(t, exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser"))
			t.Log("Test startete das gebaute Release-Binary")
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
	call := func(method, path, body string, status int) (response *http.Response) {
		t.Helper()
		if method == "GET" {
			return sendProjectRequest(t, client, launch, cookie, method, path, body, "", "")
		}
		operation++
		op := workflowOperation(operation)
		rev := fmt.Sprint(revision)
		if path == collection {
			rev = ""
		}
		response = sendProjectRequest(t, client, launch, cookie, method, path, body, op, rev)
		if response.StatusCode == status && status < 300 {
			revision++
		}
		return response
	}
	treePost := call("POST", collection, `{"name":"Synthetische Release-Forschung"}`, 201)
	tree := treePost.Header.Get("Location")
	decodeProjectResponse[httpapi.WriteReceipt](t, treePost, 201)
	const personBody = `{"names":[{"ref":"first","kind":"birth","name":{"full":"Aïcha 仮名"}},{"ref":"other","kind":"alias","name":{"full":"仮名","script":"Jpan"}}],"displayNameRef":"first"}`
	post := call("POST", tree+"/persons", personBody, 201)
	person := post.Header.Get("Location")
	created := decodeProjectResponse[httpapi.WriteReceipt](t, post, 201)
	post = call("POST", tree+"/persons", `{"names":[]}`, 201)
	emptyPerson := post.Header.Get("Location")
	decodeProjectResponse[httpapi.WriteReceipt](t, post, 201)
	profile := decodeProjectResponse[httpapi.PersonDetail](t, call("GET", person, "", 200), 200)
	var nameID string
	if profile.Person.DisplayName.Label != "Aïcha 仮名" || profile.NameQuestionCount != 2 {
		t.Fatalf("Initialprofil: %+v", profile)
	}
	for _, ref := range created.Created {
		if ref.Ref != nil && *ref.Ref == "other" {
			nameID = ref.Id
		}
	}
	if nameID == "" {
		t.Fatal("Namensreferenz fehlt in der Quittung")
	}
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", person+"/display-name", fmt.Sprintf(`{"assertionId":%q,"reason":"Synthetischer Namenswechsel"}`, nameID), 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", person+"/changes", `{"reason":"Fiktive Geburtsangaben","changes":[{"kind":"record_life","eventKind":"birth","occurred":true,"date":{"kind":"single","qualifier":"estimated","start":{"calendar":"gregorian","year":1865}}}]}`, 200), 200)
	profile = decodeProjectResponse[httpapi.PersonDetail](t, call("GET", person, "", 200), 200)
	if profile.Person.Birth == nil || profile.Person.Birth.DateAssertionId == nil {
		t.Fatalf("Geburtsangabe fehlt: %+v", profile)
	}
	first := *profile.Person.Birth.DateAssertionId
	event := profile.Person.Birth.EventId
	questions := decodeProjectResponse[httpapi.QuestionPage](t, call("GET", tree+"/questions?subjectKind=event&subjectId="+event, "", 200), 200)
	var dateQuestion string
	for _, q := range questions.Items {
		if kind, _ := q.Spec.Discriminator(); kind == "event_date" {
			dateQuestion = q.Id
		}
	}
	if dateQuestion == "" {
		t.Fatal("Geburtsdatumsfrage fehlt")
	}
	question := tree + "/questions/" + dateQuestion
	alternative := call("POST", question+"/assertions", fmt.Sprintf(`{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"unqualified","start":{"calendar":"gregorian","year":1866}}},"supersedesId":%q,"reason":"Fiktiver Gegenbefund"}`, first), 201)
	newAssertionPath := alternative.Header.Get("Location")
	second := strings.TrimPrefix(newAssertionPath, tree+"/assertions/")
	decodeProjectResponse[httpapi.WriteReceipt](t, alternative, 201)
	preference := func(assertion string) {
		t.Helper()
		body := fmt.Sprintf(`{"choices":[{"questionId":%q,"assertionId":%s}],"reason":"Synthetische Auswahl"}`, dateQuestion, assertion)
		decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/preferences", body, 200), 200)
	}
	preference(fmt.Sprintf("%q", second))
	profile = decodeProjectResponse[httpapi.PersonDetail](t, call("GET", person, "", 200), 200)
	if profile.Person.Birth.DateAssertionId == nil || *profile.Person.Birth.DateAssertionId != second {
		t.Fatal("neue Auswahl fehlt in der Projektion")
	}
	preference("null")
	page := decodeProjectResponse[httpapi.PersonPage](t, call("GET", tree+"/persons?sort=name", "", 200), 200)
	if len(page.Items) != 2 || page.Items[0].DisplayName.Label != "仮名" || page.Items[0].Birth.Date != nil {
		t.Fatalf("Namenswechsel und aufgehobene Präferenz: %+v", page)
	}
	stopProcess(t, app, syscall.SIGTERM)
	app, launch = start()
	decodeProjectResponse[httpapi.Problem](t, call("GET", person, "", 401), 401)
	cookie = getLocalCookie(t, client, launch)
	persisted := decodeProjectResponse[httpapi.PersonPage](t, call("GET", tree+"/persons?sort=name", "", 200), 200)
	if !reflect.DeepEqual(page.Items, persisted.Items) {
		t.Fatalf("Neustart änderte Personenprojektion: %+v %+v", page, persisted)
	}
	replayed := sendProjectRequest(t, client, launch, cookie, "POST", tree+"/persons", personBody, workflowOperation(2), "1")
	if replayed.Header.Get("Location") != person || !reflect.DeepEqual(created, decodeProjectResponse[httpapi.WriteReceipt](t, replayed, 201)) {
		t.Fatal("Quittung der Personenanlage wurde nach Neustart nicht identisch wiedergegeben")
	}
	selected := decodeProjectResponse[httpapi.Question](t, call("GET", question, "", 200), 200)
	claims := decodeProjectResponse[httpapi.AssertionPage](t, call("GET", question+"/assertions", "", 200), 200)
	successor := decodeProjectResponse[httpapi.Assertion](t, call("GET", newAssertionPath, "", 200), 200)
	if !selected.PreferredAssertionId.IsNull() || len(claims.Items) != 2 || successor.SupersedesId == nil || *successor.SupersedesId != first {
		t.Fatalf("persistierte Varianten oder Präferenz ungültig: %+v %+v", selected, claims)
	}
	blocked := decodeProjectResponse[httpapi.Problem](t, call("DELETE", person, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked || blocked.Blockers == nil || len(*blocked.Blockers) == 0 {
		t.Fatalf("Forschungsabhängigkeiten löschbar: %+v", blocked)
	}
	decodeProjectResponse[httpapi.WriteReceipt](t, call("DELETE", emptyPerson, "", 200), 200)
	decodeProjectResponse[httpapi.Problem](t, call("GET", emptyPerson, "", 404), 404)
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
	var violations int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations); err != nil || violations != 0 {
		t.Fatalf("SQLite-Fremdschlüssel: %d verletzte Referenzen (%v)", violations, err)
	}
	var count int64
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM audit_log").Scan(&count); err != nil || count != revision {
		t.Fatalf("Audit-Anzahl %d, Revision %d: %v", count, revision, err)
	}
	t.Logf("Bootstrap, zwei Prozessstarts, Namen, Lebensdaten, Nachfolge, aufgehobene Präferenz, Replay und Löschschutz geprüft. Revision %d, integrity_check=ok, foreign_key_check leer.", revision)
}

func workflowOperation(n int) string { return fmt.Sprintf("01939cc9-0800-7000-8000-%012x", n) }
