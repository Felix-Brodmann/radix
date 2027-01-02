package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	DefaultMaxConcurrentUploads = 4
	DefaultMaxSpoolBytes        = 256 << 20 // 256 MiB across active upload spools
	spoolCopyBufSize            = 32 * 1024
)

// Spool manages bounded, private temporary upload files under <data-dir>/tmp/uploads.
type Spool struct {
	root        *os.Root
	slots       chan struct{}
	maxBytes    int64
	activeBytes atomic.Int64
	seq         atomic.Uint64
}

// OpenSpool creates/opens <data-dir>/tmp/uploads via os.Root and purges leftover files.
func OpenSpool(dataRoot *os.Root, maxConcurrent int, maxBytes int64) (*Spool, error) {
	if dataRoot == nil {
		return nil, errors.New("Datenverzeichnis fehlt")
	}
	if maxConcurrent <= 0 {
		maxConcurrent = DefaultMaxConcurrentUploads
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxSpoolBytes
	}
	if err := ensureDir(dataRoot, "tmp"); err != nil {
		return nil, err
	}
	tmpRoot, err := dataRoot.OpenRoot("tmp")
	if err != nil {
		return nil, err
	}
	defer tmpRoot.Close()

	if err := ensureDir(tmpRoot, "uploads"); err != nil {
		return nil, err
	}
	uploadRoot, err := tmpRoot.OpenRoot("uploads")
	if err != nil {
		return nil, err
	}
	s := &Spool{
		root:     uploadRoot,
		slots:    make(chan struct{}, maxConcurrent),
		maxBytes: maxBytes,
	}
	if _, err := s.Purge(); err != nil {
		_ = uploadRoot.Close()
		return nil, err
	}
	return s, nil
}

func ensureDir(parent *os.Root, name string) error {
	info, err := parent.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return parent.Mkdir(name, 0o700)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Verzeichnis %s darf kein symbolischer Link sein", name)
	}
	return nil
}

// Close releases the underlying os.Root handle.
func (s *Spool) Close() error {
	if s.root == nil {
		return nil
	}
	return s.root.Close()
}

// ActiveBytes returns the total byte volume currently held in active upload spools.
func (s *Spool) ActiveBytes() int64 {
	return s.activeBytes.Load()
}

// Purge removes all leftover temporary files inside tmp/uploads (safe at startup under radix.lock).
func (s *Spool) Purge() (int, error) {
	removed := 0
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	var errs error
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err := s.root.Remove(entry.Name()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = errors.Join(errs, err)
		} else {
			removed++
		}
	}
	return removed, errs
}

// SpoolFile represents a validated temporary upload file that cleans itself up on Close.
type SpoolFile struct {
	File   *os.File
	Size   int64
	SHA256 string

	spool    *Spool
	name     string
	reserved int64
	once     sync.Once
}

// Close closes and removes the temporary file and releases its concurrency slot and byte budget.
func (f *SpoolFile) Close() error {
	var err error
	f.once.Do(func() {
		if f.File != nil {
			err = f.File.Close()
		}
		if f.spool != nil && f.name != "" {
			if remErr := f.spool.root.Remove(f.name); remErr != nil && !errors.Is(remErr, fs.ErrNotExist) {
				err = errors.Join(err, remErr)
			}
		}
		if f.spool != nil {
			if f.reserved > 0 {
				f.spool.activeBytes.Add(-f.reserved)
				f.reserved = 0
			}
			<-f.spool.slots
		}
	})
	return err
}

// Acquire streams r into a private temporary file up to maxFileBytes while computing SHA-256
// and enforcing both concurrency and total spool byte budgets.
func (s *Spool) Acquire(ctx context.Context, r io.Reader, maxFileBytes int64) (*SpoolFile, error) {
	if maxFileBytes <= 0 || maxFileBytes > MaxFileBytes {
		maxFileBytes = MaxFileBytes
	}
	select {
	case s.slots <- struct{}{}:
	default:
		// Brief wait before rejecting with ErrSpoolBusy so short bursts succeed cleanly.
		timer := time.NewTimer(250 * time.Millisecond)
		select {
		case s.slots <- struct{}{}:
			timer.Stop()
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
			return nil, ErrSpoolBusy
		}
	}

	name := fmt.Sprintf("upload-%d-%d-%d.spool", os.Getpid(), time.Now().UnixNano(), s.seq.Add(1))
	file, err := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		<-s.slots
		return nil, err
	}

	sf := &SpoolFile{
		File:  file,
		spool: s,
		name:  name,
	}

	hasher := sha256.New()
	buf := make([]byte, spoolCopyBufSize)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			_ = sf.Close()
			return nil, err
		}
		n, readErr := r.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			total += int64(n)
			if total > maxFileBytes {
				_ = sf.Close()
				return nil, ErrPayloadTooLarge
			}
			if !s.reserveBytes(int64(n)) {
				_ = sf.Close()
				return nil, ErrSpoolBusy
			}
			sf.reserved += int64(n)
			written, writeErr := file.Write(chunk)
			if writeErr != nil {
				_ = sf.Close()
				return nil, writeErr
			}
			if written != n {
				_ = sf.Close()
				return nil, io.ErrShortWrite
			}
			_, _ = hasher.Write(chunk)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = sf.Close()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			var maxBytesErr *http.MaxBytesError
			if errors.As(readErr, &maxBytesErr) {
				return nil, ErrPayloadTooLarge
			}
			return nil, readErr
		}
	}

	sf.Size = total
	sf.SHA256 = hex.EncodeToString(hasher.Sum(nil))
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		_ = sf.Close()
		return nil, err
	}
	return sf, nil
}

func (s *Spool) reserveBytes(delta int64) bool {
	for {
		cur := s.activeBytes.Load()
		if cur+delta > s.maxBytes {
			return false
		}
		if s.activeBytes.CompareAndSwap(cur, cur+delta) {
			return true
		}
	}
}
