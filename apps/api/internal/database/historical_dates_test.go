package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestUpgradeHistoricalDateProjection(t *testing.T) {
	root := testRoot(t)
	if err := prepareFile(root); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	path := filepath.Join(root.Name(), Filename)
	if err := activateWAL(ctx, path, 0); err != nil {
		t.Fatal(err)
	}
	if err := runRebuild(ctx, path); err != nil {
		t.Fatal(err)
	}
	before, err := openPool(path, "rw", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := migrationProvider(before)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, assertionHistoryVersion); err != nil {
		t.Fatal(err)
	}
	p, good, bad, unsupported, known := testID(4600), testID(4601), testID(4602), testID(4603), testID(4604)
	execute(t, before, "INSERT INTO projects(id,name) VALUES (?,'Fiktiver historischer Bestand')", p)
	insert := "INSERT INTO historical_dates(project_id,id,form,original_text,start_calendar,start_year,start_month,start_day) VALUES (?,?,'single',?,?,?,?,?)"
	execute(t, before, insert, p, good, "  Anno 1970  ", "gregorian", 1970, nil, nil)
	execute(t, before, insert, p, bad, "31. Februar", "gregorian", 1970, 2, 31)
	execute(t, before, insert, p, unsupported, "Festtag", "unknown", 1970, 2, 12)
	execute(t, before, insert, p, known, "Ursprüngliche Projektion", "gregorian", 1970, nil, nil)
	execute(t, before, "UPDATE historical_dates SET sort_day=140,projection_version=1 WHERE id=?", known)
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		store, err := Open(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		scalar(t, store.reader, "SELECT max(version_id) FROM goose_db_version", SchemaVersion)
		scalar(t, store.reader, "SELECT original_text FROM historical_dates WHERE id=?", "  Anno 1970  ", good)
		scalar(t, store.reader, "SELECT start_day FROM historical_dates WHERE id=?", sql.NullInt64{}, good)
		scalar(t, store.reader, "SELECT upper_day-lower_day FROM historical_dates WHERE id=?", 365, good)
		scalar(t, store.reader, "SELECT sort_day FROM historical_dates WHERE id=?", 182, good)
		scalar(t, store.reader, "SELECT count(*) FROM historical_dates WHERE id IN (?,?) AND projection_version IS NULL", 2, bad, unsupported)
		scalar(t, store.reader, "SELECT sort_day FROM historical_dates WHERE id=?", 140, known)
		scalar(t, store.reader, "SELECT count(*) FROM audit_log", 0)
		mustIntegrity(t, store)
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
