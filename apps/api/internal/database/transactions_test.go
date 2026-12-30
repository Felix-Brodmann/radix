package database

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"radix.local/api/internal/database/schemagen"
)

func projectFixture(t *testing.T, s *Store) WriteResult {
	t.Helper()
	if err := s.EnsureLocalUser(t.Context(), testID(1)); err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= 4; i++ {
		execute(t, s.writer, "INSERT INTO users (id,display_name) VALUES (?, 'Fiktives Mitglied')", testID(i))
	}
	result, err := s.CreateProject(t.Context(), testID(1), testID(100), ProjectSeed{Name: "Fiktiver Stammbaum"})
	if err != nil || result.Status != 201 || result.Receipt.Revision != 1 || !validUUID(result.Receipt.AuditID) {
		t.Fatalf("unexpected project creation: %+v (%v)", result, err)
	}
	return result
}

func command(project string, operation int, revision int64) WriteCommand {
	return WriteCommand{
		ProjectID: project, ActorID: testID(1), MinimumRole: Editor,
		ExpectedRevision: &revision, OperationID: testID(operation), Action: "fixtureWrite",
		Request: CommandRequest{
			Method: "PUT", Route: "/api/v1/trees/" + project,
			Query:   url.Values{"x": {"1"}, "y": {"2"}},
			Payload: json.RawMessage(`{"name":"Fiktiv","sequence":[1,2],"privateFixture":"opaque-value"}`),
		},
	}
}

func noopChange(context.Context, *schemagen.Queries, Snapshot) (Change, error) {
	return Change{}, nil
}

func addTestOwner(member string) func(context.Context, *schemagen.Queries, Snapshot) (Change, error) {
	return func(ctx context.Context, q *schemagen.Queries, snapshot Snapshot) (Change, error) {
		err := q.InsertProjectOwner(ctx, schemagen.InsertProjectOwnerParams{ProjectID: snapshot.ProjectID, UserID: member})
		return Change{Affected: []ObjectRef{{Kind: "member", ID: member}}, Reason: "Synthetische Änderung"}, err
	}
}

func assertState(t *testing.T, s *Store, project string, revision, audits, members int) {
	t.Helper()
	scalar(t, s.reader, "SELECT revision FROM projects WHERE id=?", revision, project)
	scalar(t, s.reader, "SELECT count(*) FROM audit_log WHERE project_id=?", audits, project)
	scalar(t, s.reader, "SELECT count(*) FROM project_members WHERE project_id=?", members, project)
}

func TestProjectWriteReplayAndIsolation(t *testing.T) {
	s := testStore(t)
	first := projectFixture(t, s)
	proj := first.ProjectID
	createReplay, err := s.CreateProject(t.Context(), testID(1), testID(100), ProjectSeed{Name: "Fiktiver Stammbaum"})
	if err != nil || !reflect.DeepEqual(first, createReplay) {
		t.Fatalf("creation replay changed: %+v (%v)", createReplay, err)
	}
	if _, err := s.CreateProject(t.Context(), testID(1), testID(100), ProjectSeed{Name: "Abweichung"}); !errors.Is(err, ErrOperationReused) {
		t.Fatalf("expected conflicting project-create replay, got %v", err)
	}

	cmd := command(proj, 101, 1)
	written, err := s.WithProjectWrite(t.Context(), cmd, addTestOwner(testID(2)))
	if err != nil || written.Receipt.Revision != 2 || written.Status != 200 {
		t.Fatalf("write failed: %+v (%v)", written, err)
	}
	assertState(t, s, proj, 2, 2, 2)
	scalar(t, s.reader, "SELECT count(*) FROM audit_log WHERE project_id=? AND revision=2 AND actor_user_id=? AND reason='Synthetische Änderung' AND created_at>0", 1, proj, testID(1))
	scalar(t, s.reader, "SELECT count(*) FROM audit_log WHERE project_id=? AND change_json LIKE '%opaque-value%'", 0, proj)
	scalar(t, s.reader, "SELECT json_extract(affected_ids, '$[0]') FROM audit_log WHERE project_id=? AND revision=2", testID(2), proj)

	if _, err := s.WithProjectWrite(t.Context(), command(proj, 102, 2), noopChange); err != nil {
		t.Fatal(err)
	}
	// Replays must retrieve the stored response before checking the old revision.
	reordered := cmd
	reordered.Request.Payload = json.RawMessage(`{ "privateFixture":"opaque-value", "sequence":[1,2], "name":"Fiktiv" }`)
	got, err := s.WithProjectWrite(t.Context(), reordered, func(context.Context, *schemagen.Queries, Snapshot) (Change, error) {
		t.Fatal("replay invoked the mutation")
		return Change{}, nil
	})
	if err != nil || !reflect.DeepEqual(written, got) {
		t.Fatalf("stored reply changed: %+v (%v)", got, err)
	}
	reordered.Request.Payload = json.RawMessage(`{"name":"Fiktiv","sequence":[2,1],"privateFixture":"opaque-value"}`)
	if _, err := s.WithProjectWrite(t.Context(), reordered, noopChange); !errors.Is(err, ErrOperationReused) {
		t.Fatalf("ordered-array change did not conflict: %v", err)
	}
	changedRevision := cmd
	changedRevision.ExpectedRevision = new(int64(2))
	if _, err := s.WithProjectWrite(t.Context(), changedRevision, noopChange); !errors.Is(err, ErrOperationReused) {
		t.Fatalf("reused operation with different revision did not conflict: %v", err)
	}
	stolen := cmd
	stolen.ActorID = testID(2)
	if _, err := s.WithProjectWrite(t.Context(), stolen, noopChange); !errors.Is(err, ErrOperationReused) {
		t.Fatalf("different actor saw a replay: %v", err)
	}
	second, err := s.CreateProject(t.Context(), testID(1), testID(103), ProjectSeed{Name: "Anderer fiktiver Stammbaum"})
	if err != nil {
		t.Fatal(err)
	}
	other := command(second.ProjectID, 101, 1)
	if _, err := s.WithProjectWrite(t.Context(), other, noopChange); !errors.Is(err, ErrOperationReused) {
		t.Fatalf("installation-wide conflict missing: %v", err)
	}
	other.ActorID = testID(2)
	if _, err := s.WithProjectWrite(t.Context(), other, noopChange); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign project disclosure: %v", err)
	}
	execute(t, s.writer, "UPDATE project_members SET role='viewer' WHERE project_id=? AND user_id=?", proj, testID(1))
	if _, err := s.WithProjectWrite(t.Context(), cmd, noopChange); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("replay did not recheck current permissions: %v", err)
	}
	assertState(t, s, proj, 3, 3, 2)
}

func TestProjectRollbackRevisionAndAudit(t *testing.T) {
	s := testStore(t)
	proj := projectFixture(t, s).ProjectID
	cmd := command(proj, 101, 1)
	failed := errors.New("synthetic business rejection")
	callback := addTestOwner(testID(2))
	_, err := s.WithProjectWrite(t.Context(), cmd, func(ctx context.Context, q *schemagen.Queries, snap Snapshot) (Change, error) {
		if _, err := callback(ctx, q, snap); err != nil {
			return Change{}, err
		}
		nestedErr := s.WithProjectRead(ctx, proj, testID(1), Viewer, func(context.Context, *schemagen.Queries, Snapshot) error {
			return errors.New("unexpected nesting")
		})
		if !errors.Is(nestedErr, ErrNested) {
			return Change{}, nestedErr
		}
		return Change{}, failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("missing domain failure: %v", err)
	}
	assertState(t, s, proj, 1, 1, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err = s.WithProjectWrite(ctx, cmd, func(ctx context.Context, q *schemagen.Queries, snap Snapshot) (Change, error) {
		change, err := callback(ctx, q, snap)
		cancel()
		return change, err
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	assertState(t, s, proj, 1, 1, 1)

	execute(t, s.writer, "CREATE TRIGGER reject_test_audit BEFORE INSERT ON audit_log WHEN NEW.action='fixtureWrite' BEGIN SELECT RAISE(ABORT, 'fixture'); END")
	if _, err := s.WithProjectWrite(t.Context(), cmd, callback); !errors.Is(err, ErrConstraint) {
		t.Fatalf("expected audit failure: %v", err)
	}
	assertState(t, s, proj, 1, 1, 1)
	execute(t, s.writer, "DROP TRIGGER reject_test_audit")
	scalar(t, s.reader, "SELECT count(*) FROM audit_log WHERE operation_id=?", 0, cmd.OperationID)

	stale := command(proj, 101, 0)
	_, err = s.WithProjectWrite(t.Context(), stale, callback)
	var conflict *RevisionConflict
	if !errors.As(err, &conflict) || conflict.Current != 1 {
		t.Fatalf("wrong revision conflict: %v", err)
	}
	stale.ExpectedRevision = nil
	if _, err := s.WithProjectWrite(t.Context(), stale, callback); !errors.Is(err, ErrRevisionRequired) {
		t.Fatalf("missing revision accepted: %v", err)
	}
	if _, err := s.WithProjectWrite(t.Context(), cmd, callback); err != nil {
		t.Fatalf("rolled-back operation was consumed: %v", err)
	}
	assertState(t, s, proj, 2, 2, 2)
	mustIntegrity(t, s)
}

func TestConcurrentProjectCommands(t *testing.T) {
	for _, identical := range []bool{false, true} {
		name := "same revision, different operations"
		if identical {
			name = "same operation and revision"
		}
		t.Run(name, func(t *testing.T) {
			s := testStore(t)
			project := projectFixture(t, s).ProjectID
			start := make(chan struct{})
			var applied atomic.Int64
			var results [2]WriteResult
			var errs [2]error
			var wait sync.WaitGroup
			for i := range results {
				wait.Go(func() {
					<-start
					operation := 101
					if !identical {
						operation += i
					}
					results[i], errs[i] = s.WithProjectWrite(t.Context(), command(project, operation, 1),
						func(ctx context.Context, q *schemagen.Queries, snap Snapshot) (Change, error) {
							applied.Add(1)
							return addTestOwner(testID(2))(ctx, q, snap)
						})
				})
			}
			close(start)
			wait.Wait()
			if identical {
				if errs[0] != nil || errs[1] != nil || !reflect.DeepEqual(results[0], results[1]) {
					t.Fatalf("identical writes did not converge: %v", errs)
				}
			} else {
				if (errs[0] == nil) == (errs[1] == nil) {
					t.Fatalf("expected exactly one commit: %v", errs)
				}
				var conflict *RevisionConflict
				if !errors.As(errors.Join(errs[:]...), &conflict) || conflict.Current != 2 {
					t.Fatalf("missing revision conflict: %v", errs)
				}
			}
			if applied.Load() != 1 {
				t.Fatal("executed business writes more than once")
			}
			assertState(t, s, project, 2, 2, 2)
		})
	}
}

func TestWALWithReadSnapshotAndImmediateWriter(t *testing.T) {
	s := testStore(t)
	project := projectFixture(t, s).ProjectID
	inside, allowCommit := make(chan struct{}), make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		_, err := s.WithProjectWrite(t.Context(), command(project, 101, 1),
			func(ctx context.Context, q *schemagen.Queries, snap Snapshot) (Change, error) {
				close(inside)
				select {
				case <-allowCommit:
					return addTestOwner(testID(2))(ctx, q, snap)
				case <-ctx.Done():
					return Change{}, ctx.Err()
				}
			})
		finished <- err
	}()
	defer func() {
		select {
		case <-allowCommit:
		default:
			close(allowCommit)
		}
	}()
	select {
	case <-inside:
	case err := <-finished:
		t.Fatalf("writer did not start: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("writer did not acquire the transaction")
	}

	// BEGIN IMMEDIATE reserves the writer before the first business write.
	stats := s.writer.Stats()
	if stats.InUse != 1 {
		t.Fatalf("expected one reserved writer, got %d", stats.InUse)
	}
	var dbPath string
	var unused int
	var name string
	if err := s.reader.QueryRow("PRAGMA database_list").Scan(&unused, &name, &dbPath); err != nil {
		t.Fatal(err)
	}
	peer, err := openPool(dbPath, "rw", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	conn, err := peer.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(t.Context(), "PRAGMA busy_timeout=25"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), "BEGIN IMMEDIATE"); !errors.Is(classify(err), ErrBusy) {
		t.Fatalf("independent writer was not blocked: %v", err)
	}
	if _, err := s.WithProjectWrite(shortContext(t), command(project, 102, 1), noopChange); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("writer pool wait did not respect deadline: %v", err)
	}

	err = s.WithProjectRead(t.Context(), project, testID(1), Viewer,
		func(ctx context.Context, q *schemagen.Queries, snap Snapshot) error {
			if snap.Revision != 1 {
				t.Fatalf("reader saw uncommitted revision %d", snap.Revision)
			}
			close(allowCommit)
			if err := <-finished; err != nil {
				return err
			}
			seen, err := q.ProjectAccess(ctx, schemagen.ProjectAccessParams{ProjectID: project, ActorID: testID(1)})
			if err == nil && seen.Revision != 1 {
				t.Fatalf("snapshot changed from revision 1 to %d", seen.Revision)
			}
			return err
		})
	if err != nil {
		t.Fatal(err)
	}
	assertState(t, s, project, 2, 2, 2)
}

func TestProjectDeletionEndsReplayWindow(t *testing.T) {
	s := testStore(t)
	project := projectFixture(t, s).ProjectID
	old := new(int64(0))
	if err := s.DeleteProject(t.Context(), project, testID(1), old, "delete"); err == nil {
		t.Fatal("stale revision accepted")
	}
	current := new(int64(1))
	if err := s.DeleteProject(t.Context(), project, testID(1), current, ""); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("unconfirmed deletion accepted: %v", err)
	}
	if err := s.DeleteProject(t.Context(), project, testID(1), current, "delete"); err != nil {
		t.Fatal(err)
	}
	scalar(t, s.reader, "SELECT count(*) FROM projects WHERE id=?", 0, project)
	scalar(t, s.reader, "SELECT count(*) FROM audit_log WHERE project_id=?", 0, project)
	scalar(t, s.reader, "SELECT count(*) FROM users WHERE id=?", 1, testID(1))
	if err := s.DeleteProject(t.Context(), project, testID(1), current, "delete"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted project exposed a receipt: %v", err)
	}
	created, err := s.CreateProject(t.Context(), testID(1), testID(100), ProjectSeed{Name: "Fiktiver Stammbaum"})
	if err != nil || created.ProjectID == project {
		t.Fatalf("old creation receipt survived its project: %+v (%v)", created, err)
	}
	mustIntegrity(t, s)
}
