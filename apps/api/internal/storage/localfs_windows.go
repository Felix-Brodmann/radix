//go:build windows

package storage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"golang.org/x/sys/windows"
)

func syncDir(_ *os.Root, _ string) error {
	// Directory handles on Windows do not support FlushFileBuffers in standard user mode.
	return nil
}

func isLinkUnsupported(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SUPPORTED) || errors.Is(err, windows.ERROR_INVALID_FUNCTION)
}

func mapFSError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrInvalidKey) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrAlreadyExists) ||
		errors.Is(err, ErrInvalidRange) || errors.Is(err, ErrSizeMismatch) || errors.Is(err, ErrChecksumMismatch) ||
		errors.Is(err, ErrPermission) || errors.Is(err, ErrTransient) || errors.Is(err, ErrCanceled) {
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return ClassifyContextErr(err)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %w", ErrAlreadyExists, err)
	}
	// Open handles on Windows block file deletion with sharing/lock violations.
	// Classify these as ErrTransient so the file_journal worker retries cleanly.
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
		errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL) {
		return fmt.Errorf("%w: %w", ErrTransient, err)
	}
	if errors.Is(err, fs.ErrPermission) || errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return fmt.Errorf("%w: %w", ErrPermission, err)
	}
	return err
}
