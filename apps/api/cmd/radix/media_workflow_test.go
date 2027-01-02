package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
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
)

func buildReleasePDF(pages int) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")
	offsets := make([]int, 0, pages+3)
	offsets = append(offsets, 0)
	offsets = append(offsets, buf.Len())
	buf.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	offsets = append(offsets, buf.Len())
	kids := make([]string, 0, pages)
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", 3+i))
	}
	fmt.Fprintf(&buf, "2 0 obj\n<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", strings.Join(kids, " "), pages)
	for i := range pages {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>\nendobj\n", 3+i)
	}
	xrefPos := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(offsets))
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets[1:] {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xrefPos)
	return buf.Bytes()
}

func buildReleaseImage(t *testing.T, asPNG bool, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 68, G: 101, B: 77, A: 255})
	var buf bytes.Buffer
	if asPNG {
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func TestMediaWorkflowAcrossProcessRestart(t *testing.T) {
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
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	cookie := getLocalCookie(t, client, launch)
	const collection = "/api/v1/trees"
	var revision int64
	var operation int
	call := func(method, path, body string, status int) *http.Response {
		t.Helper()
		id, rev := "", ""
		if method != "GET" && method != "HEAD" {
			operation++
			id = workflowOperation(operation)
			if path != collection {
				rev = fmt.Sprint(revision)
			}
		}
		out := sendProjectRequest(t, client, launch, cookie, method, path, body, id, rev)
		if out.StatusCode == status && status < 300 && method != "GET" && method != "HEAD" {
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
	upload := func(treePath, filename, mimeHint string, content []byte, title, opID, revStr string) *http.Response {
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
		req, err := http.NewRequest("POST", "http://"+launch.Host+treePath+"/media", &body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://"+launch.Host)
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

	_, tree, _ := create(collection, `{"name":"Fiktives Medienprojekt Release"}`, "project")
	treeID := strings.TrimPrefix(tree, collection+"/")
	person, _, _ := create(tree+"/persons", `{"names":[{"ref":"n","kind":"birth","name":{"full":"Fiktive Clara"}}],"displayNameRef":"n"}`, "person")
	source, _, _ := create(tree+"/sources", `{"title":"Fiktives Taufbuch 1890","kind":"church"}`, "source")
	cit1, _, _ := create(tree+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Fol. 12r, Nr. 3"}`, source), "citation")
	cit2, _, _ := create(tree+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Fol. 18v, Nr. 9"}`, source), "citation")

	// Upload PDF and two portraits.
	pdfBytes := buildReleasePDF(4)
	pdfSum := sha256.Sum256(pdfBytes)
	pdfSHA := hex.EncodeToString(pdfSum[:])
	operation++
	pdfReplayOp := workflowOperation(operation)
	pdfReplayRev := fmt.Sprint(revision)
	pdfRes := upload(tree, "taufbuch_1890.pdf", "application/pdf", pdfBytes, "Taufbuch 1890", pdfReplayOp, pdfReplayRev)
	pdfLoc := pdfRes.Header.Get("Location")
	pdfReceipt := decodeProjectResponse[httpapi.WriteReceipt](t, pdfRes, 201)
	pdfID := pdfReceipt.Created[0].Id
	revision++

	img1Bytes := buildReleaseImage(t, false, 32, 24)
	img2Bytes := buildReleaseImage(t, true, 64, 48)
	operation++
	img1ID := decodeProjectResponse[httpapi.WriteReceipt](t, upload(tree, "portraet1.jpg", "image/jpeg", img1Bytes, "Porträt 1", workflowOperation(operation), fmt.Sprint(revision)), 201).Created[0].Id
	revision++
	operation++
	img2ID := decodeProjectResponse[httpapi.WriteReceipt](t, upload(tree, "portraet2.png", "image/png", img2Bytes, "Porträt 2", workflowOperation(operation), fmt.Sprint(revision)), 201).Created[0].Id
	revision++

	// Link PDF to source & two citations with distinct PDF page ranges; set primary portrait to img2.
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree+"/media/"+pdfID+"/links/source/"+source, `{"label":"Gesamtscan"}`, 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree+"/media/"+pdfID+"/links/citation/"+cit1+"?segment=Nr.+3", `{"pageStart":1,"pageEnd":2}`, 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree+"/media/"+pdfID+"/links/citation/"+cit2+"?segment=Nr.+9", `{"pageStart":3,"pageEnd":4}`, 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree+"/media/"+img1ID+"/links/person/"+person, `{"label":"Jugendfoto"}`, 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree+"/media/"+img2ID+"/links/person/"+person, `{"label":"Altersporträt","isPrimary":true}`, 200), 200)

	// Create a second project with its own media to verify project-isolated project deletion later.
	operation++
	proj2Res := sendProjectRequest(t, client, launch, cookie, "POST", collection, `{"name":"Zweites Projekt bleibt erhalten"}`, workflowOperation(operation), "")
	tree2 := proj2Res.Header.Get("Location")
	tree2ID := strings.TrimPrefix(tree2, collection+"/")
	decodeProjectResponse[httpapi.WriteReceipt](t, proj2Res, 201)
	operation++
	survivingMediaID := decodeProjectResponse[httpapi.WriteReceipt](t, upload(tree2, "bleibt.jpg", "image/jpeg", img1Bytes, "Bleibt", workflowOperation(operation), "1"), 201).Created[0].Id

	verifyState := func() {
		t.Helper()
		detail := decodeProjectResponse[httpapi.MediaDetail](t, call("GET", pdfLoc, "", 200), 200)
		if detail.LinkCount != 3 || detail.Media.PageCount == nil || *detail.Media.PageCount != 4 || *detail.Media.ChecksumSha256 != pdfSHA {
			t.Fatalf("PDF-Detail fehlerhaft: %+v", detail)
		}
		profile := decodeProjectResponse[httpapi.PersonDetail](t, call("GET", tree+"/persons/"+person, "", 200), 200)
		if profile.Person.PortraitMediaId == nil || *profile.Person.PortraitMediaId != img2ID {
			t.Fatalf("Primärporträt = %v, erwartet %s", profile.Person.PortraitMediaId, img2ID)
		}
		// Full download + Range 206 check.
		dlReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
		dlReq.AddCookie(cookie)
		dlRes, err := client.Do(dlReq)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, _ := io.ReadAll(dlRes.Body)
		_ = dlRes.Body.Close()
		if dlRes.StatusCode != 200 || !bytes.Equal(gotBytes, pdfBytes) || dlRes.Header.Get("Accept-Ranges") != "bytes" {
			t.Fatalf("Volldownload fehlgeschlagen: status=%d len=%d", dlRes.StatusCode, len(gotBytes))
		}
		rngReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
		rngReq.Header.Set("Range", "bytes=10-39")
		rngReq.AddCookie(cookie)
		rngRes, err := client.Do(rngReq)
		if err != nil {
			t.Fatal(err)
		}
		gotRange, _ := io.ReadAll(rngRes.Body)
		_ = rngRes.Body.Close()
		if rngRes.StatusCode != 206 || !bytes.Equal(gotRange, pdfBytes[10:40]) {
			t.Fatalf("Range-Download fehlgeschlagen: status=%d", rngRes.StatusCode)
		}
	}
	verifyState()

	// Graceful restart -> verify persistence, portrait, downloads, and Operation-Id replay!
	stopProcess(t, app, syscall.SIGTERM)
	app, launch = start()
	cookie = getLocalCookie(t, client, launch)
	verifyState()

	replayRes := upload(tree, "taufbuch_1890.pdf", "application/pdf", pdfBytes, "Taufbuch 1890", pdfReplayOp, pdfReplayRev)
	if replayRes.Header.Get("Location") != pdfLoc || !reflect.DeepEqual(decodeProjectResponse[httpapi.WriteReceipt](t, replayRes, 201), pdfReceipt) {
		t.Fatal("Upload-Replay nach Neustart wich ab")
	}

	// Delete protection while linked, then unlink and delete img1 (verifying blob disappears).
	blocked := decodeProjectResponse[httpapi.Problem](t, call("DELETE", tree+"/media/"+img1ID, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked {
		t.Fatalf("Löschschutz fehlte: %+v", blocked)
	}
	decodeProjectResponse[httpapi.WriteReceipt](t, call("DELETE", tree+"/media/"+img1ID+"/links/person/"+person, "", 200), 200)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("DELETE", tree+"/media/"+img1ID, "", 200), 200)
	if _, err := os.Stat(filepath.Join(dir, "blobs", "media", treeID, img1ID)); !os.IsNotExist(err) {
		t.Fatalf("Gelöschte Mediendatei liegt noch auf der Platte: %v", err)
	}

	// Confirmed project deletion removes all remaining blobs of tree 1 while preserving tree 2!
	delReq, _ := http.NewRequest("DELETE", "http://"+launch.Host+tree, nil)
	delReq.Header.Set("Origin", "http://"+launch.Host)
	delReq.Header.Set("If-Project-Revision", fmt.Sprint(revision))
	delReq.Header.Set("Confirm-Project-Deletion", "delete")
	delReq.AddCookie(cookie)
	delRes, err := client.Do(delReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = delRes.Body.Close()
	if delRes.StatusCode != 204 {
		t.Fatalf("Projektlöschung mit Medien ergab %d statt 204", delRes.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(dir, "blobs", "media", treeID)); !os.IsNotExist(err) {
		t.Fatalf("Projektverzeichnis nach Projektlöschung noch vorhanden: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "blobs", "media", tree2ID, survivingMediaID)); err != nil {
		t.Fatalf("Medium des zweiten Projekts wurde beschädigt: %v", err)
	}

	stopProcess(t, app, syscall.SIGTERM)

	// Inspect SQLite integrity and file_journal finality after clean shutdown.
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
		"SELECT count(*) FROM pragma_foreign_key_check":                     0,
		"SELECT count(*) FROM media WHERE project_id = '" + treeID + "'":    0,
		"SELECT count(*) FROM media WHERE project_id = '" + tree2ID + "'":   1,
		"SELECT count(*) FROM file_journal WHERE state <> 'done'":           0,
	} {
		var got int64
		if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s = %d, erwartet %d: %v", query, got, want, err)
		}
	}
	t.Logf("Authentifizierter Release-Medienworkflow (PDF, Range, Porträts, Neustart, Replay, Löschung, Projektlöschung, SQLite) bestanden.")
}
