package media_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

func makeSyntheticJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 68, G: 101, B: 77, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeSyntheticPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 41, G: 53, B: 44, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeSyntheticWebPVP8L(w, h int) []byte {
	// Minimal lossless WebP header with VP8L chunk (14-bit width-1, 14-bit height-1).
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

func makeSyntheticWebPVP8X(w, h int) []byte {
	payload := make([]byte, 10)
	wm1 := uint32(w - 1)
	hm1 := uint32(h - 1)
	payload[4], payload[5], payload[6] = byte(wm1), byte(wm1>>8), byte(wm1>>16)
	payload[7], payload[8], payload[9] = byte(hm1), byte(hm1>>8), byte(hm1>>16)
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+len(payload)))
	buf.WriteString("WEBP")
	buf.WriteString("VP8X")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
	buf.Write(payload)
	return buf.Bytes()
}

func makeSyntheticTIFF(order binary.ByteOrder, w, h uint32) []byte {
	var buf bytes.Buffer
	if order == binary.LittleEndian {
		buf.WriteString("II")
	} else {
		buf.WriteString("MM")
	}
	_ = binary.Write(&buf, order, uint16(42))
	_ = binary.Write(&buf, order, uint32(8)) // first IFD at offset 8
	_ = binary.Write(&buf, order, uint16(2)) // 2 entries: ImageWidth (256) & ImageLength (257)
	// Tag 256, LONG (4), count 1, value w
	_ = binary.Write(&buf, order, uint16(256))
	_ = binary.Write(&buf, order, uint16(4))
	_ = binary.Write(&buf, order, uint32(1))
	_ = binary.Write(&buf, order, w)
	// Tag 257, LONG (4), count 1, value h
	_ = binary.Write(&buf, order, uint16(257))
	_ = binary.Write(&buf, order, uint16(4))
	_ = binary.Write(&buf, order, uint32(1))
	_ = binary.Write(&buf, order, h)
	// Next IFD = 0
	_ = binary.Write(&buf, order, uint32(0))
	return buf.Bytes()
}

func makeSyntheticPDF(pages int) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")
	offsets := make([]int, 0, pages+3)
	offsets = append(offsets, 0) // obj 0

	// 1: Catalog
	offsets = append(offsets, buf.Len())
	buf.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")

	// 2: Pages
	offsets = append(offsets, buf.Len())
	kids := make([]string, 0, pages)
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", 3+i))
	}
	fmt.Fprintf(&buf, "2 0 obj\n<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", strings.Join(kids, " "), pages)

	// 3..: Page objects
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

func makeSyntheticCompressedPDFWithoutPlainPages() []byte {
	// Valid PDF 1.7 envelope with encrypted/compressed xref stream where page count cannot be reliably read.
	return []byte("%PDF-1.7\n1 0 obj\n<< /Type /ObjStm /N 1 /First 5 /Length 8 >>\nstream\n12345678\nendstream\nendobj\n2 0 obj\n<< /Type /XRef /Size 3 /Root 1 0 R /Encrypt 3 0 R >>\nstream\n\nendstream\nendobj\nstartxref\n100\n%%EOF\n")
}

func writeTemp(t *testing.T, data []byte) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "inspect-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if _, err := f.Write(data); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestInspectFileAllowedFormatsAndMetadata(t *testing.T) {
	jpegBytes := makeSyntheticJPEG(t, 64, 48)
	pngBytes := makeSyntheticPNG(t, 32, 24)
	webpL := makeSyntheticWebPVP8L(120, 80)
	webpX := makeSyntheticWebPVP8X(320, 240)
	tiffLE := makeSyntheticTIFF(binary.LittleEndian, 640, 480)
	tiffBE := makeSyntheticTIFF(binary.BigEndian, 800, 600)
	pdf3 := makeSyntheticPDF(3)
	pdfUnknown := makeSyntheticCompressedPDFWithoutPlainPages()
	txt := []byte("Synthetische Kirchenbuch-Transkription\nZeile 2 mit Umlauten: ÄÖÜß\n")

	for _, tc := range []struct {
		name     string
		data     []byte
		declared string
		wantMIME string
		wantW    int
		wantH    int
		wantPg   int
	}{
		{"jpeg", jpegBytes, "application/octet-stream", "image/jpeg", 64, 48, 0},
		{"png", pngBytes, "text/plain", "image/png", 32, 24, 0},
		{"webp_vp8l", webpL, "image/webp", "image/webp", 120, 80, 0},
		{"webp_vp8x", webpX, "", "image/webp", 320, 240, 0},
		{"tiff_le", tiffLE, "image/tiff", "image/tiff", 640, 480, 0},
		{"tiff_be", tiffBE, "image/tiff", "image/tiff", 800, 600, 0},
		{"pdf_3pages", pdf3, "application/pdf", "application/pdf", 0, 0, 3},
		{"pdf_unknown_pages", pdfUnknown, "application/pdf", "application/pdf", 0, 0, 0},
		{"utf8_plaintext", txt, "text/plain", "text/plain", 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := writeTemp(t, tc.data)
			meta, err := media.InspectFile(f, int64(len(tc.data)), tc.declared)
			if err != nil {
				t.Fatalf("InspectFile failed: %v", err)
			}
			if meta.MIMEType != tc.wantMIME {
				t.Fatalf("MIME = %q, want %q", meta.MIMEType, tc.wantMIME)
			}
			if tc.wantW > 0 {
				if meta.Width == nil || meta.Height == nil || *meta.Width != tc.wantW || *meta.Height != tc.wantH {
					t.Fatalf("dimensions = (%v,%v), want (%d,%d)", meta.Width, meta.Height, tc.wantW, tc.wantH)
				}
			} else if meta.Width != nil || meta.Height != nil {
				t.Fatalf("unexpected dimensions on non-image: (%v,%v)", meta.Width, meta.Height)
			}
			if tc.wantPg > 0 {
				if meta.PageCount == nil || *meta.PageCount != tc.wantPg {
					t.Fatalf("pageCount = %v, want %d", meta.PageCount, tc.wantPg)
				}
			} else if meta.PageCount != nil {
				t.Fatalf("unknown pageCount must remain nil, got %d", *meta.PageCount)
			}
		})
	}
}

func TestInspectFileRejectsCorruptBombsAndActiveFormats(t *testing.T) {
	// Corrupt / malformed allowed formats -> ErrInvalidMedia (422).
	corruptCases := []struct {
		name string
		data []byte
	}{
		{"empty", []byte{}},
		{"truncated_jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}},
		{"jpeg_without_eoi", makeSyntheticJPEG(t, 8, 8)[:len(makeSyntheticJPEG(t, 8, 8))-2]},
		{"truncated_png", []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 13}},
		{"png_without_iend", makeSyntheticPNG(t, 8, 8)[:len(makeSyntheticPNG(t, 8, 8))-12]},
		{"bad_webp", []byte("RIFF\x20\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")},
		{"webp_bomb_dimensions", makeSyntheticWebPVP8X(30000, 100)},
		{"webp_bomb_pixels", makeSyntheticWebPVP8X(15000, 15000)},
		{"tiff_bomb_dimensions", makeSyntheticTIFF(binary.LittleEndian, 30000, 100)},
		{"tiff_bomb_pixels", makeSyntheticTIFF(binary.BigEndian, 15000, 15000)},
		{"pdf_without_eof", []byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog >>\nendobj\nstartxref\n10\n")},
		{"pdf_without_startxref", []byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog >>\nendobj\n%%EOF\n")},
	}
	for _, tc := range corruptCases {
		t.Run("corrupt_"+tc.name, func(t *testing.T) {
			f := writeTemp(t, tc.data)
			if _, err := media.InspectFile(f, int64(len(tc.data)), ""); !errors.Is(err, media.ErrInvalidMedia) {
				t.Fatalf("expected ErrInvalidMedia, got %v", err)
			}
		})
	}

	// Cyclic TIFF IFD must fail quickly without hanging.
	cyclicTIFF := makeSyntheticTIFF(binary.LittleEndian, 100, 100)
	binary.LittleEndian.PutUint32(cyclicTIFF[len(cyclicTIFF)-4:], 8) // points back to offset 8!
	if _, err := media.InspectFile(writeTemp(t, cyclicTIFF), int64(len(cyclicTIFF)), "image/tiff"); !errors.Is(err, media.ErrInvalidMedia) {
		t.Fatalf("cyclic TIFF: expected ErrInvalidMedia, got %v", err)
	}

	// Disallowed / active / spoofed formats -> ErrUnsupportedMediaType (415).
	disallowedCases := []struct {
		name     string
		data     []byte
		declared string
	}{
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "image/svg+xml"},
		{"svg_spoofed_png", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), "image/png"},
		{"html", []byte(`<!DOCTYPE html><html><script>alert(1)</script></html>`), "text/plain"},
		{"xml", []byte(`<?xml version="1.0"?><doc/>`), "text/plain"},
		{"pdf_polyglot_html", append([]byte("<html>"), makeSyntheticPDF(1)...), "application/pdf"},
		{"zip", []byte{'P', 'K', 0x03, 0x04, 0x14, 0x00, 0x00, 0x00}, "application/zip"},
		{"elf", []byte{0x7F, 'E', 'L', 'F', 2, 1, 1, 0}, "application/octet-stream"},
		{"pe_exe", []byte("MZ\x90\x00\x03\x00\x00\x00"), "application/octet-stream"},
		{"gif", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), "image/gif"},
		{"nul_in_text", []byte("hello\x00world"), "text/plain"},
		{"invalid_utf8", []byte{0xFF, 0xFE, 0x80, 0x81}, "text/plain"},
		{"plaintext_claiming_jpeg", []byte("das ist gar kein jpeg"), "image/jpeg"},
	}
	for _, tc := range disallowedCases {
		t.Run("disallowed_"+tc.name, func(t *testing.T) {
			f := writeTemp(t, tc.data)
			if _, err := media.InspectFile(f, int64(len(tc.data)), tc.declared); !errors.Is(err, media.ErrUnsupportedMediaType) {
				t.Fatalf("expected ErrUnsupportedMediaType, got %v", err)
			}
		})
	}
}

func TestSanitizeFilenameAndDisposition(t *testing.T) {
	got, err := media.SanitizeFilename(`../../secret\..\dir/taufe_1890.pdf`)
	if err != nil || got != "taufe_1890.pdf" {
		t.Fatalf("got (%q, %v), want taufe_1890.pdf", got, err)
	}
	got, err = media.SanitizeFilename("bild\u202efdp.exe\r\nSet-Cookie: bad")
	if err != nil || strings.ContainsAny(got, "\r\n\u202e") {
		t.Fatalf("control/bidi characters survived: %q (%v)", got, err)
	}
	disp := media.FormatAttachmentDisposition(`"quoted"; header.pdf`)
	if !strings.HasPrefix(disp, "attachment;") || strings.ContainsAny(disp, "\r\n") {
		t.Fatalf("unsafe Content-Disposition: %q", disp)
	}
	for _, bad := range []string{"", ".", "..", "///", "\x00\x01", string([]byte{0xFF, 0xFE})} {
		if _, err := media.SanitizeFilename(bad); !errors.Is(err, media.ErrInvalidFilename) {
			t.Fatalf("SanitizeFilename(%q): expected ErrInvalidFilename, got %v", bad, err)
		}
	}
}

func TestSpoolLimitsAndCleanup(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Max 2 concurrent uploads, max 1 KiB total spool budget.
	spool, err := media.OpenSpool(root, 2, 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer spool.Close()

	sf1, err := spool.Acquire(t.Context(), bytes.NewReader(bytes.Repeat([]byte("a"), 600)), media.MaxFileBytes)
	if err != nil {
		t.Fatal(err)
	}
	// Exceeds 1024 byte total spool budget -> ErrSpoolBusy.
	if _, err := spool.Acquire(t.Context(), bytes.NewReader(bytes.Repeat([]byte("b"), 600)), media.MaxFileBytes); !errors.Is(err, media.ErrSpoolBusy) {
		t.Fatalf("expected ErrSpoolBusy on budget exhaustion, got %v", err)
	}
	// Second smaller upload fits within budget and fills slot 2.
	sf2, err := spool.Acquire(t.Context(), bytes.NewReader(bytes.Repeat([]byte("c"), 400)), media.MaxFileBytes)
	if err != nil {
		t.Fatal(err)
	}
	// Third concurrent upload exceeds slot limit -> ErrSpoolBusy.
	if _, err := spool.Acquire(t.Context(), bytes.NewReader([]byte("d")), media.MaxFileBytes); !errors.Is(err, media.ErrSpoolBusy) {
		t.Fatalf("expected ErrSpoolBusy on concurrency limit, got %v", err)
	}
	_ = sf1.Close()
	_ = sf2.Close()
	if spool.ActiveBytes() != 0 {
		t.Fatalf("active spool bytes leaked: %d", spool.ActiveBytes())
	}
	// Exceeding per-file limit returns ErrPayloadTooLarge and cleans up immediately.
	if _, err := spool.Acquire(t.Context(), bytes.NewReader(bytes.Repeat([]byte("x"), 200)), 100); !errors.Is(err, media.ErrPayloadTooLarge) {
		t.Fatalf("expected ErrPayloadTooLarge, got %v", err)
	}
	if spool.ActiveBytes() != 0 {
		t.Fatalf("active spool bytes leaked after oversize error: %d", spool.ActiveBytes())
	}
}

type flakyDeleteStore struct {
	storage.BlobStore
	failDeletes atomic.Int32
}

func (f *flakyDeleteStore) Delete(ctx context.Context, key string) error {
	if f.failDeletes.Add(-1) >= 0 {
		return storage.ErrTransient
	}
	return f.BlobStore.Delete(ctx, key)
}

func openMediaTestEnv(t *testing.T) (*os.Root, *database.Store, *storage.LocalFSAdapter, *media.Service, string, string) {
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
	created, err := store.CreateProject(t.Context(), actor, "01939cc9-0800-7000-8000-000000000001", database.ProjectSeed{Name: "Fiktives Medienprojekt"})
	if err != nil {
		t.Fatal(err)
	}
	blobs, err := storage.OpenLocalFS(root, "blobs")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = blobs.Close() })
	spool, err := media.OpenSpool(root, 4, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = spool.Close() })
	svc := media.NewService(store, blobs, spool, nil)
	return root, store, blobs, svc, actor, created.ProjectID
}

func TestJournalConsistencyLeasesAndSimulatedFaults(t *testing.T) {
	_, store, blobs, svc, actor, projectID := openMediaTestEnv(t)
	ctx := t.Context()
	pdfBytes := makeSyntheticPDF(2)

	publish := func(opID string, rev int64) (database.WriteResult, error) {
		sf, err := svc.Spool().Acquire(ctx, bytes.NewReader(pdfBytes), media.MaxFileBytes)
		if err != nil {
			return database.WriteResult{}, err
		}
		defer sf.Close()
		meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
		if err != nil {
			return database.WriteResult{}, err
		}
		meta.SHA256 = sf.SHA256
		return svc.Publish(ctx, media.PublishInput{
			ProjectID:        projectID,
			ActorID:          actor,
			OperationID:      opID,
			ExpectedRevision: rev,
			Route:            "/api/v1/trees/" + projectID + "/media",
			OriginalFilename: "register.pdf",
			Metadata:         meta,
			Spool:            sf,
		})
	}

	// 1. Simulated fault: revision changes between Phase 2 (BlobStore.Put) and Phase 3 (DB commit).
	var orphanedKey string
	svc.SetHooks(media.PublishHooks{
		AfterBlobPut: func(ctx context.Context, _, objectKey string) error {
			orphanedKey = objectKey
			// Concurrent project metadata edit bumps revision from 1 -> 2.
			rev := int64(1)
			_, err := store.UpdateProject(ctx, actor, projectID, "01939cc9-0800-7000-8000-000000000010", &rev, database.ProjectEdit{Name: "Umbenannt waehrend Upload"})
			return err
		},
	})
	_, err := publish("01939cc9-0800-7000-8000-000000000011", 1)
	var revConflict *database.RevisionConflict
	if !errors.As(err, &revConflict) || revConflict.Current != 2 {
		t.Fatalf("expected RevisionConflict(2), got %v", err)
	}
	// Orphan object must have been cleaned up immediately and must NOT appear in media!
	if _, err := blobs.Stat(ctx, orphanedKey); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("orphan object survived failed commit: %v", err)
	}
	svc.SetHooks(media.PublishHooks{})

	// 2. Concurrent identical Operation-Id uploads: both converge to the same 201 receipt and leave exactly 1 blob!
	var wg sync.WaitGroup
	results := make([]database.WriteResult, 2)
	errs := make([]error, 2)
	start := make(chan struct{})
	const sameOp = "01939cc9-0800-7000-8000-000000000012"
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			results[idx], errs[idx] = publish(sameOp, 2)
		}(i)
	}
	close(start)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || results[0].Receipt.Created[0].ID != results[1].Receipt.Created[0].ID {
		t.Fatalf("concurrent identical uploads diverged: errs=%v results=%+v", errs, results)
	}
	listed, err := blobs.ListPrefix(ctx, storage.ListOptions{Prefix: "media/" + projectID + "/"})
	if err != nil || len(listed.Objects) != 1 {
		t.Fatalf("expected exactly 1 stored blob after concurrent identical upload, got %d (%v)", len(listed.Objects), err)
	}

	// 3. Golden Recovery Rule: a stuck 'writing' journal entry whose object IS in media must NEVER delete the blob!
	winnerID := results[0].Receipt.Created[0].ID
	winnerKey := "media/" + projectID + "/" + winnerID
	stuckJournalID := "01939cc9-0800-7000-8000-000000000099"
	if err := store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		return q.InsertFileJournal(txCtx, schemagen.InsertFileJournalParams{
			ID: stuckJournalID, ProjectID: projectID, Op: "publish", Scope: "media",
			ObjectKey: winnerKey, State: "writing", Attempts: 0, CreatedAt: 1, UpdatedAt: 1,
		})
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Recover(ctx, true); err != nil {
		t.Fatal(err)
	}
	if _, err := blobs.Stat(ctx, winnerKey); err != nil {
		t.Fatalf("Golden Recovery Rule violated: live media object deleted! %v", err)
	}

	// 4. Backup delete lease defers deletion until release, and flaky transient Delete retries cleanly.
	flaky := &flakyDeleteStore{BlobStore: blobs}
	flaky.failDeletes.Store(1) // simulate 1 transient Windows sharing violation
	flakySvc := media.NewService(store, flaky, svc.Spool(), nil)

	releaseLease := flakySvc.Leases().AcquireDeleteLease([]string{winnerKey})
	var delJournalID string
	rev3 := int64(3)
	if _, err := store.WithProjectWrite(ctx, database.WriteCommand{
		ProjectID: projectID, ActorID: actor, MinimumRole: database.Editor,
		ExpectedRevision: &rev3, OperationID: "01939cc9-0800-7000-8000-000000000013", Action: "deleteMedia",
		Request: database.CommandRequest{Method: "DELETE", Route: "/api/v1/trees/" + projectID + "/media/" + winnerID},
	}, func(txCtx context.Context, q *schemagen.Queries, _ database.Snapshot) (database.Change, error) {
		if err := q.RemoveMedia(txCtx, schemagen.RemoveMediaParams{ProjectID: projectID, ID: winnerID}); err != nil {
			return database.Change{}, err
		}
		var jerr error
		delJournalID, jerr = media.ScheduleDeleteObject(txCtx, q, projectID, winnerID, winnerKey, 100)
		return database.Change{Affected: []database.ObjectRef{{Kind: "media", ID: winnerID}}}, jerr
	}); err != nil {
		t.Fatal(err)
	}

	// While lease is active, DrainJournalEntry & Recover must NOT delete the file.
	flakySvc.DrainJournalEntry(ctx, delJournalID)
	if _, err := blobs.Stat(ctx, winnerKey); err != nil {
		t.Fatalf("object deleted despite active backup delete lease: %v", err)
	}
	releaseLease()

	// First attempt hits simulated ErrTransient (Windows sharing violation).
	if err := flakySvc.Recover(ctx, true); !errors.Is(err, storage.ErrTransient) {
		t.Fatalf("expected simulated ErrTransient, got %v", err)
	}
	if _, err := blobs.Stat(ctx, winnerKey); err != nil {
		t.Fatalf("object should still exist after transient delete error: %v", err)
	}
	// Retry (startup=true bypasses backoff wait) succeeds and removes the object!
	if err := flakySvc.Recover(ctx, true); err != nil {
		t.Fatalf("retry recovery failed: %v", err)
	}
	if _, err := blobs.Stat(ctx, winnerKey); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("object still exists after successful retry: %v", err)
	}
	// Repeated Recover calls are idempotent.
	if err := flakySvc.Recover(ctx, true); err != nil {
		t.Fatalf("repeated Recover failed: %v", err)
	}
}

func sha256Of(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestStreamChecksumIntegrity(t *testing.T) {
	_, _, blobs, svc, actor, projectID := openMediaTestEnv(t)
	ctx := t.Context()
	data := makeSyntheticPDF(4)
	sf, err := svc.Spool().Acquire(ctx, bytes.NewReader(data), media.MaxFileBytes)
	if err != nil {
		t.Fatal(err)
	}
	defer sf.Close()
	meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	meta.SHA256 = sf.SHA256
	res, err := svc.Publish(ctx, media.PublishInput{
		ProjectID: projectID, ActorID: actor, OperationID: "01939cc9-0800-7000-8000-000000000055",
		ExpectedRevision: 1, Route: "/api/v1/trees/" + projectID + "/media",
		OriginalFilename: "kirchenbuch.pdf", Metadata: meta, Spool: sf,
	})
	if err != nil {
		t.Fatal(err)
	}
	key := "media/" + projectID + "/" + res.Receipt.Created[0].ID
	stream, err := blobs.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	got, err := io.ReadAll(stream.Body)
	if err != nil || sha256Of(got) != sha256Of(data) {
		t.Fatalf("stored bytes checksum mismatch: err=%v", err)
	}
}

func TestRecoverPaginationWithOverBatchSizeLeaseProtectedEntries(t *testing.T) {
	_, store, blobs, svc, _, projectID := openMediaTestEnv(t)
	ctx := t.Context()

	// Insert 105 lease-protected delete_pending entries (> recoveryBatchSize=100)
	// plus 1 unprotected entry (#106) with a real blob on disk.
	// Before F-03 fix, Recover() looped forever on the first 100 entries and starved #106!
	protectedKeys := make([]string, 0, 105)
	for i := 1; i <= 105; i++ {
		jID := fmt.Sprintf("01939cc9-0800-7000-8000-%012x", 1000+i)
		mID := fmt.Sprintf("01939cc9-0800-7000-8000-%012x", 2000+i)
		key := "media/" + projectID + "/" + mID
		protectedKeys = append(protectedKeys, key)
		if err := store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
			return q.InsertFileJournal(txCtx, schemagen.InsertFileJournalParams{
				ID: jID, ProjectID: projectID, Op: "delete_object", Scope: "media",
				ObjectKey: key, State: "delete_pending", Attempts: 0,
				CreatedAt: int64(i), UpdatedAt: int64(i),
			})
		}); err != nil {
			t.Fatal(err)
		}
	}

	unprotectedKey := "media/" + projectID + "/01939cc9-0800-7000-8000-000000009999"
	payload := []byte("unprotected-entry-106")
	if _, err := blobs.Put(ctx, unprotectedKey, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: sha256Of(payload), IfNotExists: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		return q.InsertFileJournal(txCtx, schemagen.InsertFileJournalParams{
			ID: "01939cc9-0800-7000-8000-000000009998", ProjectID: projectID,
			Op: "delete_object", Scope: "media", ObjectKey: unprotectedKey,
			State: "delete_pending", Attempts: 0, CreatedAt: 200, UpdatedAt: 200,
		})
	}); err != nil {
		t.Fatal(err)
	}

	release := svc.Leases().AcquireDeleteLease(protectedKeys)
	defer release()

	// Must terminate promptly AND delete entry #106 beyond batch 1!
	if err := svc.Recover(ctx, false); err != nil {
		t.Fatalf("Recover failed: %v", err)
	}
	if _, err := blobs.Stat(ctx, unprotectedKey); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("F-03: unprotected entry #106 behind 105 leased entries was starved: %v", err)
	}

	// Releasing lease drains all 105 remaining entries cleanly.
	release()
	if err := svc.Recover(ctx, false); err != nil {
		t.Fatalf("Recover after lease release failed: %v", err)
	}
	var openCount int64
	if err := store.WithRead(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		openCount, rerr = q.CountOpenFileJournal(txCtx)
		return rerr
	}); err != nil || openCount != 0 {
		t.Fatalf("expected 0 open file_journal rows after lease release, got %d (%v)", openCount, err)
	}
}

func TestProjectDeletionDuringConcurrentUpload(t *testing.T) {
	_, store, blobs, svc, actor, project1ID := openMediaTestEnv(t)
	ctx := t.Context()

	// Create a sibling project with an existing file to prove strict isolation.
	proj2, err := store.CreateProject(ctx, actor, "01939cc9-0800-7000-8000-000000000701", database.ProjectSeed{Name: "Nachbarprojekt"})
	if err != nil {
		t.Fatal(err)
	}
	siblingBytes := makeSyntheticPDF(1)
	sfSib, err := svc.Spool().Acquire(ctx, bytes.NewReader(siblingBytes), media.MaxFileBytes)
	if err != nil {
		t.Fatal(err)
	}
	defer sfSib.Close()
	metaSib, err := media.InspectFile(sfSib.File, sfSib.Size, "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	metaSib.SHA256 = sfSib.SHA256
	sibRes, err := svc.Publish(ctx, media.PublishInput{
		ProjectID: proj2.ProjectID, ActorID: actor, OperationID: "01939cc9-0800-7000-8000-000000000702",
		ExpectedRevision: 1, Route: "/api/v1/trees/" + proj2.ProjectID + "/media",
		OriginalFilename: "bleibt.pdf", Metadata: metaSib, Spool: sfSib,
	})
	if err != nil {
		t.Fatal(err)
	}
	siblingKey := "media/" + proj2.ProjectID + "/" + sibRes.Receipt.Created[0].ID

	// Start an upload on project 1 and delete project 1 while the upload is in Phase 2 (after BlobStore.Put, before Phase 3)!
	pdfBytes := makeSyntheticPDF(3)
	sf, err := svc.Spool().Acquire(ctx, bytes.NewReader(pdfBytes), media.MaxFileBytes)
	if err != nil {
		t.Fatal(err)
	}
	defer sf.Close()
	meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	meta.SHA256 = sf.SHA256

	var uploadedKey string
	svc.SetHooks(media.PublishHooks{
		AfterBlobPut: func(hookCtx context.Context, _, objectKey string) error {
			uploadedKey = objectKey
			rev := int64(1)
			if err := store.DeleteProject(hookCtx, project1ID, actor, &rev, "delete"); err != nil {
				return err
			}
			svc.DrainProjectDeletes(hookCtx, project1ID)
			return nil
		},
	})
	defer svc.SetHooks(media.PublishHooks{})

	_, err = svc.Publish(ctx, media.PublishInput{
		ProjectID: project1ID, ActorID: actor, OperationID: "01939cc9-0800-7000-8000-000000000703",
		ExpectedRevision: 1, Route: "/api/v1/trees/" + project1ID + "/media",
		OriginalFilename: "race_upload.pdf", Metadata: meta, Spool: sf,
	})
	if !errors.Is(err, database.ErrNotFound) {
		t.Fatalf("expected ErrNotFound when project is deleted during upload, got %v", err)
	}

	// Deleted project must have ZERO blobs and ZERO open journal entries; sibling project must be intact!
	if _, err := blobs.Stat(ctx, uploadedKey); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("orphan blob from upload racing project deletion survived: %v", err)
	}
	p1List, err := blobs.ListPrefix(ctx, storage.ListOptions{Prefix: "media/" + project1ID + "/"})
	if err != nil || len(p1List.Objects) != 0 {
		t.Fatalf("deleted project prefix not empty: %+v (%v)", p1List.Objects, err)
	}
	if _, err := blobs.Stat(ctx, siblingKey); err != nil {
		t.Fatalf("sibling project media damaged: %v", err)
	}
	var openCount int64
	if err := store.WithRead(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		openCount, rerr = q.CountOpenFileJournal(txCtx)
		return rerr
	}); err != nil || openCount != 0 {
		t.Fatalf("expected 0 open file_journal rows, got %d (%v)", openCount, err)
	}
}
