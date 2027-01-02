package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"radix.local/api/internal/database/schemagen"
)

const treesRoute = "/api/v1/trees"

var ErrReferenceConflict = errors.New("Projektbezug konnte nicht aufgelöst werden")

type ProjectFilesBlockDeletion struct {
	MediaIDs []string
}

func (e *ProjectFilesBlockDeletion) Error() string {
	return "Dateiverweise blockieren die Projektlöschung"
}

// LocalActor preserves the single installation identity directly on its users row.
// Existing users are never inferred from names, roles or the order of creation.
func (s *Store) LocalActor(ctx context.Context) (string, error) {
	var actor string
	err := s.withTx(ctx, false, func(ctx context.Context, q *schemagen.Queries) error {
		row, err := q.FindLocalActor(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			actor = id.String()
			return q.InsertLocalActor(ctx, schemagen.InsertLocalActorParams{ID: actor, CreatedAt: time.Now().UnixMilli()})
		}
		if err != nil {
			return err
		}
		if row.State != "active" {
			return ErrInactiveActor
		}
		actor = row.ID
		return nil
	})
	if err != nil {
		return "", err
	}
	return actor, nil
}

type ProjectPage struct {
	Items      []schemagen.ListAccessibleProjectsRow
	NextCursor string
}

func (s *Store) ListProjects(ctx context.Context, actor string, limit int, cursor *string) (ProjectPage, error) {
	if limit < 1 || limit > 100 {
		return ProjectPage{}, ErrInvalidCommand
	}
	var page ProjectPage
	err := s.withTx(ctx, true, func(ctx context.Context, q *schemagen.Queries) error {
		if _, err := q.ActiveUser(ctx, actor); errors.Is(err, sql.ErrNoRows) {
			return ErrInactiveActor
		} else if err != nil {
			return err
		}
		scope := CursorScope{ActorID: actor, Route: treesRoute, Sort: "uuid"}
		after := ""
		if cursor != nil {
			position, err := s.Cursors().Decode(scope, *cursor)
			if err != nil || len(position.Values) != 0 {
				return ErrInvalidCursor
			}
			after = position.ID
		}
		items, err := q.ListAccessibleProjects(ctx, schemagen.ListAccessibleProjectsParams{
			ActorID: actor, AfterID: after, PageSize: int64(limit + 1),
		})
		if err != nil {
			return err
		}
		if len(items) > limit {
			items = items[:limit]
			page.NextCursor, err = s.Cursors().Encode(scope, CursorPosition{ID: items[limit-1].ID})
			if err != nil {
				return err
			}
		}
		page.Items = items
		return nil
	})
	if err != nil {
		return ProjectPage{}, err
	}
	return page, nil
}

type ProjectOverview struct {
	Snapshot Snapshot
	Details  schemagen.ProjectDetailsRow
	Activity []ProjectActivity
}

type ProjectActivity struct {
	ID        string
	Action    string
	Revision  int64
	CreatedAt int64
	Affected  []ObjectRef
}

func (s *Store) GetProject(ctx context.Context, actor, project string) (ProjectOverview, error) {
	var result ProjectOverview
	err := s.WithProjectRead(ctx, project, actor, Viewer, func(ctx context.Context, q *schemagen.Queries, snap Snapshot) error {
		details, err := q.ProjectDetails(ctx, project)
		if err != nil {
			return err
		}
		rows, err := q.RecentProjectChanges(ctx, project)
		if err != nil {
			return err
		}
		activity := make([]ProjectActivity, 0, len(rows))
		for _, row := range rows {
			var refs []ObjectRef
			// A historical audit without typed receipt references still carries
			// its own action, timestamp and revision.
			if err := json.Unmarshal([]byte(row.Affected), &refs); err != nil {
				return err
			}
			if len(refs) > 50 {
				refs = refs[:50]
			}
			activity = append(activity, ProjectActivity{
				ID: row.ID, Action: row.Action, Revision: row.Revision, CreatedAt: row.CreatedAt, Affected: refs,
			})
		}
		result = ProjectOverview{Snapshot: snap, Details: details, Activity: activity}
		return nil
	})
	return result, err
}

type ProjectEdit struct {
	Name          string  `json:"name"`
	Description   *string `json:"description,omitempty"`
	FocusPersonID *string `json:"focusPersonId,omitempty"`
}

func (s *Store) UpdateProject(ctx context.Context, actor, project, operation string, expected *int64, edit ProjectEdit) (WriteResult, error) {
	cmd := WriteCommand{
		ProjectID: project, ActorID: actor, MinimumRole: Owner, ExpectedRevision: expected,
		OperationID: operation, Action: "updateTree",
		Request: CommandRequest{Method: "PUT", Route: treesRoute + "/" + project, Payload: edit},
	}
	return s.WithProjectWrite(ctx, cmd, func(ctx context.Context, q *schemagen.Queries, snap Snapshot) (Change, error) {
		if edit.FocusPersonID != nil {
			exists, err := q.ProjectFocusExists(ctx, schemagen.ProjectFocusExistsParams{ProjectID: snap.ProjectID, PersonID: *edit.FocusPersonID})
			if err != nil {
				return Change{}, err
			}
			if exists == 0 {
				return Change{}, ErrReferenceConflict
			}
		}
		if err := q.ReplaceProjectMetadata(ctx, schemagen.ReplaceProjectMetadataParams{
			ID: snap.ProjectID, Name: edit.Name,
			Description:   sql.NullString{String: stringValue(edit.Description), Valid: edit.Description != nil},
			FocusPersonID: sql.NullString{String: stringValue(edit.FocusPersonID), Valid: edit.FocusPersonID != nil},
		}); err != nil {
			return Change{}, err
		}
		return Change{Affected: []ObjectRef{{Kind: "project", ID: snap.ProjectID}}}, nil
	})
}
