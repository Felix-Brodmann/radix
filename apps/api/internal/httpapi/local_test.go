package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"radix.local/api/internal/auth"
	"radix.local/api/internal/database"
)

const (
	testHost   = "127.0.0.1:49152"
	testOrigin = "http://" + testHost
	testID     = "01939cc9-0800-7000-8000-000000000001"
)

func testRequest(handler http.Handler, method, path string, body io.Reader, headers http.Header, cookie *http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, body)
	request.Host = testHost
	if headers != nil {
		request.Header = headers.Clone()
	}
	if cookie != nil {
		request.AddCookie(cookie)
	}
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, request)
	return out
}

func checkProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code ProblemCode) {
	t.Helper()
	var value Problem
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("Problem decode (HTTP %d): %v", response.Code, err)
	}
	if response.Code != status || value.Status != status || value.Code != code ||
		value.Title == "" || value.Type != "/api/problems/"+string(code) {
		t.Fatalf("HTTP %d, problem %+v, want %d %s", response.Code, value, status, code)
	}
	if response.Header().Get("Content-Type") != "application/problem+json" ||
		response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("invalid problem response headers")
	}
}

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"index.html":                {Data: []byte("<!doctype html><title>Radix</title>")},
		"radix.svg":                 {Data: []byte("<svg/>")},
		"assets/app-abc123.js":      {Data: []byte("console.log('radix')")},
		"assets/inter-abc123.woff2": {Data: []byte("wOF2")},
	}
}

func TestLocalBootstrap(t *testing.T) {
	now := time.Now()
	sessions := auth.NewLocalSession(testID, func() time.Time { return now })
	var logs bytes.Buffer
	handler := LocalHandler(testHost, sessions, testAssets(), slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})), nil)
	token := sessions.IssueLaunch()
	launchPath := "/auth/local?token=" + token

	for _, spoof := range []string{"localhost:49152", "127.0.0.1", "127.0.0.1:49153", "rebound.example"} {
		req := httptest.NewRequest(http.MethodGet, launchPath, nil)
		req.Host = spoof
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		checkProblem(t, out, http.StatusForbidden, ProblemCodePermissionDenied)
		if out.Header().Get("Set-Cookie") != "" {
			t.Fatal("host rejection emitted a cookie")
		}
	}
	absolute := testRequest(handler, http.MethodGet, testOrigin+launchPath, nil, nil, nil)
	checkProblem(t, absolute, http.StatusForbidden, ProblemCodePermissionDenied)

	disallowed := []http.Header{
		{"Origin": {"http://example.test"}},
		{"Origin": {testOrigin, testOrigin}},
		{"Sec-Fetch-Site": {"cross-site"}},
		{"Sec-Fetch-Site": {"same-site"}},
		{"Sec-Fetch-Mode": {"cors"}},
		{"Sec-Fetch-Dest": {"iframe"}},
		{"Sec-Purpose": {"prefetch"}},
	}
	for _, headers := range disallowed {
		response := testRequest(handler, http.MethodGet, launchPath, nil, headers, nil)
		checkProblem(t, response, http.StatusForbidden, ProblemCodeOriginDenied)
		if response.Header().Get("Set-Cookie") != "" {
			t.Fatal("rejected bootstrap emitted a cookie")
		}
	}
	head := testRequest(handler, http.MethodHead, launchPath, nil, nil, nil)
	checkProblem(t, head, http.StatusMethodNotAllowed, ProblemCodeMethodNotAllowed)
	if head.Header().Get("Allow") != http.MethodGet {
		t.Fatal("only GET may redeem a token")
	}
	for _, path := range []string{
		"/auth/local", "/auth/local?token=fake", launchPath + "&token=" + token, launchPath + "&extra=1",
	} {
		checkProblem(t, testRequest(handler, http.MethodGet, path, nil, nil, nil),
			http.StatusUnauthorized, ProblemCodeSessionRequired)
	}

	headers := http.Header{"Sec-Fetch-Site": {"none"}, "Sec-Fetch-Mode": {"navigate"}, "Sec-Fetch-Dest": {"document"}}
	out := testRequest(handler, http.MethodGet, launchPath, nil, headers, nil)
	if out.Code != http.StatusSeeOther || out.Header().Get("Location") != "/" ||
		out.Header().Get("Cache-Control") != "no-store" || out.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal("bootstrap must produce a clean, uncached redirect")
	}
	cookies := out.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("bootstrap did not issue exactly one session cookie")
	}
	cookie := cookies[0]
	if cookie.Name != auth.CookieName || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.Path != "/" || cookie.Domain != "" || cookie.Secure || !cookie.Expires.IsZero() || cookie.MaxAge != 0 ||
		cookie.Value == token || len(cookie.Value) != 43 {
		t.Fatal("invalid session cookie properties")
	}
	checkProblem(t, testRequest(handler, http.MethodGet, launchPath, nil, nil, nil),
		http.StatusUnauthorized, ProblemCodeSessionRequired)

	expired := sessions.IssueLaunch()
	now = now.Add(auth.LaunchTTL)
	checkProblem(t, testRequest(handler, http.MethodGet, "/auth/local?token="+expired, nil, nil, nil),
		http.StatusUnauthorized, ProblemCodeSessionRequired)
	replaced := sessions.IssueLaunch()
	fresh := sessions.IssueLaunch()
	checkProblem(t, testRequest(handler, http.MethodGet, "/auth/local?token="+replaced, nil, nil, nil),
		http.StatusUnauthorized, ProblemCodeSessionRequired)

	var wait sync.WaitGroup
	statuses := make(chan int, 8)
	for range cap(statuses) {
		wait.Go(func() {
			statuses <- testRequest(handler, http.MethodGet, "/auth/local?token="+fresh, nil, nil, nil).Code
		})
	}
	wait.Wait()
	close(statuses)
	redeemed := 0
	for status := range statuses {
		switch status {
		case http.StatusSeeOther:
			redeemed++
		case http.StatusUnauthorized:
		default:
			t.Fatalf("unexpected concurrent redemption status: %d", status)
		}
	}
	if redeemed != 1 {
		t.Fatalf("concurrent successful redemptions: %d", redeemed)
	}

	checkProblem(t, testRequest(handler, http.MethodGet, "/api/v1/trees", nil, nil, cookie),
		http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable)
	for _, secret := range []string{token, cookie.Value, expired, fresh, replaced} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("diagnostics contain a credential")
		}
	}
}

func TestLocalAPISecurityAndRouting(t *testing.T) {
	sessions := auth.NewLocalSession(testID, time.Now)
	handler := LocalHandler(testHost, sessions, testAssets(), slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	id, _ := sessions.RedeemLaunch(sessions.IssueLaunch())
	cookie := &http.Cookie{Name: auth.CookieName, Value: id}
	get := "/api/v1/trees"
	invalid := &http.Cookie{Name: auth.CookieName, Value: "invalid"}

	for _, credential := range []*http.Cookie{nil, invalid} {
		out := testRequest(handler, http.MethodGet, get, nil, nil, credential)
		checkProblem(t, out, http.StatusUnauthorized, ProblemCodeSessionRequired)
		if out.Header().Get("WWW-Authenticate") != `Session realm="Radix"` {
			t.Fatal("401 missing challenge")
		}
	}
	duplicate := http.Header{"Cookie": {auth.CookieName + "=bogus"}}
	checkProblem(t, testRequest(handler, http.MethodGet, get, nil, duplicate, cookie),
		http.StatusUnauthorized, ProblemCodeSessionRequired)

	origin := http.Header{"Origin": {testOrigin}}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		for _, headers := range []http.Header{
			nil, {"Origin": {"null"}}, {"Origin": {testOrigin + "/"}},
			{"Origin": {testOrigin, "http://example.test"}},
			{"Origin": {testOrigin}, "Sec-Fetch-Site": {"cross-site"}},
			{"Origin": {testOrigin}, "Sec-Fetch-Site": {"same-site"}},
		} {
			out := testRequest(handler, method, get, nil, headers, cookie)
			checkProblem(t, out, http.StatusForbidden, ProblemCodeOriginDenied)
			if out.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("unexpected CORS")
			}
		}
	}

	for _, path := range []string{"/api", "/api/v1", "/api/v1/nope", "/api/v2/trees", "/api%2fv1/nope"} {
		checkProblem(t, testRequest(handler, http.MethodGet, path, nil, nil, cookie),
			http.StatusNotFound, ProblemCodeNotFound)
	}
	for _, method := range []string{http.MethodHead, http.MethodOptions, http.MethodTrace, "CUSTOM"} {
		out := testRequest(handler, method, get, nil, origin, cookie)
		checkProblem(t, out, http.StatusMethodNotAllowed, ProblemCodeMethodNotAllowed)
		if out.Header().Get("Allow") != "GET, POST" {
			t.Fatalf("wrong Allow: %s", out.Header().Get("Allow"))
		}
	}
	checkProblem(t, testRequest(handler, "CUSTOM", "/api/v1/nope", nil, origin, cookie),
		http.StatusNotFound, ProblemCodeNotFound)
	checkProblem(t, testRequest(handler, http.MethodGet, get+"?limit=invalid", nil, nil, cookie),
		http.StatusBadRequest, ProblemCodeInvalidRequest)

	headers := http.Header{"Origin": {testOrigin}, "Content-Type": {"application/json"}, "Operation-Id": {testID}}
	oversize := strings.Repeat("x", jsonLimit+1)
	for _, body := range []io.Reader{strings.NewReader(oversize), io.MultiReader(strings.NewReader(oversize))} {
		checkProblem(t, testRequest(handler, http.MethodPost, get, body, headers, cookie),
			http.StatusRequestEntityTooLarge, ProblemCodePayloadTooLarge)
	}
	for _, invalidBody := range []string{"{", "[]", `{"name":"Test"} trailing`} {
		checkProblem(t, testRequest(handler, http.MethodPost, get, strings.NewReader(invalidBody), headers, cookie),
			http.StatusBadRequest, ProblemCodeInvalidRequest)
	}
	for _, fetchSite := range []string{"same-origin", "none"} {
		headers.Set("Sec-Fetch-Site", fetchSite)
		out := testRequest(handler, http.MethodPost, get, strings.NewReader(`{"name":"Fiktives Projekt"}`), headers, cookie)
		checkProblem(t, out, http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable)
		if !strings.Contains(out.Body.String(), "noch nicht implementiert") {
			t.Fatal("missing implementation status")
		}
	}

	headers.Set("Content-Type", "text/plain")
	checkProblem(t, testRequest(handler, http.MethodPost, get, strings.NewReader("{}"), headers, cookie),
		http.StatusUnsupportedMediaType, ProblemCodeUnsupportedMediaType)

	upload := get + "/" + testID + "/media"
	headers.Set("Content-Type", "multipart/form-data; boundary=example")
	headers.Set("If-Project-Revision", "1")
	checkProblem(t, testRequest(handler, http.MethodPost, upload, io.LimitReader(repeatingBody{}, jsonLimit+1), headers, cookie),
		http.StatusServiceUnavailable, ProblemCodeTemporarilyUnavailable)
	checkProblem(t, testRequest(handler, http.MethodPost, upload, io.LimitReader(repeatingBody{}, mediaLimit+1), headers, cookie),
		http.StatusRequestEntityTooLarge, ProblemCodePayloadTooLarge)
}

type repeatingBody struct{}

func (repeatingBody) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

func TestLocalFrontendAndInternalError(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	handler := LocalHandler(testHost, auth.NewLocalSession(testID, time.Now), testAssets(), logger, nil)
	for _, path := range []string{"/", "/personen", "/personen/profil", "/personen/"} {
		out := testRequest(handler, http.MethodGet, path, nil, nil, nil)
		if out.Code != http.StatusOK || !strings.HasPrefix(out.Header().Get("Content-Type"), "text/html") ||
			out.Header().Get("Cache-Control") != "no-store" || !strings.Contains(out.Body.String(), "<title>Radix</title>") {
			t.Fatalf("no SPA entry for %s", path)
		}
		if out.Header().Get("X-Content-Type-Options") != "nosniff" ||
			out.Header().Get("Referrer-Policy") != "no-referrer" ||
			out.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" ||
			!strings.Contains(out.Header().Get("Content-Security-Policy"), "script-src 'self'") ||
			!strings.Contains(out.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatal("incomplete security headers")
		}
	}
	for asset, contentType := range map[string]string{
		"/radix.svg":                 "image/svg+xml",
		"/assets/app-abc123.js":      "text/javascript",
		"/assets/inter-abc123.woff2": "font/woff2",
	} {
		out := testRequest(handler, http.MethodGet, asset, nil, nil, nil)
		if out.Code != http.StatusOK || !strings.HasPrefix(out.Header().Get("Content-Type"), contentType) {
			t.Fatalf("unexpected asset response for %s: %d %s", asset, out.Code, out.Header().Get("Content-Type"))
		}
		cached := strings.Contains(out.Header().Get("Cache-Control"), "immutable")
		if cached != strings.HasPrefix(asset, "/assets/") {
			t.Fatalf("wrong cache policy for %s", asset)
		}
	}
	for _, path := range []string{"/assets", "/assets/missing.js", "/demo/missing", "/favicon.ico",
		"/auth/missing", "/assets/../index.html", "/mockServiceWorker.js",
	} {
		checkProblem(t, testRequest(handler, http.MethodGet, path, nil, nil, nil), http.StatusNotFound, ProblemCodeNotFound)
	}
	if out := testRequest(handler, http.MethodGet, "/healthz", nil, nil, nil); out.Code != http.StatusNoContent || out.Body.Len() != 0 {
		t.Fatal("health route should expose only process readiness")
	}
	out := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trees?private=confidential-value", nil)
	localHandler{logger: logger}.serveLogged(out, req, "api", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(errors.New("confidential-value"))
	}))
	checkProblem(t, out, http.StatusInternalServerError, ProblemCodeInternalError)
	if strings.Contains(out.Body.String(), "confidential-value") || strings.Contains(logs.String(), "confidential-value") {
		t.Fatal("internal detail leaked")
	}
}

func TestLocalRequestContext(t *testing.T) {
	sessions := auth.NewLocalSession(testID, time.Now)
	local := localHandler{origin: testOrigin, session: sessions}
	id, _ := sessions.RedeemLaunch(sessions.IssueLaunch())
	request := httptest.NewRequest(http.MethodGet, "/api/v1/trees", nil)
	request.AddCookie(&http.Cookie{Name: auth.CookieName, Value: id})
	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()

	local.serveAPI(httptest.NewRecorder(), request.WithContext(ctx), http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		principal, ok := auth.PrincipalFromContext(r.Context())
		if !ok || principal.UserID != testID {
			t.Fatal("local identity missing from request context")
		}
		cancel()
		if !errors.Is(r.Context().Err(), context.Canceled) {
			t.Fatal("request cancellation did not reach the handler")
		}
	}))
}

func TestOperationProblemsPreserveContract(t *testing.T) {
	for _, test := range []struct {
		err      error
		status   int
		code     ProblemCode
		revision *int64
	}{
		{&database.RevisionConflict{Current: 17}, 412, ProblemCodeRevisionConflict, new(int64(17))},
		{&database.CursorStale{Current: 21}, 409, ProblemCodeCursorStale, new(int64(21))},
		{database.ErrRevisionRequired, 428, ProblemCodeRevisionRequired, nil},
		{database.ErrInvalidCursor, 400, ProblemCodeInvalidCursor, nil},
		{database.ErrOperationReused, 409, ProblemCodeOperationIdReused, nil},
		{fmt.Errorf("Fixture mit vertraulichem SQL-Text: %w", database.ErrBusy), 503, ProblemCodeTemporarilyUnavailable, nil},
		{errors.New("vertraulichem SQL-Text"), 500, ProblemCodeInternalError, nil},
	} {
		rr := httptest.NewRecorder()
		writeOperationError(rr, test.err)
		checkProblem(t, rr, test.status, test.code)
		if errors.Is(test.err, database.ErrBusy) && rr.Header().Get("Retry-After") != "1" {
			t.Fatal("missing Retry-After for SQLite contention")
		}
		var payload Problem
		if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if (test.revision == nil) != (payload.CurrentRevision == nil) ||
			(test.revision != nil && *payload.CurrentRevision != *test.revision) {
			t.Fatalf("unexpected currentRevision in %s", rr.Body.String())
		}
		if strings.Contains(rr.Body.String(), "vertraulichem SQL-Text") {
			t.Fatal("SQLite error leaked into HTTP")
		}
	}
}
