//go:build darwin || linux

package app

import (
	"errors"
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func checkPrivate(_ string, info fs.FileInfo, directory bool) error {
	if (directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular()) {
		return errors.New("unerwarteter Dateityp im Datenverzeichnis")
	}
	stat := info.Sys().(*syscall.Stat_t)
	if int(stat.Uid) != os.Geteuid() || info.Mode().Perm()&0077 != 0 {
		return errors.New("Datenverzeichnis und Sperrdatei müssen dem aktuellen Benutzer gehören und privat sein (0700/0600)")
	}
	return nil
}

func lockInstance(file *os.File) error {
	err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
		return errAlreadyRunning
	}
	return err
}
