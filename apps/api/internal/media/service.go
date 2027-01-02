package media

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/storage"
)

const (
	publishLeaseDuration = 5 * time.Minute
	recoveryBatchSize    = 100
	workerPollInterval   = 5 * time.Second
)

// PublishHooks provides deterministic injection points for fault and crash testing.
// All fields are nil in production.
type PublishHooks struct {
	AfterJournalReserve func(ctx context.Context, journalID, objectKey string) error
	AfterBlobPut        func(ctx context.Context, journalID, objectKey string) error
	AfterCommit         func(ctx context.Context, journalID, objectKey string, result database.WriteResult) error
}

// PublishInput carries validated upload metadata and the open spooled file into Phase 1–3.
type PublishInput struct {
	ProjectID        string
	ActorID          string
	OperationID      string
	ExpectedRevision int64
	Route            string
	OriginalFilename string
	Title            *string
	RightsNote       *string
	Metadata         FileMetadata
	Spool            *SpoolFile
}

// CanonicalUploadPayload is hashed into the Operation-Id replay digest (never raw multipart bytes).
type CanonicalUploadPayload struct {
	OriginalFilename string  `json:"originalFilename"`
	MIMEType         string  `json:"mimeType"`
	ByteSize         int64   `json:"byteSize"`
	SHA256           string  `json:"sha256"`
	Title            *string `json:"title,omitempty"`
	RightsNote       *string `json:"rightsNote,omitempty"`
}

// LeaseManager tracks backup delete leases and active in-process upload leases.
type LeaseManager struct {
	mu             sync.RWMutex
	activeUploads  map[string]struct{} // journalID -> active in this process
	keyLeases      map[string]int      // objectKey -> refcount
	prefixLeases   map[string]int      // prefix -> refcount
	globalLeases   int
	onLeaseRelease func()
}

func newLeaseManager(onRelease func()) *LeaseManager {
	return &LeaseManager{
		activeUploads:  make(map[string]struct{}),
		keyLeases:      make(map[string]int),
		prefixLeases:   make(map[string]int),
		onLeaseRelease: onRelease,
	}
}

func (l *LeaseManager) beginUpload(journalID string) func() {
	l.mu.Lock()
	l.activeUploads[journalID] = struct{}{}
	l.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			delete(l.activeUploads, journalID)
			l.mu.Unlock()
		})
	}
}

func (l *LeaseManager) isUploadActive(journalID string) bool {
	l.mu.RLock()
	_, ok := l.activeUploads[journalID]
	l.mu.RUnlock()
	return ok
}

// AcquireDeleteLease protects specific object keys from physical deletion during backup.
func (l *LeaseManager) AcquireDeleteLease(keys []string) func() {
	l.mu.Lock()
	for _, k := range keys {
		l.keyLeases[k]++
	}
	l.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			for _, k := range keys {
				if l.keyLeases[k] <= 1 {
					delete(l.keyLeases, k)
				} else {
					l.keyLeases[k]--
				}
			}
			l.mu.Unlock()
			if l.onLeaseRelease != nil {
				l.onLeaseRelease()
			}
		})
	}
}

// AcquirePrefixDeleteLease protects all objects under prefix (e.g. "media/<project-id>/") during backup.
func (l *LeaseManager) AcquirePrefixDeleteLease(prefix string) func() {
	l.mu.Lock()
	l.prefixLeases[prefix]++
	l.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			if l.prefixLeases[prefix] <= 1 {
				delete(l.prefixLeases, prefix)
			} else {
				l.prefixLeases[prefix]--
			}
			l.mu.Unlock()
			if l.onLeaseRelease != nil {
				l.onLeaseRelease()
			}
		})
	}
}

// AcquireGlobalBackupLease defers all physical storage deletions until released.
func (l *LeaseManager) AcquireGlobalBackupLease() func() {
	l.mu.Lock()
	l.globalLeases++
	l.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			if l.globalLeases > 0 {
				l.globalLeases--
			}
			l.mu.Unlock()
			if l.onLeaseRelease != nil {
				l.onLeaseRelease()
			}
		})
	}
}

// IsDeleteProtected reports whether key or prefix is protected by any active backup delete lease.
func (l *LeaseManager) IsDeleteProtected(keyOrPrefix string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.globalLeases > 0 {
		return true
	}
	if l.keyLeases[keyOrPrefix] > 0 {
		return true
	}
	for prefix := range l.prefixLeases {
		if strings.HasPrefix(keyOrPrefix, prefix) || strings.HasPrefix(prefix, keyOrPrefix) {
			return true
		}
	}
	if strings.HasSuffix(keyOrPrefix, "/") {
		for k := range l.keyLeases {
			if strings.HasPrefix(k, keyOrPrefix) {
				return true
			}
		}
	}
	return false
}

// Service coordinates SQLite metadata, BlobStore persistence, upload spools, and file_journal recovery.
type Service struct {
	store  *database.Store
	blobs  storage.BlobStore
	spool  *Spool
	leases *LeaseManager
	logger *slog.Logger
	hooks  PublishHooks

	wake   chan struct{}
	stopCh chan struct{}
	doneCh chan struct{}
	once   sync.Once
}

// NewService constructs a productive media service for the given database store, BlobStore, and Spool.
func NewService(store *database.Store, blobs storage.BlobStore, spool *Spool, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	svc := &Service{
		store:  store,
		blobs:  blobs,
		spool:  spool,
		logger: logger,
		wake:   make(chan struct{}, 1),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
	svc.leases = newLeaseManager(svc.Wake)
	return svc
}

// SetHooks installs deterministic test/crash hooks.
func (s *Service) SetHooks(hooks PublishHooks) { s.hooks = hooks }

// BlobStore returns the active provider-neutral BlobStore.
func (s *Service) BlobStore() storage.BlobStore { return s.blobs }

// Spool returns the active bounded upload spool.
func (s *Service) Spool() *Spool { return s.spool }

// Leases returns the backup/upload lease manager.
func (s *Service) Leases() *LeaseManager { return s.leases }

// StartupRecover cleans leftover temp files and processes abandoned journal entries
// before the HTTP listener begins accepting traffic (ADR 0014 §4).
func (s *Service) StartupRecover(ctx context.Context) error {
	if s.spool != nil {
		if _, err := s.spool.Purge(); err != nil {
			s.logger.Warn("Temp-Spool-Bereinigung mit Hinweis", "fehler", redactError(err))
		}
	}
	if local, ok := s.blobs.(*storage.LocalFSAdapter); ok {
		if _, err := local.PurgeTempFiles(); err != nil {
			s.logger.Warn("Storage-Temp-Bereinigung mit Hinweis", "fehler", redactError(err))
		}
	}
	return s.Recover(ctx, true)
}

// StartWorker launches the background journal worker until Stop or ctx cancellation.
func (s *Service) StartWorker(ctx context.Context) {
	go func() {
		defer close(s.doneCh)
		ticker := time.NewTicker(workerPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.stopCh:
				return
			case <-s.wake:
				_ = s.Recover(ctx, false)
			case <-ticker.C:
				_ = s.Recover(ctx, false)
			}
		}
	}()
}

// Stop terminates the background worker cleanly if it was started.
func (s *Service) Stop() {
	s.once.Do(func() {
		close(s.stopCh)
	})
}

// WaitWorker waits for the background worker goroutine to exit.
func (s *Service) WaitWorker() {
	<-s.doneCh
}

// Wake notifies the background worker to process pending journal work promptly.
func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Publish executes ADR 0014's two-stage media publication without holding SQLite write locks
// during BlobStore I/O:
//   - Phase 1: short SQLite write tx checks auth/replay/revision and inserts file_journal('writing')
//   - Phase 2: BlobStore.Put outside any DB tx
//   - Phase 3: short WithProjectWrite tx re-checks auth/replay/revision, inserts media('available'),
//     updates revision + audit + file_journal('done').
func (s *Service) Publish(ctx context.Context, in PublishInput) (database.WriteResult, error) {
	if in.Spool == nil || in.Spool.File == nil {
		return database.WriteResult{}, database.ErrInvalidCommand
	}
	expectedRev := in.ExpectedRevision
	cmd := database.WriteCommand{
		ProjectID:        in.ProjectID,
		ActorID:          in.ActorID,
		MinimumRole:      database.Editor,
		ExpectedRevision: &expectedRev,
		OperationID:      in.OperationID,
		Action:           "uploadMedia",
		Request: database.CommandRequest{
			Method: "POST",
			Route:  in.Route,
			Payload: CanonicalUploadPayload{
				OriginalFilename: in.OriginalFilename,
				MIMEType:         in.Metadata.MIMEType,
				ByteSize:         in.Metadata.ByteSize,
				SHA256:           in.Metadata.SHA256,
				Title:            in.Title,
				RightsNote:       in.RightsNote,
			},
		},
	}

	mediaUUID, err := uuid.NewV7()
	if err != nil {
		return database.WriteResult{}, err
	}
	journalUUID, err := uuid.NewV7()
	if err != nil {
		return database.WriteResult{}, err
	}
	mediaID := mediaUUID.String()
	journalID := journalUUID.String()
	objectKey := "media/" + in.ProjectID + "/" + mediaID

	// Register in-process upload lease before committing the Phase-1 journal reservation so
	// concurrent background recovery cannot race this upload.
	endUpload := s.leases.beginUpload(journalID)
	defer endUpload()

	// Phase 1: short reservation transaction (auth + replay + revision + journal insert).
	now := time.Now().UnixMilli()
	leaseUntil := now + publishLeaseDuration.Milliseconds()
	replayedResult, replayed, err := s.store.ReserveMediaPublish(ctx, cmd, func(txCtx context.Context, q *schemagen.Queries, _ database.Snapshot) error {
		return q.InsertFileJournal(txCtx, schemagen.InsertFileJournalParams{
			ID:             journalID,
			ProjectID:      in.ProjectID,
			Op:             "publish",
			Scope:          "media",
			ObjectKey:      objectKey,
			MediaID:        nullString(mediaID),
			OperationID:    nullString(in.OperationID),
			ExpectedSha256: nullString(in.Metadata.SHA256),
			ExpectedBytes:  sql.NullInt64{Int64: in.Metadata.ByteSize, Valid: true},
			State:          "writing",
			Attempts:       0,
			LeaseUntil:     sql.NullInt64{Int64: leaseUntil, Valid: true},
			CreatedAt:      now,
			UpdatedAt:      now,
		})
	})
	if err != nil {
		return database.WriteResult{}, err
	}
	if replayed {
		return replayedResult, nil
	}

	if s.hooks.AfterJournalReserve != nil {
		if err := s.hooks.AfterJournalReserve(ctx, journalID, objectKey); err != nil {
			s.cleanupFailedPublish(journalID, objectKey, err)
			return database.WriteResult{}, err
		}
	}

	// Phase 2: stream from local spool to BlobStore completely outside any SQLite transaction.
	if _, err := in.Spool.File.Seek(0, io.SeekStart); err != nil {
		s.cleanupFailedPublish(journalID, objectKey, err)
		return database.WriteResult{}, err
	}
	if _, err := s.blobs.Put(ctx, objectKey, in.Spool.File, storage.PutOptions{
		Size:        in.Metadata.ByteSize,
		ContentType: in.Metadata.MIMEType,
		SHA256:      in.Metadata.SHA256,
		IfNotExists: true,
	}); err != nil {
		s.logger.Warn("BlobStore-Upload fehlgeschlagen", "journal_id", journalID, "media_id", mediaID, "fehler", redactError(err))
		s.cleanupFailedPublish(journalID, objectKey, err)
		return database.WriteResult{}, err
	}

	if s.hooks.AfterBlobPut != nil {
		if err := s.hooks.AfterBlobPut(ctx, journalID, objectKey); err != nil {
			s.cleanupFailedPublish(journalID, objectKey, err)
			return database.WriteResult{}, err
		}
	}

	// Phase 3: final authoritative SQLite commit (auth + replay + revision + media + audit + journal done).
	committed := false
	result, err := s.store.WithProjectWrite(ctx, cmd, func(txCtx context.Context, q *schemagen.Queries, _ database.Snapshot) (database.Change, error) {
		commitNow := time.Now().UnixMilli()
		if err := q.InsertMedia(txCtx, schemagen.InsertMediaParams{
			ProjectID:        in.ProjectID,
			ID:               mediaID,
			OriginalFilename: in.OriginalFilename,
			Title:            nullStringPtr(in.Title),
			MimeType:         in.Metadata.MIMEType,
			ByteSize:         sql.NullInt64{Int64: in.Metadata.ByteSize, Valid: true},
			Checksum:         nullString(in.Metadata.SHA256),
			RightsNote:       nullStringPtr(in.RightsNote),
			StoragePath:      objectKey,
			State:            "available",
			Origin:           "upload",
			Width:            nullIntPtr(in.Metadata.Width),
			Height:           nullIntPtr(in.Metadata.Height),
			PageCount:        nullIntPtr(in.Metadata.PageCount),
			VerifiedAt:       sql.NullInt64{Int64: commitNow, Valid: true},
			CreatedAt:        commitNow,
		}); err != nil {
			return database.Change{}, err
		}
		if err := q.MarkFileJournalDone(txCtx, schemagen.MarkFileJournalDoneParams{
			UpdatedAt: commitNow,
			ID:        journalID,
		}); err != nil {
			return database.Change{}, err
		}
		committed = true
		return database.Change{
			Created:  []database.CreatedRef{{ObjectRef: database.ObjectRef{Kind: "media", ID: mediaID}}},
			Affected: []database.ObjectRef{{Kind: "media", ID: mediaID}},
			Location: in.Route + "/" + mediaID,
		}, nil
	})
	if err != nil {
		s.cleanupFailedPublish(journalID, objectKey, err)
		return database.WriteResult{}, err
	}

	// If a concurrent identical Operation-Id upload won Phase 3 first, WithProjectWrite returned
	// that winning receipt without running our callback. Clean up our unused orphan object!
	if !committed {
		s.cleanupFailedPublish(journalID, objectKey, nil)
		return result, nil
	}

	if s.hooks.AfterCommit != nil {
		if err := s.hooks.AfterCommit(ctx, journalID, objectKey, result); err != nil {
			return result, err
		}
	}
	return result, nil
}

// ScheduleDeleteObject inserts a durable delete_pending journal entry inside the caller's
// SQLite write transaction (used by DELETE /media/{mediaId}).
func ScheduleDeleteObject(ctx context.Context, q *schemagen.Queries, projectID, mediaID, objectKey string, now int64) (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	journalID := id.String()
	err = q.InsertFileJournal(ctx, schemagen.InsertFileJournalParams{
		ID:        journalID,
		ProjectID: projectID,
		Op:        "delete_object",
		Scope:     "media",
		ObjectKey: objectKey,
		MediaID:   nullString(mediaID),
		State:     "delete_pending",
		Attempts:  0,
		CreatedAt: now,
		UpdatedAt: now,
	})
	return journalID, err
}

// DrainJournalEntry synchronously attempts to execute a single pending journal entry right
// after commit; any failure leaves it safely in the journal for retry by the background worker.
func (s *Service) DrainJournalEntry(ctx context.Context, journalID string) {
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	var entry schemagen.FileJournal
	err := s.store.WithRead(cleanCtx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		entry, rerr = q.GetFileJournal(txCtx, journalID)
		return rerr
	})
	if err != nil {
		s.Wake()
		return
	}
	if _, err := s.processEntry(cleanCtx, entry, false); err != nil {
		s.Wake()
	}
}

// DrainProjectDeletes synchronously attempts to process delete_pending entries for a deleted project.
func (s *Service) DrainProjectDeletes(ctx context.Context, projectID string) {
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	var entries []schemagen.FileJournal
	err := s.store.WithRead(cleanCtx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		entries, rerr = q.ListProjectPendingDeletes(txCtx, projectID)
		return rerr
	})
	if err != nil {
		s.Wake()
		return
	}
	for _, entry := range entries {
		if _, err := s.processEntry(cleanCtx, entry, false); err != nil {
			s.Wake()
		}
	}
}

// Recover scans pending file_journal entries with keyset pagination and advances them
// idempotently according to ADR 0014's Golden Recovery Rule. When startup is true, all
// 'writing' entries are treated as abandoned (safe because radix.lock guarantees no prior
// process is alive). Cursor pagination guarantees bounded termination without spinning on
// lease-protected or backoff-deferred entries and prevents starvation past batch 1.
func (s *Service) Recover(ctx context.Context, startup bool) error {
	var firstErr error
	var afterCreatedAt int64
	afterID := ""
	for {
		var entries []schemagen.FileJournal
		err := s.store.WithRead(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
			var rerr error
			entries, rerr = q.ListPendingFileJournal(txCtx, schemagen.ListPendingFileJournalParams{
				AfterID:        afterID,
				AfterCreatedAt: afterCreatedAt,
				PageSize:       recoveryBatchSize,
			})
			return rerr
		})
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return firstErr
		}
		now := time.Now().UnixMilli()
		for _, entry := range entries {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			afterCreatedAt = entry.CreatedAt
			afterID = entry.ID
			if !startup && entry.LeaseUntil.Valid && entry.LeaseUntil.Int64 > now {
				continue
			}
			if _, err := s.processEntry(ctx, entry, startup); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		if len(entries) < recoveryBatchSize {
			return firstErr
		}
	}
}

func (s *Service) cleanupFailedPublish(journalID, objectKey string, cause error) {
	cleanCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Transition to cleanup_pending first so even a crash during cleanup leaves a durable marker.
	now := time.Now().UnixMilli()
	_ = s.store.WithWrite(cleanCtx, func(txCtx context.Context, q *schemagen.Queries) error {
		return q.MarkFileJournalState(txCtx, schemagen.MarkFileJournalStateParams{
			State:      "cleanup_pending",
			Attempts:   0,
			LastError:  nullString(redactError(cause)),
			LeaseUntil: sql.NullInt64{},
			UpdatedAt:  now,
			ID:         journalID,
		})
	})

	// Golden Recovery Rule: never delete an object if SQLite references it in media.
	exists, err := s.mediaExists(cleanCtx, objectKey)
	if err != nil {
		s.Wake()
		return
	}
	if exists {
		_ = s.markDone(cleanCtx, journalID)
		return
	}
	if s.leases.IsDeleteProtected(objectKey) {
		s.Wake()
		return
	}
	if err := s.blobs.Delete(cleanCtx, objectKey); err != nil {
		s.recordFailure(cleanCtx, journalID, "cleanup_pending", 1, err)
		s.Wake()
		return
	}
	_ = s.markDone(cleanCtx, journalID)
}

func (s *Service) processEntry(ctx context.Context, entry schemagen.FileJournal, startup bool) (bool, error) {
	switch entry.Op {
	case "publish":
		return s.recoverPublish(ctx, entry, startup)
	case "delete_object":
		return s.processDeleteObject(ctx, entry)
	case "delete_prefix":
		return s.processDeletePrefix(ctx, entry)
	default:
		return false, nil
	}
}

func (s *Service) recoverPublish(ctx context.Context, entry schemagen.FileJournal, startup bool) (bool, error) {
	// Never clean up an upload actively running inside this process.
	if s.leases.isUploadActive(entry.ID) {
		return false, nil
	}
	now := time.Now().UnixMilli()
	if entry.State == "writing" && !startup && entry.LeaseUntil.Valid && entry.LeaseUntil.Int64 > now {
		return false, nil
	}

	// Golden Recovery Rule (ADR 0014 §4): check SQLite media table before touching storage!
	exists, err := s.mediaExists(ctx, entry.ObjectKey)
	if err != nil {
		return false, err
	}
	if exists {
		// Commit already succeeded: preserve the object and finalize the journal entry.
		return true, s.markDone(ctx, entry.ID)
	}
	if s.leases.IsDeleteProtected(entry.ObjectKey) {
		return false, nil
	}
	if err := s.blobs.Delete(ctx, entry.ObjectKey); err != nil {
		s.recordFailure(ctx, entry.ID, "cleanup_pending", entry.Attempts+1, err)
		return false, err
	}
	return true, s.markDone(ctx, entry.ID)
}

func (s *Service) processDeleteObject(ctx context.Context, entry schemagen.FileJournal) (bool, error) {
	if s.leases.IsDeleteProtected(entry.ObjectKey) {
		return false, nil
	}
	// Defense in depth: never delete an object still referenced by media.
	exists, err := s.mediaExists(ctx, entry.ObjectKey)
	if err != nil {
		return false, err
	}
	if exists {
		s.logger.Warn("Löschauftrag übersprungen: Objekt noch referenziert", "journal_id", entry.ID)
		return false, nil
	}
	if err := s.blobs.Delete(ctx, entry.ObjectKey); err != nil {
		s.recordFailure(ctx, entry.ID, "delete_pending", entry.Attempts+1, err)
		return false, err
	}
	return true, s.markDone(ctx, entry.ID)
}

func (s *Service) processDeletePrefix(ctx context.Context, entry schemagen.FileJournal) (bool, error) {
	// Strictly validate that the prefix matches exactly one canonical project directory
	// belonging to entry.ProjectID.
	_, prefixProject, err := storage.ValidateProjectPrefix(entry.ObjectKey)
	if err != nil || prefixProject != entry.ProjectID {
		s.logger.Error("Ungültiges Löschpräfix im Dateijournal abgewiesen", "journal_id", entry.ID)
		return false, storage.ErrInvalidKey
	}
	if s.leases.IsDeleteProtected(entry.ObjectKey) {
		return false, nil
	}
	// Defense in depth: never wipe storage for a project that still exists in SQLite.
	projectAlive, err := s.projectExists(ctx, entry.ProjectID)
	if err != nil {
		return false, err
	}
	if projectAlive {
		s.logger.Warn("Präfixlöschung übersprungen: Projekt existiert noch", "journal_id", entry.ID)
		return false, nil
	}

	deletedAny := false
	for {
		page, err := s.blobs.ListPrefix(ctx, storage.ListOptions{
			Prefix:  entry.ObjectKey,
			MaxKeys: 200,
		})
		if err != nil {
			s.recordFailure(ctx, entry.ID, "delete_pending", entry.Attempts+1, err)
			return deletedAny, err
		}
		if len(page.Objects) == 0 {
			return true, s.markDone(ctx, entry.ID)
		}
		for _, obj := range page.Objects {
			if !strings.HasPrefix(obj.Key, entry.ObjectKey) {
				return deletedAny, storage.ErrInvalidKey
			}
			if s.leases.IsDeleteProtected(obj.Key) {
				return deletedAny, nil
			}
			if err := s.blobs.Delete(ctx, obj.Key); err != nil {
				s.recordFailure(ctx, entry.ID, "delete_pending", entry.Attempts+1, err)
				return deletedAny, err
			}
			deletedAny = true
		}
	}
}

func (s *Service) mediaExists(ctx context.Context, storagePath string) (bool, error) {
	var exists bool
	err := s.store.WithRead(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		exists, rerr = q.MediaExistsByStoragePath(txCtx, storagePath)
		return rerr
	})
	return exists, err
}

func (s *Service) projectExists(ctx context.Context, projectID string) (bool, error) {
	var exists bool
	err := s.store.WithRead(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		var rerr error
		exists, rerr = q.ProjectExistsByID(txCtx, projectID)
		return rerr
	})
	return exists, err
}

func (s *Service) markDone(ctx context.Context, journalID string) error {
	return s.store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		return q.MarkFileJournalDone(txCtx, schemagen.MarkFileJournalDoneParams{
			UpdatedAt: time.Now().UnixMilli(),
			ID:        journalID,
		})
	})
}

func (s *Service) recordFailure(ctx context.Context, journalID, state string, nextAttempts int64, cause error) {
	backoff := retryBackoff(nextAttempts)
	now := time.Now().UnixMilli()
	_ = s.store.WithWrite(ctx, func(txCtx context.Context, q *schemagen.Queries) error {
		return q.MarkFileJournalState(txCtx, schemagen.MarkFileJournalStateParams{
			State:      state,
			Attempts:   1,
			LastError:  nullString(redactError(cause)),
			LeaseUntil: sql.NullInt64{Int64: now + backoff.Milliseconds(), Valid: true},
			UpdatedAt:  now,
			ID:         journalID,
		})
	})
}

func retryBackoff(attempt int64) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Second << (attempt - 1) // 1s, 2s, 4s, 8s, 16s, 32s
}

func redactError(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, storage.ErrInvalidKey):
		return "invalid_key"
	case errors.Is(err, storage.ErrNotFound):
		return "not_found"
	case errors.Is(err, storage.ErrAlreadyExists):
		return "already_exists"
	case errors.Is(err, storage.ErrSizeMismatch):
		return "size_mismatch"
	case errors.Is(err, storage.ErrChecksumMismatch):
		return "checksum_mismatch"
	case errors.Is(err, storage.ErrPermission):
		return "permission_denied"
	case errors.Is(err, storage.ErrTransient):
		return "transient_storage_error"
	case errors.Is(err, storage.ErrCanceled), errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "canceled"
	case errors.Is(err, database.ErrPermissionDenied):
		return "permission_denied"
	case errors.Is(err, database.ErrNotFound):
		return "not_found"
	case errors.Is(err, database.ErrOperationReused):
		return "operation_id_reused"
	default:
		var rev *database.RevisionConflict
		if errors.As(err, &rev) {
			return "revision_conflict"
		}
		return "internal_error"
	}
}

func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func nullStringPtr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func nullIntPtr(v *int) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}
