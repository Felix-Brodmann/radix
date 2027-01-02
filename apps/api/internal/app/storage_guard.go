package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/storage"
)

const storageIdentityFile = "storage-identity.json"

type storageIdentity struct {
	Version     int    `json:"version"`
	Backend     string `json:"backend"`
	Fingerprint string `json:"fingerprint"`
}

// openBlobStore initializes the configured BlobStore (LocalFS default, or S3 when explicitly
// selected), verifies storage readiness, and guards against unnoticed backend switches or
// silent fallback onto an empty local store when media references already exist.
func openBlobStore(ctx context.Context, directory *os.Root, store *database.Store, config Config) (storage.BlobStore, error) {
	var (
		blobs       storage.BlobStore
		fingerprint string
		err         error
	)

	switch config.StorageBackend {
	case StorageBackendLocal:
		blobs, err = storage.OpenLocalFS(directory, "blobs")
		if err != nil {
			return nil, fmt.Errorf("Lokalen Medienspeicher initialisieren: %w", err)
		}
		fingerprint = "local"
	case StorageBackendS3:
		s3Adapter, serr := storage.OpenS3(ctx, config.S3)
		if serr != nil {
			return nil, fmt.Errorf("S3-Medienspeicher konfigurieren: %w", serr)
		}
		if herr := s3Adapter.CheckHealth(ctx); herr != nil {
			_ = s3Adapter.Close()
			return nil, fmt.Errorf("S3-Medienspeicher nicht bereit: %w", herr)
		}
		blobs = s3Adapter
		fingerprint = config.S3.TargetFingerprint()
	default:
		return nil, fmt.Errorf("unbekanntes Storage-Backend %q", config.StorageBackend)
	}

	if err := verifyStorageIdentity(ctx, directory, store, blobs, config.StorageBackend, fingerprint); err != nil {
		_ = blobs.Close()
		return nil, err
	}
	return blobs, nil
}

func verifyStorageIdentity(ctx context.Context, directory *os.Root, store *database.Store, blobs storage.BlobStore, backend, fingerprint string) error {
	existing, found, err := readStorageIdentity(directory)
	if err != nil {
		return fmt.Errorf("Storage-Identität lesen: %w", err)
	}

	var (
		mediaOrJournalCount int64
		sampleKey           string
		hasSample           bool
	)
	if err := store.WithRead(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		mediaOrJournalCount, rerr = q.CountMediaAndOpenJournal(txCtx)
		if rerr != nil {
			return rerr
		}
		key, serr := q.SampleAvailableMediaKey(txCtx)
		if serr == nil {
			sampleKey = key
			hasSample = true
		} else if !errors.Is(serr, sql.ErrNoRows) {
			return serr
		}
		return nil
	}); err != nil {
		return fmt.Errorf("Medienbestand prüfen: %w", err)
	}

	if found {
		if existing.Backend != backend || existing.Fingerprint != fingerprint {
			return fmt.Errorf(
				"Storage-Backend-Wechsel erkannt (gespeichert: %s, konfiguriert: %s). "+
					"Ein unbemerkter Speicherwechsel ist nicht zulässig; vorhandene Daten erfordern eine explizite Storage-Migration",
				existing.Backend, backend,
			)
		}
		return nil
	}

	// First startup with storage-identity tracking on a pre-existing database:
	// if SQLite already references available media, verify the active store actually holds
	// at least the sampled object so Radix never silently attaches an empty store to existing DB references.
	if hasSample {
		if _, err := blobs.Stat(ctx, sampleKey); errors.Is(err, storage.ErrNotFound) {
			return fmt.Errorf(
				"Vorhandene SQLite-Medienreferenzen fehlen im konfigurierten %s-Speicher (erwarteter Bestand nicht gefunden; eine explizite Migration ist erforderlich)",
				backend,
			)
		} else if err != nil {
			return fmt.Errorf("Medienbestand im %s-Speicher verifizieren: %w", backend, err)
		}
	} else if mediaOrJournalCount > 0 && backend == StorageBackendS3 {
		// Defensive guard when open journal entries exist on an uninitialized S3 binding.
		return fmt.Errorf("Offene Dateijournal-Einträge ohne bestätigte Storage-Identität verhindern automatische Umschaltung auf %s", backend)
	}

	return writeStorageIdentity(directory, storageIdentity{
		Version:     1,
		Backend:     backend,
		Fingerprint: fingerprint,
	})
}

func readStorageIdentity(directory *os.Root) (storageIdentity, bool, error) {
	info, err := directory.Lstat(storageIdentityFile)
	if errors.Is(err, fs.ErrNotExist) {
		return storageIdentity{}, false, nil
	}
	if err != nil {
		return storageIdentity{}, false, err
	}
	if !info.Mode().IsRegular() {
		return storageIdentity{}, false, errors.New("storage-identity.json muss eine reguläre Datei sein")
	}
	f, err := directory.Open(storageIdentityFile)
	if err != nil {
		return storageIdentity{}, false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 4096))
	if err != nil {
		return storageIdentity{}, false, err
	}
	var id storageIdentity
	if err := json.Unmarshal(data, &id); err != nil || id.Version != 1 || id.Backend == "" || id.Fingerprint == "" {
		return storageIdentity{}, false, errors.New("storage-identity.json ist beschädigt")
	}
	return id, true, nil
}

func writeStorageIdentity(directory *os.Root, id storageIdentity) error {
	data, err := json.Marshal(id)
	if err != nil {
		return err
	}
	tmp := ".tmp-storage-identity"
	_ = directory.Remove(tmp)
	f, err := directory.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = directory.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = directory.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = directory.Remove(tmp)
		return err
	}
	if err := directory.Rename(tmp, storageIdentityFile); err != nil {
		_ = directory.Remove(tmp)
		return err
	}
	return nil
}
