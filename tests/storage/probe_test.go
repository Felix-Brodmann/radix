// Isolated feasibility probes for Stage 4.8.1 (Storage Architecture & Media Concept).
// Uses only the Go standard library, synthetic PDFs and temporary directories.
// Live AWS SDK for Go v2 + SeaweedFS container integration tests are deferred to Stage 4.8.4.
package storageprobe

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var (
	errInvalidKey       = errors.New("invalid object key")
	errNotFound         = errors.New("object not found")
	errAlreadyExists    = errors.New("object already exists")
	errInvalidRange     = errors.New("invalid byte range")
	errSizeMismatch     = errors.New("object size mismatch")
	errChecksumMismatch = errors.New("object checksum mismatch")
	errTransient        = errors.New("transient storage error")
)

type objectInfo struct {
	Key         string
	Size        int64
	ContentType string
	SHA256      string
}

type putOptions struct {
	Size        int64
	ContentType string
	SHA256      string
	IfNotExists bool
}

type byteRange struct {
	Start int64
	End   int64 // inclusive, or -1 for EOF
}

type objectStream struct {
	Body        io.ReadCloser
	TotalSize   int64
	RangeStart  int64
	RangeLength int64
	ContentType string
}

type listPage struct {
	Objects    []objectInfo
	NextCursor string
	Truncated  bool
}

type blobStore interface {
	Put(ctx context.Context, key string, r io.Reader, opts putOptions) (objectInfo, error)
	Stat(ctx context.Context, key string) (objectInfo, error)
	Open(ctx context.Context, key string) (objectStream, error)
	OpenRange(ctx context.Context, key string, rng byteRange) (objectStream, error)
	Delete(ctx context.Context, key string) error
	ListPrefix(ctx context.Context, prefix, afterKey string, maxKeys int) (listPage, error)
	Close() error
}

func validateKey(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") ||
		strings.Contains(key, "\\") || strings.Contains(key, "\x00") {
		return errInvalidKey
	}
	if !strings.HasPrefix(key, "media/") && !strings.HasPrefix(key, "originals/") && !strings.HasPrefix(key, "derived/") {
		return errInvalidKey
	}
	parts := strings.Split(key, "/")
	if len(parts) < 3 {
		return errInvalidKey
	}
	for _, segment := range parts {
		if segment == "" || segment == "." || segment == ".." {
			return errInvalidKey
		}
		for i := 0; i < len(segment); i++ {
			c := segment[i]
			valid := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.'
			if !valid {
				return errInvalidKey
			}
		}
	}
	return nil
}

func validatePrefix(prefix string) error {
	if prefix == "" || strings.HasPrefix(prefix, "/") || strings.Contains(prefix, "\\") ||
		strings.Contains(prefix, "..") || strings.Contains(prefix, "\x00") {
		return errInvalidKey
	}
	if !strings.HasPrefix(prefix, "media/") && !strings.HasPrefix(prefix, "originals/") && !strings.HasPrefix(prefix, "derived/") {
		return errInvalidKey
	}
	return nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, 32*1024)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			written, writeErr := dst.Write(buf[:n])
			total += int64(written)
			if writeErr != nil {
				return total, writeErr
			}
			if written != n {
				return total, io.ErrShortWrite
			}
		}
		if readErr == io.EOF {
			return total, nil
		}
		if readErr != nil {
			return total, readErr
		}
	}
}

// --- Prototype 1: LocalFSAdapter using Go stdlib os.OpenRoot ---

type localRootStore struct {
	root    *os.Root
	baseDir string
	putMu   sync.Mutex
	seq     atomic.Uint64
}

func newLocalRootStore(dir string) (*localRootStore, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &localRootStore{root: root, baseDir: dir}, nil
}

func (s *localRootStore) Close() error {
	return s.root.Close()
}

func (s *localRootStore) Put(ctx context.Context, key string, r io.Reader, opts putOptions) (objectInfo, error) {
	if err := validateKey(key); err != nil {
		return objectInfo{}, err
	}
	if opts.Size <= 0 || len(opts.SHA256) != 64 {
		return objectInfo{}, fmt.Errorf("invalid put options")
	}
	dir := path.Dir(key)
	if err := s.root.MkdirAll(dir, 0o700); err != nil {
		return objectInfo{}, err
	}
	tmpName := path.Join(dir, fmt.Sprintf(".tmp-%d-%d", time.Now().UnixNano(), s.seq.Add(1)))
	tmpFile, err := s.root.OpenFile(tmpName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return objectInfo{}, err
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
	written, err := copyWithContext(ctx, io.MultiWriter(tmpFile, hasher), limited)
	if err != nil {
		return objectInfo{}, err
	}
	if written != opts.Size {
		return objectInfo{}, errSizeMismatch
	}
	sum := hex.EncodeToString(hasher.Sum(nil))
	if sum != opts.SHA256 {
		return objectInfo{}, errChecksumMismatch
	}
	if err := tmpFile.Sync(); err != nil {
		return objectInfo{}, err
	}
	if err := tmpFile.Close(); err != nil {
		return objectInfo{}, err
	}

	s.putMu.Lock()
	defer s.putMu.Unlock()
	if opts.IfNotExists {
		if _, err := s.root.Lstat(key); err == nil {
			return objectInfo{}, errAlreadyExists
		} else if !errors.Is(err, fs.ErrNotExist) {
			return objectInfo{}, err
		}
	}
	if err := s.root.Rename(tmpName, key); err != nil {
		return objectInfo{}, err
	}
	cleanup = false
	return objectInfo{Key: key, Size: written, ContentType: opts.ContentType, SHA256: sum}, nil
}

func (s *localRootStore) Stat(_ context.Context, key string) (objectInfo, error) {
	if err := validateKey(key); err != nil {
		return objectInfo{}, err
	}
	info, err := s.root.Lstat(key)
	if errors.Is(err, fs.ErrNotExist) {
		return objectInfo{}, errNotFound
	}
	if err != nil {
		return objectInfo{}, err
	}
	if !info.Mode().IsRegular() {
		return objectInfo{}, errInvalidKey
	}
	return objectInfo{Key: key, Size: info.Size()}, nil
}

func (s *localRootStore) Open(_ context.Context, key string) (objectStream, error) {
	if err := validateKey(key); err != nil {
		return objectStream{}, err
	}
	file, err := s.root.Open(key)
	if errors.Is(err, fs.ErrNotExist) {
		return objectStream{}, errNotFound
	}
	if err != nil {
		return objectStream{}, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = file.Close()
		if err != nil {
			return objectStream{}, err
		}
		return objectStream{}, errInvalidKey
	}
	return objectStream{Body: file, TotalSize: info.Size(), RangeStart: 0, RangeLength: info.Size()}, nil
}

type limitedReadCloser struct {
	io.Reader
	io.Closer
}

func (s *localRootStore) OpenRange(_ context.Context, key string, rng byteRange) (objectStream, error) {
	if err := validateKey(key); err != nil {
		return objectStream{}, err
	}
	file, err := s.root.Open(key)
	if errors.Is(err, fs.ErrNotExist) {
		return objectStream{}, errNotFound
	}
	if err != nil {
		return objectStream{}, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = file.Close()
		return objectStream{}, errInvalidKey
	}
	total := info.Size()
	start, end, err := normalizeRange(rng, total)
	if err != nil {
		_ = file.Close()
		return objectStream{}, err
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		_ = file.Close()
		return objectStream{}, err
	}
	length := end - start + 1
	return objectStream{
		Body:        limitedReadCloser{Reader: io.LimitReader(file, length), Closer: file},
		TotalSize:   total,
		RangeStart:  start,
		RangeLength: length,
	}, nil
}

func normalizeRange(rng byteRange, total int64) (int64, int64, error) {
	if total <= 0 || rng.Start < 0 || rng.Start >= total {
		return 0, 0, errInvalidRange
	}
	end := rng.End
	if end < 0 || end >= total {
		end = total - 1
	}
	if end < rng.Start {
		return 0, 0, errInvalidRange
	}
	return rng.Start, end, nil
}

func (s *localRootStore) Delete(_ context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	err := s.root.Remove(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s *localRootStore) ListPrefix(_ context.Context, prefix, afterKey string, maxKeys int) (listPage, error) {
	if err := validatePrefix(prefix); err != nil {
		return listPage{}, err
	}
	if maxKeys <= 0 {
		maxKeys = 1000
	}
	var all []objectInfo
	err := fs.WalkDir(s.root.FS(), ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || strings.HasPrefix(path.Base(p), ".tmp-") {
			return nil
		}
		if !strings.HasPrefix(p, prefix) || (afterKey != "" && p <= afterKey) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		all = append(all, objectInfo{Key: p, Size: info.Size()})
		return nil
	})
	if err != nil {
		return listPage{}, err
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Key < all[j].Key })
	if len(all) > maxKeys {
		return listPage{Objects: all[:maxKeys], NextCursor: all[maxKeys-1].Key, Truncated: true}, nil
	}
	return listPage{Objects: all}, nil
}

// --- Prototype 2: S3 Path-Style HTTP Wire Server & Client (offline wire-protocol probe) ---

type s3MemObject struct {
	data        []byte
	contentType string
	sha256Hex   string
}

type fakeS3Server struct {
	mu          sync.Mutex
	bucket      string
	objects     map[string]s3MemObject
	failDeletes atomic.Bool
	failPuts    atomic.Bool
}

type handlerTransport struct {
	handler http.Handler
}

func (t handlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.Context().Err(); err != nil {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, err
	}
	rec := httptest.NewRecorder()
	// Run ServeHTTP directly against the request to exercise the full HTTP wire contract
	// without requiring loopback TCP sockets in restricted sandboxes.
	t.handler.ServeHTTP(rec, req)
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}

func newFakeS3Server(bucket string) (*fakeS3Server, *http.Client, string) {
	srv := &fakeS3Server{bucket: bucket, objects: make(map[string]s3MemObject)}
	client := &http.Client{Transport: handlerTransport{handler: srv}}
	return srv, client, "http://s3.local.test:8333"
}

func (f *fakeS3Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/")
	bucket, key, hasSlash := strings.Cut(trimmed, "/")
	if bucket != f.bucket {
		http.Error(w, "NoSuchBucket", http.StatusNotFound)
		return
	}
	if !hasSlash || key == "" {
		if r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2" {
			f.handleList(w, r)
			return
		}
		http.Error(w, "MethodNotAllowed", http.StatusMethodNotAllowed)
		return
	}

	switch r.Method {
	case http.MethodPut:
		if f.failPuts.Load() {
			http.Error(w, "ServiceUnavailable", http.StatusServiceUnavailable)
			return
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			if errors.Is(err, errSizeMismatch) || errors.Is(err, errChecksumMismatch) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, "IncompleteBody", http.StatusBadRequest)
			return
		}
		sum := sha256.Sum256(data)
		wantB64 := r.Header.Get("x-amz-checksum-sha256")
		if wantB64 != "" && wantB64 != base64.StdEncoding.EncodeToString(sum[:]) {
			http.Error(w, "BadDigest", http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("If-None-Match") == "*" {
			if _, exists := f.objects[key]; exists {
				http.Error(w, "PreconditionFailed", http.StatusPreconditionFailed)
				return
			}
		}
		f.objects[key] = s3MemObject{
			data:        data,
			contentType: r.Header.Get("Content-Type"),
			sha256Hex:   hex.EncodeToString(sum[:]),
		}
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
		w.WriteHeader(http.StatusOK)

	case http.MethodHead, http.MethodGet:
		f.mu.Lock()
		obj, ok := f.objects[key]
		f.mu.Unlock()
		if !ok {
			http.Error(w, "NoSuchKey", http.StatusNotFound)
			return
		}
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Type", obj.contentType)
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", strconv.Itoa(len(obj.data)))
			w.WriteHeader(http.StatusOK)
			return
		}
		if rngHeader := r.Header.Get("Range"); rngHeader != "" {
			start, end, err := parseHTTPRange(rngHeader, int64(len(obj.data)))
			if err != nil {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(obj.data)))
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			slice := obj.data[start : end+1]
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(obj.data)))
			w.Header().Set("Content-Length", strconv.Itoa(len(slice)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(slice)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(obj.data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(obj.data)

	case http.MethodDelete:
		if f.failDeletes.Load() {
			http.Error(w, "ServiceUnavailable", http.StatusServiceUnavailable)
			return
		}
		f.mu.Lock()
		delete(f.objects, key)
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "MethodNotAllowed", http.StatusMethodNotAllowed)
	}
}

func (f *fakeS3Server) handleList(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("prefix")
	after := r.URL.Query().Get("start-after")
	maxKeys, _ := strconv.Atoi(r.URL.Query().Get("max-keys"))
	if maxKeys <= 0 {
		maxKeys = 1000
	}
	f.mu.Lock()
	var keys []string
	for k := range f.objects {
		if strings.HasPrefix(k, prefix) && (after == "" || k > after) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	truncated := len(keys) > maxKeys
	if truncated {
		keys = keys[:maxKeys]
	}
	items := make([]objectInfo, 0, len(keys))
	for _, k := range keys {
		obj := f.objects[k]
		items = append(items, objectInfo{Key: k, Size: int64(len(obj.data)), ContentType: obj.contentType, SHA256: obj.sha256Hex})
	}
	f.mu.Unlock()
	page := listPage{Objects: items, Truncated: truncated}
	if truncated && len(items) > 0 {
		page.NextCursor = items[len(items)-1].Key
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(page)
}

func parseHTTPRange(header string, total int64) (int64, int64, error) {
	if !strings.HasPrefix(header, "bytes=") {
		return 0, 0, errInvalidRange
	}
	spec := strings.TrimPrefix(header, "bytes=")
	if strings.Contains(spec, ",") {
		return 0, 0, errInvalidRange
	}
	left, right, ok := strings.Cut(spec, "-")
	if !ok {
		return 0, 0, errInvalidRange
	}
	if left == "" {
		suffix, err := strconv.ParseInt(right, 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, errInvalidRange
		}
		if suffix > total {
			suffix = total
		}
		return total - suffix, total - 1, nil
	}
	start, err := strconv.ParseInt(left, 10, 64)
	if err != nil {
		return 0, 0, errInvalidRange
	}
	end := int64(-1)
	if right != "" {
		end, err = strconv.ParseInt(right, 10, 64)
		if err != nil {
			return 0, 0, errInvalidRange
		}
	}
	return normalizeRange(byteRange{Start: start, End: end}, total)
}

type httpS3WireStore struct {
	endpoint string
	bucket   string
	client   *http.Client
}

func (c *httpS3WireStore) Close() error { return nil }

func (c *httpS3WireStore) objectURL(key string) string {
	return strings.TrimRight(c.endpoint, "/") + "/" + c.bucket + "/" + key
}

func (c *httpS3WireStore) Put(ctx context.Context, key string, r io.Reader, opts putOptions) (objectInfo, error) {
	if err := validateKey(key); err != nil {
		return objectInfo{}, err
	}
	if opts.Size <= 0 || len(opts.SHA256) != 64 {
		return objectInfo{}, fmt.Errorf("invalid put options")
	}
	sumBytes, err := hex.DecodeString(opts.SHA256)
	if err != nil {
		return objectInfo{}, err
	}
	// Verify stream size + SHA-256 while streaming into request pipe.
	pr, pw := io.Pipe()
	var pipeErrMu sync.Mutex
	var pipeErr error
	setPipeErr := func(e error) {
		pipeErrMu.Lock()
		pipeErr = e
		pipeErrMu.Unlock()
	}
	go func() {
		hasher := sha256.New()
		written, copyErr := copyWithContext(ctx, io.MultiWriter(pw, hasher), io.LimitReader(r, opts.Size+1))
		if copyErr != nil {
			setPipeErr(copyErr)
			_ = pw.CloseWithError(copyErr)
			return
		}
		if written != opts.Size {
			setPipeErr(errSizeMismatch)
			_ = pw.CloseWithError(errSizeMismatch)
			return
		}
		if hex.EncodeToString(hasher.Sum(nil)) != opts.SHA256 {
			setPipeErr(errChecksumMismatch)
			_ = pw.CloseWithError(errChecksumMismatch)
			return
		}
		_ = pw.Close()
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.objectURL(key), pr)
	if err != nil {
		return objectInfo{}, err
	}
	req.ContentLength = opts.Size
	req.Header.Set("Content-Type", opts.ContentType)
	req.Header.Set("x-amz-checksum-sha256", base64.StdEncoding.EncodeToString(sumBytes))
	if opts.IfNotExists {
		req.Header.Set("If-None-Match", "*")
	}
	resp, err := c.client.Do(req)
	pipeErrMu.Lock()
	streamErr := pipeErr
	pipeErrMu.Unlock()
	if streamErr != nil {
		if resp != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		return objectInfo{}, streamErr
	}
	if err != nil {
		if ctx.Err() != nil {
			return objectInfo{}, ctx.Err()
		}
		return objectInfo{}, fmt.Errorf("%w: %v", errTransient, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	switch resp.StatusCode {
	case http.StatusOK:
		return objectInfo{Key: key, Size: opts.Size, ContentType: opts.ContentType, SHA256: opts.SHA256}, nil
	case http.StatusPreconditionFailed:
		return objectInfo{}, errAlreadyExists
	case http.StatusBadRequest:
		return objectInfo{}, errChecksumMismatch
	default:
		return objectInfo{}, fmt.Errorf("%w: status %d", errTransient, resp.StatusCode)
	}
}

func (c *httpS3WireStore) Stat(ctx context.Context, key string) (objectInfo, error) {
	if err := validateKey(key); err != nil {
		return objectInfo{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, c.objectURL(key), nil)
	if err != nil {
		return objectInfo{}, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return objectInfo{}, fmt.Errorf("%w: %v", errTransient, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return objectInfo{}, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return objectInfo{}, fmt.Errorf("%w: status %d", errTransient, resp.StatusCode)
	}
	return objectInfo{Key: key, Size: resp.ContentLength, ContentType: resp.Header.Get("Content-Type")}, nil
}

func (c *httpS3WireStore) Open(ctx context.Context, key string) (objectStream, error) {
	if err := validateKey(key); err != nil {
		return objectStream{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.objectURL(key), nil)
	if err != nil {
		return objectStream{}, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return objectStream{}, fmt.Errorf("%w: %v", errTransient, err)
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return objectStream{}, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return objectStream{}, fmt.Errorf("%w: status %d", errTransient, resp.StatusCode)
	}
	return objectStream{
		Body:        resp.Body,
		TotalSize:   resp.ContentLength,
		RangeStart:  0,
		RangeLength: resp.ContentLength,
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}

func (c *httpS3WireStore) OpenRange(ctx context.Context, key string, rng byteRange) (objectStream, error) {
	if err := validateKey(key); err != nil {
		return objectStream{}, err
	}
	if rng.Start < 0 || (rng.End >= 0 && rng.End < rng.Start) {
		return objectStream{}, errInvalidRange
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.objectURL(key), nil)
	if err != nil {
		return objectStream{}, err
	}
	rangeVal := fmt.Sprintf("bytes=%d-", rng.Start)
	if rng.End >= 0 {
		rangeVal = fmt.Sprintf("bytes=%d-%d", rng.Start, rng.End)
	}
	req.Header.Set("Range", rangeVal)
	resp, err := c.client.Do(req)
	if err != nil {
		return objectStream{}, fmt.Errorf("%w: %v", errTransient, err)
	}
	switch resp.StatusCode {
	case http.StatusNotFound:
		resp.Body.Close()
		return objectStream{}, errNotFound
	case http.StatusRequestedRangeNotSatisfiable:
		resp.Body.Close()
		return objectStream{}, errInvalidRange
	case http.StatusPartialContent:
		_, totalStr, ok := strings.Cut(resp.Header.Get("Content-Range"), "/")
		total, parseErr := strconv.ParseInt(totalStr, 10, 64)
		if !ok || parseErr != nil {
			resp.Body.Close()
			return objectStream{}, fmt.Errorf("%w: invalid content-range", errTransient)
		}
		return objectStream{
			Body:        resp.Body,
			TotalSize:   total,
			RangeStart:  rng.Start,
			RangeLength: resp.ContentLength,
			ContentType: resp.Header.Get("Content-Type"),
		}, nil
	default:
		resp.Body.Close()
		return objectStream{}, fmt.Errorf("%w: status %d", errTransient, resp.StatusCode)
	}
}

func (c *httpS3WireStore) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.objectURL(key), nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", errTransient, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return fmt.Errorf("%w: status %d", errTransient, resp.StatusCode)
}

func (c *httpS3WireStore) ListPrefix(ctx context.Context, prefix, afterKey string, maxKeys int) (listPage, error) {
	if err := validatePrefix(prefix); err != nil {
		return listPage{}, err
	}
	u := fmt.Sprintf("%s/%s?list-type=2&prefix=%s&start-after=%s&max-keys=%d",
		strings.TrimRight(c.endpoint, "/"), c.bucket, prefix, afterKey, maxKeys)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return listPage{}, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return listPage{}, fmt.Errorf("%w: %v", errTransient, err)
	}
	defer resp.Body.Close()
	var page listPage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return listPage{}, err
	}
	return page, nil
}

// --- Synthetic Multi-Page PDF Generator ---

func buildSyntheticPDF(pages int, padPerPage int) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, 0, 2+pages*2)
	addObj := func(id int, body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
	}
	addObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	var kids strings.Builder
	for i := 0; i < pages; i++ {
		fmt.Fprintf(&kids, "%d 0 R ", 3+i*2)
	}
	addObj(2, fmt.Sprintf("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), pages))
	padding := strings.Repeat("X", padPerPage)
	for i := 0; i < pages; i++ {
		pageObj := 3 + i*2
		contentObj := pageObj + 1
		addObj(pageObj, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R >>", contentObj))
		stream := fmt.Sprintf("%% Synthetic Radix Genealogy Test Page %d\n%% %s\n", i+1, padding)
		addObj(contentObj, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream))
	}
	xrefOffset := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xrefOffset)
	return buf.Bytes()
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// --- Tests ---

func TestStorageProbeCompliance(t *testing.T) {
	pdfBytes := buildSyntheticPDF(5, 4096)
	pdfSum := sha256Hex(pdfBytes)
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4")) || !bytes.Contains(pdfBytes[len(pdfBytes)-32:], []byte("%%EOF")) {
		t.Fatal("synthetic PDF lacks expected PDF header/EOF")
	}

	factories := []struct {
		name string
		make func(t *testing.T) blobStore
	}{
		{
			name: "LocalFS_osOpenRoot",
			make: func(t *testing.T) blobStore {
				store, err := newLocalRootStore(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = store.Close() })
				return store
			},
		},
		{
			name: "S3_PathStyle_WireProbe",
			make: func(t *testing.T) blobStore {
				_, client, endpoint := newFakeS3Server("radix-test-bucket")
				return &httpS3WireStore{endpoint: endpoint, bucket: "radix-test-bucket", client: client}
			},
		},
	}

	for _, factory := range factories {
		t.Run(factory.name, func(t *testing.T) {
			store := factory.make(t)
			ctx := context.Background()
			key := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000aa"

			// 1. Put synthetic multi-page PDF.
			info, err := store.Put(ctx, key, bytes.NewReader(pdfBytes), putOptions{
				Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
			})
			if err != nil {
				t.Fatalf("Put failed: %v", err)
			}
			if info.Size != int64(len(pdfBytes)) {
				t.Fatalf("got size %d, want %d", info.Size, len(pdfBytes))
			}

			// 2. Overwrite protection (IfNotExists).
			if _, err := store.Put(ctx, key, bytes.NewReader(pdfBytes), putOptions{
				Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
			}); !errors.Is(err, errAlreadyExists) {
				t.Fatalf("expected errAlreadyExists on overwrite, got %v", err)
			}

			// 3. Size & checksum validation.
			badKey := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000ab"
			if _, err := store.Put(ctx, badKey, bytes.NewReader(pdfBytes), putOptions{
				Size: int64(len(pdfBytes) - 10), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
			}); !errors.Is(err, errSizeMismatch) {
				t.Fatalf("expected errSizeMismatch, got %v", err)
			}
			if _, err := store.Put(ctx, badKey, bytes.NewReader(pdfBytes), putOptions{
				Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: strings.Repeat("0", 64), IfNotExists: true,
			}); !errors.Is(err, errChecksumMismatch) {
				t.Fatalf("expected errChecksumMismatch, got %v", err)
			}
			if _, err := store.Stat(ctx, badKey); !errors.Is(err, errNotFound) {
				t.Fatalf("failed Put left object behind: %v", err)
			}

			// 4. Full streaming download & SHA-256 verification.
			stream, err := store.Open(ctx, key)
			if err != nil {
				t.Fatalf("Open failed: %v", err)
			}
			gotAll, err := io.ReadAll(stream.Body)
			stream.Body.Close()
			if err != nil || sha256Hex(gotAll) != pdfSum {
				t.Fatalf("downloaded PDF mismatch: err=%v", err)
			}

			// 5. Byte-Range requests (head, middle, tail, invalid).
			for _, rng := range []byteRange{{0, 1023}, {4096, 8191}, {int64(len(pdfBytes) - 128), -1}} {
				rs, err := store.OpenRange(ctx, key, rng)
				if err != nil {
					t.Fatalf("OpenRange %+v failed: %v", rng, err)
				}
				chunk, err := io.ReadAll(rs.Body)
				rs.Body.Close()
				if err != nil {
					t.Fatalf("read range failed: %v", err)
				}
				end := rng.End
				if end < 0 {
					end = int64(len(pdfBytes)) - 1
				}
				want := pdfBytes[rng.Start : end+1]
				if !bytes.Equal(chunk, want) || rs.TotalSize != int64(len(pdfBytes)) {
					t.Fatalf("range %+v mismatch: got %d bytes, want %d bytes", rng, len(chunk), len(want))
				}
			}
			if _, err := store.OpenRange(ctx, key, byteRange{Start: int64(len(pdfBytes)), End: int64(len(pdfBytes) + 10)}); !errors.Is(err, errInvalidRange) {
				t.Fatalf("expected errInvalidRange, got %v", err)
			}

			// 6. Concurrent PutIfAbsent race (only 1 winner).
			raceKey := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000ac"
			var wg sync.WaitGroup
			var wins, conflicts atomic.Int32
			for i := 0; i < 6; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					_, err := store.Put(ctx, raceKey, bytes.NewReader(pdfBytes), putOptions{
						Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
					})
					if err == nil {
						wins.Add(1)
					} else if errors.Is(err, errAlreadyExists) {
						conflicts.Add(1)
					} else {
						t.Errorf("unexpected race error: %v", err)
					}
				}()
			}
			wg.Wait()
			if wins.Load() != 1 || conflicts.Load() != 5 {
				t.Fatalf("race result: wins=%d conflicts=%d, want 1 and 5", wins.Load(), conflicts.Load())
			}

			// 7. ListPrefix pagination.
			page1, err := store.ListPrefix(ctx, "media/01939cc9-0800-7000-8000-000000000001/", "", 1)
			if err != nil || len(page1.Objects) != 1 || !page1.Truncated {
				t.Fatalf("unexpected page1: %+v, err=%v", page1, err)
			}
			page2, err := store.ListPrefix(ctx, "media/01939cc9-0800-7000-8000-000000000001/", page1.NextCursor, 10)
			if err != nil || len(page2.Objects) != 1 || page2.Truncated {
				t.Fatalf("unexpected page2: %+v, err=%v", page2, err)
			}

			// 8. Idempotent Delete (existing + already missing).
			if err := store.Delete(ctx, key); err != nil {
				t.Fatalf("first Delete failed: %v", err)
			}
			if err := store.Delete(ctx, key); err != nil {
				t.Fatalf("second idempotent Delete failed: %v", err)
			}
			if _, err := store.Stat(ctx, key); !errors.Is(err, errNotFound) {
				t.Fatalf("expected errNotFound after Delete, got %v", err)
			}
		})
	}
}

func TestLocalFSSymlinkAndTraversalProtection(t *testing.T) {
	outsideDir := t.TempDir()
	secretPath := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(secretPath, []byte("DO-NOT-LEAK"), 0o600); err != nil {
		t.Fatal(err)
	}

	rootDir := t.TempDir()
	store, err := newLocalRootStore(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Create a symlink inside rootDir pointing to outside secret.
	projectDir := filepath.Join(rootDir, "media", "01939cc9-0800-7000-8000-000000000001")
	if err := os.MkdirAll(projectDir, 0o700); err != nil {
		t.Fatal(err)
	}
	escapeLink := filepath.Join(projectDir, "01939cc9-0800-7000-8000-0000000000ff")
	if err := os.Symlink(secretPath, escapeLink); err != nil {
		t.Skipf("symlink creation not permitted: %v", err)
	}

	// os.OpenRoot must reject reading through the escaping symlink.
	if _, err := store.Open(context.Background(), "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000ff"); err == nil {
		t.Fatal("expected symlink escape outside os.Root to be rejected")
	}

	// Key validation must reject traversal & unexpected prefixes.
	for _, bad := range []string{
		"",
		"/media/a/b",
		"media/../etc/passwd",
		"media/proj/../../secret",
		"media/proj\\file",
		"media/proj/file\x00.pdf",
		"unknown/proj/file",
		"media/proj/UPPERCASE",
	} {
		if err := validateKey(bad); !errors.Is(err, errInvalidKey) {
			t.Fatalf("key %q should fail with errInvalidKey, got %v", bad, err)
		}
	}
}

func TestHTTPRangeEndpointForPDFViewer(t *testing.T) {
	pdfBytes := buildSyntheticPDF(10, 16*1024)
	pdfSum := sha256Hex(pdfBytes)
	key := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000dd"

	store, err := newLocalRootStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.Put(context.Background(), key, bytes.NewReader(pdfBytes), putOptions{
		Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
	}); err != nil {
		t.Fatal(err)
	}

	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="kirchenbuch-1911.pdf"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")

		if rngHeader := r.Header.Get("Range"); rngHeader != "" {
			info, err := store.Stat(r.Context(), key)
			if err != nil {
				http.Error(w, "missing", http.StatusConflict)
				return
			}
			start, end, err := parseHTTPRange(rngHeader, info.Size)
			if err != nil {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", info.Size))
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			stream, err := store.OpenRange(r.Context(), key, byteRange{Start: start, End: end})
			if err != nil {
				http.Error(w, "range error", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			defer stream.Body.Close()
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, stream.TotalSize))
			w.Header().Set("Content-Length", strconv.FormatInt(stream.RangeLength, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.Copy(w, stream.Body)
			return
		}

		stream, err := store.Open(r.Context(), key)
		if err != nil {
			http.Error(w, "missing", http.StatusConflict)
			return
		}
		defer stream.Body.Close()
		w.Header().Set("Content-Length", strconv.FormatInt(stream.TotalSize, 10))
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, stream.Body)
	})
	apiClient := &http.Client{Transport: handlerTransport{handler: apiHandler}}

	// Simulated PDF.js 64 KiB chunk request.
	req, _ := http.NewRequest(http.MethodGet, "http://radix.local.test/content", nil)
	req.Header.Set("Range", "bytes=0-65535")
	resp, err := apiClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	chunk, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("got status %d, want 206", resp.StatusCode)
	}
	if resp.Header.Get("Accept-Ranges") != "bytes" || resp.Header.Get("X-Content-Type-Options") != "nosniff" ||
		resp.Header.Get("Cache-Control") != "no-store" || !strings.HasPrefix(resp.Header.Get("Content-Disposition"), "attachment;") {
		t.Fatalf("unexpected security/range headers: %v", resp.Header)
	}
	if !bytes.Equal(chunk, pdfBytes[:65536]) {
		t.Fatalf("PDF.js first chunk mismatch")
	}

	// Out-of-bounds range => 416.
	badReq, _ := http.NewRequest(http.MethodGet, "http://radix.local.test/content", nil)
	badReq.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", len(pdfBytes)+10, len(pdfBytes)+20))
	badResp, err := apiClient.Do(badReq)
	if err != nil {
		t.Fatal(err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("got status %d, want 416", badResp.StatusCode)
	}
}

type journalEntry struct {
	ID        string
	Op        string // publish | delete_object
	ObjectKey string
	State     string // writing | cleanup_pending | delete_pending | done
}

func TestInterruptedOperationsAndJournalRecovery(t *testing.T) {
	srv, client, endpoint := newFakeS3Server("radix-recovery-bucket")
	store := &httpS3WireStore{endpoint: endpoint, bucket: "radix-recovery-bucket", client: client}
	pdfBytes := buildSyntheticPDF(3, 2048)
	pdfSum := sha256Hex(pdfBytes)

	// Scenario 1: Context canceled mid-upload => no object committed.
	cancelCtx, cancel := context.WithCancel(context.Background())
	pr, pw := io.Pipe()
	go func() {
		_, _ = pw.Write(pdfBytes[:512])
		cancel()
		_ = pw.CloseWithError(context.Canceled)
	}()
	canceledKey := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000e1"
	if _, err := store.Put(cancelCtx, canceledKey, pr, putOptions{
		Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
	}); err == nil {
		t.Fatal("expected canceled Put to fail")
	}
	if _, err := store.Stat(context.Background(), canceledKey); !errors.Is(err, errNotFound) {
		t.Fatalf("canceled Put must not leave published object: %v", err)
	}

	// Scenario 2: Put succeeds, SQLite commit fails (412 / crash) => journal recovery cleans orphan.
	orphanKey := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000e2"
	committedMedia := map[string]bool{} // simulates SQLite media table
	journal := []*journalEntry{{ID: "j1", Op: "publish", ObjectKey: orphanKey, State: "writing"}}

	if _, err := store.Put(context.Background(), orphanKey, bytes.NewReader(pdfBytes), putOptions{
		Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
	}); err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	// Simulate SQLite commit failure (committedMedia stays empty) + recovery pass.
	recoverJournal := func() error {
		for _, entry := range journal {
			switch entry.State {
			case "writing", "cleanup_pending":
				// Golden Recovery Rule: delete ONLY if SQLite has no media reference.
				if committedMedia[entry.ObjectKey] {
					entry.State = "done"
					continue
				}
				if err := store.Delete(context.Background(), entry.ObjectKey); err != nil {
					return err
				}
				entry.State = "done"
			case "delete_pending":
				if err := store.Delete(context.Background(), entry.ObjectKey); err != nil {
					return err
				}
				entry.State = "done"
			}
		}
		return nil
	}
	if err := recoverJournal(); err != nil {
		t.Fatalf("recovery failed: %v", err)
	}
	if journal[0].State != "done" {
		t.Fatalf("expected journal done, got %s", journal[0].State)
	}
	if _, err := store.Stat(context.Background(), orphanKey); !errors.Is(err, errNotFound) {
		t.Fatalf("orphan object should be removed by recovery: %v", err)
	}

	// Scenario 3: DB delete committed, transient S3 outage during Delete, retry succeeds after outage ends.
	liveKey := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000e3"
	if _, err := store.Put(context.Background(), liveKey, bytes.NewReader(pdfBytes), putOptions{
		Size: int64(len(pdfBytes)), ContentType: "application/pdf", SHA256: pdfSum, IfNotExists: true,
	}); err != nil {
		t.Fatal(err)
	}
	delEntry := &journalEntry{ID: "j2", Op: "delete_object", ObjectKey: liveKey, State: "delete_pending"}
	journal = append(journal, delEntry)

	srv.failDeletes.Store(true)
	if err := recoverJournal(); !errors.Is(err, errTransient) {
		t.Fatalf("expected transient error during S3 delete outage, got %v", err)
	}
	if delEntry.State != "delete_pending" {
		t.Fatalf("entry must remain delete_pending during outage, got %s", delEntry.State)
	}
	srv.failDeletes.Store(false)
	if err := recoverJournal(); err != nil {
		t.Fatalf("retry after outage should succeed: %v", err)
	}
	if delEntry.State != "done" {
		t.Fatalf("expected delete_pending -> done, got %s", delEntry.State)
	}
	if _, err := store.Stat(context.Background(), liveKey); !errors.Is(err, errNotFound) {
		t.Fatalf("deleted object still present: %v", err)
	}
}

func TestStreamingResourceMeasurement(t *testing.T) {
	// Generate a ~25 MiB synthetic multi-page PDF on disk and stream it without loading into RAM.
	workDir := t.TempDir()
	srcPath := filepath.Join(workDir, "synthetic-25mib.pdf")
	pdfFile, err := os.Create(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	// 50 pages * ~512 KiB comment stream ≈ 25 MiB valid synthetic PDF.
	const pages = 50
	const padSize = 512 * 1024
	hasher := sha256.New()
	mw := io.MultiWriter(pdfFile, hasher)
	var written int64
	writeStr := func(s string) {
		n, err := io.WriteString(mw, s)
		if err != nil {
			t.Fatal(err)
		}
		written += int64(n)
	}
	writeStr("%PDF-1.4\n")
	offsets := make([]int64, 0, 2+pages*2)
	addObj := func(id int, body string) {
		offsets = append(offsets, written)
		writeStr(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", id, body))
	}
	addObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	var kids strings.Builder
	for i := 0; i < pages; i++ {
		fmt.Fprintf(&kids, "%d 0 R ", 3+i*2)
	}
	addObj(2, fmt.Sprintf("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), pages))
	padChunk := bytes.Repeat([]byte("A"), 32*1024)
	for i := 0; i < pages; i++ {
		pageObj := 3 + i*2
		contentObj := pageObj + 1
		addObj(pageObj, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R >>", contentObj))
		header := fmt.Sprintf("%% Page %d\n%% ", i+1)
		streamLen := len(header) + padSize + 1
		offsets = append(offsets, written)
		writeStr(fmt.Sprintf("%d 0 obj\n<< /Length %d >>\nstream\n%s", contentObj, streamLen, header))
		for rem := padSize; rem > 0; rem -= len(padChunk) {
			n, err := mw.Write(padChunk)
			if err != nil {
				t.Fatal(err)
			}
			written += int64(n)
		}
		writeStr("\nendstream\nendobj\n")
	}
	xrefOff := written
	writeStr(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1))
	for _, off := range offsets {
		writeStr(fmt.Sprintf("%010d 00000 n \n", off))
	}
	writeStr(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xrefOff))
	if err := pdfFile.Close(); err != nil {
		t.Fatal(err)
	}
	totalSum := hex.EncodeToString(hasher.Sum(nil))

	store, err := newLocalRootStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	key := "media/01939cc9-0800-7000-8000-000000000001/01939cc9-0800-7000-8000-0000000000fe"
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	src, err := os.Open(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	startPut := time.Now()
	_, err = store.Put(context.Background(), key, src, putOptions{
		Size: written, ContentType: "application/pdf", SHA256: totalSum, IfNotExists: true,
	})
	putDur := time.Since(startPut)
	src.Close()
	if err != nil {
		t.Fatalf("25 MiB Put failed: %v", err)
	}

	// Stream full read & verify SHA-256 without buffering the file in RAM.
	startRead := time.Now()
	stream, err := store.Open(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	readHasher := sha256.New()
	readBytes, err := copyWithContext(context.Background(), readHasher, stream.Body)
	stream.Body.Close()
	readDur := time.Since(startRead)
	if err != nil || readBytes != written || hex.EncodeToString(readHasher.Sum(nil)) != totalSum {
		t.Fatalf("25 MiB streaming download mismatch: err=%v bytes=%d", err, readBytes)
	}

	// Measure a single 64 KiB PDF.js range request near EOF.
	startRange := time.Now()
	rs, err := store.OpenRange(context.Background(), key, byteRange{Start: written - 65536, End: written - 1})
	if err != nil {
		t.Fatal(err)
	}
	rangeBytes, err := io.Copy(io.Discard, rs.Body)
	rs.Body.Close()
	rangeDur := time.Since(startRange)
	if err != nil || rangeBytes != 65536 {
		t.Fatalf("64 KiB range mismatch: err=%v bytes=%d", err, rangeBytes)
	}

	runtime.ReadMemStats(&after)
	totalAllocDelta := after.TotalAlloc - before.TotalAlloc
	if totalAllocDelta > 4*1024*1024 {
		t.Fatalf("streaming allocated too much heap: %d bytes (expected O(1) < 4 MiB for 25 MiB file)", totalAllocDelta)
	}
	t.Logf("25 MiB synthetic PDF (%d B): Put=%v, FullStreamRead=%v, 64KiB-Range=%v, TotalAllocDelta=%d KiB",
		written, putDur.Round(time.Microsecond), readDur.Round(time.Microsecond), rangeDur.Round(time.Microsecond), totalAllocDelta/1024)
}
