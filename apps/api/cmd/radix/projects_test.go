package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"radix.local/api/internal/httpapi"
)

func TestProjectWorkflowAcrossProcessRestart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal lifecycle")
	}
	dir := filepath.Join(t.TempDir(), "data")
	start := func() (*exec.Cmd, *url.URL, *bytes.Buffer) {
		t.Helper()
		if binary := os.Getenv("RADIX_RELEASE_BINARY"); binary != "" {
			return awaitProcess(t, exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser"))
		}
		return startProcess(t, dir)
	}
	app, launch, logs := start()
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	cookie := getLocalCookie(t, client, launch)
	const collection = "/api/v1/trees"
	const operationID = "01939cc9-0800-7000-8000-000000000001"
	const creation = `{"name":"Fiktiver Prozess-Stammbaum"}`
	page := decodeProjectResponse[httpapi.TreePage](t, sendProjectRequest(t, client, launch, cookie, "GET", collection, "", "", ""), 200)
	if page.Items == nil || len(page.Items) != 0 {
		t.Fatal("fresh installation should have an empty project list")
	}
	post := sendProjectRequest(t, client, launch, cookie, "POST", collection, creation, operationID, "")
	path := post.Header.Get("Location")
	created := decodeProjectResponse[httpapi.WriteReceipt](t, post, 201)
	page = decodeProjectResponse[httpapi.TreePage](t, sendProjectRequest(t, client, launch, cookie, "GET", collection, "", "", ""), 200)
	if len(page.Items) != 1 || page.Items[0].Role != "owner" {
		t.Fatal("created project is absent from the owner's list")
	}
	view := decodeProjectResponse[httpapi.TreeOverview](t, sendProjectRequest(t, client, launch, cookie, "GET", path, "", "", ""), 200)
	if view.Tree.Name != "Fiktiver Prozess-Stammbaum" || len(view.RecentActivity) != 1 {
		t.Fatal("creation was not visible in overview")
	}
	put := sendProjectRequest(t, client, launch, cookie, "PUT", path,
		`{"name":"Fiktiver Neustart-Nachweis","description":"Synthetische Daten"}`,
		"01939cc9-0800-7000-8000-000000000002", "1")
	if result := decodeProjectResponse[httpapi.WriteReceipt](t, put, 200); result.Revision != 2 {
		t.Fatal("project edit did not increase revision")
	}
	stopProcess(t, app, syscall.SIGTERM)
	if strings.Contains(logs.String(), cookie.Value) || strings.Contains(logs.String(), launch.RawQuery) {
		t.Fatal("request credentials appeared in application logs")
	}

	app, restart, _ := start()
	stale := sendProjectRequest(t, client, restart, cookie, "GET", path, "", "", "")
	if stale.StatusCode != 401 {
		stale.Body.Close()
		t.Fatal("old process cookie authenticated after restart")
	}
	stale.Body.Close()
	freshCookie := getLocalCookie(t, client, restart)
	viewRes := sendProjectRequest(t, client, restart, freshCookie, "GET", path, "", "", "")
	view = decodeProjectResponse[httpapi.TreeOverview](t, viewRes, 200)
	if viewRes.Header.Get("Project-Revision") != "2" || view.Tree.Name != "Fiktiver Neustart-Nachweis" ||
		view.Tree.Role != "owner" || len(view.RecentActivity) != 2 {
		t.Fatalf("persisted project or actor changed: %+v", view)
	}
	replay := sendProjectRequest(t, client, restart, freshCookie, "POST", collection, creation, operationID, "")
	replayed := decodeProjectResponse[httpapi.WriteReceipt](t, replay, 201)
	if replayed.AuditId != created.AuditId || replay.Header.Get("Location") != path || replayed.Revision != 1 {
		t.Fatal("creation receipt did not survive the restart for the same actor")
	}
	deleted := sendProjectRequest(t, client, restart, freshCookie, "DELETE", path, "", "", "2")
	if deleted.StatusCode != 204 {
		deleted.Body.Close()
		t.Fatalf("project deletion failed: %s", deleted.Status)
	}
	deleted.Body.Close()
	page = decodeProjectResponse[httpapi.TreePage](t, sendProjectRequest(t, client, restart, freshCookie, "GET", collection, "", "", ""), 200)
	if len(page.Items) != 0 {
		t.Fatal("deleted project remains visible")
	}
	stopProcess(t, app, syscall.SIGTERM)
}

func getLocalCookie(t *testing.T, client *http.Client, link *url.URL) *http.Cookie {
	t.Helper()
	res, err := client.Get(link.String())
	if err != nil {
		t.Fatal("local session request failed")
	}
	defer res.Body.Close()
	cookies := res.Cookies()
	if res.StatusCode != 303 || len(cookies) != 1 {
		t.Fatalf("local session bootstrap returned %d and %d cookies", res.StatusCode, len(cookies))
	}
	return cookies[0]
}

func sendProjectRequest(t *testing.T, client *http.Client, launch *url.URL, cookie *http.Cookie,
	method, path, body, operation, revision string,
) *http.Response {
	t.Helper()
	origin := launch.Scheme + "://" + launch.Host
	req, err := http.NewRequest(method, origin+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	if method != "GET" {
		req.Header.Set("Origin", origin)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if operation != "" {
		req.Header.Set("Operation-Id", operation)
	}
	if revision != "" {
		req.Header.Set("If-Project-Revision", revision)
	}
	if method == "DELETE" {
		req.Header.Set("Confirm-Project-Deletion", "delete")
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func decodeProjectResponse[T any](t *testing.T, response *http.Response, status int) T {
	t.Helper()
	defer response.Body.Close()
	var value T
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status {
		t.Fatalf("HTTP %d, want %d: %s", response.StatusCode, status, body)
	}
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatal(err)
	}
	return value
}
