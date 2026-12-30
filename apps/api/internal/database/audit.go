package database

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"radix.local/api/internal/database/schemagen"
)

// CommandRequest contains the already validated, normalized request components.
// Payload may be a typed command or json.RawMessage. For uploads, pass the
// validated metadata and the content digest instead of the multipart envelope.
type CommandRequest struct {
	Method  string
	Route   string
	Query   url.Values
	Payload any
}

func (r CommandRequest) digest(revision *int64) (string, error) {
	if r.Method == "" || !strings.HasPrefix(r.Route, "/api/v1/") || strings.ContainsAny(r.Route, "?#") {
		return "", ErrInvalidCommand
	}
	data, err := json.Marshal(r.Payload)
	if err != nil {
		return "", ErrInvalidCommand
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var payload any
	if err := decoder.Decode(&payload); err != nil {
		return "", ErrInvalidCommand
	}
	// encoding/json emits map keys in sorted order. UseNumber avoids rounding
	// large integers and leaves the validated command's decimal spelling intact.
	data, err = json.Marshal(struct {
		Version  int
		Method   string
		Route    string
		Query    string
		Revision *int64
		Payload  any
	}{1, r.Method, r.Route, r.Query.Encode(), revision, payload})
	if err != nil {
		return "", ErrInvalidCommand
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

type ObjectRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type CreatedRef struct {
	ObjectRef
	Ref       string `json:"ref,omitempty"`
	ParentRef string `json:"parentRef,omitempty"`
}

// ReferenceChange records structured before/after identifiers. Audit metadata
// accepts business references and an explicit research reason, never HTTP input.
type ReferenceChange struct {
	Field  string     `json:"field"`
	Before *ObjectRef `json:"before,omitempty"`
	After  *ObjectRef `json:"after,omitempty"`
}

type Change struct {
	Created    []CreatedRef
	Affected   []ObjectRef
	References []ReferenceChange
	Reason     string
	Location   string
}

type Receipt struct {
	Revision     int64        `json:"revision"`
	AuditID      string       `json:"auditId"`
	Created      []CreatedRef `json:"created"`
	Affected     []ObjectRef  `json:"affected"`
	MoreAffected bool         `json:"moreAffected"`
}

type WriteResult struct {
	ProjectID string
	Status    int
	Location  string
	Receipt   Receipt
}

type auditMetadata struct {
	Version    int               `json:"version"`
	Digest     string            `json:"requestDigest"`
	Status     int               `json:"status"`
	Location   string            `json:"location,omitempty"`
	Receipt    Receipt           `json:"receipt"`
	References []ReferenceChange `json:"references,omitempty"`
}

func replay(ctx context.Context, q *schemagen.Queries, project, actor, op, action, digest string) (WriteResult, bool, error) {
	// This lookup uses audit_by_operation_id across the installation, including
	// collisions with operations of other projects and actors.
	row, err := q.FindAuditByOperationId(ctx, sql.NullString{String: op, Valid: true})
	if errors.Is(err, sql.ErrNoRows) {
		return WriteResult{}, false, nil
	}
	if err != nil {
		return WriteResult{}, false, err
	}
	if !row.ActorUserID.Valid || row.ActorUserID.String != actor || row.Action != action ||
		(project != "" && row.ProjectID != project) {
		return WriteResult{}, false, ErrOperationReused
	}
	var metadata auditMetadata
	if !row.ChangeJson.Valid || json.Unmarshal([]byte(row.ChangeJson.String), &metadata) != nil ||
		metadata.Version != 1 || metadata.Digest != digest ||
		metadata.Receipt.AuditID != row.ID || metadata.Receipt.Revision != row.Revision ||
		!validLocation(metadata.Location) || metadata.Status != resultStatus(metadata.Location) {
		return WriteResult{}, false, ErrOperationReused
	}
	return WriteResult{ProjectID: row.ProjectID, Status: metadata.Status, Location: metadata.Location,
		Receipt: metadata.Receipt}, true, nil
}

func commitChange(ctx context.Context, q *schemagen.Queries, snapshot Snapshot, operation, action, digest string,
	now time.Time, change Change,
) (WriteResult, error) {
	if len(change.Created) > 1200 || !validLocation(change.Location) {
		return WriteResult{}, ErrInvalidCommand
	}
	auditID, err := uuid.NewV7()
	if err != nil {
		return WriteResult{}, err
	}
	ids := make([]string, 0, len(change.Affected)+len(change.Created))
	seen := make(map[string]bool)
	for _, ref := range change.Affected {
		if !validObjectRef(ref) {
			return WriteResult{}, ErrInvalidCommand
		}
		if !seen[ref.ID] {
			seen[ref.ID] = true
			ids = append(ids, ref.ID)
		}
	}
	for _, ref := range change.Created {
		if !validObjectRef(ref.ObjectRef) {
			return WriteResult{}, ErrInvalidCommand
		}
		if !seen[ref.ID] {
			seen[ref.ID] = true
			ids = append(ids, ref.ID)
		}
	}
	for _, link := range change.References {
		if link.Field == "" || (link.Before == nil && link.After == nil) ||
			(link.Before != nil && !validObjectRef(*link.Before)) ||
			(link.After != nil && !validObjectRef(*link.After)) {
			return WriteResult{}, ErrInvalidCommand
		}
	}

	receipt := Receipt{
		Revision: snapshot.Revision + 1, AuditID: auditID.String(),
		Created: append([]CreatedRef{}, change.Created...), Affected: append([]ObjectRef{}, change.Affected...),
	}
	if len(receipt.Affected) > 100 {
		receipt.MoreAffected = true
		receipt.Affected = slices.Clip(receipt.Affected[:100])
	}
	status := resultStatus(change.Location)
	metadata, err := json.Marshal(auditMetadata{Version: 1, Digest: digest, Status: status,
		Location: change.Location, Receipt: receipt, References: change.References})
	if err != nil {
		return WriteResult{}, err
	}
	affected, err := json.Marshal(ids)
	if err != nil {
		return WriteResult{}, err
	}

	updated, err := q.UpdateProjectRevisionCAS(ctx, schemagen.UpdateProjectRevisionCASParams{
		ProjectID: snapshot.ProjectID, ExpectedRevision: snapshot.Revision,
	})
	if err != nil {
		return WriteResult{}, err
	}
	if updated != 1 {
		return WriteResult{}, errors.New("Projekt-Revision änderte sich innerhalb des Schreibauftrags")
	}
	if err := q.InsertAuditLog(ctx, schemagen.InsertAuditLogParams{
		ProjectID: snapshot.ProjectID, ID: receipt.AuditID, Revision: receipt.Revision,
		ActorUserID: sql.NullString{String: snapshot.ActorID, Valid: true}, Action: action,
		Reason:      sql.NullString{String: change.Reason, Valid: change.Reason != ""},
		OperationID: sql.NullString{String: operation, Valid: true}, AffectedIds: string(affected),
		ChangeJson: sql.NullString{String: string(metadata), Valid: true}, CreatedAt: now.UnixMilli(),
	}); err != nil {
		return WriteResult{}, err
	}
	return WriteResult{ProjectID: snapshot.ProjectID, Status: status, Location: change.Location, Receipt: receipt}, nil
}

func validObjectRef(ref ObjectRef) bool {
	return ref.Kind != "" && validUUID(ref.ID)
}

func validLocation(location string) bool {
	return location == "" || (strings.HasPrefix(location, "/api/v1/") && !strings.ContainsAny(location, " \r\n\t\\"))
}

func resultStatus(location string) int {
	if location != "" {
		return http.StatusCreated
	}
	return http.StatusOK
}
