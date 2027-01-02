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

func TestNoteWorkflowAcrossProcessRestart(t *testing.T) {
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

	_, tree, _ := create(collection, `{"name":"Fiktive Notizforschung im Release"}`, "project")
	person, personPath, _ := create(tree+"/persons", `{"names":[{"ref":"name","kind":"birth","name":{"full":"Fiktive Henriette"}}],"displayNameRef":"name"}`, "person")
	source, _, _ := create(tree+"/sources", `{"title":"Fiktives Standesamt","kind":"civil"}`, "source")
	citation, _, _ := create(tree+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Reg.-Nr. 42/1904"}`, source), "citation")
	event, _, _ := create(tree+"/events", fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true}`, person), "event")

	const noteText = "  Offene Forschungsfrage zu Henriette\nAbgleich zwischen Standesamt und Kirchenbuch:\n- Namensform „Henriette“ vs. „Henny“\n"
	createBody := fmt.Sprintf(`{"title":"Übersicht Geburtsbelege","body":%q,"status":"open","links":[
		{"kind":"person","id":%q},{"kind":"citation","id":%q},{"kind":"event","id":%q}
	]}`, noteText, person, citation, event)
	replayRev := fmt.Sprint(revision)
	noteID, notePath, noteReceipt := create(tree+"/notes", createBody, "note")
	replayOp := workflowOperation(operation)

	secondNoteID, secondNotePath, _ := create(tree+"/notes", `{"title":"Archivbesuch abgeschlossen","body":"Keine weiteren Einträge gefunden.","status":"closed","links":[]}`, "note")
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", notePath, fmt.Sprintf(`{"title":"Übersicht Geburtsbelege","body":%q,"status":"in_progress","links":[
		{"kind":"person","id":%q},{"kind":"citation","id":%q}
	]}`, noteText, person, citation), 200), 200)

	snapshot := func() []any {
		t.Helper()
		overview := decodeProjectResponse[httpapi.TreeOverview](t, call("GET", tree, "", 200), 200)
		note := decodeProjectResponse[httpapi.Note](t, call("GET", notePath, "", 200), 200)
		closed := decodeProjectResponse[httpapi.Note](t, call("GET", secondNotePath, "", 200), 200)
		filtered := decodeProjectResponse[httpapi.NotePage](t, call("GET", tree+"/notes?status=in_progress&q=ub&targetKind=person&targetId="+person, "", 200), 200)
		if overview.Counts.OpenNotes != 1 || note.Body != noteText || note.Status != httpapi.NoteStatusInProgress ||
			len(note.Links) != 2 || closed.Status != httpapi.NoteStatusClosed ||
			len(filtered.Items) != 1 || filtered.Items[0].Id != noteID {
			t.Fatalf("Notizworkflow unvollständig: overview=%+v note=%+v filtered=%+v", overview.Counts, note, filtered)
		}
		return []any{overview.Counts, note, closed, filtered}
	}
	before := snapshot()
	blocked := decodeProjectResponse[httpapi.Problem](t, call("DELETE", personPath, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked {
		t.Fatalf("Personenlöschschutz durch Notiz fehlte: %+v", blocked)
	}

	stopProcess(t, app, syscall.SIGTERM)
	app, launch = start()
	cookie = getLocalCookie(t, client, launch)
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatal("Notizprojektionen änderten sich nach dem Neustart")
	}

	// Identical Operation-Id replay returns original 201 receipt and Location.
	replay := sendProjectRequest(t, client, launch, cookie, "POST", tree+"/notes", createBody, replayOp, replayRev)
	if replay.Header.Get("Location") != notePath || !reflect.DeepEqual(decodeProjectResponse[httpapi.WriteReceipt](t, replay, 201), noteReceipt) {
		t.Fatal("CreateNote-Replay wich von der ursprünglichen Quittung ab")
	}

	// Delete both notes and verify openNotes drops to 0.
	decodeProjectResponse[httpapi.WriteReceipt](t, call("DELETE", notePath, "", 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("DELETE", secondNotePath, "", 200), 200)
	afterDelete := decodeProjectResponse[httpapi.TreeOverview](t, call("GET", tree, "", 200), 200)
	if afterDelete.Counts.OpenNotes != 0 || secondNoteID == "" {
		t.Fatalf("openNotes nach Löschung = %d, erwartet 0", afterDelete.Counts.OpenNotes)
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
		"SELECT count(*) FROM pragma_foreign_key_check": 0,
		"SELECT count(*) FROM audit_log":                revision,
		"SELECT count(*) FROM notes":                    0,
		"SELECT count(*) FROM note_links":               0,
	} {
		var got int64
		if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s = %d, erwartet %d: %v", query, got, want, err)
		}
	}
	t.Logf("Forschungsnotizen CRUD, Mehrfachlinks, Status/Filter, Neustart, Replay, Löschschutz und SQLite geprüft. Revision %d.", revision)
}
