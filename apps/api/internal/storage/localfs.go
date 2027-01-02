package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const tempFilePrefix = ".tmp-"

// LocalFSAdapter implements BlobStore on top of Go's os.OpenRoot for local desktop and
// single-node installations without external dependencies (ADR 0013).
type LocalFSAdapter struct {
	root  *os.Root
	putMu sync.Mutex
	seq   atomic.Uint64
}

// OpenLocalFS opens (and if needed creates) an isolated subdirectory under parent via os.Root.
func OpenLocalFS(parent *os.Root, subdir string) (*LocalFSAdapter, error) {
	if parent == nil || subdir == "" || strings.ContainsAny(subdir, "/\\\x00") || subdir == "." || subdir == ".." {
		return nil, ErrInvalidKey
	}
	info, err := parent.Lstat(subdir)
	if errors.Is(err, fs.ErrNotExist) {
		if err := parent.Mkdir(subdir, 0o700); err != nil {
			return nil, mapFSError(err)
		}
	} else if err != nil {
		return nil, mapFSError(err)
	} else if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%w: Speicherverzeichnis darf kein symbolischer Link sein", ErrPermission)
	}
	root, err := parent.OpenRoot(subdir)
	if err != nil {
		return nil, mapFSError(err)
	}
	return &LocalFSAdapter{root: root}, nil
}

// OpenLocalFSDir opens a standalone directory via os.OpenRoot (useful for tests and tools).
func OpenLocalFSDir(dir string) (*LocalFSAdapter, error) {
	if info, err := os.Lstat(dir); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return nil, fmt.Errorf("%w: Speicherverzeichnis darf kein symbolischer Link sein", ErrPermission)
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, mapFSError(err)
		}
	} else {
		return nil, mapFSError(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, mapFSError(err)
	}
	return &LocalFSAdapter{root: root}, nil
}

// Close releases the underlying os.Root handle.
func (s *LocalFSAdapter) Close() error {
	if s.root == nil {
		return nil
	}
	return s.root.Close()
}

// PurgeTempFiles removes leftover internal .tmp-* files from interrupted Put calls at startup.
func (s *LocalFSAdapter) PurgeTempFiles() (int, error) {
	removed := 0
	var walkErr error
	err := fs.WalkDir(s.root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), tempFilePrefix) {
			if remErr := s.root.Remove(p); remErr != nil && !errors.Is(remErr, fs.ErrNotExist) {
				walkErr = errors.Join(walkErr, remErr)
			} else {
				removed++
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return removed, mapFSError(err)
	}
	if walkErr != nil {
		return removed, mapFSError(walkErr)
	}
	return removed, nil
}

// Put streams an immutable object into a temporary file, validates exact size and SHA-256,
// fsyncs the file and parent directory, and publishes it atomically under key.
func (s *LocalFSAdapter) Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return ObjectInfo{}, err
	}
	if r == nil || opts.Size <= 0 || !ValidateSHA256(opts.SHA256) {
		return ObjectInfo{}, fmt.Errorf("%w: ungültige Put-Optionen", ErrInvalidKey)
	}

	dir := path.Dir(key)
	if err := s.root.MkdirAll(dir, 0o700); err != nil {
		return ObjectInfo{}, mapFSError(err)
	}

	tmpName := path.Join(dir, fmt.Sprintf("%s%d-%d-%d", tempFilePrefix, os.Getpid(), time.Now().UnixNano(), s.seq.Add(1)))
	tmpFile, err := s.root.OpenFile(tmpName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return ObjectInfo{}, mapFSError(err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmpFile.Close()
			_ = s.root.Remove(tmpName)
		}
	}()

	hasher := sha256.New()
	limited := io.LimitReader(r, opts.Size+1)
	written, err := CopyWithContext(ctx, io.MultiWriter(tmpFile, hasher), limited)
	if err != nil {
		return ObjectInfo{}, mapFSError(err)
	}
	if written != opts.Size {
		return ObjectInfo{}, ErrSizeMismatch
	}
	sum := hex.EncodeToString(hasher.Sum(nil))
	if sum != opts.SHA256 {
		return ObjectInfo{}, ErrChecksumMismatch
	}
	if err := tmpFile.Sync(); err != nil {
		return ObjectInfo{}, mapFSError(err)
	}
	if err := tmpFile.Close(); err != nil {
		return ObjectInfo{}, mapFSError(err)
	}

	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, ClassifyContextErr(err)
	}

	s.putMu.Lock()
	defer s.putMu.Unlock()

	if opts.IfNotExists {
		if _, err := s.root.Lstat(key); err == nil {
			return ObjectInfo{}, ErrAlreadyExists
		} else if !errors.Is(err, fs.ErrNotExist) {
			return ObjectInfo{}, mapFSError(err)
		}
		// Prefer kernel-enforced non-overwriting Link + Remove when supported.
		if err := s.root.Link(tmpName, key); err == nil {
			_ = s.root.Remove(tmpName)
			cleanup = false
		} else if errors.Is(err, fs.ErrExist) {
			return ObjectInfo{}, ErrAlreadyExists
		} else if isLinkUnsupported(err) {
			if renErr := s.root.Rename(tmpName, key); renErr != nil {
				return ObjectInfo{}, mapFSError(renErr)
			}
			cleanup = false
		} else {
			return ObjectInfo{}, mapFSError(err)
		}
	} else {
		if err := s.root.Rename(tmpName, key); err != nil {
			return ObjectInfo{}, mapFSError(err)
		}
		cleanup = false
	}

	if err := syncDir(s.root, dir); err != nil {
		return ObjectInfo{}, mapFSError(err)
	}

	info, err := s.root.Lstat(key)
	if err != nil {
		return ObjectInfo{}, mapFSError(err)
	}
	return ObjectInfo{
		Key:          key,
		Size:         written,
		ContentType:  opts.ContentType,
		SHA256:       sum,
		ETag:         formatETag(written, info.ModTime()),
		LastModified: info.ModTime().UTC(),
	}, nil
}

// Stat returns metadata for a stored object without reading its body.
func (s *LocalFSAdapter) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return ObjectInfo{}, err
	}
	info, err := s.root.Lstat(key)
	if errors.Is(err, fs.ErrNotExist) {
		return ObjectInfo{}, ErrNotFound
	}
	if err != nil {
		return ObjectInfo{}, mapFSError(err)
	}
	if !info.Mode().IsRegular() {
		return ObjectInfo{}, ErrInvalidKey
	}
	return ObjectInfo{
		Key:          key,
		Size:         info.Size(),
		ETag:         formatETag(info.Size(), info.ModTime()),
		LastModified: info.ModTime().UTC(),
	}, nil
}

// Open opens the full immutable object stream.
func (s *LocalFSAdapter) Open(ctx context.Context, key string) (ObjectStream, error) {
	if err := ctx.Err(); err != nil {
		return ObjectStream{}, ClassifyContextErr(err)
	}
	file, info, err := s.openRegular(key)
	if err != nil {
		return ObjectStream{}, err
	}
	size := info.Size()
	return ObjectStream{
		Body:        &ctxReadCloser{ctx: ctx, r: file, closer: file},
		TotalSize:   size,
		RangeStart:  0,
		RangeLength: size,
		ETag:        formatETag(size, info.ModTime()),
	}, nil
}

// OpenRange opens an inclusive byte range [Start, End] (End < 0 means until EOF).
func (s *LocalFSAdapter) OpenRange(ctx context.Context, key string, rng ByteRange) (ObjectStream, error) {
	if err := ctx.Err(); err != nil {
		return ObjectStream{}, ClassifyContextErr(err)
	}
	if rng.Start < 0 || (rng.End >= 0 && rng.End < rng.Start) {
		return ObjectStream{}, ErrInvalidRange
	}
	file, info, err := s.openRegular(key)
	if err != nil {
		return ObjectStream{}, err
	}
	total := info.Size()
	if total <= 0 || rng.Start >= total {
		_ = file.Close()
		return ObjectStream{}, ErrInvalidRange
	}
	end := rng.End
	if end < 0 || end >= total {
		end = total - 1
	}
	length := end - rng.Start + 1
	if _, err := file.Seek(rng.Start, io.SeekStart); err != nil {
		_ = file.Close()
		return ObjectStream{}, mapFSError(err)
	}
	return ObjectStream{
		Body:        &ctxReadCloser{ctx: ctx, r: io.LimitReader(file, length), closer: file},
		TotalSize:   total,
		RangeStart:  rng.Start,
		RangeLength: length,
		ETag:        formatETag(total, info.ModTime()),
	}, nil
}

// Delete removes an object idempotently (missing object returns nil) and prunes empty project directories.
func (s *LocalFSAdapter) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return ClassifyContextErr(err)
	}
	if err := ValidateKey(key); err != nil {
		return err
	}
	if info, err := s.root.Lstat(key); err == nil {
		if info.IsDir() {
			return ErrInvalidKey
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else {
		return mapFSError(err)
	}
	if err := s.root.Remove(key); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return mapFSError(err)
	}
	s.pruneEmptyParents(path.Dir(key))
	return nil
}

// ListPrefix lists stored objects lexicographically under opts.Prefix.
func (s *LocalFSAdapter) ListPrefix(ctx context.Context, opts ListOptions) (ListPage, error) {
	if err := ctx.Err(); err != nil {
		return ListPage{}, ClassifyContextErr(err)
	}
	if err := ValidatePrefix(opts.Prefix); err != nil {
		return ListPage{}, err
	}
	maxKeys := opts.MaxKeys
	if maxKeys <= 0 || maxKeys > DefaultListMaxKeys {
		maxKeys = DefaultListMaxKeys
	}

	walkRoot := listWalkRoot(opts.Prefix)
	if _, err := s.root.Lstat(walkRoot); errors.Is(err, fs.ErrNotExist) {
		return ListPage{Objects: []ObjectInfo{}}, nil
	} else if err != nil {
		return ListPage{}, mapFSError(err)
	}

	var matched []ObjectInfo
	err := fs.WalkDir(s.root.FS(), walkRoot, func(p string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ClassifyContextErr(ctxErr)
		}
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || strings.HasPrefix(d.Name(), tempFilePrefix) {
			return nil
		}
		if !strings.HasPrefix(p, opts.Prefix) || p <= opts.AfterKey {
			return nil
		}
		info, statErr := d.Info()
		if statErr != nil {
			if errors.Is(statErr, fs.ErrNotExist) {
				return nil
			}
			return statErr
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		matched = append(matched, ObjectInfo{
			Key:          p,
			Size:         info.Size(),
			ETag:         formatETag(info.Size(), info.ModTime()),
			LastModified: info.ModTime().UTC(),
		})
		return nil
	})
	if err != nil {
		return ListPage{}, mapFSError(err)
	}

	sort.Slice(matched, func(i, j int) bool { return matched[i].Key < matched[j].Key })
	page := ListPage{Objects: matched}
	if len(matched) > maxKeys {
		page.Objects = matched[:maxKeys]
		page.Truncated = true
		page.NextCursor = page.Objects[maxKeys-1].Key
	}
	if page.Objects == nil {
		page.Objects = []ObjectInfo{}
	}
	return page, nil
}

func (s *LocalFSAdapter) openRegular(key string) (*os.File, fs.FileInfo, error) {
	if err := ValidateKey(key); err != nil {
		return nil, nil, err
	}
	lstatInfo, err := s.root.Lstat(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, mapFSError(err)
	}
	if !lstatInfo.Mode().IsRegular() {
		return nil, nil, ErrInvalidKey
	}
	file, err := s.root.Open(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, mapFSError(err)
	}
	openInfo, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, mapFSError(err)
	}
	if !openInfo.Mode().IsRegular() || !os.SameFile(lstatInfo, openInfo) {
		_ = file.Close()
		return nil, nil, ErrInvalidKey
	}
	return file, openInfo, nil
}

func (s *LocalFSAdapter) pruneEmptyParents(dir string) {
	// Never remove the top-level scope directories ("media", "originals", "derived").
	for dir != "." && dir != "/" && strings.Contains(dir, "/") {
		if err := s.root.Remove(dir); err != nil {
			return
		}
		dir = path.Dir(dir)
	}
}

func listWalkRoot(prefix string) string {
	trimmed := strings.TrimSuffix(prefix, "/")
	if strings.HasSuffix(prefix, "/") {
		return trimmed
	}
	return path.Dir(trimmed)
}

func formatETag(size int64, modTime time.Time) string {
	return fmt.Sprintf(`"%x-%x"`, size, modTime.UTC().UnixNano())
}

type ctxReadCloser struct {
	ctx    context.Context
	r      io.Reader
	closer io.Closer
}

func (c *ctxReadCloser) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, ClassifyContextErr(err)
	}
	n, err := c.r.Read(p)
	if err != nil && err != io.EOF && c.ctx.Err() != nil {
		return n, ClassifyContextErr(c.ctx.Err())
	}
	return n, err
}

func (c *ctxReadCloser) Close() error {
	return c.closer.Close()
}
