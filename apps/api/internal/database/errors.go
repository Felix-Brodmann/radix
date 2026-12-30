package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	ErrIncompatible     = errors.New("nicht unterstütztes Radix-Datenbankschema")
	ErrCorrupt          = errors.New("beschädigte SQLite-Datenbank")
	ErrBusy             = errors.New("SQLite ist vorübergehend gesperrt")
	ErrConstraint       = errors.New("SQLite-Integritätsbedingung verletzt")
	ErrNotFound         = errors.New("Projekt nicht zugänglich")
	ErrInactiveActor    = errors.New("kein aktiver Akteur")
	ErrPermissionDenied = errors.New("Projektrolle reicht nicht aus")
	ErrRevisionRequired = errors.New("Projekt-Revision erforderlich")
	ErrInvalidCommand   = errors.New("ungültiger Schreibauftrag")
	ErrOperationReused  = errors.New("Operations-ID bereits vergeben")
	ErrNested           = errors.New("verschachtelte Radix-Transaktion")
)

type RevisionConflict struct {
	Current int64
}

func (e *RevisionConflict) Error() string { return "Projekt-Revision hat sich geändert" }

func classify(err error) error {
	var failure *sqlite.Error
	if !errors.As(err, &failure) {
		return err
	}
	switch failure.Code() & 255 {
	case sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED:
		return fmt.Errorf("%w: %w", ErrBusy, err)
	case sqlite3.SQLITE_CONSTRAINT:
		return fmt.Errorf("%w: %w", ErrConstraint, err)
	case sqlite3.SQLITE_CORRUPT, sqlite3.SQLITE_NOTADB:
		return ErrCorrupt
	default:
		return err
	}
}

func transactionError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	// Prefer the cancellation cause when database/sql has already rolled back.
	if errors.Is(err, sql.ErrTxDone) && ctx.Err() != nil {
		return ctx.Err()
	}
	return classify(err)
}
