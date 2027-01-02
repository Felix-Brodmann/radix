package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/storage"
)

func TestStorageSwitchGuardAndOpenJournalProtection(t *testing.T) {
	ctx := t.Context()
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()

	store, err := database.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	actor, err := store.LocalActor(ctx)
	if err != nil {
		t.Fatal(err)
	}
	proj, err := store.CreateProject(ctx, actor, "01939cc9-0800-7000-8000-000000000801", database.ProjectSeed{Name: "Guard-Test"})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Fresh empty DB binds cleanly to local and persists storage-identity.json.
	blobs, err := openBlobStore(ctx, dir, store, Config{StorageBackend: StorageBackendLocal}, nil)
	if err != nil {
		t.Fatalf("fresh local openBlobStore failed: %v", err)
	}
	// Put a real media object + SQLite row.
	mediaID := "01939cc9-0800-7000-8000-000000000802"
	key := "media/" + proj.ProjectID + "/" + mediaID
	payload := []byte("Synthetisches-Bestandsobjekt")
	sum := sha256.Sum256(payload)
	sumHex := hex.EncodeToString(sum[:])
	if _, err := blobs.Put(ctx, key, bytes.NewReader(payload), storage.PutOptions{
		Size: int64(len(payload)), ContentType: "text/plain", SHA256: sumHex, IfNotExists: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		return q.InsertMedia(txCtx, schemagen.InsertMediaParams{
			ProjectID: proj.ProjectID, ID: mediaID, OriginalFilename: "bestand.txt",
			MimeType: "text/plain", ByteSize: sql.NullInt64{Int64: int64(len(payload)), Valid: true},
			Checksum: sql.NullString{String: sumHex, Valid: true}, StoragePath: key,
			State: "available", Origin: "upload", CreatedAt: 1,
		})
	}); err != nil {
		t.Fatal(err)
	}
	_ = blobs.Close()

	// 2. Switching backend when storage-identity.json exists is rejected.
	err = verifyStorageIdentity(ctx, dir, store, nil, StorageBackendS3, "s3:other")
	if err == nil || !strings.Contains(err.Error(), "Storage-Backend-Wechsel") {
		t.Fatalf("expected backend switch rejection, got: %v", err)
	}

	// 3. Re-binding without storage-identity.json succeeds when sampled objects exist in store.
	if err := dir.Remove(storageIdentityFile); err != nil {
		t.Fatal(err)
	}
	blobs2, err := openBlobStore(ctx, dir, store, Config{StorageBackend: StorageBackendLocal}, nil)
	if err != nil {
		t.Fatalf("re-binding with intact existing media failed: %v", err)
	}
	_ = blobs2.Close()

	// 4. Re-binding without storage-identity.json MUST FAIL if sampled object is missing (no silent empty fallback!).
	if err := dir.Remove(storageIdentityFile); err != nil {
		t.Fatal(err)
	}
	localForDelete, err := storage.OpenLocalFS(dir, "blobs")
	if err != nil {
		t.Fatal(err)
	}
	_ = localForDelete.Delete(ctx, key)
	_ = localForDelete.Close()

	if _, err := openBlobStore(ctx, dir, store, Config{StorageBackend: StorageBackendLocal}, nil); err == nil || !strings.Contains(err.Error(), "fehlen im konfigurierten") {
		t.Fatalf("expected missing media sample to block silent binding, got: %v", err)
	}

	// 5. F-08: Open file_journal without storage-identity.json MUST block binding on BOTH local and s3!
	if err := store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		if err := q.RemoveMedia(txCtx, schemagen.RemoveMediaParams{ProjectID: proj.ProjectID, ID: mediaID}); err != nil {
			return err
		}
		return q.InsertFileJournal(txCtx, schemagen.InsertFileJournalParams{
			ID: "01939cc9-0800-7000-8000-000000000809", ProjectID: proj.ProjectID,
			Op: "delete_prefix", Scope: "media", ObjectKey: "media/" + proj.ProjectID + "/",
			State: "delete_pending", Attempts: 0, CreatedAt: 1, UpdatedAt: 1,
		})
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := openBlobStore(ctx, dir, store, Config{StorageBackend: StorageBackendLocal}, nil); err == nil || !strings.Contains(err.Error(), "Offene Dateijournal-Einträge") {
		t.Fatalf("F-08: expected open file_journal without identity to block local binding, got: %v", err)
	}
}
