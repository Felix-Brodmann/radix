package database

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"strings"
)

const maxCursorLength = 2048

var ErrInvalidCursor = errors.New("ungültiger Cursor")

type CursorStale struct {
	Current int64
}

func (e *CursorStale) Error() string { return "Cursor gehört zu einer älteren Projekt-Revision" }

type CursorScope struct {
	// Route includes concrete path identifiers. Filters contain the validated,
	// normalized filter values used by the underlying query.
	Route     string
	ProjectID string
	ActorID   string
	Filters   url.Values
	Sort      string
	Revision  *int64
}

type CursorPosition struct {
	// Values follow the query's sort tuple. The UUID is the stable tie-breaker.
	// An SQL nullable sort uses a separate null class in the tuple.
	Values []string `json:"values,omitempty"`
	ID     string   `json:"id"`
}

type CursorCodec struct {
	key [32]byte
}

type cursorData struct {
	Version  int            `json:"v"`
	Scope    [32]byte       `json:"s"`
	Revision *int64         `json:"r,omitempty"`
	Position CursorPosition `json:"p"`
}

func newCursorCodec() *CursorCodec {
	codec := new(CursorCodec)
	rand.Read(codec.key[:])
	return codec
}

// Cursors returns the codec for the lifetime of this Store. A restart
// invalidates old cursors and clients can restart pagination at the first page.
func (s *Store) Cursors() *CursorCodec { return s.cursors }

func (c *CursorCodec) Encode(scope CursorScope, position CursorPosition) (string, error) {
	digest, ok := scope.fingerprint()
	if !ok || !validUUID(position.ID) || c.key == [32]byte{} {
		return "", ErrInvalidCursor
	}
	data, err := json.Marshal(cursorData{Version: 1, Scope: digest, Revision: scope.Revision, Position: position})
	if err != nil {
		return "", ErrInvalidCursor
	}
	signature := c.sign(data)
	token := base64.RawURLEncoding.EncodeToString(append(data, signature...))
	if len(token) > maxCursorLength {
		return "", ErrInvalidCursor
	}
	return token, nil
}

func (c *CursorCodec) Decode(scope CursorScope, token string) (CursorPosition, error) {
	digest, ok := scope.fingerprint()
	if !ok || len(token) > maxCursorLength || strings.ContainsAny(token, "\r\n") || c.key == [32]byte{} {
		return CursorPosition{}, ErrInvalidCursor
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) <= sha256.Size {
		return CursorPosition{}, ErrInvalidCursor
	}
	data, signature := raw[:len(raw)-sha256.Size], raw[len(raw)-sha256.Size:]
	if !hmac.Equal(signature, c.sign(data)) {
		return CursorPosition{}, ErrInvalidCursor
	}
	var cursor cursorData
	if err := json.Unmarshal(data, &cursor); err != nil || cursor.Version != 1 || cursor.Scope != digest ||
		!validUUID(cursor.Position.ID) || (cursor.Revision == nil) != (scope.Revision == nil) {
		return CursorPosition{}, ErrInvalidCursor
	}
	if scope.Revision != nil && *cursor.Revision != *scope.Revision {
		return CursorPosition{}, &CursorStale{Current: *scope.Revision}
	}
	return cursor.Position, nil
}

func (c *CursorCodec) sign(data []byte) []byte {
	mac := hmac.New(sha256.New, c.key[:])
	mac.Write(data)
	return mac.Sum(nil)
}

func (s CursorScope) fingerprint() ([32]byte, bool) {
	if !strings.HasPrefix(s.Route, "/api/v1/") || strings.ContainsAny(s.Route, "?#") ||
		s.Sort == "" || !validUUID(s.ActorID) || (s.ProjectID == "") != (s.Revision == nil) ||
		(s.ProjectID != "" && (!validUUID(s.ProjectID) || *s.Revision < 0 || *s.Revision > MaxRevision)) {
		return [32]byte{}, false
	}
	filters := maps.Clone(s.Filters)
	delete(filters, "limit")
	delete(filters, "cursor")
	data, err := json.Marshal([5]string{s.Route, s.ProjectID, s.ActorID, filters.Encode(), s.Sort})
	return sha256.Sum256(data), err == nil
}
