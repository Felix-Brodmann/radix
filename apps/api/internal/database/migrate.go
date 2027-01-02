package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/pressly/goose/v3"
)

const (
	SchemaVersion           = mediaStorageVersion
	mediaStorageVersion     = 7
	mediaRebuildFile        = "00007_media_and_file_journal.sql"
	sourcePaginationVersion = 6
	dateProjectionVersion   = 5
	assertionHistoryVersion = 4
	localActorVersion       = 3
	rebuildVersion          = 2
	rebuildFile             = "00002_audit_refinements.sql"
)

//go:embed migrations/*.sql
var migrations embed.FS

func migrate(ctx context.Context, path string) error {
	version, err := inspectSchema(ctx, path)
	if err != nil {
		return fmt.Errorf("SQLite-Schema prüfen: %w", classify(err))
	}
	if err := activateWAL(ctx, path, version); err != nil {
		return fmt.Errorf("SQLite vorbereiten: %w", classify(err))
	}
	if version < rebuildVersion {
		if err := runRebuild(ctx, path); err != nil {
			return fmt.Errorf("SQLite-Migration %05d: %w", rebuildVersion, classify(err))
		}
	}
	if version < sourcePaginationVersion {
		if err := migrateUpTo(ctx, path, sourcePaginationVersion); err != nil {
			return fmt.Errorf("SQLite-Migration %05d: %w", sourcePaginationVersion, classify(err))
		}
	}
	if version < mediaStorageVersion {
		if err := runMediaRebuild(ctx, path); err != nil {
			return fmt.Errorf("SQLite-Migration %05d: %w", mediaStorageVersion, classify(err))
		}
	}
	if version < SchemaVersion {
		if err := migrateUpTo(ctx, path, SchemaVersion); err != nil {
			return fmt.Errorf("SQLite-Migration %05d: %w", SchemaVersion, classify(err))
		}
	}
	return nil
}

func inspectSchema(ctx context.Context, path string) (int, error) {
	probe, err := openPool(path, "ro", 1, true)
	if err != nil {
		return 0, err
	}
	defer probe.Close()

	var tracked int
	if err := probe.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name = 'goose_db_version' AND type = 'table'").Scan(&tracked); err != nil {
		return 0, err
	}
	if tracked == 0 {
		var objects int
		if err := probe.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name NOT GLOB 'sqlite_*'").Scan(&objects); err != nil {
			return 0, err
		}
		if objects != 0 {
			return 0, ErrIncompatible
		}
		return 0, nil
	}

	var latest int
	if err := probe.QueryRowContext(ctx, "SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&latest); err != nil {
		return 0, fmt.Errorf("%w: unlesbare Goose-Versionstabelle: %w", ErrIncompatible, err)
	}
	if latest > SchemaVersion {
		return 0, fmt.Errorf("%w: Schema %d gefunden, maximal Schema %d unterstützt", ErrIncompatible, latest, SchemaVersion)
	}
	rows, err := probe.QueryContext(ctx, "SELECT version_id FROM goose_db_version WHERE is_applied ORDER BY version_id")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	next := 0
	for rows.Next() {
		var current int
		if err := rows.Scan(&current); err != nil {
			return 0, err
		}
		if current != next {
			return 0, fmt.Errorf("%w: ungültige Goose-Historie", ErrIncompatible)
		}
		next++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if next != latest+1 {
		return 0, fmt.Errorf("%w: unvollständige Goose-Historie", ErrIncompatible)
	}
	return latest, nil
}

func activateWAL(ctx context.Context, path string, version int) error {
	pool, err := openPool(path, "rw", 1, true)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Verify the existing database before changing its journal mode.
	if err := integrityCheck(ctx, pool, "PRAGMA quick_check(1)"); err != nil {
		return err
	}
	var journal string
	if err := pool.QueryRowContext(ctx, "PRAGMA journal_mode = WAL").Scan(&journal); err != nil {
		return err
	}
	if journal != "wal" {
		return errors.New("WAL-Modus konnte nicht aktiviert werden")
	}
	if version >= 1 {
		return checkSchemaObjects(ctx, pool, version)
	}
	provider, err := migrationProvider(pool)
	if err != nil {
		return err
	}
	_, err = provider.UpTo(ctx, 1)
	return err
}

func migrationProvider(pool *sql.DB) (*goose.Provider, error) {
	directory, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectSQLite3, pool, directory,
		goose.WithDisableGlobalRegistry(true),
		goose.WithExcludeNames([]string{rebuildFile, mediaRebuildFile}),
		goose.WithGoMigrations(
			goose.NewGoMigration(rebuildVersion, &goose.GoFunc{RunTx: rebuild}, nil),
			goose.NewGoMigration(dateProjectionVersion, &goose.GoFunc{RunTx: projectHistoricalDates}, nil),
			goose.NewGoMigration(mediaStorageVersion, &goose.GoFunc{RunTx: rebuildMedia}, nil),
		),
	)
}

func runRebuild(ctx context.Context, path string) error {
	// This short-lived connection alone has foreign_keys disabled. The writer DSN
	// supplies BEGIN IMMEDIATE and Goose records version 2 in that same transaction.
	pool, err := openPool(path, "rw", 1, false)
	if err != nil {
		return err
	}
	defer pool.Close()

	provider, err := migrationProvider(pool)
	if err != nil {
		return err
	}
	_, err = provider.UpTo(ctx, rebuildVersion)
	return err
}

func runMediaRebuild(ctx context.Context, path string) error {
	pool, err := openPool(path, "rw", 1, false)
	if err != nil {
		return err
	}
	defer pool.Close()

	provider, err := migrationProvider(pool)
	if err != nil {
		return err
	}
	if _, err := provider.UpTo(ctx, mediaStorageVersion); err != nil {
		return err
	}
	// Re-open with foreign_keys enabled to verify full referential integrity after rebuild.
	checkPool, err := openPool(path, "ro", 1, true)
	if err != nil {
		return err
	}
	defer checkPool.Close()
	return integrityCheck(ctx, checkPool, "PRAGMA integrity_check")
}

func migrateUpTo(ctx context.Context, path string, target int64) error {
	pool, err := openPool(path, "rw", 1, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	provider, err := migrationProvider(pool)
	if err != nil {
		return err
	}
	if _, err := provider.UpTo(ctx, target); err != nil {
		return err
	}
	return integrityCheck(ctx, pool, "PRAGMA integrity_check")
}

func rebuildMedia(ctx context.Context, tx *sql.Tx) error {
	data, err := migrations.ReadFile("migrations/" + mediaRebuildFile)
	if err != nil {
		return err
	}
	up, _, hasDown := strings.Cut(string(data), "\n-- +goose Down\n")
	_, body, hasBegin := strings.Cut(up, "\nPRAGMA foreign_keys = OFF;\nBEGIN IMMEDIATE;")
	body, hasEnd := strings.CutSuffix(strings.TrimSpace(body), "COMMIT;\nPRAGMA foreign_keys = ON;")
	if !hasDown || !hasBegin || !hasEnd {
		return errors.New("Transaktionsgrenzen der eingebetteten Medienmigration stimmen nicht")
	}
	var foreignKeys int
	if err := tx.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		return err
	}
	if foreignKeys != 0 {
		return errors.New("Medientabellenumbau benötigt einen isolierten Migrationszugriff")
	}
	if _, err := tx.ExecContext(ctx, body); err != nil {
		return err
	}
	return integrityCheck(ctx, tx, "PRAGMA integrity_check")
}

func rebuild(ctx context.Context, tx *sql.Tx) error {
	data, err := migrations.ReadFile("migrations/" + rebuildFile)
	if err != nil {
		return err
	}
	up, _, hasDown := strings.Cut(string(data), "\n-- +goose Down\n")
	_, body, hasBegin := strings.Cut(up, "\nPRAGMA foreign_keys = OFF;\nBEGIN IMMEDIATE;")
	body, hasEnd := strings.CutSuffix(strings.TrimSpace(body), "COMMIT;\nPRAGMA foreign_keys = ON;")
	if !hasDown || !hasBegin || !hasEnd {
		return errors.New("Transaktionsgrenzen der eingebetteten Migration stimmen nicht")
	}
	var foreignKeys int
	if err := tx.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		return err
	}
	if foreignKeys != 0 {
		return errors.New("Tabellenumbau benötigt einen isolierten Migrationszugriff")
	}
	var duplicates int
	check := "SELECT EXISTS (SELECT 1 FROM audit_log WHERE operation_id IS NOT NULL GROUP BY operation_id HAVING count(*) > 1)"
	if err := tx.QueryRowContext(ctx, check).Scan(&duplicates); err != nil {
		return err
	}
	if duplicates != 0 {
		return fmt.Errorf("%w: mehrfache Operations-ID im bestehenden Audit", ErrIncompatible)
	}
	if _, err := tx.ExecContext(ctx, body); err != nil {
		return err
	}
	return integrityCheck(ctx, tx, "PRAGMA integrity_check")
}

type schemaReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func integrityCheck(ctx context.Context, db schemaReader, check string) error {
	var status string
	if err := db.QueryRowContext(ctx, check).Scan(&status); err != nil {
		return err
	}
	if status != "ok" {
		return ErrCorrupt
	}
	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return fmt.Errorf("%w: ungültige Fremdschlüssel", ErrCorrupt)
	}
	return rows.Err()
}

func checkSchemaObjects(ctx context.Context, db schemaReader, version int) error {
	var count int
	query := "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name IN ('users','projects','project_members','audit_log')"
	if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return err
	}
	if count != 4 {
		return fmt.Errorf("%w: SQLite-Kerntabellen fehlen", ErrIncompatible)
	}
	if version >= rebuildVersion {
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND name = 'audit_by_operation_id' AND tbl_name = 'audit_log'"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("%w: SQLite-Auditindex fehlt", ErrIncompatible)
		}
	}
	if version >= localActorVersion {
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND name = 'users_one_local_actor' AND tbl_name = 'users'"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("%w: Index für lokalen Akteur fehlt", ErrIncompatible)
		}
	}
	if version >= assertionHistoryVersion {
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'trigger' AND name IN ('assertions_remember_evaluation_insert','assertions_remember_evaluation_update','evidence_remember_evaluation')"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 3 {
			return fmt.Errorf("%w: Auswertungshistorie für Aussagen fehlt", ErrIncompatible)
		}
	}
	if version >= sourcePaginationVersion {
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND name IN ('citations_by_source_id','evidence_by_citation_assertion')"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 2 {
			return fmt.Errorf("%w: Quellenindizes fehlen", ErrIncompatible)
		}
	}
	if version >= mediaStorageVersion {
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name = 'file_journal'"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("%w: Dateijournal fehlt", ErrIncompatible)
		}
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND name IN ('media_links_one_primary_portrait','media_by_checksum','file_journal_pending')"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 3 {
			return fmt.Errorf("%w: Medienindizes fehlen", ErrIncompatible)
		}
		query = "SELECT count(*) FROM sqlite_schema WHERE type = 'trigger' AND name IN ('media_supersedes_no_cycle_insert','media_supersedes_no_cycle_update')"
		if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return err
		}
		if count != 2 {
			return fmt.Errorf("%w: Mediennachfolge-Trigger fehlen", ErrIncompatible)
		}
	}
	return nil
}
