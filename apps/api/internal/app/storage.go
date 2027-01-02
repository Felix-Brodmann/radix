package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const lockName = "radix.lock"

var errAlreadyRunning = errors.New("Radix verwendet dieses Datenverzeichnis bereits")

func openDataDir(name string) (*os.Root, error) {
	if name == "" {
		return nil, errors.New("Datenverzeichnis fehlt")
	}
	absolute, err := filepath.Abs(name)
	if err != nil {
		return nil, err
	}
	// Resolve existing ancestors before creating anything. This also covers Git worktrees
	// reached through an alias, and catches dangerous destinations before mkdir.
	canonical, err := resolveDestination(absolute)
	if err != nil {
		return nil, err
	}
	if err := checkDataLocation(canonical); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(absolute); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("Datenverzeichnis darf kein symbolischer Link sein")
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if err := os.MkdirAll(canonical, 0700); err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(".")
	if err == nil {
		err = checkPrivate(root.Name(), info, true)
	}
	if err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func resolveDestination(absolute string) (string, error) {
	resolved, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if _, err := os.Lstat(absolute); err == nil {
		return "", errors.New("Ziel oder übergeordnetes Verzeichnis enthält einen defekten Link")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	parent := filepath.Dir(absolute)
	if parent == absolute {
		return "", err
	}
	resolved, err = resolveDestination(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, filepath.Base(absolute)), nil
}

func checkDataLocation(directory string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	install, err := os.Stat(filepath.Dir(exe))
	if err != nil {
		return err
	}
	for ancestor := directory; ; ancestor = filepath.Dir(ancestor) {
		if info, err := os.Stat(ancestor); err == nil && os.SameFile(info, install) {
			return errors.New("Datenverzeichnis liegt im Installationsverzeichnis")
		}
		if _, err := os.Lstat(filepath.Join(ancestor, ".git")); err == nil {
			return errors.New("Datenverzeichnis liegt in einem Git-Arbeitsverzeichnis")
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if ancestor == filepath.Dir(ancestor) {
			return nil
		}
	}
}

// The file identity stays stable across processes. The OS releases the lock on
// close or process death, so a leftover radix.lock file can be reused safely.
func acquireInstance(root *os.Root) (*os.File, error) {
	if info, err := root.Lstat(lockName); err == nil {
		if err := checkPrivate(filepath.Join(root.Name(), lockName), info, false); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	file, err := root.OpenFile(lockName, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	info, err := root.Lstat(lockName)
	if err == nil {
		err = checkPrivate(filepath.Join(root.Name(), lockName), info, false)
	}
	if err == nil {
		var openInfo fs.FileInfo
		openInfo, err = file.Stat()
		if err == nil && !os.SameFile(info, openInfo) {
			err = errors.New("Sperrdatei wurde beim Öffnen ersetzt")
		}
	}
	if err == nil {
		err = lockInstance(file)
	}
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("Prozesssperre: %w", err)
	}
	return file, nil
}
