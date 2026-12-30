package database

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestCursorScopeIntegrityAndRevision(t *testing.T) {
	codec := testStore(t).Cursors()
	scope := CursorScope{
		Route: "/api/v1/trees/" + testID(10) + "/persons", ActorID: testID(1), ProjectID: testID(10),
		Sort: "name", Filters: url.Values{"q": {"muller"}, "limit": {"30"}}, Revision: new(int64(11)),
	}
	position := CursorPosition{Values: []string{"0", "anna muller"}, ID: testID(100)}
	token, err := codec.Encode(scope, position)
	if err != nil {
		t.Fatal(err)
	}
	scope.Filters.Set("limit", "100")
	scope.Filters.Set("cursor", token)
	got, err := codec.Decode(scope, token)
	if err != nil || !reflect.DeepEqual(got, position) {
		t.Fatalf("cursor incorrectly bound to page size: %+v (%v)", got, err)
	}

	for _, alter := range []func(*CursorScope){
		func(s *CursorScope) { s.Sort = "-name" },
		func(s *CursorScope) { s.ActorID = testID(2) },
		func(s *CursorScope) { s.ProjectID = testID(11) },
		func(s *CursorScope) { s.Route = "/api/v1/trees/" + testID(10) + "/notes" },
		func(s *CursorScope) { s.Filters = url.Values{"q": {"other"}} },
	} {
		mismatch := scope
		alter(&mismatch)
		if _, err := codec.Decode(mismatch, token); !errors.Is(err, ErrInvalidCursor) {
			t.Fatalf("cursor reused in another scope: %v", err)
		}
	}
	stale := scope
	stale.Revision = new(int64(12))
	var revision *CursorStale
	if _, err := codec.Decode(stale, token); !errors.As(err, &revision) || revision.Current != 12 {
		t.Fatalf("missing current revision in stale cursor error: %v", err)
	}

	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 1
	for _, invalid := range []string{
		"", token[:len(token)-3], token + "=", token + "\n", strings.Repeat("x", maxCursorLength+1),
		base64.RawURLEncoding.EncodeToString(raw),
	} {
		if _, err := codec.Decode(scope, invalid); !errors.Is(err, ErrInvalidCursor) {
			t.Fatalf("malformed or manipulated cursor accepted: %v", err)
		}
	}
	if _, err := newCursorCodec().Decode(scope, token); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("cursor survived key rotation: %v", err)
	}

	digest, _ := scope.fingerprint()
	future, err := json.Marshal(cursorData{Version: 2, Scope: digest, Revision: scope.Revision, Position: position})
	if err != nil {
		t.Fatal(err)
	}
	signed := base64.RawURLEncoding.EncodeToString(append(future, codec.sign(future)...))
	if _, err := codec.Decode(scope, signed); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("unsupported cursor format accepted: %v", err)
	}
}

func TestGlobalProjectCursorAndSearchNormalization(t *testing.T) {
	codec := newCursorCodec()
	scope := CursorScope{Route: "/api/v1/trees", ActorID: testID(1), Sort: "uuid"}
	position := CursorPosition{ID: testID(9)}
	token, err := codec.Encode(scope, position)
	if err != nil {
		t.Fatal(err)
	}
	got, err := codec.Decode(scope, token)
	if err != nil || got.ID != position.ID {
		t.Fatalf("unexpected global cursor: %+v (%v)", got, err)
	}
	if result := NormalizeSearch("  MÜLLER\t Straße  ﬁancé\u00a0"); result != "muller strasse fiance" {
		t.Fatalf("incorrect Unicode search key: %q", result)
	}
}
