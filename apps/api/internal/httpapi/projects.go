package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"radix.local/api/internal/auth"
	"radix.local/api/internal/database"
	"radix.local/api/internal/media"
)

type projectServer struct {
	Unimplemented
	store *database.Store
	media *media.Service
}

func (s projectServer) ListTrees(w http.ResponseWriter, r *http.Request, params ListTreesParams) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		invalidRequest.write(w)
		return
	}
	for key, values := range query {
		if (key != "cursor" && key != "limit") || len(values) != 1 || (key == "limit" && values[0] == "") {
			invalidRequest.write(w)
			return
		}
	}
	limit := 30
	if params.Limit != nil {
		limit = *params.Limit
	}
	// The binder may collapse an empty optional string into a nil pointer.
	if values := query["cursor"]; len(values) == 1 && values[0] == "" {
		writeOperationError(w, database.ErrInvalidCursor)
		return
	}
	page, err := s.store.ListProjects(r.Context(), projectActor(r), limit, params.Cursor)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	result := TreePage{Items: make([]TreeSummary, 0, len(page.Items))}
	for _, row := range page.Items {
		result.Items = append(result.Items, TreeSummary{Id: row.ID, Name: row.Name, Role: ProjectRole(row.Role)})
	}
	if page.NextCursor != "" {
		result.NextCursor = &page.NextCursor
	}
	writeJSON(w, http.StatusOK, result)
}

func (s projectServer) CreateTree(w http.ResponseWriter, r *http.Request, params CreateTreeParams) {
	if r.URL.RawQuery != "" {
		invalidRequest.write(w)
		return
	}
	body, ok := readProjectEdit(w, r, false)
	if !ok {
		return
	}
	result, err := s.store.CreateProject(r.Context(), projectActor(r), params.OperationId,
		database.ProjectSeed{Name: body.Name, Description: body.Description})
	writeProjectResult(w, result, err)
}

func (s projectServer) GetTree(w http.ResponseWriter, r *http.Request, id TreeId) {
	if !projectPath(w, r, id) {
		return
	}
	view, err := s.store.GetProject(r.Context(), projectActor(r), id)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	row := view.Details
	// The contract requires exactly three fractional digits. time.Time's
	// default JSON encoder drops trailing zeroes.
	type activityJSON struct {
		ProjectActivity
		CreatedAt string `json:"createdAt"`
	}
	overview := struct {
		TreeOverview
		CreatedAt      string         `json:"createdAt"`
		RecentActivity []activityJSON `json:"recentActivity"`
	}{
		TreeOverview: TreeOverview{
			Tree:          TreeSummary{Id: id, Name: row.Name, Role: projectRole(view.Snapshot.Role)},
			Description:   nullableText(row.Description),
			FocusPersonId: nullableText(row.FocusPersonID),
			Counts: TreeCounts{Persons: int(row.Persons), Families: int(row.Families), Events: int(row.Events),
				Places: int(row.Places), Sources: int(row.Sources), OpenNotes: int(row.OpenNotes)},
		},
		CreatedAt:      projectTimestamp(row.CreatedAt),
		RecentActivity: make([]activityJSON, 0, len(view.Activity)),
	}
	for _, event := range view.Activity {
		refs := make([]ResourceRef, 0, len(event.Affected))
		for _, ref := range event.Affected {
			if ObjectKind(ref.Kind).Valid() && canonicalUUIDv7(ref.ID) {
				refs = append(refs, resourceRef(ref))
			}
		}
		overview.RecentActivity = append(overview.RecentActivity, activityJSON{
			ProjectActivity: ProjectActivity{Id: event.ID, Revision: event.Revision, Action: event.Action, Affected: refs},
			CreatedAt:       projectTimestamp(event.CreatedAt),
		})
	}
	w.Header().Set("Project-Revision", strconv.FormatInt(view.Snapshot.Revision, 10))
	writeJSON(w, http.StatusOK, overview)
}

func (s projectServer) UpdateTree(w http.ResponseWriter, r *http.Request, id TreeId, params UpdateTreeParams) {
	if !projectPath(w, r, id) || !projectRevision(w, r) {
		return
	}
	body, ok := readProjectEdit(w, r, true)
	if !ok {
		return
	}
	result, err := s.store.UpdateProject(r.Context(), projectActor(r), id, params.OperationId,
		&params.IfProjectRevision, body)
	writeProjectResult(w, result, err)
}

func (s projectServer) DeleteTree(w http.ResponseWriter, r *http.Request, id TreeId, params DeleteTreeParams) {
	if !projectPath(w, r, id) || !projectRevision(w, r) {
		return
	}
	if err := s.store.DeleteProject(r.Context(), id, projectActor(r), &params.IfProjectRevision,
		string(params.ConfirmProjectDeletion)); err != nil {
		writeOperationError(w, err)
		return
	}
	if s.media != nil {
		s.media.DrainProjectDeletes(r.Context(), id)
	}
	w.WriteHeader(http.StatusNoContent)
}

func projectTimestamp(millis int64) string {
	return time.UnixMilli(millis).UTC().Format("2006-01-02T15:04:05.000Z")
}

func projectActor(r *http.Request) string {
	principal, _ := auth.PrincipalFromContext(r.Context())
	return principal.UserID
}

func projectPath(w http.ResponseWriter, r *http.Request, id string) bool {
	if r.URL.RawQuery != "" || !canonicalUUIDv7(id) {
		invalidRequest.write(w)
		return false
	}
	return true
}

func projectRevision(w http.ResponseWriter, r *http.Request) bool {
	// Missing and repeated headers are already handled by the generated binder.
	// Keep the decimal syntax and safe JSON integer range at the HTTP boundary.
	value, err := strconv.ParseUint(r.Header.Get("If-Project-Revision"), 10, 53)
	if err != nil || value > database.MaxRevision {
		invalidRequest.write(w)
		return false
	}
	return true
}

func canonicalUUIDv7(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id.Version() == 7 && id.Variant() == uuid.RFC4122 && id.String() == value
}

func projectRole(role database.Role) ProjectRole {
	switch role {
	case database.Owner:
		return "owner"
	case database.Editor:
		return "editor"
	default:
		return "viewer"
	}
}

func nullableText(value sql.NullString) *string {
	if value.Valid {
		return &value.String
	}
	return nil
}

func readProjectEdit(w http.ResponseWriter, r *http.Request, allowFocus bool) (database.ProjectEdit, bool) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeBodyError(w, err)
		return database.ProjectEdit{}, false
	}
	form, ok := decodeProjectEdit(data, allowFocus)
	if !ok {
		invalidRequest.write(w)
		return database.ProjectEdit{}, false
	}
	if strings.TrimSpace(form.Name) == "" {
		problem{http.StatusUnprocessableEntity, ProblemCodeValidationFailed, "Der Projektname darf nicht nur aus Leerraum bestehen"}.write(w)
		return database.ProjectEdit{}, false
	}
	return form, true
}

func decodeProjectEdit(data []byte, allowFocus bool) (database.ProjectEdit, bool) {
	var form database.ProjectEdit
	if !utf8.Valid(data) || !json.Valid(data) {
		return form, false
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	start, _ := decoder.Token()
	if start != json.Delim('{') {
		return form, false
	}
	fields := make(map[string]*string, 3)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return form, false
		}
		key, ok := token.(string)
		if !ok || (key != "name" && key != "description" && !(allowFocus && key == "focusPersonId")) || fields[key] != nil {
			return form, false
		}
		var value *string
		if err := decoder.Decode(&value); err != nil || value == nil || strings.ContainsRune(*value, 0) {
			return form, false
		}
		fields[key] = value
	}
	name, description, focus := fields["name"], fields["description"], fields["focusPersonId"]
	if name == nil || *name == "" || utf8.RuneCountInString(*name) > 100 ||
		(description != nil && (*description == "" || utf8.RuneCountInString(*description) > 20000)) ||
		(focus != nil && !canonicalUUIDv7(*focus)) {
		return form, false
	}
	return database.ProjectEdit{Name: *name, Description: description, FocusPersonID: focus}, true
}

func resourceRef(ref database.ObjectRef) ResourceRef {
	return ResourceRef{Id: ref.ID, Kind: ObjectKind(ref.Kind)}
}

func writeProjectResult(w http.ResponseWriter, result database.WriteResult, err error) {
	if err != nil {
		writeOperationError(w, err)
		return
	}
	receipt := result.Receipt
	response := WriteReceipt{
		AuditId: receipt.AuditID, Revision: receipt.Revision, MoreAffected: receipt.MoreAffected,
		Affected: make([]ResourceRef, 0, len(receipt.Affected)), Created: make([]CreatedRef, 0, len(receipt.Created)),
	}
	for _, ref := range receipt.Affected {
		response.Affected = append(response.Affected, resourceRef(ref))
	}
	for _, ref := range receipt.Created {
		created := CreatedRef{Id: ref.ID, Kind: ObjectKind(ref.Kind)}
		if ref.Ref != "" {
			created.Ref = &ref.Ref
		}
		if ref.ParentRef != "" {
			created.ParentRef = &ref.ParentRef
		}
		response.Created = append(response.Created, created)
	}
	w.Header().Set("Project-Revision", strconv.FormatInt(response.Revision, 10))
	if result.Location != "" {
		w.Header().Set("Location", result.Location)
	}
	writeJSON(w, result.Status, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
