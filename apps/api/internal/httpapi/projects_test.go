package httpapi

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/routers/legacy"

	"radix.local/api/internal/auth"
	"radix.local/api/internal/database"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

const projectCollection = "/api/v1/trees"

type projectFixture struct {
	root  *os.Root
	store *database.Store
	blobs *storage.LocalFSAdapter
	media *media.Service
	sql   *sql.DB
	actor string
}

func openProjectFixture(t *testing.T) projectFixture {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	store, err := database.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	actor, err := store.LocalActor(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	blobs, err := storage.OpenLocalFS(root, "blobs")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = blobs.Close() })
	spool, err := media.OpenSpool(root, media.DefaultMaxConcurrentUploads, media.DefaultMaxSpoolBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = spool.Close() })
	mediaSvc := media.NewService(store, blobs, spool, slog.New(slog.NewTextHandler(io.Discard, nil)))
	dsn := url.URL{Scheme: "file", Path: filepath.Join(root.Name(), database.Filename),
		RawQuery: "mode=rw&_pragma=foreign_keys(1)&_pragma=busy_timeout(500)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return projectFixture{root: root, store: store, blobs: blobs, media: mediaSvc, actor: actor, sql: db}
}

func (f projectFixture) authenticated(t *testing.T, actor string) (http.Handler, *http.Cookie) {
	t.Helper()
	session := auth.NewLocalSession(actor, time.Now)
	handler := LocalHandler(testHost, session, testAssets(), slog.New(slog.NewTextHandler(io.Discard, nil)), f.store, f.media)
	out := testRequest(handler, http.MethodGet, "/auth/local?token="+session.IssueLaunch(), nil, nil, nil)
	if out.Code != http.StatusSeeOther || len(out.Result().Cookies()) != 1 {
		t.Fatal("local session bootstrap failed")
	}
	return handler, out.Result().Cookies()[0]
}

func (f projectFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.sql.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func (f projectFixture) count(t *testing.T, want int, query string, args ...any) {
	t.Helper()
	var got int
	if err := f.sql.QueryRowContext(t.Context(), query, args...).Scan(&got); err != nil || want != got {
		t.Fatalf("%s: got %d, want %d (%v)", query, got, want, err)
	}
}

func projectID(n int) string { return fmt.Sprintf("01939cc9-0800-7000-8000-%012x", n) }

func headersForOperation(n int, revision string) http.Header {
	headers := http.Header{"Origin": {testOrigin}, "Content-Type": {"application/json"}}
	if n != 0 {
		headers.Set("Operation-Id", projectID(n))
	}
	if revision != "" {
		headers.Set("If-Project-Revision", revision)
	}
	return headers
}

func parseResponse[T any](t *testing.T, r *httptest.ResponseRecorder, status int) T {
	t.Helper()
	if r.Code != status || r.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("HTTP %d, want %d (with no-store): %s", r.Code, status, r.Body.String())
	}
	var result T
	if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func createTestProject(t *testing.T, handler http.Handler, cookie *http.Cookie, op int, name string) (string, WriteReceipt) {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"description":"Fiktive Beschreibung"}`, name)
	out := testRequest(handler, "POST", projectCollection, strings.NewReader(body), headersForOperation(op, ""), cookie)
	receipt := parseResponse[WriteReceipt](t, out, 201)
	location := out.Header().Get("Location")
	if len(receipt.Created) != 1 || location != projectCollection+"/"+receipt.Created[0].Id ||
		receipt.Revision != 1 || out.Header().Get("Project-Revision") != "1" {
		t.Fatalf("invalid create receipt: %+v", receipt)
	}
	return location, receipt
}

func TestProjectRouterResponsesMatchOpenAPI(t *testing.T) {
	f := openProjectFixture(t)
	handler, cookie := f.authenticated(t, f.actor)
	router, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string, status int, headers http.Header) *httptest.ResponseRecorder {
		var inputBody io.Reader
		if body != "" {
			inputBody = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, inputBody)
		req.Host = testHost
		req.Header = headers.Clone()
		req.AddCookie(cookie)
		input := requestInput(t, router, req)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != status {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, out.Code, status, out.Body)
		}
		validateResponse(t, input, status, out.Header(), out.Body.Bytes())
		return out
	}
	page := parseResponse[TreePage](t, call("GET", projectCollection, "", 200, make(http.Header)), 200)
	if page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("new installation returned projects: %+v", page)
	}
	body := `{"name":"Fiktives Projekt","description":"Synthetische Angaben"}`
	out := call("POST", projectCollection, body, 201, headersForOperation(1, ""))
	path := out.Header().Get("Location")
	created := parseResponse[WriteReceipt](t, out, 201)
	f.exec(t, "UPDATE projects SET created_at=1700000000000 WHERE id=?", created.Created[0].Id)
	if got := call("POST", projectCollection, `{"description":"Synthetische Angaben","name":"Fiktives Projekt"}`, 201,
		headersForOperation(1, "")); got.Body.String() != out.Body.String() || got.Header().Get("Location") != path {
		t.Fatal("creation replay changed its response")
	}
	page = parseResponse[TreePage](t, call("GET", projectCollection, "", 200, make(http.Header)), 200)
	if len(page.Items) != 1 || page.Items[0].Role != "owner" {
		t.Fatalf("missing automatic owner: %+v", page)
	}
	view := parseResponse[TreeOverview](t, call("GET", path, "", 200, make(http.Header)), 200)
	if view.Counts != (TreeCounts{}) || len(view.RecentActivity) != 1 || view.RecentActivity[0].Id != created.AuditId {
		t.Fatalf("invalid empty project overview: %+v", view)
	}
	put := call("PUT", path, `{"name":"Umbenannt"}`, 200, headersForOperation(2, "1"))
	checkProblem(t, call("PUT", path, `{"name":"Veraltet"}`, 412, headersForOperation(3, "1")), 412, ProblemCodeRevisionConflict)
	checkProblem(t, call("PUT", path, `{"name":"Abweichender Auftrag"}`, 409, headersForOperation(2, "1")), 409, ProblemCodeOperationIdReused)
	if replay := call("PUT", path, `{"name":"Umbenannt"}`, 200, headersForOperation(2, "1")); replay.Body.String() != put.Body.String() {
		t.Fatal("update replay changed its response")
	}
	view = parseResponse[TreeOverview](t, call("GET", path, "", 200, make(http.Header)), 200)
	if view.Tree.Name != "Umbenannt" || view.Description != nil || len(view.RecentActivity) != 2 {
		t.Fatalf("PUT replacement did not clear omitted fields: %+v", view)
	}
	deleteHeaders := headersForOperation(0, "2")
	deleteHeaders.Set("Confirm-Project-Deletion", "delete")
	deleted := call("DELETE", path, "", 204, deleteHeaders)
	if deleted.Body.Len() != 0 {
		t.Fatal("DELETE 204 returned a body")
	}
	checkProblem(t, call("GET", path, "", 404, make(http.Header)), 404, ProblemCodeNotFound)
	f.count(t, 0, "SELECT count(*) FROM audit_log")
}

func TestProjectRouterInputAndSessionErrors(t *testing.T) {
	f := openProjectFixture(t)
	router, cookie := f.authenticated(t, f.actor)
	path, _ := createTestProject(t, router, cookie, 1, "Fiktiver Stammbaum")
	for _, input := range []string{
		`{}`, `{"Name":"Fiktiv"}`, `{"name":"Fiktiv","name":"Doppelt"}`, `{"name":"Fiktiv","actorUserId":"fremd"}`,
		`{"name":"Fiktiv","role":"owner"}`, `{"name":"Fiktiv","description":null}`, `{"name":"Fiktiv","focusPersonId":null}`,
		`{"name":"Fiktiv","focusPersonId":"kein-uuid"}`, `{"name":null}`, `{"name":"Fiktiv"} {}`,
	} {
		result := testRequest(router, "PUT", path, strings.NewReader(input), headersForOperation(2, "1"), cookie)
		checkProblem(t, result, 400, ProblemCodeInvalidRequest)
	}
	checkProblem(t, testRequest(router, "POST", projectCollection, strings.NewReader(`{"name":"  "}`),
		headersForOperation(2, ""), cookie), 422, ProblemCodeValidationFailed)
	checkProblem(t, testRequest(router, "PUT", path, strings.NewReader(`{"name":"Fiktiv"}`),
		headersForOperation(2, ""), cookie), 428, ProblemCodeRevisionRequired)
	checkProblem(t, testRequest(router, "PUT", path, strings.NewReader(`{"name":"Fiktiv"}`),
		headersForOperation(2, "+1"), cookie), 400, ProblemCodeInvalidRequest)
	checkProblem(t, testRequest(router, "DELETE", path, nil, headersForOperation(0, "1"), cookie), 400, ProblemCodeInvalidRequest)
	for _, query := range []string{"limit=101", "limit=0", "limit=1&limit=2", "limit=", "q=fiktiv", "cursor=%zz"} {
		checkProblem(t, testRequest(router, "GET", projectCollection+"?"+query, nil, nil, cookie), 400, ProblemCodeInvalidRequest)
	}
	for _, query := range []string{"cursor=", "cursor=manipuliert"} {
		checkProblem(t, testRequest(router, "GET", projectCollection+"?"+query, nil, nil, cookie), 400, ProblemCodeInvalidCursor)
	}
	checkProblem(t, testRequest(router, "GET", projectCollection, nil, nil, nil), 401, ProblemCodeSessionRequired)
	fake := &http.Cookie{Name: auth.CookieName, Value: "ungueltig"}
	checkProblem(t, testRequest(router, "GET", projectCollection, nil, nil, fake), 401, ProblemCodeSessionRequired)
	checkProblem(t, testRequest(router, "POST", projectCollection, strings.NewReader(`{"name":"Fiktiv"}`),
		http.Header{"Origin": {"http://example.test"}}, cookie), 403, ProblemCodeOriginDenied)
	headers := headersForOperation(2, "")
	headers.Set("Content-Type", "text/plain")
	checkProblem(t, testRequest(router, "POST", projectCollection, strings.NewReader(`{"name":"Fiktiv"}`), headers, cookie),
		415, ProblemCodeUnsupportedMediaType)
	checkProblem(t, testRequest(router, "POST", projectCollection, io.MultiReader(strings.NewReader(strings.Repeat("x", jsonLimit+1))),
		headersForOperation(2, ""), cookie), 413, ProblemCodePayloadTooLarge)
	checkProblem(t, testRequest(router, "PATCH", path, nil, headersForOperation(0, ""), cookie), 405, ProblemCodeMethodNotAllowed)
	checkProblem(t, testRequest(router, "GET", path+"/activity", nil, nil, cookie), 503, ProblemCodeTemporarilyUnavailable)
	checkProblem(t, testRequest(router, "GET", path+"/workspace", nil, nil, cookie), 404, ProblemCodeNotFound)
	f.count(t, 1, "SELECT count(*) FROM audit_log")
}

func TestProjectRouterRolesCountsAndDeletion(t *testing.T) {
	f := openProjectFixture(t)
	owner, cookie := f.authenticated(t, f.actor)
	path, created := createTestProject(t, owner, cookie, 1, "Synthetisches Hauptprojekt")
	otherPath, _ := createTestProject(t, owner, cookie, 2, "Synthetisches Nebenprojekt")
	id, other := strings.TrimPrefix(path, projectCollection+"/"), strings.TrimPrefix(otherPath, projectCollection+"/")
	person, foreign := projectID(11), projectID(12)
	f.exec(t, "INSERT INTO persons(project_id,id) VALUES (?,?),(?,?)", id, person, other, foreign)
	f.exec(t, "INSERT INTO families(project_id,id,label) VALUES (?,?,'Synthetischer Verband')", id, projectID(13))
	f.exec(t, "INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'birth',?)", id, projectID(14), person)
	f.exec(t, "INSERT INTO places(project_id,id) VALUES (?,?)", id, projectID(15))
	f.exec(t, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Synthetisches Register','civil')", id, projectID(16))
	f.exec(t, "INSERT INTO notes(project_id,id,title,body,state) VALUES (?,?,'Fiktiv','Test','in_progress'),(?,?,'Fiktiv','Test','closed')",
		id, projectID(17), id, projectID(18))
	f.exec(t, "INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id) VALUES (?,?,?,?)",
		id, projectID(19), person, created.AuditId)
	f.exec(t, "UPDATE projects SET revision=2 WHERE id=?", id)
	f.exec(t, "INSERT INTO audit_log(project_id,id,revision,actor_user_id,action,reason,affected_ids,change_json) VALUES (?,?,2,?,'fixture','Vertraulicher Testgrund','[]',?)",
		id, projectID(29), f.actor, `{"private":"Nur im SQLite-Audit"}`)

	for i, role := range []string{"viewer", "editor", "outsider"} {
		actor := projectID(20 + i)
		f.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Fiktiver Benutzer')", actor)
		if role != "outsider" {
			f.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,?)", id, actor, role)
		}
		router, authCookie := f.authenticated(t, actor)
		page := parseResponse[TreePage](t, testRequest(router, "GET", projectCollection, nil, nil, authCookie), 200)
		write := testRequest(router, "PUT", path, strings.NewReader(`{"name":"Fiktiv"}`), headersForOperation(3, "2"), authCookie)
		deletion := headersForOperation(0, "2")
		deletion.Set("Confirm-Project-Deletion", "delete")
		remove := testRequest(router, "DELETE", path, nil, deletion, authCookie)
		if role == "outsider" {
			if len(page.Items) != 0 {
				t.Fatal("nonmember saw projects")
			}
			checkProblem(t, write, 404, ProblemCodeNotFound)
			checkProblem(t, remove, 404, ProblemCodeNotFound)
			checkProblem(t, testRequest(router, "GET", path, nil, nil, authCookie), 404, ProblemCodeNotFound)
		} else {
			if len(page.Items) != 1 || string(page.Items[0].Role) != role {
				t.Fatal("wrong role-filtered listing")
			}
			checkProblem(t, write, 403, ProblemCodePermissionDenied)
			checkProblem(t, remove, 403, ProblemCodePermissionDenied)
			out := testRequest(router, "GET", path, nil, http.Header{"X-Actor-Id": {f.actor}}, authCookie)
			view := parseResponse[TreeOverview](t, out, 200)
			if len(view.RecentActivity) != 2 || view.RecentActivity[0].Revision != 2 || view.Tree.Role != ProjectRole(role) || view.Counts != (TreeCounts{Persons: 1, Families: 1, Events: 1, Places: 1, Sources: 1, OpenNotes: 1}) {
				t.Fatalf("incorrect accessible data: %+v", view)
			}
			for _, secret := range []string{"actorUserId", "reason", "requestDigest", f.actor, "operationId", "Vertraulicher Testgrund", "Nur im SQLite-Audit", other} {
				if strings.Contains(out.Body.String(), secret) {
					t.Fatalf("private audit or project data present: %s", secret)
				}
			}
		}
	}
	focus := fmt.Sprintf(`{"name":"Synthetisches Hauptprojekt","focusPersonId":%q}`, foreign)
	checkProblem(t, testRequest(owner, "PUT", path, strings.NewReader(focus), headersForOperation(3, "2"), cookie),
		409, ProblemCodeReferenceConflict)
	focus = fmt.Sprintf(`{"name":"Synthetisches Hauptprojekt","focusPersonId":%q}`, person)
	parseResponse[WriteReceipt](t, testRequest(owner, "PUT", path, strings.NewReader(focus), headersForOperation(3, "2"), cookie), 200)
	view := parseResponse[TreeOverview](t, testRequest(owner, "GET", path, nil, nil, cookie), 200)
	if view.FocusPersonId == nil || *view.FocusPersonId != person {
		t.Fatal("missing same-project focus")
	}

	mediaID := projectID(25)
	otherMediaID := projectID(26)
	mediaKey := "media/" + id + "/" + mediaID
	otherMediaKey := "media/" + other + "/" + otherMediaID
	f.exec(t, "INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state) VALUES (?,?,'fiktiv.png','image/png',4,?,'available')",
		id, mediaID, mediaKey)
	f.exec(t, "INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state) VALUES (?,?,'fremd.png','image/png',4,?,'available')",
		other, otherMediaID, otherMediaKey)
	for _, key := range []string{mediaKey, otherMediaKey} {
		if _, err := f.blobs.Put(t.Context(), key, strings.NewReader("test"), storage.PutOptions{
			Size: 4, ContentType: "image/png", SHA256: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", IfNotExists: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	deletion := headersForOperation(0, "3")
	deletion.Set("Confirm-Project-Deletion", "delete")
	if out := testRequest(owner, "DELETE", path, nil, deletion, cookie); out.Code != 204 {
		t.Fatalf("journal-backed project cascade with media failed: %d %s", out.Code, out.Body)
	}
	if _, err := f.blobs.Stat(t.Context(), mediaKey); err == nil {
		t.Fatal("deleted project's media blob survived project deletion")
	}
	if _, err := f.blobs.Stat(t.Context(), otherMediaKey); err != nil {
		t.Fatalf("other project's media blob was affected by project deletion: %v", err)
	}
	f.count(t, 1, "SELECT count(*) FROM file_journal WHERE project_id=? AND op='delete_prefix' AND state='done'", id)
	for _, table := range []string{"persons", "families", "events", "places", "sources", "notes", "media", "person_redirects", "project_members", "audit_log"} {
		f.count(t, 0, "SELECT count(*) FROM "+table+" WHERE project_id=?", id)
	}
	f.count(t, 1, "SELECT count(*) FROM persons WHERE project_id=?", other)
	f.count(t, 1, "SELECT count(*) FROM audit_log WHERE project_id=?", other)
	f.count(t, 0, "SELECT count(*) FROM pragma_foreign_key_check")
	var checked string
	if err := f.sql.QueryRow("PRAGMA integrity_check").Scan(&checked); err != nil || checked != "ok" {
		t.Fatalf("integrity check: %q, %v", checked, err)
	}
}

func TestProjectRouterConcurrencyCursorAndRollback(t *testing.T) {
	f := openProjectFixture(t)
	router, cookie := f.authenticated(t, f.actor)
	parallel := func(run func(int) *httptest.ResponseRecorder) [2]*httptest.ResponseRecorder {
		var results [2]*httptest.ResponseRecorder
		var group sync.WaitGroup
		for i := range results {
			group.Go(func() { results[i] = run(i) })
		}
		group.Wait()
		return results
	}
	creates := parallel(func(_ int) *httptest.ResponseRecorder {
		return testRequest(router, "POST", projectCollection, strings.NewReader(`{"name":"Fiktiv"}`), headersForOperation(1, ""), cookie)
	})
	if creates[0].Code != 201 || creates[1].Code != 201 || creates[0].Body.String() != creates[1].Body.String() {
		t.Fatal("concurrent identical creation did not replay")
	}
	path := creates[0].Header().Get("Location")
	id := strings.TrimPrefix(path, projectCollection+"/")
	f.count(t, 1, "SELECT count(*) FROM projects")
	f.count(t, 1, "SELECT count(*) FROM audit_log")
	f.exec(t, "CREATE TRIGGER reject_test_project_update BEFORE INSERT ON audit_log WHEN NEW.action='updateTree' BEGIN SELECT RAISE(ABORT, 'fiktiver Testfehler'); END")
	update := func(i int) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"name":"Synthetischer Versuch %d"}`, i)
		return testRequest(router, "PUT", path, strings.NewReader(body), headersForOperation(2+i, "1"), cookie)
	}
	checkProblem(t, update(0), 500, ProblemCodeInternalError)
	f.count(t, 1, "SELECT count(*) FROM projects WHERE id=? AND revision=1 AND name='Fiktiv'", id)
	f.count(t, 0, "SELECT count(*) FROM audit_log WHERE operation_id=?", projectID(2))
	f.exec(t, "DROP TRIGGER reject_test_project_update")
	changed := parallel(update)
	statuses := []int{changed[0].Code, changed[1].Code}
	if !reflect.DeepEqual(statuses, []int{200, 412}) && !reflect.DeepEqual(statuses, []int{412, 200}) {
		t.Fatalf("write competition yielded %v", statuses)
	}
	f.count(t, 2, "SELECT count(*) FROM audit_log")

	createTestProject(t, router, cookie, 4, "Zweites synthetisches Projekt")
	createTestProject(t, router, cookie, 5, "Drittes synthetisches Projekt")
	first := parseResponse[TreePage](t, testRequest(router, "GET", projectCollection+"?limit=1", nil, nil, cookie), 200)
	if len(first.Items) != 1 || first.NextCursor == nil {
		t.Fatal("missing continuation")
	}
	pagePath := projectCollection + "?limit=2&cursor=" + *first.NextCursor
	second := parseResponse[TreePage](t, testRequest(router, "GET", pagePath, nil, nil, cookie), 200)
	if len(second.Items) != 2 || second.NextCursor != nil ||
		!(first.Items[0].Id < second.Items[0].Id && second.Items[0].Id < second.Items[1].Id) {
		t.Fatal("cursor order or cross-page contents invalid")
	}
	foreign := projectID(33)
	f.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Fiktiv')", foreign)
	other, otherCookie := f.authenticated(t, foreign)
	checkProblem(t, testRequest(other, "GET", pagePath, nil, nil, otherCookie), 400, ProblemCodeInvalidCursor)
}
