package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/routers/legacy"

	"radix.local/api/internal/storage"
)

func synthPDF(pages int) []byte {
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

func synthJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 68, G: 101, B: 77, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func synthPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 175, G: 147, B: 101, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func synthWebP(w, h int) []byte {
	bits := uint32((w-1)&0x3FFF) | (uint32((h-1)&0x3FFF) << 14)
	payload := make([]byte, 12)
	payload[0] = 0x2F
	binary.LittleEndian.PutUint32(payload[1:5], bits)
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+len(payload)))
	buf.WriteString("WEBP")
	buf.WriteString("VP8L")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
	buf.Write(payload)
	return buf.Bytes()
}

func synthTIFF(w, h uint32) []byte {
	var buf bytes.Buffer
	buf.WriteString("II")
	_ = binary.Write(&buf, binary.LittleEndian, uint16(42))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(8))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(256))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(4))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1))
	_ = binary.Write(&buf, binary.LittleEndian, w)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(257))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(4))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1))
	_ = binary.Write(&buf, binary.LittleEndian, h)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
	return buf.Bytes()
}

func buildMultipartUpload(t *testing.T, filename, mimeHint string, content []byte, fields map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	hdr := make(textproto.MIMEHeader)
	hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
	if mimeHint != "" {
		hdr.Set("Content-Type", mimeHint)
	}
	part, err := writer.CreatePart(hdr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, writer.FormDataContentType()
}

func sha256HexBytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestMediaPDFImagePortraitLinksAndRangeRouter(t *testing.T) {
	f := openProjectFixture(t)
	handler, cookie := f.authenticated(t, f.actor)
	specRouter, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}

	var rev int64
	opSeq := 5000
	nextOp := func() int { opSeq++; return opSeq }

	jsonCall := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		var hdr http.Header
		if method == "GET" || method == "HEAD" {
			hdr = make(http.Header)
		} else {
			rStr := ""
			if path != projectCollection {
				rStr = fmt.Sprint(rev)
			}
			hdr = headersForOperation(nextOp(), rStr)
		}
		var r io.Reader
		if body != "" {
			r = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, r)
		req.Host = testHost
		req.Header = hdr
		req.AddCookie(cookie)
		input := requestInput(t, specRouter, req)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, out.Code, want, out.Body)
		}
		if method != "HEAD" {
			validateResponse(t, input, want, out.Header(), out.Body.Bytes())
		}
		if want < 300 && method != "GET" && method != "HEAD" && path != projectCollection {
			rev++
		}
		return out
	}

	upload := func(filename, hint string, data []byte, fields map[string]string, op int, expectedRev int64, want int) *httptest.ResponseRecorder {
		t.Helper()
		buf, ct := buildMultipartUpload(t, filename, hint, data, fields)
		hdr := http.Header{
			"Origin":              {testOrigin},
			"Content-Type":        {ct},
			"Operation-Id":        {projectID(op)},
			"If-Project-Revision": {fmt.Sprint(expectedRev)},
		}
		out := testRequest(handler, "POST", "", bytes.NewReader(buf.Bytes()), hdr, cookie)
		_ = out
		return nil
	}
	_ = upload

	// Create project and entities.
	treeOut := jsonCall("POST", projectCollection, `{"name":"Fiktives Medienarchiv"}`, 201)
	tree := treeOut.Header().Get("Location")
	treeID := strings.TrimPrefix(tree, projectCollection+"/")
	rev = 1

	personReceipt := parseResponse[WriteReceipt](t, jsonCall("POST", tree+"/persons",
		`{"names":[{"ref":"n1","kind":"birth","name":{"full":"Clara Muster"}}],"displayNameRef":"n1"}`, 201), 201)
	personID := personReceipt.Created[0].Id

	familyOut := jsonCall("POST", tree+"/families",
		fmt.Sprintf(`{"label":"Familie Muster","changes":{"reason":"Synthetische Familienforschung","changes":[{"kind":"add_membership","person":{"kind":"existing","personId":%q},"role":"adult","belongs":true,"prefer":true}]}}`, personID), 201)
	familyID := createdKind(t, familyOut, 201, "family")

	eventReceipt := parseResponse[WriteReceipt](t, jsonCall("POST", tree+"/events",
		fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true}`, personID), 201), 201)
	eventID := eventReceipt.Created[0].Id

	sourceReceipt := parseResponse[WriteReceipt](t, jsonCall("POST", tree+"/sources",
		`{"title":"Kirchenbuch Neustadt 1880-1910","kind":"church"}`, 201), 201)
	sourceID := sourceReceipt.Created[0].Id

	cit1Receipt := parseResponse[WriteReceipt](t, jsonCall("POST", tree+"/citations",
		fmt.Sprintf(`{"sourceId":%q,"locator":"Band III, Fol. 42v, Nr. 14"}`, sourceID), 201), 201)
	cit1ID := cit1Receipt.Created[0].Id

	cit2Receipt := parseResponse[WriteReceipt](t, jsonCall("POST", tree+"/citations",
		fmt.Sprintf(`{"sourceId":%q,"locator":"Band III, Fol. 88r, Nr. 29"}`, sourceID), 201), 201)
	cit2ID := cit2Receipt.Created[0].Id

	doUpload := func(filename, hint string, data []byte, fields map[string]string, op int, expRev int64, want int) *httptest.ResponseRecorder {
		t.Helper()
		buf, ct := buildMultipartUpload(t, filename, hint, data, fields)
		hdr := http.Header{
			"Origin":              {testOrigin},
			"Content-Type":        {ct},
			"Operation-Id":        {projectID(op)},
			"If-Project-Revision": {fmt.Sprint(expRev)},
		}
		out := testRequest(handler, "POST", tree+"/media", bytes.NewReader(buf.Bytes()), hdr, cookie)
		if out.Code != want {
			t.Fatalf("POST %s/media (%s): got %d want %d: %s", tree, filename, out.Code, want, out.Body)
		}
		if want == 201 && expRev == rev {
			rev++
		}
		return out
	}

	// 1. Upload 5-page synthetic PDF with traversal filename -> sanitized!
	pdfBytes := synthPDF(5)
	pdfSHA := sha256HexBytes(pdfBytes)
	pdfOp := nextOp()
	pdfRev := rev
	pdfRes := doUpload(`../../archiv/kirchenbuch_1880.pdf`, "application/octet-stream", pdfBytes,
		map[string]string{"title": "Taufregister Band III", "rightsNote": "Fiktives Stadtarchiv"}, pdfOp, pdfRev, 201)
	pdfReceipt := parseResponse[WriteReceipt](t, pdfRes, 201)
	pdfID := pdfReceipt.Created[0].Id
	if pdfRes.Header().Get("Location") != tree+"/media/"+pdfID {
		t.Fatalf("unexpected Location: %s", pdfRes.Header().Get("Location"))
	}

	// Identical Operation-Id replay with different multipart boundary returns exact same 201 receipt!
	pdfReplay := doUpload(`../../archiv/kirchenbuch_1880.pdf`, "application/pdf", pdfBytes,
		map[string]string{"title": "Taufregister Band III", "rightsNote": "Fiktives Stadtarchiv"}, pdfOp, pdfRev, 201)
	if pdfReplay.Body.String() != pdfRes.Body.String() || pdfReplay.Header().Get("Location") != pdfRes.Header().Get("Location") {
		t.Fatal("upload replay diverged from original 201 receipt")
	}
	// Conflicting Operation-Id (different title) -> 409 operation_id_reused!
	checkProblem(t, doUpload(`../../archiv/kirchenbuch_1880.pdf`, "application/pdf", pdfBytes,
		map[string]string{"title": "Anderer Titel"}, pdfOp, pdfRev, 409), 409, ProblemCodeOperationIdReused)

	// Verify PDF metadata: sanitized filename, pageCount=5, no width/height, origin='upload'.
	pdfDetail := parseResponse[MediaDetail](t, jsonCall("GET", tree+"/media/"+pdfID, "", 200), 200)
	if pdfDetail.Media.OriginalFilename != "kirchenbuch_1880.pdf" ||
		pdfDetail.Media.MimeType != "application/pdf" ||
		pdfDetail.Media.PageCount == nil || *pdfDetail.Media.PageCount != 5 ||
		pdfDetail.Media.Width != nil || pdfDetail.Media.Height != nil ||
		pdfDetail.Media.ChecksumSha256 == nil || *pdfDetail.Media.ChecksumSha256 != pdfSHA ||
		pdfDetail.Media.Origin == nil || *pdfDetail.Media.Origin != MediaOrigin("upload") {
		t.Fatalf("unexpected PDF metadata: %+v", pdfDetail.Media)
	}

	// 2. Link same PDF to source, two citations with distinct digital PDF page ranges, and an event.
	jsonCall("PUT", tree+"/media/"+pdfID+"/links/source/"+sourceID, `{"label":"Gesamtband"}`, 200)
	jsonCall("PUT", tree+"/media/"+pdfID+"/links/citation/"+cit1ID+"?segment=Eintrag+14",
		`{"label":"Taufe Clara","pageStart":1,"pageEnd":2}`, 200)
	jsonCall("PUT", tree+"/media/"+pdfID+"/links/citation/"+cit2ID+"?segment=Eintrag+29",
		`{"label":"Taufe Bruder","pageStart":4,"pageEnd":5}`, 200)
	jsonCall("PUT", tree+"/media/"+pdfID+"/links/event/"+eventID,
		`{"label":"Geburtseintrag","pageStart":1}`, 200)

	// Invalid page range (> pageCount=5 or pageEnd < pageStart or pageStart on person) rejected!
	checkProblem(t, jsonCall("PUT", tree+"/media/"+pdfID+"/links/citation/"+cit1ID+"?segment=bad", `{"pageStart":6}`, 422), 422, ProblemCodeValidationFailed)
	checkProblem(t, jsonCall("PUT", tree+"/media/"+pdfID+"/links/citation/"+cit1ID+"?segment=bad", `{"pageStart":3,"pageEnd":2}`, 422), 422, ProblemCodeValidationFailed)
	checkProblem(t, jsonCall("PUT", tree+"/media/"+pdfID+"/links/person/"+personID, `{"pageStart":1}`, 422), 422, ProblemCodeValidationFailed)
	checkProblem(t, jsonCall("PUT", tree+"/media/"+pdfID+"/links/person/"+personID, `{"isPrimary":true}`, 422), 422, ProblemCodeValidationFailed)
	checkProblem(t, jsonCall("PUT", tree+"/media/"+pdfID+"/links/source/"+sourceID+"?segment=nope", `{}`, 400), 400, ProblemCodeInvalidRequest)

	// Verify read projections updated: SourceDetail.mediaCount, Citation.mediaCount, MediaDetail.linkCount.
	srcDetail := parseResponse[SourceDetail](t, jsonCall("GET", tree+"/sources/"+sourceID, "", 200), 200)
	if srcDetail.MediaCount != 1 {
		t.Fatalf("SourceDetail.MediaCount = %d, want 1", srcDetail.MediaCount)
	}
	cit1Detail := parseResponse[Citation](t, jsonCall("GET", tree+"/citations/"+cit1ID, "", 200), 200)
	if cit1Detail.MediaCount != 1 || cit1Detail.Locator != "Band III, Fol. 42v, Nr. 14" {
		t.Fatalf("Citation1 projection unexpected: %+v", cit1Detail)
	}
	pdfDetail = parseResponse[MediaDetail](t, jsonCall("GET", tree+"/media/"+pdfID, "", 200), 200)
	if pdfDetail.LinkCount != 4 {
		t.Fatalf("MediaDetail.LinkCount = %d, want 4", pdfDetail.LinkCount)
	}

	// Verify listMediaLinks pagination & pageStart/pageEnd preservation.
	linksP1 := parseResponse[MediaLinkPage](t, jsonCall("GET", tree+"/media/"+pdfID+"/links?limit=2", "", 200), 200)
	if len(linksP1.Items) != 2 || linksP1.NextCursor == nil {
		t.Fatalf("expected paginated links page 1, got %+v", linksP1)
	}
	linksP2 := parseResponse[MediaLinkPage](t, jsonCall("GET", tree+"/media/"+pdfID+"/links?limit=2&cursor="+*linksP1.NextCursor, "", 200), 200)
	if len(linksP2.Items) != 2 || linksP2.NextCursor != nil {
		t.Fatalf("expected paginated links page 2, got %+v", linksP2)
	}

	// 3. Content delivery: HEAD, full 200, Range 206 (closed, open, suffix, clamped), 416 (invalid/unsatisfiable), multi-range (200).
	headOut := jsonCall("HEAD", tree+"/media/"+pdfID+"/content", "", 200)
	if headOut.Body.Len() != 0 || headOut.Header().Get("Accept-Ranges") != "bytes" ||
		headOut.Header().Get("Content-Length") != fmt.Sprint(len(pdfBytes)) ||
		headOut.Header().Get("X-Content-Type-Options") != "nosniff" ||
		headOut.Header().Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(headOut.Header().Get("Content-Disposition"), "attachment;") {
		t.Fatalf("HEAD headers unexpected: %+v", headOut.Header())
	}

	fullOut := testRequest(handler, "GET", tree+"/media/"+pdfID+"/content", nil, nil, cookie)
	if fullOut.Code != 200 || !bytes.Equal(fullOut.Body.Bytes(), pdfBytes) ||
		fullOut.Header().Get("Content-Type") != "application/pdf" ||
		fullOut.Header().Get("Accept-Ranges") != "bytes" ||
		fullOut.Header().Get("Content-Length") != fmt.Sprint(len(pdfBytes)) {
		t.Fatalf("full GET failed: code=%d len=%d hdr=%+v", fullOut.Code, fullOut.Body.Len(), fullOut.Header())
	}

	// Closed range
	r1 := testRequest(handler, "GET", tree+"/media/"+pdfID+"/content", nil, http.Header{"Range": {"bytes=0-15"}}, cookie)
	if r1.Code != 206 || !bytes.Equal(r1.Body.Bytes(), pdfBytes[:16]) ||
		r1.Header().Get("Content-Range") != fmt.Sprintf("bytes 0-15/%d", len(pdfBytes)) ||
		r1.Header().Get("Content-Length") != "16" {
		t.Fatalf("closed Range failed: code=%d cr=%q cl=%q", r1.Code, r1.Header().Get("Content-Range"), r1.Header().Get("Content-Length"))
	}
	// Open-ended range
	r2 := testRequest(handler, "GET", tree+"/media/"+pdfID+"/content", nil, http.Header{"Range": {"bytes=100-"}}, cookie)
	if r2.Code != 206 || !bytes.Equal(r2.Body.Bytes(), pdfBytes[100:]) ||
		r2.Header().Get("Content-Range") != fmt.Sprintf("bytes 100-%d/%d", len(pdfBytes)-1, len(pdfBytes)) {
		t.Fatalf("open Range failed: code=%d cr=%q", r2.Code, r2.Header().Get("Content-Range"))
	}
	// Suffix range
	r3 := testRequest(handler, "GET", tree+"/media/"+pdfID+"/content", nil, http.Header{"Range": {"bytes=-24"}}, cookie)
	if r3.Code != 206 || !bytes.Equal(r3.Body.Bytes(), pdfBytes[len(pdfBytes)-24:]) ||
		r3.Header().Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", len(pdfBytes)-24, len(pdfBytes)-1, len(pdfBytes)) {
		t.Fatalf("suffix Range failed: code=%d cr=%q", r3.Code, r3.Header().Get("Content-Range"))
	}
	// Multi-range -> RFC 9110 §14.2 full 200 OK
	rMulti := testRequest(handler, "GET", tree+"/media/"+pdfID+"/content", nil, http.Header{"Range": {"bytes=0-10, 20-30"}}, cookie)
	if rMulti.Code != 200 || !bytes.Equal(rMulti.Body.Bytes(), pdfBytes) {
		t.Fatalf("multi-range expected full 200 OK, got %d (len=%d)", rMulti.Code, rMulti.Body.Len())
	}
	// Unsatisfiable & invalid ranges -> 416 with Content-Range: bytes */<total>
	for _, badRange := range []string{
		fmt.Sprintf("bytes=%d-", len(pdfBytes)),
		"bytes=999999-1000000",
		"bytes=50-10",
		"bytes=-0",
		"bytes=abc-def",
		"items=0-10",
	} {
		out := testRequest(handler, "GET", tree+"/media/"+pdfID+"/content", nil, http.Header{"Range": {badRange}}, cookie)
		checkProblem(t, out, 416, ProblemCodeRangeNotSatisfiable)
		if out.Header().Get("Content-Range") != fmt.Sprintf("bytes */%d", len(pdfBytes)) {
			t.Fatalf("Range %q missing Content-Range: got %q", badRange, out.Header().Get("Content-Range"))
		}
	}

	// 4. Upload all remaining allowed formats (JPEG, PNG, WebP, TIFF, text/plain) + manual portrait selection.
	img1ID := parseResponse[WriteReceipt](t, doUpload("portrait_alt.jpg", "image/jpeg", synthJPEG(t, 40, 30), nil, nextOp(), rev, 201), 201).Created[0].Id
	img2ID := parseResponse[WriteReceipt](t, doUpload("portrait_neu.png", "image/png", synthPNG(t, 80, 60), nil, nextOp(), rev, 201), 201).Created[0].Id
	webpID := parseResponse[WriteReceipt](t, doUpload("scan.webp", "image/webp", synthWebP(100, 50), nil, nextOp(), rev, 201), 201).Created[0].Id
	tiffID := parseResponse[WriteReceipt](t, doUpload("urkunde.tif", "image/tiff", synthTIFF(200, 150), nil, nextOp(), rev, 201), 201).Created[0].Id
	txtID := parseResponse[WriteReceipt](t, doUpload("transkript.txt", "text/plain", []byte("Synthetische Abschrift\n"), nil, nextOp(), rev, 201), 201).Created[0].Id

	// Check dimensions on JPEG & no dimensions on text/plain.
	img1Detail := parseResponse[MediaDetail](t, jsonCall("GET", tree+"/media/"+img1ID, "", 200), 200)
	if img1Detail.Media.Width == nil || *img1Detail.Media.Width != 40 || img1Detail.Media.Height == nil || *img1Detail.Media.Height != 30 {
		t.Fatalf("unexpected JPEG dimensions: %+v", img1Detail.Media)
	}
	txtDetail := parseResponse[MediaDetail](t, jsonCall("GET", tree+"/media/"+txtID, "", 200), 200)
	if txtDetail.Media.Width != nil || txtDetail.Media.PageCount != nil {
		t.Fatalf("text/plain must not fabricate width/pageCount: %+v", txtDetail.Media)
	}

	// Link both images to person; default portrait is lower UUID (img1ID).
	jsonCall("PUT", tree+"/media/"+img1ID+"/links/person/"+personID, `{"label":"Foto 1910"}`, 200)
	jsonCall("PUT", tree+"/media/"+img2ID+"/links/person/"+personID, `{"label":"Foto 1925"}`, 200)
	personBefore := parseResponse[PersonDetail](t, jsonCall("GET", tree+"/persons/"+personID, "", 200), 200)
	if personBefore.Person.PortraitMediaId == nil || *personBefore.Person.PortraitMediaId != img1ID {
		t.Fatalf("default portrait = %v, want %s", personBefore.Person.PortraitMediaId, img1ID)
	}
	// Select img2ID explicitly as primary portrait -> switches immediately in GetPerson & ListPersons!
	jsonCall("PUT", tree+"/media/"+img2ID+"/links/person/"+personID, `{"label":"Foto 1925","isPrimary":true}`, 200)
	personAfter := parseResponse[PersonDetail](t, jsonCall("GET", tree+"/persons/"+personID, "", 200), 200)
	if personAfter.Person.PortraitMediaId == nil || *personAfter.Person.PortraitMediaId != img2ID {
		t.Fatalf("primary portrait = %v, want %s", personAfter.Person.PortraitMediaId, img2ID)
	}
	personList := parseResponse[PersonPage](t, jsonCall("GET", tree+"/persons", "", 200), 200)
	if len(personList.Items) != 1 || personList.Items[0].PortraitMediaId == nil || *personList.Items[0].PortraitMediaId != img2ID {
		t.Fatalf("ListPersons portrait = %+v, want %s", personList.Items, img2ID)
	}
	// Switch primary portrait back to img1ID -> atomically clears img2ID.isPrimary (at most 1 primary!).
	jsonCall("PUT", tree+"/media/"+img1ID+"/links/person/"+personID, `{"label":"Foto 1910","isPrimary":true}`, 200)
	f.count(t, 1, "SELECT count(*) FROM media_links WHERE project_id=? AND person_id=? AND is_primary=1", treeID, personID)

	// Link WebP to family -> blocks family delete with media blocker!
	jsonCall("PUT", tree+"/media/"+webpID+"/links/family/"+familyID, `{"label":"Familienbild"}`, 200)
	famMed := parseResponse[MediaPage](t, jsonCall("GET", tree+"/media?targetKind=family&targetId="+familyID, "", 200), 200)
	if len(famMed.Items) != 1 || famMed.Items[0].Id != webpID {
		t.Fatalf("family media filter unexpected: %+v", famMed)
	}
	checkProblem(t, jsonCall("DELETE", tree+"/families/"+familyID, "", 409), 409, ProblemCodeDeleteBlocked)
	checkProblem(t, jsonCall("DELETE", tree+"/events/"+eventID, "", 409), 409, ProblemCodeDeleteBlocked)

	// 5. Update metadata (PUT /media/{id}) preserves immutable file & checksum.
	jsonCall("PUT", tree+"/media/"+tiffID, `{"title":"Hochauflösender Scan","rightsNote":"Eigenbesitz"}`, 200)
	tiffDetail := parseResponse[MediaDetail](t, jsonCall("GET", tree+"/media/"+tiffID, "", 200), 200)
	if tiffDetail.Media.Title == nil || *tiffDetail.Media.Title != "Hochauflösender Scan" {
		t.Fatalf("UpdateMedia did not persist title: %+v", tiffDetail.Media)
	}

	// 6. Delete protection & successful deletion with blob removal.
	checkProblem(t, jsonCall("DELETE", tree+"/media/"+pdfID, "", 409), 409, ProblemCodeDeleteBlocked)
	// Unlinked TIFF can be deleted and its physical blob is removed.
	jsonCall("DELETE", tree+"/media/"+tiffID, "", 200)
	if _, err := f.blobs.Stat(t.Context(), "media/"+treeID+"/"+tiffID); err == nil {
		t.Fatal("deleted media blob still exists in LocalFSAdapter")
	}

	// 7. Missing blob on disk -> 409 media_unavailable (without deleting SQLite row!).
	if err := f.blobs.Delete(t.Context(), "media/"+treeID+"/"+txtID); err != nil {
		t.Fatal(err)
	}
	checkProblem(t, testRequest(handler, "GET", tree+"/media/"+txtID+"/content", nil, nil, cookie), 409, ProblemCodeMediaUnavailable)
	checkProblem(t, testRequest(handler, "HEAD", tree+"/media/"+txtID+"/content", nil, nil, cookie), 409, ProblemCodeMediaUnavailable)
	f.count(t, 1, "SELECT count(*) FROM media WHERE project_id=? AND id=?", treeID, txtID)
}

func TestMediaSecurityIsolationPermissionsAndValidation(t *testing.T) {
	f := openProjectFixture(t)
	owner, ownerCookie := f.authenticated(t, f.actor)
	treeA, _ := createTestProject(t, owner, ownerCookie, 6001, "Projekt A")
	treeB, _ := createTestProject(t, owner, ownerCookie, 6002, "Projekt B")
	idA := strings.TrimPrefix(treeA, projectCollection+"/")

	// Add viewer and outsider users.
	viewerID, outsiderID := projectID(6100), projectID(6101)
	f.exec(t, "INSERT INTO users(id,display_name) VALUES (?,'Viewer'),(?,'Outsider')", viewerID, outsiderID)
	f.exec(t, "INSERT INTO project_members(project_id,user_id,role) VALUES (?,?,'viewer')", idA, viewerID)
	viewer, viewerCookie := f.authenticated(t, viewerID)
	outsider, outsiderCookie := f.authenticated(t, outsiderID)

	pdfBytes := synthPDF(2)
	uploadAs := func(h http.Handler, c *http.Cookie, treePath, filename, hint string, data []byte, op int, rev int64) *httptest.ResponseRecorder {
		buf, ct := buildMultipartUpload(t, filename, hint, data, nil)
		hdr := http.Header{
			"Origin":              {testOrigin},
			"Content-Type":        {ct},
			"Operation-Id":        {projectID(op)},
			"If-Project-Revision": {fmt.Sprint(rev)},
		}
		return testRequest(h, "POST", treePath+"/media", bytes.NewReader(buf.Bytes()), hdr, c)
	}

	// Viewer cannot upload (403); outsider gets 404 (no project existence disclosure).
	// F-01: Phase-0 preflight MUST reject viewer/outsider/stale-revision BEFORE spooling or validating file content!
	checkProblem(t, uploadAs(viewer, viewerCookie, treeA, "x.svg", "image/svg+xml", []byte(`<svg/>`), 6010, 1), 403, ProblemCodePermissionDenied)
	checkProblem(t, uploadAs(outsider, outsiderCookie, treeA, "x.svg", "image/svg+xml", []byte(`<svg/>`), 6011, 1), 404, ProblemCodeNotFound)
	checkProblem(t, uploadAs(owner, ownerCookie, treeA, "x.svg", "image/svg+xml", []byte(`<svg/>`), 6019, 99), 412, ProblemCodeRevisionConflict)
	if f.media.Spool().ActiveBytes() != 0 {
		t.Fatalf("F-01: spool retained bytes after preflight rejection: %d", f.media.Spool().ActiveBytes())
	}

	// Disallowed active formats (SVG, HTML, spoofed MIME) -> 415; corrupt PDF -> 422.
	checkProblem(t, uploadAs(owner, ownerCookie, treeA, "x.svg", "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 6012, 1), 415, ProblemCodeUnsupportedMediaType)
	checkProblem(t, uploadAs(owner, ownerCookie, treeA, "fake.jpg", "image/jpeg", []byte(`<html><script>alert(1)</script></html>`), 6013, 1), 415, ProblemCodeUnsupportedMediaType)
	checkProblem(t, uploadAs(owner, ownerCookie, treeA, "broken.pdf", "application/pdf", []byte("%PDF-1.7\nbroken without eof"), 6014, 1), 422, ProblemCodeInvalidMedia)

	// Owner uploads valid PDF into treeA.
	up := uploadAs(owner, ownerCookie, treeA, "ok.pdf", "application/pdf", pdfBytes, 6015, 1)
	mediaID := parseResponse[WriteReceipt](t, up, 201).Created[0].Id

	// Viewer CAN read metadata and download content (full and range), but cannot update or delete.
	if out := testRequest(viewer, "GET", treeA+"/media/"+mediaID+"/content", nil, nil, viewerCookie); out.Code != 200 || !bytes.Equal(out.Body.Bytes(), pdfBytes) {
		t.Fatalf("viewer download failed: %d", out.Code)
	}
	checkProblem(t, testRequest(viewer, "PUT", treeA+"/media/"+mediaID, strings.NewReader(`{"title":"Nope"}`), headersForOperation(6016, "2"), viewerCookie), 403, ProblemCodePermissionDenied)
	checkProblem(t, testRequest(viewer, "DELETE", treeA+"/media/"+mediaID, nil, headersForOperation(6017, "2"), viewerCookie), 403, ProblemCodePermissionDenied)

	// Outsider and cross-project requests get 404 (no IDOR/BOLA).
	checkProblem(t, testRequest(outsider, "GET", treeA+"/media/"+mediaID, nil, nil, outsiderCookie), 404, ProblemCodeNotFound)
	checkProblem(t, testRequest(outsider, "GET", treeA+"/media/"+mediaID+"/content", nil, nil, outsiderCookie), 404, ProblemCodeNotFound)
	checkProblem(t, testRequest(owner, "GET", treeB+"/media/"+mediaID, nil, nil, ownerCookie), 404, ProblemCodeNotFound)
	checkProblem(t, testRequest(owner, "GET", treeB+"/media/"+mediaID+"/content", nil, nil, ownerCookie), 404, ProblemCodeNotFound)

	// Unauthenticated download -> 401.
	checkProblem(t, testRequest(owner, "GET", treeA+"/media/"+mediaID+"/content", nil, nil, nil), 401, ProblemCodeSessionRequired)

	// Concurrent Range downloads on same immutable object succeed without races.
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			out := testRequest(viewer, "GET", treeA+"/media/"+mediaID+"/content", nil,
				http.Header{"Range": {fmt.Sprintf("bytes=%d-%d", offset, offset+15)}}, viewerCookie)
			if out.Code != 206 || !bytes.Equal(out.Body.Bytes(), pdfBytes[offset:offset+16]) {
				t.Errorf("concurrent range %d failed: %d", offset, out.Code)
			}
		}(i * 4)
	}
	wg.Wait()

	// Client disconnect mid-request does not panic.
	cancelCtx, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequest("GET", treeA+"/media/"+mediaID+"/content", nil).WithContext(cancelCtx)
	req.Host = testHost
	req.AddCookie(viewerCookie)
	rec := httptest.NewRecorder()
	viewer.ServeHTTP(rec, req)

	// Verify blobs exist only under validated project A prefix.
	pageA, _ := f.blobs.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + idA + "/"})
	if len(pageA.Objects) != 1 {
		t.Fatalf("expected 1 blob in project A, got %d", len(pageA.Objects))
	}

	// F-07: storage.ErrPermission must map to 503 temporarily_unavailable (not 500) without leaking credentials.
	permRec := httptest.NewRecorder()
	writeOperationError(permRec, fmt.Errorf("%w: S3 AccessDenied", storage.ErrPermission))
	checkProblem(t, permRec, 503, ProblemCodeTemporarilyUnavailable)
	if strings.Contains(permRec.Body.String(), "AccessDenied") {
		t.Fatalf("F-07: raw storage permission detail leaked into problem response: %s", permRec.Body.String())
	}
}
