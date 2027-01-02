package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func testRoot(t *testing.T) *os.Root {
	t.Helper()
	parent := t.TempDir()
	dir := filepath.Join(parent, "radix # tests %")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}

func testStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(t.Context(), testRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func testID(number int) string {
	return fmt.Sprintf("01939cc9-0800-7000-8000-%012x", number)
}

func execute(t testing.TB, db *sql.DB, sql string, args ...any) {
	t.Helper()
	if _, err := db.Exec(sql, args...); err != nil {
		t.Fatal(err)
	}
}

func scalar[T comparable](t testing.TB, db schemaReader, statement string, want T, args ...any) {
	t.Helper()
	var got T
	if err := db.QueryRowContext(context.Background(), statement, args...).Scan(&got); err != nil || got != want {
		t.Fatalf("%s: got %v, want %v (%v)", statement, got, want, err)
	}
}

func mustIntegrity(t *testing.T, store *Store) {
	t.Helper()
	if err := integrityCheck(t.Context(), store.reader, "PRAGMA integrity_check"); err != nil {
		t.Fatal(err)
	}
}

func TestProductionDatabaseLifecycle(t *testing.T) {
	root := testRoot(t)
	for range 2 {
		store, err := Open(t.Context(), root)
		if err != nil {
			t.Fatal(err)
		}
		scalar(t, store.reader, "SELECT max(version_id) FROM goose_db_version", SchemaVersion)
		scalar(t, store.reader, "SELECT count(*) FROM goose_db_version", SchemaVersion+1)
		scalar(t, store.reader, "SELECT count(*) FROM projects", 0)
		scalar(t, store.reader, "PRAGMA journal_mode", "wal")
		mustIntegrity(t, store)
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(root.Name())
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, entry := range entries {
		files = append(files, entry.Name())
	}
	if !reflect.DeepEqual(files, []string{Filename}) {
		t.Fatalf("unexpected files after closing SQLite: %v", files)
	}
	info, err := root.Stat(Filename)
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
		t.Fatalf("invalid database file permissions: %v, %v", info, err)
	}
}

func fixtureV1(t *testing.T, root *os.Root) *sql.DB {
	t.Helper()
	if err := prepareFile(root); err != nil {
		t.Fatal(err)
	}
	legacy, err := openPool(filepath.Join(root.Name(), Filename), "rw", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = legacy.Close() })
	provider, err := migrationProvider(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	return legacy
}

func TestProductionRebuildAndVersionCommit(t *testing.T) {
	root := testRoot(t)
	legacy := fixtureV1(t, root)
	execute(t, legacy, "INSERT INTO users (id, display_name) VALUES (?, 'Fiktive Forscherin')", testID(1))
	execute(t, legacy, "INSERT INTO projects (id, name, revision) VALUES (?, 'Synthetischer Stammbaum', 1)", testID(2))
	execute(t, legacy, "INSERT INTO project_members (project_id,user_id,role) VALUES (?,?,'owner')", testID(2), testID(1))
	execute(t, legacy, "INSERT INTO persons (project_id,id) VALUES (?,?)", testID(2), testID(3))
	execute(t, legacy, "INSERT INTO questions (project_id,id,kind,person_id,category,slot) VALUES (?,?,'name',?,'given','specimen')", testID(2), testID(4), testID(3))
	execute(t, legacy, "INSERT INTO audit_log (project_id,id,revision,actor_user_id,action,operation_id,affected_ids) VALUES (?,?,1,?,'fixture',?,'[]')",
		testID(2), testID(5), testID(1), testID(6))
	// Fail precisely when Goose writes the schema version after the rebuild.
	execute(t, legacy, "CREATE TRIGGER stop_upgrade BEFORE INSERT ON goose_db_version WHEN NEW.version_id = 2 BEGIN SELECT RAISE(ABORT, 'fixture'); END")
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	if store, err := Open(t.Context(), root); !errors.Is(err, ErrConstraint) {
		if store != nil {
			store.Close()
		}
		t.Fatalf("expected failed commit of version marker, got %v", err)
	}
	probe, err := openPool(filepath.Join(root.Name(), Filename), "rw", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	scalar(t, probe, "SELECT max(version_id) FROM goose_db_version", 1)
	scalar(t, probe, "SELECT count(*) FROM pragma_table_info('assertions') WHERE name = 'supersedes_id'", 0)
	scalar(t, probe, "SELECT count(*) FROM questions WHERE id = ?", 1, testID(4))
	scalar(t, probe, "SELECT count(*) FROM sqlite_schema WHERE name = 'questions_new'", 0)
	execute(t, probe, "DROP TRIGGER stop_upgrade")
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	scalar(t, store.reader, "SELECT max(version_id) FROM goose_db_version", SchemaVersion)
	scalar(t, store.reader, "SELECT count(*) FROM pragma_table_info('assertions') WHERE name = 'supersedes_id'", 1)
	scalar(t, store.reader, "SELECT count(*) FROM sqlite_schema WHERE name = 'audit_by_operation_id'", 1)
	scalar(t, store.reader, "SELECT count(*) FROM questions WHERE id = ?", 1, testID(4))
	scalar(t, store.reader, "SELECT count(*) FROM audit_log WHERE operation_id = ?", 1, testID(6))
	mustIntegrity(t, store)
}

func TestProductionRejectsUnsupportedDatabases(t *testing.T) {
	t.Run("future schema", func(t *testing.T) {
		root := testRoot(t)
		db := fixtureV1(t, root)
		execute(t, db, "INSERT INTO goose_db_version (version_id,is_applied) VALUES (999,1)")
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(t.Context(), root); !errors.Is(err, ErrIncompatible) || !strings.Contains(err.Error(), "999") {
			t.Fatalf("expected future version rejection, got %v", err)
		}
		probe, err := openPool(filepath.Join(root.Name(), Filename), "ro", 1, true)
		if err != nil {
			t.Fatal(err)
		}
		defer probe.Close()
		scalar(t, probe, "PRAGMA journal_mode", "delete")
		scalar(t, probe, "SELECT max(version_id) FROM goose_db_version", 999)
	})
	t.Run("corrupt", func(t *testing.T) {
		root := testRoot(t)
		if err := root.WriteFile(Filename, []byte(strings.Repeat("keine SQLite-Daten", 32)), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(t.Context(), root); !errors.Is(err, ErrCorrupt) {
			t.Fatalf("expected corrupt database rejection, got %v", err)
		}
	})
	t.Run("orphaned sidecar", func(t *testing.T) {
		root := testRoot(t)
		if err := root.WriteFile(Filename+"-wal", []byte("orphaned"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(t.Context(), root); err == nil {
			t.Fatal("orphaned WAL accepted")
		}
		if _, err := root.Stat(Filename); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("unexpected empty replacement database")
		}
	})
	t.Run("untracked schema", func(t *testing.T) {
		root := testRoot(t)
		if err := prepareFile(root); err != nil {
			t.Fatal(err)
		}
		db, err := openPool(filepath.Join(root.Name(), Filename), "rw", 1, true)
		if err != nil {
			t.Fatal(err)
		}
		execute(t, db, "CREATE TABLE another_application (id INT)")
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(t.Context(), root); !errors.Is(err, ErrIncompatible) {
			t.Fatalf("untracked database accepted: %v", err)
		}
	})
}

func TestProductionConnectionSettingsSurviveReplacement(t *testing.T) {
	store := testStore(t)
	if store.writer.Stats().MaxOpenConnections != 1 || store.reader.Stats().MaxOpenConnections != readerCount {
		t.Fatal("unexpected pool sizes")
	}
	store.reader.SetMaxIdleConns(0)
	for range 2 {
		var readers []*sql.Conn
		for range readerCount {
			conn, err := store.reader.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			readers = append(readers, conn)
			scalar(t, conn, "PRAGMA foreign_keys", 1)
			scalar(t, conn, "PRAGMA busy_timeout", busyTimeout)
			scalar(t, conn, "PRAGMA synchronous", 2)
			scalar(t, conn, "PRAGMA query_only", 1)
			if _, err := conn.ExecContext(t.Context(), "PRAGMA query_only=OFF"); err != nil {
				t.Fatal(err)
			}
			if _, err := conn.ExecContext(t.Context(), "CREATE TABLE unwanted_write (id INT)"); err == nil {
				t.Fatal("reader connection is not opened read-only")
			}
		}
		for _, reader := range readers {
			reader.Close()
		}
	}
	store.writer.SetMaxIdleConns(0)
	for range 2 {
		conn, err := store.writer.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		scalar(t, conn, "PRAGMA foreign_keys", 1)
		scalar(t, conn, "PRAGMA busy_timeout", busyTimeout)
		scalar(t, conn, "PRAGMA synchronous", 2)
		scalar(t, conn, "PRAGMA wal_autocheckpoint", checkpoint)
		_, err = conn.ExecContext(t.Context(), "INSERT INTO project_members (project_id,user_id,role) VALUES (?,?,'viewer')", testID(1), testID(2))
		conn.Close()
		if !errors.Is(classify(err), ErrConstraint) {
			t.Fatalf("expected FK rejection on fresh writer: %v", err)
		}
	}
}

func shortContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	t.Cleanup(cancel)
	return ctx
}

func TestLocalActorStableWithoutAdoptingExistingUsers(t *testing.T) {
	root := testRoot(t)
	path := filepath.Join(root.Name(), Filename)
	legacy := fixtureV1(t, root)
	execute(t, legacy, "INSERT INTO users (id, display_name) VALUES (?, 'Lokaler Benutzer')", testID(91))
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	if err := runRebuild(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	store, err := Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	actor, err := store.LocalActor(t.Context())
	if err != nil || actor == testID(91) || !validUUID(actor) {
		t.Fatalf("new local actor did not get a dedicated UUIDv7: %v", err)
	}
	scalar(t, store.reader, "SELECT count(*) FROM users", 2)
	scalar(t, store.reader, "SELECT local_actor FROM users WHERE id=?", 0, testID(91))
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	again, err := store.LocalActor(t.Context())
	if err != nil || again != actor {
		t.Fatalf("local actor changed after database restart: %v", err)
	}
	scalar(t, store.reader, "SELECT count(*) FROM users WHERE local_actor=1", 1)
	execute(t, store.writer, "UPDATE users SET state='disabled' WHERE id=?", actor)
	if _, err := store.LocalActor(t.Context()); !errors.Is(err, ErrInactiveActor) {
		t.Fatalf("disabled actor must not be replaced or reactivated: %v", err)
	}
}
