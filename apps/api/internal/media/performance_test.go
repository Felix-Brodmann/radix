package media_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/media"
	"radix.local/api/internal/storage"
)

// makeSizedSyntheticPDF builds a valid PDF-1.7 document of approximately targetBytes
// without keeping excessive duplicate buffers.
func makeSizedSyntheticPDF(targetBytes int) []byte {
	base := makeSyntheticPDF(10)
	if targetBytes <= len(base) {
		return base
	}
	// Insert a valid PDF comment padding block right after %PDF-1.7\n (valid per ISO 32000).
	padLen := targetBytes - len(base)
	// Build fresh offsets by padding inside page 1 stream or comment block before obj 1.
	var buf bytes.Buffer
	buf.Grow(targetBytes + 256)
	buf.WriteString("%PDF-1.7\n")
	chunk := bytes.Repeat([]byte("%0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABC\n"), 1)
	for written := 0; written < padLen; {
		n := min(len(chunk), padLen-written)
		if n < len(chunk) {
			buf.WriteByte('%')
			for i := 1; i < n-1; i++ {
				buf.WriteByte('A')
			}
			buf.WriteByte('\n')
		} else {
			buf.Write(chunk)
		}
		written += n
	}

	offsets := make([]int, 0, 13)
	offsets = append(offsets, 0)
	offsets = append(offsets, buf.Len())
	buf.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	offsets = append(offsets, buf.Len())
	buf.WriteString("2 0 obj\n<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R 6 0 R 7 0 R 8 0 R 9 0 R 10 0 R 11 0 R 12 0 R] /Count 10 >>\nendobj\n")
	for i := range 10 {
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

// TestMediaStreamingPerformanceAndSQLiteNonBlocking runs reproducible measurements across
// file sizes up to the 50 MiB limit when RADIX_MEDIA_BENCH=1 (or quick 1 MiB check by default).
func TestMediaStreamingPerformanceAndSQLiteNonBlocking(t *testing.T) {
	sizes := []struct {
		label string
		bytes int
	}{
		{"64KiB", 64 << 10},
		{"1MiB", 1 << 20},
	}
	if testing.Short() {
		sizes = sizes[:1]
	}
	if bench := len(t.Name()); bench > 0 {
		// Include 10 MiB and 50 MiB (full upload limit) when RADIX_MEDIA_BENCH=1.
		if v, ok := lookupEnv("RADIX_MEDIA_BENCH"); ok && v == "1" {
			sizes = append(sizes,
				struct {
					label string
					bytes int
				}{"10MiB", 10 << 20},
				struct {
					label string
					bytes int
				}{"50MiB", 49<<20 + 512<<10}, // ~49.5 MiB (< 50 MiB limit)
			)
		}
	}

	_, store, blobs, svc, actor, projectID := openMediaTestEnv(t)
	ctx := t.Context()
	var rev int64 = 1
	opNum := 7000

	for _, sz := range sizes {
		t.Run(sz.label, func(t *testing.T) {
			data := makeSizedSyntheticPDF(sz.bytes)
			runtime.GC()
			var beforeMem, afterMem runtime.MemStats
			runtime.ReadMemStats(&beforeMem)

			// 1. Spool + Inspect + Two-stage Publish.
			upStart := time.Now()
			sf, err := svc.Spool().Acquire(ctx, bytes.NewReader(data), media.MaxFileBytes)
			if err != nil {
				t.Fatal(err)
			}
			peakSpool := svc.Spool().ActiveBytes()
			meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
			if err != nil {
				_ = sf.Close()
				t.Fatal(err)
			}
			meta.SHA256 = sf.SHA256
			opNum++
			res, err := svc.Publish(ctx, media.PublishInput{
				ProjectID:        projectID,
				ActorID:          actor,
				OperationID:      fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum),
				ExpectedRevision: rev,
				Route:            "/api/v1/trees/" + projectID + "/media",
				OriginalFilename: sz.label + ".pdf",
				Metadata:         meta,
				Spool:            sf,
			})
			_ = sf.Close()
			uploadDur := time.Since(upStart)
			if err != nil {
				t.Fatalf("Publish(%s) failed: %v", sz.label, err)
			}
			rev++
			if svc.Spool().ActiveBytes() != 0 {
				t.Fatalf("spool leaked %d bytes", svc.Spool().ActiveBytes())
			}

			key := "media/" + projectID + "/" + res.Receipt.Created[0].ID

			// 2. Full streaming download (discards into io.Discard to measure pure streaming heap).
			runtime.GC()
			runtime.ReadMemStats(&beforeMem)
			dlStart := time.Now()
			stream, err := blobs.Open(ctx, key)
			if err != nil {
				t.Fatal(err)
			}
			n, err := storage.CopyWithContext(ctx, io.Discard, stream.Body)
			_ = stream.Body.Close()
			dlDur := time.Since(dlStart)
			runtime.ReadMemStats(&afterMem)
			if err != nil || n != int64(len(data)) {
				t.Fatalf("full download failed: n=%d err=%v", n, err)
			}
			dlAllocDelta := afterMem.TotalAlloc - beforeMem.TotalAlloc

			// 3. 64 KiB PDF.js-style Range read near EOF.
			rngStart := time.Now()
			offset := max(int64(0), int64(len(data))-65536)
			rStream, err := blobs.OpenRange(ctx, key, storage.ByteRange{Start: offset, End: int64(len(data)) - 1})
			if err != nil {
				t.Fatal(err)
			}
			rn, err := io.Copy(io.Discard, rStream.Body)
			_ = rStream.Body.Close()
			rngDur := time.Since(rngStart)
			if err != nil || rn != int64(len(data))-offset {
				t.Fatalf("range read failed: rn=%d err=%v", rn, err)
			}

			// Streaming download heap allocation must stay bounded (O(1), well below file size for large files).
			if len(data) >= 10<<20 && dlAllocDelta > 2<<20 {
				t.Fatalf("streaming download allocated %d bytes for %d byte file (not O(1))", dlAllocDelta, len(data))
			}

			t.Logf("PERF size=%s bytes=%d upload=%s download=%s range64k=%s dl_alloc=%dB peak_spool=%dB",
				sz.label, len(data), uploadDur.Round(time.Microsecond), dlDur.Round(time.Microsecond),
				rngDur.Round(time.Microsecond), dlAllocDelta, peakSpool)
		})
	}

	// Verify SQLite write transactions remain fast and unblocked during an active BlobStore.Put!
	t.Run("SQLiteWritesUnblockedDuringUploadIO", func(t *testing.T) {
		secondProj, err := store.CreateProject(ctx, actor, "01939cc9-0800-7000-8000-000000008001", database.ProjectSeed{Name: "Paralleles Projekt"})
		if err != nil {
			t.Fatal(err)
		}
		uploadInPhase2 := make(chan struct{})
		releasePhase2 := make(chan struct{})
		svc.SetHooks(media.PublishHooks{
			AfterJournalReserve: func(context.Context, string, string) error {
				close(uploadInPhase2)
				<-releasePhase2
				return nil
			},
		})
		defer svc.SetHooks(media.PublishHooks{})

		pdf := makeSyntheticPDF(2)
		var wg sync.WaitGroup
		wg.Add(1)
		var uploadErr error
		go func() {
			defer wg.Done()
			sf, err := svc.Spool().Acquire(ctx, bytes.NewReader(pdf), media.MaxFileBytes)
			if err != nil {
				uploadErr = err
				return
			}
			defer sf.Close()
			meta, _ := media.InspectFile(sf.File, sf.Size, "application/pdf")
			meta.SHA256 = sf.SHA256
			opNum++
			_, uploadErr = svc.Publish(ctx, media.PublishInput{
				ProjectID: projectID, ActorID: actor, OperationID: fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum),
				ExpectedRevision: rev, Route: "/api/v1/trees/" + projectID + "/media",
				OriginalFilename: "slow.pdf", Metadata: meta, Spool: sf,
			})
		}()

		<-uploadInPhase2
		// Perform 5 normal SQLite write transactions while upload is held in Phase 2!
		var maxWrite time.Duration
		for i := range 5 {
			wStart := time.Now()
			r := int64(i + 1)
			_, err := store.UpdateProject(ctx, actor, secondProj.ProjectID,
				fmt.Sprintf("01939cc9-0800-7000-8000-00000000810%d", i), &r,
				database.ProjectEdit{Name: fmt.Sprintf("Schreibvorgang %d", i)})
			wDur := time.Since(wStart)
			if err != nil {
				close(releasePhase2)
				t.Fatalf("concurrent SQLite write %d failed while upload in Phase 2: %v", i, err)
			}
			if wDur > maxWrite {
				maxWrite = wDur
			}
		}
		close(releasePhase2)
		wg.Wait()
		if uploadErr != nil {
			t.Fatalf("upload failed: %v", uploadErr)
		}
		t.Logf("PERF concurrent_sqlite_write_max=%s (5 commits while upload held outside SQLite lock)", maxWrite.Round(time.Microsecond))
	})

	t.Run("ParallelTransfersAndSpoolPeak", func(t *testing.T) {
		const workers = 4
		chunkSize := 1 << 20
		if v, ok := lookupEnv("RADIX_MEDIA_BENCH"); ok && v == "1" {
			chunkSize = 10 << 20
		}
		payload := makeSizedSyntheticPDF(chunkSize)
		var wg sync.WaitGroup
		var maxSpool int64
		var mu sync.Mutex
		uploadDurs := make([]time.Duration, workers)
		keys := make([]string, workers)
		errs := make([]error, workers)

		// Create 4 separate projects so each worker commits independently without 412 contention.
		projects := make([]string, workers)
		for i := range workers {
			opNum++
			p, err := store.CreateProject(ctx, actor, fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum),
				database.ProjectSeed{Name: fmt.Sprintf("Parallel-%d", i)})
			if err != nil {
				t.Fatal(err)
			}
			projects[i] = p.ProjectID
		}

		startAll := time.Now()
		for i := range workers {
			opNum++
			op := fmt.Sprintf("01939cc9-0800-7000-8000-%012x", opNum)
			wg.Add(1)
			go func(idx int, opID string) {
				defer wg.Done()
				t0 := time.Now()
				sf, err := svc.Spool().Acquire(ctx, bytes.NewReader(payload), media.MaxFileBytes)
				if err != nil {
					errs[idx] = err
					return
				}
				cur := svc.Spool().ActiveBytes()
				mu.Lock()
				if cur > maxSpool {
					maxSpool = cur
				}
				mu.Unlock()
				defer sf.Close()
				meta, err := media.InspectFile(sf.File, sf.Size, "application/pdf")
				if err != nil {
					errs[idx] = err
					return
				}
				meta.SHA256 = sf.SHA256
				res, err := svc.Publish(ctx, media.PublishInput{
					ProjectID: projects[idx], ActorID: actor, OperationID: opID,
					ExpectedRevision: 1, Route: "/api/v1/trees/" + projects[idx] + "/media",
					OriginalFilename: fmt.Sprintf("par-%d.pdf", idx), Metadata: meta, Spool: sf,
				})
				uploadDurs[idx] = time.Since(t0)
				if err != nil {
					errs[idx] = err
					return
				}
				keys[idx] = "media/" + projects[idx] + "/" + res.Receipt.Created[0].ID
			}(i, op)
		}
		wg.Wait()
		totalUp := time.Since(startAll)
		for i, err := range errs {
			if err != nil {
				t.Fatalf("parallel upload %d failed: %v", i, err)
			}
		}
		if svc.Spool().ActiveBytes() != 0 {
			t.Fatalf("spool leaked %d bytes after parallel uploads", svc.Spool().ActiveBytes())
		}

		// 4 parallel streaming downloads.
		dlStart := time.Now()
		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				st, err := blobs.Open(ctx, keys[idx])
				if err != nil {
					errs[idx] = err
					return
				}
				defer st.Body.Close()
				n, err := storage.CopyWithContext(ctx, io.Discard, st.Body)
				if err != nil || n != int64(len(payload)) {
					errs[idx] = fmt.Errorf("download %d: n=%d err=%v", idx, n, err)
				}
			}(i)
		}
		wg.Wait()
		totalDL := time.Since(dlStart)
		for i, err := range errs {
			if err != nil {
				t.Fatalf("parallel download %d failed: %v", i, err)
			}
		}
		t.Logf("PERF parallel=%dx%dB total_upload=%s total_download=%s peak_spool=%dB",
			workers, len(payload), totalUp.Round(time.Microsecond), totalDL.Round(time.Microsecond), maxSpool)
	})
}

func lookupEnv(k string) (string, bool) {
	return os.LookupEnv(k)
}
