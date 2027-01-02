// Package contracttest provides a provider-neutral compliance test suite for storage.BlobStore.
// Both LocalFSAdapter (Stage 4.8.3) and S3Adapter (Stage 4.8.4) run against this identical suite.
package contracttest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"

	"radix.local/api/internal/storage"
)

const (
	projA = "01939cc9-0800-7000-8000-0000000000a1"
	projB = "01939cc9-0800-7000-8000-0000000000b2"
)

func mediaID(n int) string {
	return fmt.Sprintf("01939cc9-0800-7000-8000-%012x", n)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Run executes the full provider-neutral BlobStore contract suite against any adapter factory.
func Run(t *testing.T, newStore func(t *testing.T) storage.BlobStore) {
	t.Run("PutStatOpenRoundtrip", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()

		// Multi-chunk streaming payload (180 KiB, deterministic synthetic bytes).
		payload := bytes.Repeat([]byte("Radix-Synthetisches-Archivdokument-0123456789\n"), 4000)
		sum := sha256Hex(payload)
		key := "media/" + projA + "/" + mediaID(1)

		info, err := store.Put(ctx, key, bytes.NewReader(payload), storage.PutOptions{
			Size:        int64(len(payload)),
			ContentType: "application/pdf",
			SHA256:      sum,
			IfNotExists: true,
		})
		if err != nil {
			t.Fatalf("Put failed: %v", err)
		}
		if info.Key != key || info.Size != int64(len(payload)) {
			t.Fatalf("unexpected Put ObjectInfo: %+v", info)
		}

		stat, err := store.Stat(ctx, key)
		if err != nil {
			t.Fatalf("Stat failed: %v", err)
		}
		if stat.Key != key || stat.Size != int64(len(payload)) {
			t.Fatalf("unexpected Stat ObjectInfo: %+v", stat)
		}

		stream, err := store.Open(ctx, key)
		if err != nil {
			t.Fatalf("Open failed: %v", err)
		}
		defer stream.Body.Close()
		if stream.TotalSize != int64(len(payload)) || stream.RangeStart != 0 || stream.RangeLength != int64(len(payload)) {
			t.Fatalf("unexpected Open stream metadata: %+v", stream)
		}
		got, err := io.ReadAll(stream.Body)
		if err != nil {
			t.Fatalf("Open read failed: %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatal("Open returned altered bytes")
		}
	})

	t.Run("PutIfNotExistsAndConcurrentRace", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()

		key := "media/" + projA + "/" + mediaID(2)
		original := []byte("Original-Dokument-Unveraenderlich")
		replacement := []byte("Abweichender-Ueberschreibversuch")

		if _, err := store.Put(ctx, key, bytes.NewReader(original), storage.PutOptions{
			Size: int64(len(original)), ContentType: "text/plain", SHA256: sha256Hex(original), IfNotExists: true,
		}); err != nil {
			t.Fatalf("initial Put failed: %v", err)
		}
		if _, err := store.Put(ctx, key, bytes.NewReader(replacement), storage.PutOptions{
			Size: int64(len(replacement)), ContentType: "text/plain", SHA256: sha256Hex(replacement), IfNotExists: true,
		}); !errors.Is(err, storage.ErrAlreadyExists) {
			t.Fatalf("expected ErrAlreadyExists on duplicate key, got: %v", err)
		}
		// Original content must remain untouched.
		stream, err := store.Open(ctx, key)
		if err != nil {
			t.Fatalf("Open after rejected overwrite failed: %v", err)
		}
		got, _ := io.ReadAll(stream.Body)
		_ = stream.Body.Close()
		if !bytes.Equal(got, original) {
			t.Fatal("rejected Put altered existing immutable object")
		}

		// Concurrent race on a brand-new key: exactly one winner.
		raceKey := "media/" + projA + "/" + mediaID(3)
		const workers = 6
		start := make(chan struct{})
		errs := make([]error, workers)
		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				data := []byte(fmt.Sprintf("Synthetischer-Race-Inhalt-%02d", idx))
				_, errs[idx] = store.Put(ctx, raceKey, bytes.NewReader(data), storage.PutOptions{
					Size: int64(len(data)), ContentType: "text/plain", SHA256: sha256Hex(data), IfNotExists: true,
				})
			}(i)
		}
		close(start)
		wg.Wait()

		winners, conflicts := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				winners++
			case errors.Is(err, storage.ErrAlreadyExists):
				conflicts++
			default:
				t.Fatalf("unexpected concurrent Put error: %v", err)
			}
		}
		if winners != 1 || conflicts != workers-1 {
			t.Fatalf("expected 1 winner and %d conflicts, got %d winners and %d conflicts", workers-1, winners, conflicts)
		}
	})

	t.Run("PutValidatesSizeAndChecksum", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()
		data := []byte("Synthetische-Pruefdaten-12345")
		sum := sha256Hex(data)

		// Declared size larger than stream.
		kShort := "media/" + projA + "/" + mediaID(10)
		if _, err := store.Put(ctx, kShort, bytes.NewReader(data), storage.PutOptions{
			Size: int64(len(data) + 5), ContentType: "text/plain", SHA256: sum, IfNotExists: true,
		}); !errors.Is(err, storage.ErrSizeMismatch) {
			t.Fatalf("short stream: expected ErrSizeMismatch, got %v", err)
		}
		if _, err := store.Stat(ctx, kShort); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("failed short Put left object behind: %v", err)
		}

		// Declared size smaller than stream.
		kLong := "media/" + projA + "/" + mediaID(11)
		if _, err := store.Put(ctx, kLong, bytes.NewReader(data), storage.PutOptions{
			Size: int64(len(data) - 5), ContentType: "text/plain", SHA256: sum, IfNotExists: true,
		}); !errors.Is(err, storage.ErrSizeMismatch) {
			t.Fatalf("long stream: expected ErrSizeMismatch, got %v", err)
		}
		if _, err := store.Stat(ctx, kLong); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("failed long Put left object behind: %v", err)
		}

		// Wrong SHA-256.
		kBadSum := "media/" + projA + "/" + mediaID(12)
		if _, err := store.Put(ctx, kBadSum, bytes.NewReader(data), storage.PutOptions{
			Size: int64(len(data)), ContentType: "text/plain", SHA256: sha256Hex([]byte("anders")), IfNotExists: true,
		}); !errors.Is(err, storage.ErrChecksumMismatch) {
			t.Fatalf("wrong checksum: expected ErrChecksumMismatch, got %v", err)
		}
		if _, err := store.Stat(ctx, kBadSum); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("failed checksum Put left object behind: %v", err)
		}
	})

	t.Run("OpenRange", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()
		data := []byte("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")
		key := "media/" + projA + "/" + mediaID(20)
		if _, err := store.Put(ctx, key, bytes.NewReader(data), storage.PutOptions{
			Size: int64(len(data)), ContentType: "application/pdf", SHA256: sha256Hex(data), IfNotExists: true,
		}); err != nil {
			t.Fatal(err)
		}

		for _, tc := range []struct {
			name    string
			rng     storage.ByteRange
			want    string
			wantErr error
		}{
			{"start", storage.ByteRange{Start: 0, End: 9}, "0123456789", nil},
			{"middle", storage.ByteRange{Start: 10, End: 15}, "ABCDEF", nil},
			{"singleByte", storage.ByteRange{Start: 35, End: 35}, "Z", nil},
			{"openEnded", storage.ByteRange{Start: 52, End: -1}, "qrstuvwxyz", nil},
			{"clampPastEnd", storage.ByteRange{Start: 56, End: 999}, "uvwxyz", nil},
			{"negativeStart", storage.ByteRange{Start: -1, End: 5}, "", storage.ErrInvalidRange},
			{"endBeforeStart", storage.ByteRange{Start: 10, End: 5}, "", storage.ErrInvalidRange},
			{"startAtEOF", storage.ByteRange{Start: int64(len(data)), End: -1}, "", storage.ErrInvalidRange},
			{"startPastEOF", storage.ByteRange{Start: int64(len(data) + 10), End: int64(len(data) + 20)}, "", storage.ErrInvalidRange},
		} {
			t.Run(tc.name, func(t *testing.T) {
				stream, err := store.OpenRange(ctx, key, tc.rng)
				if tc.wantErr != nil {
					if !errors.Is(err, tc.wantErr) {
						t.Fatalf("expected %v, got %v", tc.wantErr, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("OpenRange failed: %v", err)
				}
				defer stream.Body.Close()
				got, err := io.ReadAll(stream.Body)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tc.want || stream.TotalSize != int64(len(data)) ||
					stream.RangeStart != tc.rng.Start || stream.RangeLength != int64(len(tc.want)) {
					t.Fatalf("got %q (meta=%+v), want %q", string(got), stream, tc.want)
				}
			})
		}
	})

	t.Run("DeleteIdempotencyAndMissing", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()
		key := "media/" + projA + "/" + mediaID(30)

		if _, err := store.Stat(ctx, key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("expected ErrNotFound on missing Stat, got %v", err)
		}
		if _, err := store.Open(ctx, key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("expected ErrNotFound on missing Open, got %v", err)
		}
		if _, err := store.OpenRange(ctx, key, storage.ByteRange{Start: 0, End: 0}); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("expected ErrNotFound on missing OpenRange, got %v", err)
		}
		if err := store.Delete(ctx, key); err != nil {
			t.Fatalf("Delete of nonexistent key must be idempotent (nil), got %v", err)
		}

		data := []byte("Loeschbares-Testobjekt")
		if _, err := store.Put(ctx, key, bytes.NewReader(data), storage.PutOptions{
			Size: int64(len(data)), ContentType: "text/plain", SHA256: sha256Hex(data), IfNotExists: true,
		}); err != nil {
			t.Fatal(err)
		}
		if err := store.Delete(ctx, key); err != nil {
			t.Fatalf("first Delete failed: %v", err)
		}
		if err := store.Delete(ctx, key); err != nil {
			t.Fatalf("second Delete must be idempotent, got: %v", err)
		}
		if _, err := store.Stat(ctx, key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("deleted key still visible: %v", err)
		}
	})

	t.Run("ListPrefixPaginationAndProjectIsolation", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()

		empty, err := store.ListPrefix(ctx, storage.ListOptions{Prefix: "media/" + projA + "/"})
		if err != nil || len(empty.Objects) != 0 || empty.Truncated {
			t.Fatalf("empty ListPrefix unexpected: %+v (%v)", empty, err)
		}

		data := []byte("x")
		sum := sha256Hex(data)
		wantA := []string{
			"media/" + projA + "/" + mediaID(40),
			"media/" + projA + "/" + mediaID(41),
			"media/" + projA + "/" + mediaID(42),
		}
		keyB := "media/" + projB + "/" + mediaID(43)
		for _, k := range append(append([]string{}, wantA...), keyB) {
			if _, err := store.Put(ctx, k, bytes.NewReader(data), storage.PutOptions{
				Size: 1, ContentType: "text/plain", SHA256: sum, IfNotExists: true,
			}); err != nil {
				t.Fatal(err)
			}
		}

		var collected []string
		after := ""
		for {
			page, err := store.ListPrefix(ctx, storage.ListOptions{
				Prefix: "media/" + projA + "/", AfterKey: after, MaxKeys: 2,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, obj := range page.Objects {
				collected = append(collected, obj.Key)
			}
			if !page.Truncated {
				break
			}
			after = page.NextCursor
		}
		if len(collected) != len(wantA) {
			t.Fatalf("got %v, want %v", collected, wantA)
		}
		for i := range wantA {
			if collected[i] != wantA[i] {
				t.Fatalf("index %d: got %q, want %q", i, collected[i], wantA[i])
			}
		}
	})

	t.Run("InvalidKeysRejected", func(t *testing.T) {
		store := newStore(t)
		ctx := t.Context()
		badKeys := []string{
			"", "/", "/media/a/b", "media/a/b/", "media/../etc/passwd",
			"media/a/..", "media/a/.", "media\\a\\b", "media/a/b\x00c",
			"etc/passwd/foo", "media/onlyone", "media/UPPER/file",
			"media/" + projA + "/.tmp-123",
		}
		data := []byte("x")
		sum := sha256Hex(data)
		for _, key := range badKeys {
			if _, err := store.Put(ctx, key, bytes.NewReader(data), storage.PutOptions{
				Size: 1, ContentType: "text/plain", SHA256: sum, IfNotExists: true,
			}); !errors.Is(err, storage.ErrInvalidKey) {
				t.Fatalf("Put(%q): expected ErrInvalidKey, got %v", key, err)
			}
			if _, err := store.Stat(ctx, key); !errors.Is(err, storage.ErrInvalidKey) {
				t.Fatalf("Stat(%q): expected ErrInvalidKey, got %v", key, err)
			}
			if _, err := store.Open(ctx, key); !errors.Is(err, storage.ErrInvalidKey) {
				t.Fatalf("Open(%q): expected ErrInvalidKey, got %v", key, err)
			}
			if err := store.Delete(ctx, key); !errors.Is(err, storage.ErrInvalidKey) {
				t.Fatalf("Delete(%q): expected ErrInvalidKey, got %v", key, err)
			}
		}
	})

	t.Run("ContextCancellation", func(t *testing.T) {
		store := newStore(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		key := "media/" + projA + "/" + mediaID(50)
		data := []byte("abgebrochen")
		if _, err := store.Put(ctx, key, bytes.NewReader(data), storage.PutOptions{
			Size: int64(len(data)), ContentType: "text/plain", SHA256: sha256Hex(data), IfNotExists: true,
		}); !errors.Is(err, storage.ErrCanceled) {
			t.Fatalf("expected ErrCanceled on canceled Put, got %v", err)
		}
		if _, err := store.Stat(t.Context(), key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("canceled Put must not leave object behind: %v", err)
		}

		// Mid-stream cancellation during Put.
		midCtx, midCancel := context.WithCancel(t.Context())
		pr, pw := io.Pipe()
		go func() {
			_, _ = pw.Write(bytes.Repeat([]byte("a"), 64*1024))
			midCancel()
			_ = pw.CloseWithError(context.Canceled)
		}()
		if _, err := store.Put(midCtx, key, pr, storage.PutOptions{
			Size: 512 * 1024, ContentType: "application/pdf", SHA256: sha256Hex(data), IfNotExists: true,
		}); !errors.Is(err, storage.ErrCanceled) {
			t.Fatalf("expected ErrCanceled on mid-stream cancel, got %v", err)
		}
		if _, err := store.Stat(t.Context(), key); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("mid-stream canceled Put left object behind: %v", err)
		}
	})
}
