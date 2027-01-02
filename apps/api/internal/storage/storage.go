package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// DefaultListMaxKeys is the default maximum number of objects returned by ListPrefix.
	DefaultListMaxKeys = 1000
	// MaxKeyLength limits logical object keys to avoid filesystem and S3 key limits.
	MaxKeyLength = 512
	copyBufSize  = 32 * 1024
)

// Stable sentinel errors mapped consistently by every BlobStore adapter (ADR 0013).
var (
	ErrInvalidKey       = errors.New("ungültiger Objektschlüssel")
	ErrNotFound         = errors.New("Objekt im Speicher nicht gefunden")
	ErrAlreadyExists    = errors.New("Objektschlüssel existiert bereits")
	ErrInvalidRange     = errors.New("ungültiger Bytebereich")
	ErrSizeMismatch     = errors.New("Objektgröße weicht von der Vorgabe ab")
	ErrChecksumMismatch = errors.New("SHA-256-Prüfsumme stimmt nicht überein")
	ErrPermission       = errors.New("fehlende Speicherberechtigung")
	ErrTransient        = errors.New("vorübergehender Speicherfehler")
	ErrCanceled         = errors.New("Speicheroperation abgebrochen")
)

// ObjectInfo describes provider-neutral metadata of a stored binary object.
type ObjectInfo struct {
	Key          string
	Size         int64
	ContentType  string
	SHA256       string
	ETag         string
	LastModified time.Time
}

// PutOptions defines deterministic write parameters for immutable objects.
type PutOptions struct {
	Size        int64
	ContentType string
	SHA256      string
	IfNotExists bool
}

// ByteRange represents an inclusive HTTP byte range [Start, End] (RFC 9110 §14.1.2).
// A negative End means "until the end of the object".
type ByteRange struct {
	Start int64
	End   int64
}

// ObjectStream delivers a readable object stream along with authoritative size/range metadata.
type ObjectStream struct {
	Body        io.ReadCloser
	TotalSize   int64
	RangeStart  int64
	RangeLength int64
	ContentType string
	ETag        string
}

// ListOptions controls lexicographical listing beneath a validated logical prefix.
type ListOptions struct {
	Prefix   string
	AfterKey string
	MaxKeys  int
}

// ListPage is a single paginated result from ListPrefix.
type ListPage struct {
	Objects    []ObjectInfo
	NextCursor string
	Truncated  bool
}

// BlobStore is the minimal, provider-neutral interface for immutable binary objects (ADR 0013).
type BlobStore interface {
	Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)
	Stat(ctx context.Context, key string) (ObjectInfo, error)
	Open(ctx context.Context, key string) (ObjectStream, error)
	OpenRange(ctx context.Context, key string, rng ByteRange) (ObjectStream, error)
	Delete(ctx context.Context, key string) error
	ListPrefix(ctx context.Context, opts ListOptions) (ListPage, error)
	Close() error
}

// ValidateKey enforces strict provider-neutral key grammar:
// allowed root scopes ("media/", "originals/", "derived/"), at least 3 segments,
// lowercase ASCII [a-z0-9._-], no traversal ("..", "."), no backslashes, no NUL bytes.
func ValidateKey(key string) error {
	if key == "" || len(key) > MaxKeyLength ||
		strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") ||
		strings.Contains(key, "\\") || strings.Contains(key, "\x00") {
		return ErrInvalidKey
	}
	if !hasAllowedScope(key) {
		return ErrInvalidKey
	}
	parts := strings.Split(key, "/")
	if len(parts) < 3 {
		return ErrInvalidKey
	}
	for _, seg := range parts {
		if !validKeySegment(seg) {
			return ErrInvalidKey
		}
	}
	return nil
}

// ValidatePrefix validates a logical prefix for ListPrefix.
func ValidatePrefix(prefix string) error {
	if prefix == "" || len(prefix) > MaxKeyLength ||
		strings.HasPrefix(prefix, "/") || strings.Contains(prefix, "\\") ||
		strings.Contains(prefix, "\x00") || strings.Contains(prefix, "..") {
		return ErrInvalidKey
	}
	if !hasAllowedScope(prefix) {
		return ErrInvalidKey
	}
	trimmed := strings.TrimSuffix(prefix, "/")
	parts := strings.Split(trimmed, "/")
	for _, seg := range parts {
		if !validKeySegment(seg) {
			return ErrInvalidKey
		}
	}
	return nil
}

// ValidateProjectPrefix enforces that a prefix deletion targets exactly one canonical
// project directory ("<scope>/<uuidv7>/") and never a broader root namespace.
func ValidateProjectPrefix(prefix string) (scope, projectID string, err error) {
	if err := ValidatePrefix(prefix); err != nil {
		return "", "", err
	}
	if !strings.HasSuffix(prefix, "/") {
		return "", "", ErrInvalidKey
	}
	parts := strings.Split(strings.TrimSuffix(prefix, "/"), "/")
	if len(parts) != 2 {
		return "", "", ErrInvalidKey
	}
	scope, projectID = parts[0], parts[1]
	switch scope {
	case "media", "originals", "derived":
	default:
		return "", "", ErrInvalidKey
	}
	if !isCanonicalUUIDv7(projectID) {
		return "", "", ErrInvalidKey
	}
	return scope, projectID, nil
}

// ValidateSHA256 checks that sum is a 64-character lowercase hexadecimal SHA-256 digest.
func ValidateSHA256(sum string) bool {
	if len(sum) != 64 {
		return false
	}
	for i := 0; i < len(sum); i++ {
		c := sum[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// ClassifyContextErr wraps context cancellation or deadline errors as ErrCanceled.
func ClassifyContextErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrCanceled, err)
	}
	return err
}

// CopyWithContext streams src to dst in fixed-size chunks while observing ctx cancellation.
func CopyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, copyBufSize)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, ClassifyContextErr(err)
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
			if ctx.Err() != nil {
				return total, ClassifyContextErr(ctx.Err())
			}
			return total, readErr
		}
	}
}

func hasAllowedScope(s string) bool {
	return strings.HasPrefix(s, "media/") || strings.HasPrefix(s, "originals/") || strings.HasPrefix(s, "derived/")
}

func validKeySegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".tmp-") {
		return false
	}
	for i := 0; i < len(seg); i++ {
		c := seg[i]
		valid := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.'
		if !valid {
			return false
		}
	}
	return true
}

func isCanonicalUUIDv7(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.Version() == 7 && parsed.Variant() == uuid.RFC4122 && parsed.String() == value
}
