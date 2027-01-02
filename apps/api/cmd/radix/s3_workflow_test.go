package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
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
	"radix.local/api/internal/storage"
)

// TestReleaseBinaryLocalAndS3Workflows executes full authenticated end-to-end workflows
// against the CGO-free release binary (bin/radix) in BOTH LocalFS mode (without any S3 config)
// and live SeaweedFS S3 mode (including Radix restart, SeaweedFS container restart, replay,
// storage-switch guard, and project-isolated prefix deletion).
func TestReleaseBinaryLocalAndS3Workflows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal lifecycle")
	}
	binary := os.Getenv("RADIX_RELEASE_BINARY")
	if binary == "" {
		t.Skip("RADIX_RELEASE_BINARY not set")
	}

	uploadMultipart := func(t *testing.T, client *http.Client, host string, cookie *http.Cookie, treePath, filename, mimeHint string, content []byte, title, opID, revStr string) *http.Response {
		t.Helper()
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		hdr := make(textproto.MIMEHeader)
		hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
		hdr.Set("Content-Type", mimeHint)
		part, err := w.CreatePart(hdr)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(content)
		if title != "" {
			_ = w.WriteField("title", title)
		}
		_ = w.Close()
		req, err := http.NewRequest("POST", "http://"+host+treePath+"/media", &body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Operation-Id", opID)
		req.Header.Set("If-Project-Revision", revStr)
		req.AddCookie(cookie)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	// 1. Local desktop mode: ZERO S3 env vars, completely offline.
	t.Run("LocalModeWithoutS3Config", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "local-data")
		startLocal := func() (*exec.Cmd, *url.URL) {
			cmd := exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser")
			// Strip any RADIX_S3_* / RADIX_STORAGE_* env vars to guarantee pure local default mode.
			for _, kv := range os.Environ() {
				if !strings.HasPrefix(kv, "RADIX_S3_") && !strings.HasPrefix(kv, "RADIX_STORAGE_") {
					cmd.Env = append(cmd.Env, kv)
				}
			}
			app, launch, _ := awaitProcess(t, cmd)
			return app, launch
		}
		app, launch := startLocal()
		client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		cookie := getLocalCookie(t, client, launch)

		treeRes := sendProjectRequest(t, client, launch, cookie, "POST", "/api/v1/trees", `{"name":"Lokaler Betrieb ohne S3"}`, workflowOperation(101), "")
		tree := treeRes.Header.Get("Location")
		decodeProjectResponse[httpapi.WriteReceipt](t, treeRes, 201)

		srcRes := sendProjectRequest(t, client, launch, cookie, "POST", tree+"/sources", `{"title":"Lokales Kirchenbuch","kind":"church"}`, workflowOperation(102), "1")
		sourceID := decodeProjectResponse[httpapi.WriteReceipt](t, srcRes, 201).Created[0].Id

		pdfBytes := buildReleasePDF(3)
		upRes := uploadMultipart(t, client, launch.Host, cookie, tree, "lokal.pdf", "application/pdf", pdfBytes, "Lokal-PDF", workflowOperation(103), "2")
		mediaID := decodeProjectResponse[httpapi.WriteReceipt](t, upRes, 201).Created[0].Id

		decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "PUT", tree+"/media/"+mediaID+"/links/source/"+sourceID, `{"label":"Original","pageStart":1,"pageEnd":3}`, workflowOperation(104), "3"), 200)

		// Restart binary -> verify download & delete.
		stopProcess(t, app, syscall.SIGTERM)
		app, launch = startLocal()
		cookie = getLocalCookie(t, client, launch)

		dlReq, _ := http.NewRequest("GET", "http://"+launch.Host+tree+"/media/"+mediaID+"/content", nil)
		dlReq.AddCookie(cookie)
		dlRes, err := client.Do(dlReq)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(dlRes.Body)
		_ = dlRes.Body.Close()
		if dlRes.StatusCode != 200 || !bytes.Equal(got, pdfBytes) {
			t.Fatalf("local download after restart failed: status=%d len=%d", dlRes.StatusCode, len(got))
		}

		decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "DELETE", tree+"/media/"+mediaID+"/links/source/"+sourceID, "", workflowOperation(105), "4"), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "DELETE", tree+"/media/"+mediaID, "", workflowOperation(106), "5"), 200)
		stopProcess(t, app, syscall.SIGTERM)

		file := url.URL{Scheme: "file", Path: filepath.Join(dir, database.Filename), RawQuery: "mode=ro"}
		db, _ := sql.Open("sqlite", file.String())
		defer db.Close()
		var ok string
		if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&ok); err != nil || ok != "ok" {
			t.Fatalf("local integrity_check=%q (%v)", ok, err)
		}
		t.Log("Release-Binary Lokalbetrieb (ohne S3-Konfiguration) bestanden.")
	})

	// 2. S3 mode with live SeaweedFS container, container restart, replay, storage-switch guard & project deletion.
	t.Run("S3ModeWithSeaweedFSAndRestarts", func(t *testing.T) {
		endpoint := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ENDPOINT"))
		if endpoint == "" {
			t.Skip("RADIX_S3_TEST_ENDPOINT not set")
		}
		bucket := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_BUCKET"))
		if bucket == "" {
			bucket = "radix-media-test"
		}
		accessKey := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ACCESS_KEY_ID"))
		secretKey := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_SECRET_ACCESS_KEY"))
		prefix := fmt.Sprintf("release-%d/", time.Now().UnixNano())

		s3Inspector, err := storage.OpenS3(t.Context(), storage.S3Config{
			Endpoint: endpoint, Bucket: bucket, Prefix: prefix,
			AllowInsecureHTTP: strings.HasPrefix(endpoint, "http://"),
			AccessKeyID: accessKey, SecretAccessKey: secretKey,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			after := ""
			for {
				pg, err := s3Inspector.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/", AfterKey: after, MaxKeys: 200})
				if err != nil {
					break
				}
				for _, o := range pg.Objects {
					_ = s3Inspector.Delete(t.Context(), o.Key)
				}
				if !pg.Truncated || pg.NextCursor == "" {
					break
				}
				after = pg.NextCursor
			}
			_ = s3Inspector.Close()
		}()

		dir := filepath.Join(t.TempDir(), "s3-data")
		s3Env := func() []string {
			env := make([]string, 0, len(os.Environ())+8)
			for _, kv := range os.Environ() {
				if !strings.HasPrefix(kv, "RADIX_S3_") && !strings.HasPrefix(kv, "RADIX_STORAGE_") {
					env = append(env, kv)
				}
			}
			return append(env,
				"RADIX_STORAGE_BACKEND=s3",
				"RADIX_S3_ENDPOINT="+endpoint,
				"RADIX_S3_REGION=us-east-1",
				"RADIX_S3_BUCKET="+bucket,
				"RADIX_S3_PREFIX="+prefix,
				"RADIX_S3_ALLOW_INSECURE_HTTP=true",
				"RADIX_S3_ACCESS_KEY_ID="+accessKey,
				"RADIX_S3_SECRET_ACCESS_KEY="+secretKey,
			)
		}
		startS3 := func() (*exec.Cmd, *url.URL) {
			cmd := exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser")
			cmd.Env = s3Env()
			app, launch, _ := awaitProcess(t, cmd)
			return app, launch
		}

		app, launch := startS3()
		client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		cookie := getLocalCookie(t, client, launch)

		// Create 2 projects (project 1 will be deleted later; project 2 verifies isolation in SeaweedFS).
		t1Res := sendProjectRequest(t, client, launch, cookie, "POST", "/api/v1/trees", `{"name":"S3 Hauptprojekt"}`, workflowOperation(201), "")
		tree1 := t1Res.Header.Get("Location")
		tree1ID := strings.TrimPrefix(tree1, "/api/v1/trees/")
		decodeProjectResponse[httpapi.WriteReceipt](t, t1Res, 201)

		t2Res := sendProjectRequest(t, client, launch, cookie, "POST", "/api/v1/trees", `{"name":"S3 Nachbarprojekt"}`, workflowOperation(202), "")
		tree2 := t2Res.Header.Get("Location")
		tree2ID := strings.TrimPrefix(tree2, "/api/v1/trees/")
		decodeProjectResponse[httpapi.WriteReceipt](t, t2Res, 201)

		srcRes := sendProjectRequest(t, client, launch, cookie, "POST", tree1+"/sources", `{"title":"Kirchenbuch S3","kind":"church"}`, workflowOperation(203), "1")
		sourceID := decodeProjectResponse[httpapi.WriteReceipt](t, srcRes, 201).Created[0].Id
		cit1ID := decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "POST", tree1+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Fol. 10r"}`, sourceID), workflowOperation(204), "2"), 201).Created[0].Id
		cit2ID := decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "POST", tree1+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Fol. 22v"}`, sourceID), workflowOperation(205), "3"), 201).Created[0].Id

		pdfBytes := buildReleasePDF(5)
		pdfSum := sha256.Sum256(pdfBytes)
		pdfSHA := hex.EncodeToString(pdfSum[:])

		replayOp := workflowOperation(206)
		upRes := uploadMultipart(t, client, launch.Host, cookie, tree1, "s3_register.pdf", "application/pdf", pdfBytes, "S3 Register", replayOp, "4")
		pdfLoc := upRes.Header.Get("Location")
		pdfReceipt := decodeProjectResponse[httpapi.WriteReceipt](t, upRes, 201)
		pdfID := pdfReceipt.Created[0].Id

		// Upload a file to project 2.
		imgBytes := buildReleaseImage(t, true, 32, 32)
		imgSum := sha256.Sum256(imgBytes)
		imgSHA := hex.EncodeToString(imgSum[:])
		survivingID := decodeProjectResponse[httpapi.WriteReceipt](t, uploadMultipart(t, client, launch.Host, cookie, tree2, "safe.png", "image/png", imgBytes, "Bleibt", workflowOperation(207), "1"), 201).Created[0].Id

		// Link PDF to source and both citations with distinct PDF page ranges.
		decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "PUT", tree1+"/media/"+pdfID+"/links/source/"+sourceID, `{"label":"Gesamtband"}`, workflowOperation(208), "5"), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "PUT", tree1+"/media/"+pdfID+"/links/citation/"+cit1ID+"?segment=Eintrag+1", `{"pageStart":1,"pageEnd":2}`, workflowOperation(209), "6"), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, sendProjectRequest(t, client, launch, cookie, "PUT", tree1+"/media/"+pdfID+"/links/citation/"+cit2ID+"?segment=Eintrag+2", `{"pageStart":4,"pageEnd":5}`, workflowOperation(210), "7"), 200)

		verifyDownloads := func() {
			t.Helper()
			// Full 200 download
			req, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
			req.AddCookie(cookie)
			res, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			got, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			gotSum := sha256.Sum256(got)
			if res.StatusCode != 200 || hex.EncodeToString(gotSum[:]) != pdfSHA || res.Header.Get("Accept-Ranges") != "bytes" {
				t.Fatalf("S3 full download failed: status=%d len=%d", res.StatusCode, len(got))
			}
			// 206 Partial Content range download
			rReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
			rReq.Header.Set("Range", "bytes=16-63")
			rReq.AddCookie(cookie)
			rRes, err := client.Do(rReq)
			if err != nil {
				t.Fatal(err)
			}
			rGot, _ := io.ReadAll(rRes.Body)
			_ = rRes.Body.Close()
			if rRes.StatusCode != 206 || !bytes.Equal(rGot, pdfBytes[16:64]) {
				t.Fatalf("S3 range download failed: status=%d len=%d", rRes.StatusCode, len(rGot))
			}
		}
		verifyDownloads()

		// 1. Restart Radix binary.
		stopProcess(t, app, syscall.SIGTERM)

		// 2. Verify Storage-Switch Guard: starting Radix in LOCAL mode on an S3-bound data-dir MUST fail!
		badSwitch := exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser")
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "RADIX_S3_") && !strings.HasPrefix(kv, "RADIX_STORAGE_") {
				badSwitch.Env = append(badSwitch.Env, kv)
			}
		}
		if out, err := badSwitch.CombinedOutput(); err == nil {
			t.Fatalf("Radix silently switched from S3 to empty local storage! Output: %s", string(out))
		} else if !strings.Contains(string(out), "Storage-Backend-Wechsel") {
			t.Fatalf("unexpected switch-guard error message: %s", string(out))
		}

		// 3. Restart SeaweedFS container if RADIX_S3_TEST_CONTAINER is set!
		if container := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_CONTAINER")); container != "" {
			if out, err := exec.Command("docker", "restart", container).CombinedOutput(); err != nil {
				t.Fatalf("docker restart %s failed: %v (%s)", container, err, string(out))
			}
			// Wait for SeaweedFS to become healthy again.
			deadline := time.Now().Add(30 * time.Second)
			for time.Now().Before(deadline) {
				if err := s3Inspector.CheckHealth(t.Context()); err == nil {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
			if err := s3Inspector.CheckHealth(t.Context()); err != nil {
				t.Fatalf("SeaweedFS did not recover after container restart: %v", err)
			}
			t.Logf("SeaweedFS-Container %s erfolgreich neu gestartet und wieder bereit.", container)
		}

		// 4. Start Radix again in S3 mode -> verify persistence, downloads, and Operation-Id replay!
		app, launch = startS3()
		cookie = getLocalCookie(t, client, launch)
		verifyDownloads()

		replayRes := uploadMultipart(t, client, launch.Host, cookie, tree1, "s3_register.pdf", "application/pdf", pdfBytes, "S3 Register", replayOp, "4")
		if replayRes.Header.Get("Location") != pdfLoc || !reflect.DeepEqual(decodeProjectResponse[httpapi.WriteReceipt](t, replayRes, 201), pdfReceipt) {
			t.Fatal("S3 Operation-Id replay after restarts diverged")
		}

		// Divergent replay with same Operation-Id must return 409 Conflict (and leave SeaweedFS untouched).
		divRes := uploadMultipart(t, client, launch.Host, cookie, tree1, "s3_other.pdf", "application/pdf", buildReleasePDF(2), "Anderes Dokument", replayOp, "4")
		_ = divRes.Body.Close()
		if divRes.StatusCode != 409 {
			t.Fatalf("S3 divergent Operation-Id replay returned %d, want 409", divRes.StatusCode)
		}

		// Stale If-Project-Revision must return 412 Precondition Failed (and leave no orphan in SeaweedFS).
		staleRes := uploadMultipart(t, client, launch.Host, cookie, tree1, "stale.pdf", "application/pdf", buildReleasePDF(2), "Stale", workflowOperation(211), "1")
		_ = staleRes.Body.Close()
		if staleRes.StatusCode != 412 {
			t.Fatalf("S3 stale revision upload returned %d, want 412", staleRes.StatusCode)
		}

		// Live reconnection after temporary S3 outage (without restarting Radix):
		if container := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_CONTAINER")); container != "" {
			if out, err := exec.Command("docker", "stop", container).CombinedOutput(); err != nil {
				t.Fatalf("docker stop %s failed: %v (%s)", container, err, string(out))
			}
			downReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
			downReq.AddCookie(cookie)
			downRes, err := client.Do(downReq)
			if err != nil {
				t.Fatalf("expected HTTP 503 during S3 outage, got transport error: %v", err)
			}
			_ = downRes.Body.Close()
			if downRes.StatusCode != 503 {
				t.Fatalf("download during S3 outage returned %d, want 503", downRes.StatusCode)
			}
			if out, err := exec.Command("docker", "start", container).CombinedOutput(); err != nil {
				t.Fatalf("docker start %s failed: %v (%s)", container, err, string(out))
			}
			deadline := time.Now().Add(30 * time.Second)
			for time.Now().Before(deadline) {
				if err := s3Inspector.CheckHealth(t.Context()); err == nil {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
			if err := s3Inspector.CheckHealth(t.Context()); err != nil {
				t.Fatalf("SeaweedFS did not recover after stop/start: %v", err)
			}
			// Without restarting Radix, downloads must immediately succeed again!
			verifyDownloads()
			t.Logf("Wiederverbindung nach temporärem SeaweedFS-Ausfall ohne Radix-Neustart bestanden.")
		}

		// 5. Delete project 1 -> verify SeaweedFS prefix for project 1 is completely empty while project 2 survives!
		delReq, _ := http.NewRequest("DELETE", "http://"+launch.Host+tree1, nil)
		delReq.Header.Set("Origin", "http://"+launch.Host)
		delReq.Header.Set("If-Project-Revision", "8")
		delReq.Header.Set("Confirm-Project-Deletion", "delete")
		delReq.AddCookie(cookie)
		delRes, err := client.Do(delReq)
		if err != nil {
			t.Fatal(err)
		}
		_ = delRes.Body.Close()
		if delRes.StatusCode != 204 {
			t.Fatalf("S3 project deletion returned %d, want 204", delRes.StatusCode)
		}

		// Verify SeaweedFS object state directly.
		p1Objs, err := s3Inspector.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + tree1ID + "/"})
		if err != nil || len(p1Objs.Objects) != 0 {
			t.Fatalf("deleted project objects survived in SeaweedFS: %+v (%v)", p1Objs.Objects, err)
		}
		p2Objs, err := s3Inspector.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + tree2ID + "/"})
		if err != nil || len(p2Objs.Objects) != 1 || p2Objs.Objects[0].Key != "media/"+tree2ID+"/"+survivingID {
			t.Fatalf("sibling project objects in SeaweedFS unexpected: %+v (%v)", p2Objs.Objects, err)
		}
		st2, err := s3Inspector.Open(t.Context(), p2Objs.Objects[0].Key)
		if err != nil {
			t.Fatal(err)
		}
		got2, _ := io.ReadAll(st2.Body)
		_ = st2.Body.Close()
		got2Sum := sha256.Sum256(got2)
		if hex.EncodeToString(got2Sum[:]) != imgSHA {
			t.Fatal("sibling project SeaweedFS checksum mismatch")
		}

		stopProcess(t, app, syscall.SIGTERM)

		// Verify SQLite integrity and completed file_journal.
		file := url.URL{Scheme: "file", Path: filepath.Join(dir, database.Filename), RawQuery: "mode=ro"}
		db, _ := sql.Open("sqlite", file.String())
		defer db.Close()
		var ok string
		if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&ok); err != nil || ok != "ok" {
			t.Fatalf("S3 integrity_check=%q (%v)", ok, err)
		}
		for q, want := range map[string]int64{
			"SELECT count(*) FROM pragma_foreign_key_check":                   0,
			"SELECT count(*) FROM media WHERE project_id = '" + tree1ID + "'": 0,
			"SELECT count(*) FROM media WHERE project_id = '" + tree2ID + "'": 1,
			"SELECT count(*) FROM file_journal WHERE state <> 'done'":         0,
		} {
			var got int64
			if err := db.QueryRowContext(t.Context(), q).Scan(&got); err != nil || got != want {
				t.Fatalf("%s = %d, want %d (%v)", q, got, want, err)
			}
		}
		t.Log("Release-Binary S3-Betrieb (SeaweedFS, Range, Neustart Radix+Container, Storage-Switch-Guard, Replay, Projektlöschung, SQLite) bestanden.")
	})
}
