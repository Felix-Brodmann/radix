package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"radix.local/api/internal/database/schemagen"
)

const MaxRevision = 1<<53 - 1

type Role uint8

const (
	Viewer Role = iota + 1
	Editor
	Owner
)

type Snapshot struct {
	ProjectID string
	ActorID   string
	Role      Role
	Revision  int64
}

type WriteCommand struct {
	ProjectID        string
	ActorID          string
	MinimumRole      Role
	ExpectedRevision *int64
	OperationID      string
	Action           string
	Request          CommandRequest
}

type txContextKey struct{}

// Callbacks use the bound Queries and the supplied context synchronously.
// Returning an error rolls back every statement. The context also guards nested
// entry to the transaction boundary instead of waiting for the current writer.
func (s *Store) withTx(ctx context.Context, readOnly bool, fn func(context.Context, *schemagen.Queries) error) error {
	if ctx.Value(txContextKey{}) != nil {
		return ErrNested
	}
	pool := s.writer
	if readOnly {
		pool = s.reader
	}
	tx, err := pool.BeginTx(ctx, &sql.TxOptions{ReadOnly: readOnly})
	if err != nil {
		return transactionError(ctx, err)
	}
	defer tx.Rollback()

	derived := context.WithValue(ctx, txContextKey{}, struct{}{})
	if err := fn(derived, schemagen.New(tx)); err != nil {
		return transactionError(ctx, err)
	}
	return transactionError(ctx, tx.Commit())
}

func (s *Store) WithRead(ctx context.Context, read func(context.Context, *schemagen.Queries) error) error {
	return s.withTx(ctx, true, read)
}

func (s *Store) WithWrite(ctx context.Context, write func(context.Context, *schemagen.Queries) error) error {
	return s.withTx(ctx, false, write)
}

func (s *Store) WithProjectRead(ctx context.Context, project, actor string, minimum Role,
	read func(context.Context, *schemagen.Queries, Snapshot) error,
) error {
	return s.withTx(ctx, true, func(ctx context.Context, queries *schemagen.Queries) error {
		snapshot, err := authorizeProject(ctx, queries, project, actor, minimum)
		if err != nil {
			return err
		}
		return read(ctx, queries, snapshot)
	})
}

// PreflightMediaPublish runs the read-only Phase-0 authorization, Operation-Id collision,
// and fail-fast revision check before streaming a multipart upload to the local disk spool
// (ADR 0014 §3.1). If the Operation-Id already matches a committed audit entry for this
// project/actor/action, it returns nil so Phase 1 can verify the full content SHA-256 digest
// and return the exact 201 replay receipt (or 409 on payload mismatch).
func (s *Store) PreflightMediaPublish(ctx context.Context, project, actor, operationID, action string, expectedRevision *int64) error {
	if !validUUID(operationID) || action == "" {
		return ErrInvalidCommand
	}
	return s.withTx(ctx, true, func(txCtx context.Context, queries *schemagen.Queries) error {
		snapshot, err := authorizeProject(txCtx, queries, project, actor, Editor)
		if err != nil {
			return err
		}
		row, err := queries.FindAuditByOperationId(txCtx, sql.NullString{String: operationID, Valid: true})
		if err == nil {
			if !row.ActorUserID.Valid || row.ActorUserID.String != actor || row.Action != action || row.ProjectID != project {
				return ErrOperationReused
			}
			// Same project/actor/action: defer exact SHA-256 digest comparison to Phase 1.
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err := expectRevision(snapshot.Revision, expectedRevision); err != nil {
			return err
		}
		if snapshot.Revision >= MaxRevision {
			return errors.New("Projekt-Revisionsbereich ausgeschöpft")
		}
		return nil
	})
}

// ReserveMediaPublish runs the short Phase-1 reservation transaction for two-stage media
// publication (ADR 0014): it checks authorization, Operation-Id replay, and the expected
// project revision before invoking reserve to record a file_journal entry.
// If the Operation-Id already matches a committed write, it returns (previous, true, nil)
// without calling reserve.
func (s *Store) ReserveMediaPublish(ctx context.Context, cmd WriteCommand,
	reserve func(context.Context, *schemagen.Queries, Snapshot) error,
) (WriteResult, bool, error) {
	if !validUUID(cmd.OperationID) || cmd.Action == "" || cmd.MinimumRole < Editor || cmd.MinimumRole > Owner {
		return WriteResult{}, false, ErrInvalidCommand
	}
	digest, err := cmd.Request.digest(cmd.ExpectedRevision)
	if err != nil {
		return WriteResult{}, false, err
	}
	var previous WriteResult
	var replayed bool
	err = s.withTx(ctx, false, func(ctx context.Context, queries *schemagen.Queries) error {
		snapshot, err := authorizeProject(ctx, queries, cmd.ProjectID, cmd.ActorID, cmd.MinimumRole)
		if err != nil {
			return err
		}
		prev, found, err := replay(ctx, queries, cmd.ProjectID, cmd.ActorID, cmd.OperationID, cmd.Action, digest)
		if err != nil {
			return err
		}
		if found {
			previous = prev
			replayed = true
			return nil
		}
		if err := expectRevision(snapshot.Revision, cmd.ExpectedRevision); err != nil {
			return err
		}
		if snapshot.Revision >= MaxRevision {
			return errors.New("Projekt-Revisionsbereich ausgeschöpft")
		}
		return reserve(ctx, queries, snapshot)
	})
	if err != nil {
		return WriteResult{}, false, err
	}
	return previous, replayed, nil
}

func (s *Store) WithProjectWrite(ctx context.Context, cmd WriteCommand,
	change func(context.Context, *schemagen.Queries, Snapshot) (Change, error),
) (WriteResult, error) {
	if !validUUID(cmd.OperationID) || cmd.Action == "" || cmd.MinimumRole < Editor || cmd.MinimumRole > Owner {
		return WriteResult{}, ErrInvalidCommand
	}
	digest, err := cmd.Request.digest(cmd.ExpectedRevision)
	if err != nil {
		return WriteResult{}, err
	}

	var result WriteResult
	err = s.withTx(ctx, false, func(ctx context.Context, queries *schemagen.Queries) error {
		snapshot, err := authorizeProject(ctx, queries, cmd.ProjectID, cmd.ActorID, cmd.MinimumRole)
		if err != nil {
			return err
		}
		previous, found, err := replay(ctx, queries, cmd.ProjectID, cmd.ActorID, cmd.OperationID, cmd.Action, digest)
		if err != nil || found {
			result = previous
			return err
		}
		if err := expectRevision(snapshot.Revision, cmd.ExpectedRevision); err != nil {
			return err
		}
		if snapshot.Revision >= MaxRevision {
			return errors.New("Projekt-Revisionsbereich ausgeschöpft")
		}
		changes, err := change(ctx, queries, snapshot)
		if err != nil {
			return err
		}
		result, err = commitChange(ctx, queries, snapshot, cmd.OperationID, cmd.Action, digest, time.Now(), changes)
		return err
	})
	if err != nil {
		return WriteResult{}, err
	}
	return result, nil
}

// ProjectSeed is the metadata required to start a project at revision one.
type ProjectSeed struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

// CreateProject allocates the identity, ownership and first audit as one unit.
func (s *Store) CreateProject(ctx context.Context, actor, operation string, seed ProjectSeed) (WriteResult, error) {
	if !validUUID(operation) || strings.TrimSpace(seed.Name) == "" {
		return WriteResult{}, ErrInvalidCommand
	}
	const action = "createTree"
	request := CommandRequest{Method: "POST", Route: treesRoute, Payload: seed}
	digest, err := request.digest(nil)
	if err != nil {
		return WriteResult{}, err
	}
	var result WriteResult
	err = s.withTx(ctx, false, func(ctx context.Context, queries *schemagen.Queries) error {
		if _, err := queries.ActiveUser(ctx, actor); errors.Is(err, sql.ErrNoRows) {
			return ErrInactiveActor
		} else if err != nil {
			return err
		}
		previous, found, err := replay(ctx, queries, "", actor, operation, action, digest)
		if err != nil {
			return err
		}
		if found {
			if _, err := authorizeProject(ctx, queries, previous.ProjectID, actor, Viewer); err != nil {
				return err
			}
			result = previous
			return nil
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		project := id.String()
		now := time.Now()
		if err := queries.InsertProjectRecord(ctx, schemagen.InsertProjectRecordParams{
			ID: project, Name: seed.Name, Description: sql.NullString{String: stringValue(seed.Description), Valid: seed.Description != nil},
			CreatedAt: now.UnixMilli(),
		}); err != nil {
			return err
		}
		if err := queries.InsertProjectOwner(ctx, schemagen.InsertProjectOwnerParams{
			ProjectID: project, UserID: actor, CreatedAt: now.UnixMilli(),
		}); err != nil {
			return err
		}
		snapshot := Snapshot{ProjectID: project, ActorID: actor, Role: Owner}
		ref := ObjectRef{Kind: "project", ID: project}
		result, err = commitChange(ctx, queries, snapshot, operation, action, digest, now, Change{
			Created: []CreatedRef{{ObjectRef: ref}}, Affected: []ObjectRef{ref},
			Location: treesRoute + "/" + project,
		})
		return err
	})
	if err != nil {
		return WriteResult{}, err
	}
	return result, nil
}

// DeleteProject implements the distinct confirmed 204 command. The project
// cascade removes all its audit records and therefore ends their replay window.
// Any stored objects under the project's validated media prefix are scheduled
// atomically in file_journal (op='delete_prefix') so cleanup survives crashes.
func (s *Store) DeleteProject(ctx context.Context, project, actor string, expected *int64, confirmation string) error {
	return s.withTx(ctx, false, func(ctx context.Context, queries *schemagen.Queries) error {
		snapshot, err := authorizeProject(ctx, queries, project, actor, Owner)
		if err != nil {
			return err
		}
		if confirmation != "delete" {
			return ErrInvalidCommand
		}
		if err := expectRevision(snapshot.Revision, expected); err != nil {
			return err
		}
		if !validUUID(project) {
			return ErrInvalidCommand
		}
		journalID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		now := time.Now().UnixMilli()
		if err := queries.InsertFileJournal(ctx, schemagen.InsertFileJournalParams{
			ID:        journalID.String(),
			ProjectID: project,
			Op:        "delete_prefix",
			Scope:     "media",
			ObjectKey: "media/" + project + "/",
			State:     "delete_pending",
			Attempts:  0,
			CreatedAt: now,
			UpdatedAt: now,
		}); err != nil {
			return err
		}
		removed, err := queries.DeleteProjectRecord(ctx, schemagen.DeleteProjectRecordParams{
			ProjectID: project, ExpectedRevision: snapshot.Revision,
		})
		if err == nil && removed != 1 {
			return ErrNotFound
		}
		return err
	})
}

func authorizeProject(ctx context.Context, q *schemagen.Queries, project, actor string, minimum Role) (Snapshot, error) {
	if minimum < Viewer || minimum > Owner {
		return Snapshot{}, ErrInvalidCommand
	}
	row, err := q.ProjectAccess(ctx, schemagen.ProjectAccessParams{ProjectID: project, ActorID: actor})
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	if err != nil {
		return Snapshot{}, err
	}
	role := map[string]Role{"viewer": Viewer, "editor": Editor, "owner": Owner}[row.Role]
	if role < minimum {
		return Snapshot{}, ErrPermissionDenied
	}
	return Snapshot{ProjectID: project, ActorID: actor, Role: role, Revision: row.Revision}, nil
}

func expectRevision(current int64, expected *int64) error {
	switch {
	case expected == nil:
		return ErrRevisionRequired
	case *expected < 0 || *expected > MaxRevision:
		return ErrInvalidCommand
	case *expected != current:
		return &RevisionConflict{Current: current}
	default:
		return nil
	}
}

func validUUID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id && parsed.Version() == 7 && parsed.Variant() == uuid.RFC4122
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// EnsureLocalUser provisions a known installation identity. Resolving the
// installation's local identity belongs to the caller, outside this transaction.
func (s *Store) EnsureLocalUser(ctx context.Context, id string) error {
	if !validUUID(id) {
		return ErrInvalidCommand
	}
	return s.withTx(ctx, false, func(ctx context.Context, q *schemagen.Queries) error {
		if err := q.EnsureLocalUser(ctx, schemagen.EnsureLocalUserParams{ID: id, CreatedAt: time.Now().UnixMilli()}); err != nil {
			return err
		}
		if _, err := q.ActiveUser(ctx, id); errors.Is(err, sql.ErrNoRows) {
			return ErrInactiveActor
		} else {
			return err
		}
	})
}
