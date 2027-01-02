package storage_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"radix.local/api/internal/storage"
	"radix.local/api/internal/storage/contracttest"
)

func TestLocalFSAdapterContract(t *testing.T) {
	contracttest.Run(t, func(t *testing.T) storage.BlobStore {
		t.Helper()
		adapter, err := storage.OpenLocalFSDir(filepath.Join(t.TempDir(), "blobs"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = adapter.Close() })
		return adapter
	})
}

func TestLocalFSSymlinkTraversalAndPurge(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX symlink fixture")
	}
	base := t.TempDir()
	secret := filepath.Join(base, "secret.txt")
	if err := os.WriteFile(secret, []byte("vertraulich"), 0o600); err != nil {
		t.Fatal(err)
	}
	blobsDir := filepath.Join(base, "blobs")
	adapter, err := storage.OpenLocalFSDir(blobsDir)
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	const proj = "01939cc9-0800-7000-8000-0000000000a1"
	const media = "01939cc9-0800-7000-8000-0000000000f1"
	projDir := filepath.Join(blobsDir, "media", proj)
	if err := os.MkdirAll(projDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Symlink file pointing outside root must be rejected on Stat and Open.
	symKey := "media/" + proj + "/" + media
	if err := os.Symlink(secret, filepath.Join(projDir, media)); err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.Stat(t.Context(), symKey); !errors.Is(err, storage.ErrInvalidKey) {
		t.Fatalf("Stat accepted symlink file: %v", err)
	}
	if _, err := adapter.Open(t.Context(), symKey); !errors.Is(err, storage.ErrInvalidKey) {
		t.Fatalf("Open accepted symlink file: %v", err)
	}
	// ListPrefix must ignore symlinks and leftover .tmp-* files.
	tmpLeftover := filepath.Join(projDir, ".tmp-crashed-123")
	if err := os.WriteFile(tmpLeftover, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	page, err := adapter.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + proj + "/"})
	if err != nil || len(page.Objects) != 0 {
		t.Fatalf("ListPrefix exposed symlink or temp file: %+v (%v)", page, err)
	}

	// PurgeTempFiles cleans up leftover temp files from crashed Put calls.
	purged, err := adapter.PurgeTempFiles()
	if err != nil || purged != 1 {
		t.Fatalf("PurgeTempFiles got (%d, %v), want (1, nil)", purged, err)
	}
	if _, err := os.Stat(tmpLeftover); !os.IsNotExist(err) {
		t.Fatalf("temp file survived purge: %v", err)
	}

	// Symlink as blobs root directory itself must be rejected.
	symRoot := filepath.Join(base, "sym-blobs")
	if err := os.Symlink(blobsDir, symRoot); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.OpenLocalFSDir(symRoot); !errors.Is(err, storage.ErrPermission) {
		t.Fatalf("OpenLocalFSDir accepted symlink root: %v", err)
	}
}

func TestLocalFSOpenDuringDeleteAndPrune(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX unlinked-open-inode semantics")
	}
	blobsDir := filepath.Join(t.TempDir(), "blobs")
	adapter, err := storage.OpenLocalFSDir(blobsDir)
	if err != nil {
		t.Fatal(err)
	}
	defer adapter.Close()

	const proj = "01939cc9-0800-7000-8000-0000000000a2"
	key := "media/" + proj + "/01939cc9-0800-7000-8000-0000000000f2"
	data := bytes.Repeat([]byte("Synthetischer-Download-Stream-"), 512)
	sum := sha256.Sum256(data)
	if _, err := adapter.Put(t.Context(), key, bytes.NewReader(data), storage.PutOptions{
		Size: int64(len(data)), ContentType: "application/pdf", SHA256: hex.EncodeToString(sum[:]), IfNotExists: true,
	}); err != nil {
		t.Fatal(err)
	}

	// Open stream, delete key concurrently, verify open stream still finishes cleanly.
	stream, err := adapter.Open(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.Delete(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(stream.Body)
	_ = stream.Body.Close()
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("active download corrupted during concurrent delete: err=%v len=%d", err, len(got))
	}
	// Empty project directory pruned after last object deleted.
	if _, err := os.Stat(filepath.Join(blobsDir, "media", proj)); !os.IsNotExist(err) {
		t.Fatalf("empty project directory was not pruned: %v", err)
	}
}

func TestValidateProjectPrefix(t *testing.T) {
	const validProj = "01939cc9-0800-7000-8000-0000000000a1"
	if scope, proj, err := storage.ValidateProjectPrefix("media/" + validProj + "/"); err != nil || scope != "media" || proj != validProj {
		t.Fatalf("valid prefix rejected: scope=%q proj=%q err=%v", scope, proj, err)
	}
	for _, bad := range []string{
		"media/", "media/" + validProj, "media/" + validProj + "/sub/",
		"media/not-a-uuid/", "media/../" + validProj + "/", "other/" + validProj + "/",
	} {
		if _, _, err := storage.ValidateProjectPrefix(bad); !errors.Is(err, storage.ErrInvalidKey) {
			t.Fatalf("ValidateProjectPrefix(%q): expected ErrInvalidKey, got %v", bad, err)
		}
	}
}
