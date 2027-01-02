package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	Filename    = "genealogy.db"
	readerCount = 4
	busyTimeout = 5000
	checkpoint  = 1000
)

type Store struct {
	writer  *sql.DB
	reader  *sql.DB
	cursors *CursorCodec
}

// Open assumes the caller owns the instance lock for the private data directory.
func Open(ctx context.Context, directory *os.Root) (*Store, error) {
	if err := prepareFile(directory); err != nil {
		return nil, fmt.Errorf("SQLite-Datei vorbereiten: %w", err)
	}
	path := filepath.Join(directory.Name(), Filename)
	if err := migrate(ctx, path); err != nil {
		return nil, err
	}

	writer, err := openPool(path, "rw", 1, true)
	if err != nil {
		return nil, err
	}
	reader, err := openPool(path, "ro", readerCount, true)
	if err != nil {
		writer.Close()
		return nil, err
	}
	store := &Store{writer: writer, reader: reader, cursors: newCursorCodec()}
	if err = verifyPool(ctx, writer, false); err == nil {
		err = verifyPool(ctx, reader, true)
	}
	if err != nil {
		store.Close()
		return nil, fmt.Errorf("SQLite-Verbindungen prüfen: %w", classify(err))
	}
	return store, nil
}

func (s *Store) Close() error {
	return errors.Join(s.reader.Close(), s.writer.Close())
}

func prepareFile(directory *os.Root) error {
	exists := false
	for _, name := range []string{Filename, Filename + "-wal", Filename + "-shm", Filename + "-journal"} {
		info, err := directory.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s muss eine reguläre Datei sein", name)
		}
		if name == Filename {
			exists = true
		} else if !exists {
			return errors.New("SQLite-Begleitdatei ohne zugehörige Datenbank")
		}
	}
	if exists {
		return nil
	}
	file, err := directory.OpenFile(Filename, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	return file.Close()
}

func openPool(path, mode string, size int, foreignKeys bool) (*sql.DB, error) {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // Windows drive path in a file URI.
	}
	query := url.Values{"mode": {mode}, "_pragma": {
		fmt.Sprintf("busy_timeout(%d)", busyTimeout),
		"synchronous(FULL)",
		fmt.Sprintf("wal_autocheckpoint(%d)", checkpoint),
	}}
	if foreignKeys {
		query.Add("_pragma", "foreign_keys(ON)")
	}
	if mode == "ro" {
		query.Add("_pragma", "query_only(ON)")
	} else {
		query.Set("_txlock", "immediate")
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: query.Encode()}
	pool, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, classify(err)
	}
	pool.SetMaxOpenConns(size)
	pool.SetMaxIdleConns(size)
	return pool, nil
}

func verifyPool(ctx context.Context, pool *sql.DB, readOnly bool) error {
	conn, err := pool.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	queryOnly := 0
	if readOnly {
		queryOnly = 1
	}
	for _, setting := range []struct {
		name string
		want int
	}{
		{"foreign_keys", 1}, {"busy_timeout", busyTimeout}, {"synchronous", 2},
		{"wal_autocheckpoint", checkpoint}, {"query_only", queryOnly},
	} {
		var got int
		if err := conn.QueryRowContext(ctx, "PRAGMA "+setting.name).Scan(&got); err != nil {
			return err
		}
		if got != setting.want {
			return fmt.Errorf("unerwarteter Wert für PRAGMA %s: %d", setting.name, got)
		}
	}
	var journal string
	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		return err
	}
	if journal != "wal" {
		return errors.New("WAL-Modus fehlt")
	}
	return nil
}
