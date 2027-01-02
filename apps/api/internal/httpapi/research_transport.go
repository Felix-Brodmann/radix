package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

type researchError struct {
	problem
	payload Problem
}

func (e *researchError) Error() string { return string(e.code) }

func researchConflict(code ProblemCode, title string) error {
	return &researchError{problem: problem{http.StatusConflict, code, title}}
}

func researchValidation(title string) error {
	return &researchError{problem: problem{http.StatusUnprocessableEntity, ProblemCodeValidationFailed, title}}
}

func blockedResearchDelete(refs []ResourceRef) error {
	more := len(refs) > 50
	if more {
		refs = refs[:50]
	}
	return &researchError{
		problem: problem{http.StatusConflict, ProblemCodeDeleteBlocked, "Fachliche Abhängigkeiten blockieren die Löschung"},
		payload: Problem{Blockers: &refs, MoreBlockers: &more},
	}
}

var researchContract = sync.OnceValues(GetSwagger)

func readResearchBody[T any](w http.ResponseWriter, r *http.Request, schema string) (T, json.RawMessage, bool) {
	var body T
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeBodyError(w, err)
		return body, nil, false
	}
	contract, err := researchContract()
	if err != nil {
		internalError.write(w)
		return body, nil, false
	}
	definition := contract.Components.Schemas[schema]
	if definition == nil || definition.Value == nil {
		internalError.write(w)
		return body, nil, false
	}
	var value any
	if !utf8.Valid(data) || json.Unmarshal(data, &value) != nil || !uniqueJSONKeys(json.NewDecoder(bytes.NewReader(data))) ||
		definition.Value.VisitJSON(value, openapi3.VisitAsRequest(), openapi3.FailFast()) != nil ||
		json.Unmarshal(data, &body) != nil {
		invalidRequest.write(w)
		return body, nil, false
	}
	return body, data, true
}

// Reject duplicate keys before decoding a typed command or computing a replay digest.
func uniqueJSONKeys(d *json.Decoder) bool {
	token, err := d.Token()
	if err != nil {
		return false
	}
	switch token {
	case json.Delim('{'):
		keys := make(map[string]bool)
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return false
			}
			field, ok := key.(string)
			if !ok || keys[field] || !uniqueJSONKeys(d) {
				return false
			}
			keys[field] = true
		}
	case json.Delim('['):
		for d.More() {
			if !uniqueJSONKeys(d) {
				return false
			}
		}
	default:
		switch value := token.(type) {
		case nil, bool, float64:
			return true
		case string:
			return !strings.ContainsRune(value, 0)
		default:
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}

func researchPath(w http.ResponseWriter, ids ...string) bool {
	for _, id := range ids {
		if !canonicalUUIDv7(id) {
			invalidRequest.write(w)
			return false
		}
	}
	return true
}

type researchWrite struct {
	ctx         context.Context
	q           *schemagen.Queries
	project     string
	now         int64
	change      database.Change
	families    map[string]bool
	memberships []schemagen.Assertion
}

func (s projectServer) writeResearch(w http.ResponseWriter, r *http.Request, tree, action, operation string,
	revision int64, body json.RawMessage, reason string, command func(*researchWrite) error) {
	if !projectPath(w, r, tree) || !projectRevision(w, r) {
		return
	}
	result, err := s.store.WithProjectWrite(r.Context(), database.WriteCommand{
		ProjectID: tree, ActorID: projectActor(r), MinimumRole: database.Editor, ExpectedRevision: &revision,
		OperationID: operation, Action: action,
		Request: database.CommandRequest{Method: r.Method, Route: r.URL.Path, Payload: body},
	}, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (database.Change, error) {
		m := researchWrite{ctx: ctx, q: q, project: tree, now: time.Now().UnixMilli(), change: database.Change{Reason: reason}}
		if err := command(&m); err != nil {
			return m.change, err
		}
		return m.change, m.validateFamilies()
	})
	writeProjectResult(w, result, err)
}

func (s projectServer) readResearch(w http.ResponseWriter, r *http.Request, tree string,
	read func(context.Context, *schemagen.Queries, database.Snapshot) (any, error)) {
	var result any
	var revision int64
	err := s.store.WithProjectRead(r.Context(), tree, projectActor(r), database.Viewer,
		func(ctx context.Context, q *schemagen.Queries, snap database.Snapshot) error {
			revision = snap.Revision
			var err error
			result, err = read(ctx, q, snap)
			return err
		})
	if err != nil {
		writeOperationError(w, err)
		return
	}
	w.Header().Set("Project-Revision", strconv.FormatInt(revision, 10))
	writeJSON(w, http.StatusOK, result)
}

func researchQuery(w http.ResponseWriter, r *http.Request, limit *Limit, allowed ...string) (url.Values, int64, bool) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		invalidRequest.write(w)
		return nil, 0, false
	}
	for key, entries := range values {
		if !slices.Contains(allowed, key) || len(entries) != 1 || entries[0] == "" {
			if key == "cursor" {
				writeOperationError(w, database.ErrInvalidCursor)
			} else {
				invalidRequest.write(w)
			}
			return nil, 0, false
		}
	}
	if limit == nil {
		return values, 30, true
	}
	if *limit < 1 || *limit > 100 {
		invalidRequest.write(w)
		return nil, 0, false
	}
	return values, int64(*limit), true
}

func (s projectServer) researchCursor(r *http.Request, snap database.Snapshot, filter url.Values,
	sort string, positionSize int) (database.CursorScope, database.CursorPosition, error) {
	scope := database.CursorScope{Route: r.URL.Path, ProjectID: snap.ProjectID, ActorID: snap.ActorID,
		Revision: &snap.Revision, Filters: filter, Sort: sort}
	var position database.CursorPosition
	if token := filter.Get("cursor"); token != "" {
		var err error
		position, err = s.store.Cursors().Decode(scope, token)
		if err != nil {
			return scope, position, err
		}
		if len(position.Values) != positionSize {
			return scope, position, database.ErrInvalidCursor
		}
	}
	return scope, position, nil
}

func newResearchID() (string, error) {
	id, err := uuid.NewV7()
	return id.String(), err
}

func absent(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return database.ErrNotFound
	}
	return err
}

func researchReference(err error) error {
	if errors.Is(err, database.ErrNotFound) {
		return database.ErrReferenceConflict
	}
	return err
}

func textField(text string) sql.NullString { return sql.NullString{String: text, Valid: text != ""} }

func valueOr[T any](pointer *T, fallback T) T {
	if pointer == nil {
		return fallback
	}
	return *pointer
}

func (m *researchWrite) affected(kind, id string) {
	ref := database.ObjectRef{Kind: kind, ID: id}
	if !slices.Contains(m.change.Affected, ref) {
		m.change.Affected = append(m.change.Affected, ref)
	}
}

func (m *researchWrite) created(kind, id, ref string) {
	m.createdWithin(kind, id, ref, "")
}

func (m *researchWrite) createdWithin(kind, id, ref, parentRef string) {
	m.change.Created = append(m.change.Created, database.CreatedRef{
		ObjectRef: database.ObjectRef{Kind: kind, ID: id}, Ref: ref, ParentRef: parentRef,
	})
}

func (m *researchWrite) reference(field, kind, before, after string) {
	if before == after {
		return
	}
	var change database.ReferenceChange
	change.Field = field
	if before != "" {
		change.Before = &database.ObjectRef{Kind: kind, ID: before}
	}
	if after != "" {
		change.After = &database.ObjectRef{Kind: kind, ID: after}
	}
	m.change.References = append(m.change.References, change)
}
