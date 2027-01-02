package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

type noteSummaryJSON struct {
	Id         UuidV7     `json:"id"`
	Title      string     `json:"title"`
	Status     NoteStatus `json:"status"`
	CreatedAt  *string    `json:"createdAt,omitempty"`
	UpdatedAt  *string    `json:"updatedAt,omitempty"`
	LegacyDate *string    `json:"legacyDate,omitempty"`
	updatedMs  sql.NullInt64
}

type noteDetailJSON struct {
	Id         UuidV7       `json:"id"`
	Title      string       `json:"title"`
	Body       string       `json:"body"`
	Status     NoteStatus   `json:"status"`
	Links      []NoteTarget `json:"links"`
	CreatedAt  *string      `json:"createdAt,omitempty"`
	UpdatedAt  *string      `json:"updatedAt,omitempty"`
	LegacyDate *string      `json:"legacyDate,omitempty"`
}

func nullableTimestamp(value sql.NullInt64) *string {
	if !value.Valid {
		return nil
	}
	formatted := projectTimestamp(value.Int64)
	return &formatted
}

func noteSummaryFromRow(row schemagen.PageNoteCandidatesRow) noteSummaryJSON {
	return noteSummaryJSON{
		Id:         row.ID,
		Title:      row.Title,
		Status:     NoteStatus(row.State),
		CreatedAt:  nullableTimestamp(row.CreatedAt),
		UpdatedAt:  nullableTimestamp(row.UpdatedAt),
		LegacyDate: nullableText(row.LegacyDate),
		updatedMs:  row.UpdatedAt,
	}
}

func noteCursor(pos database.CursorPosition) (int64, sql.NullInt64, error) {
	if pos.ID == "" {
		return 0, sql.NullInt64{}, nil
	}
	nullClass, err := strconv.ParseInt(pos.Values[0], 10, 64)
	if err != nil || nullClass < 0 || nullClass > 1 {
		return 0, sql.NullInt64{}, database.ErrInvalidCursor
	}
	updated, err := strconv.ParseInt(pos.Values[1], 10, 64)
	if err != nil {
		return 0, sql.NullInt64{}, database.ErrInvalidCursor
	}
	if nullClass == 1 {
		return 1, sql.NullInt64{}, nil
	}
	return 0, sql.NullInt64{Int64: updated, Valid: true}, nil
}

func notePosition(item noteSummaryJSON) database.CursorPosition {
	if item.updatedMs.Valid {
		return database.CursorPosition{ID: item.Id, Values: []string{"0", strconv.FormatInt(item.updatedMs.Int64, 10)}}
	}
	return database.CursorPosition{ID: item.Id, Values: []string{"1", "0"}}
}

func (s projectServer) ListNotes(w http.ResponseWriter, r *http.Request, tree TreeId, p ListNotesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "q", "status", "targetKind", "targetId")
	if !ok || !researchPath(w, tree) {
		return
	}
	if (p.TargetId == nil) != (p.TargetKind == nil) ||
		(p.TargetKind != nil && !p.TargetKind.Valid()) ||
		(p.Status != nil && !p.Status.Valid()) {
		invalidRequest.write(w)
		return
	}
	targetKind, targetID := string(valueOr(p.TargetKind, "")), valueOr(p.TargetId, "")
	if p.TargetId != nil && !researchPath(w, targetID) {
		return
	}
	status := string(valueOr(p.Status, ""))
	prefix := ""
	if p.Q != nil {
		prefix = database.NormalizeSearch(*p.Q)
		if !utf8.ValidString(*p.Q) || strings.ContainsRune(prefix, 0) || utf8.RuneCountInString(prefix) < 2 || utf8.RuneCountInString(prefix) > 100 {
			writeOperationError(w, researchValidation("Der normalisierte Suchpräfix benötigt 2 bis 100 Zeichen"))
			return
		}
		filters.Set("q", prefix)
	}
	readResearchPage(s, w, r, tree, filters, limit, "updated-desc-id", 2,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]noteSummaryJSON, error) {
			resolvedTarget := targetID
			if targetKind != "" {
				if targetKind == "person" {
					canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: targetID})
					if err != nil {
						return nil, absent(err)
					}
					resolvedTarget = canonical
				} else {
					found, err := q.CheckResearchAnchor(ctx, schemagen.CheckResearchAnchorParams{
						ProjectID: tree, SubjectKind: targetKind, SubjectID: targetID,
					})
					if err != nil {
						return nil, err
					}
					if !found {
						return nil, database.ErrNotFound
					}
				}
			}
			afterNull, afterUpdated, err := noteCursor(pos)
			if err != nil {
				return nil, err
			}
			return notePageItems(ctx, q, tree, status, targetKind, resolvedTarget, prefix, pos.ID, afterNull, afterUpdated, size)
		}, notePosition)
}

func notePageItems(ctx context.Context, q *schemagen.Queries, tree, status, targetKind, targetID, prefix, afterID string,
	afterNull int64, afterUpdated sql.NullInt64, size int64,
) ([]noteSummaryJSON, error) {
	const maxCandidates = 50000
	batch := size
	if prefix != "" {
		batch = 256
	}
	items := make([]noteSummaryJSON, 0, size)
	for seen := 0; ; {
		var rows []schemagen.PageNoteCandidatesRow
		var err error
		if targetKind != "" {
			linked, lerr := q.PageLinkedNoteCandidates(ctx, schemagen.PageLinkedNoteCandidatesParams{
				TargetKind: targetKind, ProjectID: tree, TargetID: textField(targetID),
				StatusFilter: status, AfterID: afterID, AfterNull: afterNull, AfterUpdated: afterUpdated, PageSize: batch,
			})
			err = lerr
			rows = make([]schemagen.PageNoteCandidatesRow, len(linked))
			for i, row := range linked {
				rows[i] = schemagen.PageNoteCandidatesRow(row)
			}
		} else {
			rows, err = q.PageNoteCandidates(ctx, schemagen.PageNoteCandidatesParams{
				ProjectID: tree, StatusFilter: status, AfterID: afterID, AfterNull: afterNull, AfterUpdated: afterUpdated, PageSize: batch,
			})
		}
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			seen++
			if prefix != "" && seen > maxCandidates {
				return nil, &researchError{problem: problem{http.StatusUnprocessableEntity, ProblemCodeSearchTooBroad, "Suchpräfix benötigt die Prüfung zu vieler Notizen"}}
			}
			afterID = row.ID
			if row.UpdatedAt.Valid {
				afterNull = 0
				afterUpdated = row.UpdatedAt
			} else {
				afterNull = 1
				afterUpdated = sql.NullInt64{}
			}
			if prefix == "" || strings.HasPrefix(database.NormalizeSearch(row.Title), prefix) {
				items = append(items, noteSummaryFromRow(row))
				if int64(len(items)) == size {
					return items, nil
				}
			}
		}
		if int64(len(rows)) < batch {
			return items, nil
		}
	}
}

func (s projectServer) GetNote(w http.ResponseWriter, r *http.Request, tree TreeId, id NoteId) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.NoteRecord(ctx, schemagen.NoteRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		rawLinks, err := q.ListNoteLinks(ctx, schemagen.ListNoteLinksParams{ProjectID: tree, NoteID: id})
		if err != nil {
			return nil, err
		}
		links := make([]NoteTarget, 0, len(rawLinks))
		for _, key := range rawLinks {
			kind, target, _ := strings.Cut(key, ":")
			links = append(links, NoteTarget{Kind: NoteTargetKind(kind), Id: target})
		}
		return noteDetailJSON{
			Id:         row.ID,
			Title:      row.Title,
			Body:       row.Body,
			Status:     NoteStatus(row.State),
			Links:      links,
			CreatedAt:  nullableTimestamp(row.CreatedAt),
			UpdatedAt:  nullableTimestamp(row.UpdatedAt),
			LegacyDate: nullableText(row.LegacyDate),
		}, nil
	})
}

func (m *researchWrite) validateNoteInput(body NoteInput) error {
	if strings.TrimSpace(body.Title) == "" {
		return researchValidation("Notiztitel benötigt sichtbare Zeichen")
	}
	if strings.TrimSpace(body.Body) == "" {
		return researchValidation("Notiztext benötigt sichtbare Zeichen")
	}
	seen := make(map[string]bool, len(body.Links))
	for _, link := range body.Links {
		if !link.Kind.Valid() || !canonicalUUIDv7(link.Id) {
			return &researchError{problem: invalidRequest}
		}
		key := string(link.Kind) + ":" + link.Id
		if seen[key] {
			return &researchError{problem: invalidRequest}
		}
		seen[key] = true
		if err := m.checkAnchor(string(link.Kind), link.Id); err != nil {
			return err
		}
	}
	return nil
}

func (m *researchWrite) insertNoteLinks(noteID string, links []NoteTarget) error {
	for _, link := range links {
		linkID, err := newResearchID()
		if err != nil {
			return err
		}
		if err := m.q.InsertNoteLink(m.ctx, schemagen.InsertNoteLinkParams{
			ProjectID:  m.project,
			ID:         linkID,
			NoteID:     noteID,
			TargetKind: string(link.Kind),
			TargetID:   link.Id,
		}); err != nil {
			return err
		}
		m.affected(string(link.Kind), link.Id)
	}
	return nil
}

func (s projectServer) CreateNote(w http.ResponseWriter, r *http.Request, tree TreeId, p CreateNoteParams) {
	body, raw, ok := readResearchBody[NoteInput](w, r, "NoteInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createNote", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		if err := m.validateNoteInput(body); err != nil {
			return err
		}
		id, err := newResearchID()
		if err != nil {
			return err
		}
		now := sql.NullInt64{Int64: m.now, Valid: true}
		if err := m.q.InsertNote(m.ctx, schemagen.InsertNoteParams{
			ProjectID: tree, ID: id, Title: body.Title, Body: body.Body, State: string(body.Status),
			CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return err
		}
		if err := m.insertNoteLinks(id, body.Links); err != nil {
			return err
		}
		m.created("note", id, "")
		m.change.Location = apiPrefix + "/trees/" + tree + "/notes/" + id
		return nil
	})
}

func (s projectServer) UpdateNote(w http.ResponseWriter, r *http.Request, tree TreeId, id NoteId, p UpdateNoteParams) {
	if !researchPath(w, id) {
		return
	}
	body, raw, ok := readResearchBody[NoteInput](w, r, "NoteInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateNote", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		row, err := m.q.NoteRecord(m.ctx, schemagen.NoteRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return absent(err)
		}
		if err := m.validateNoteInput(body); err != nil {
			return err
		}
		oldLinks, err := m.q.ListNoteLinks(m.ctx, schemagen.ListNoteLinksParams{ProjectID: tree, NoteID: id})
		if err != nil {
			return err
		}
		updatedAt := m.now
		if row.CreatedAt.Valid && updatedAt < row.CreatedAt.Int64 {
			updatedAt = row.CreatedAt.Int64
		}
		if err := m.q.ReplaceNote(m.ctx, schemagen.ReplaceNoteParams{
			ProjectID: tree, ID: id, Title: body.Title, Body: body.Body, State: string(body.Status),
			UpdatedAt: sql.NullInt64{Int64: updatedAt, Valid: true},
		}); err != nil {
			return err
		}
		if err := m.q.ClearNoteLinks(m.ctx, schemagen.ClearNoteLinksParams{ProjectID: tree, LinkedNoteID: id}); err != nil {
			return err
		}
		m.affected("note", id)
		for _, key := range oldLinks {
			kind, target, _ := strings.Cut(key, ":")
			m.affected(kind, target)
		}
		return m.insertNoteLinks(id, body.Links)
	})
}

func (s projectServer) DeleteNote(w http.ResponseWriter, r *http.Request, tree TreeId, id NoteId, p DeleteNoteParams) {
	if !researchPath(w, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteNote", p.OperationId, p.IfProjectRevision, nil, "", func(m *researchWrite) error {
		if _, err := m.q.NoteRecord(m.ctx, schemagen.NoteRecordParams{ProjectID: tree, ID: id}); err != nil {
			return absent(err)
		}
		deps, err := m.q.NoteDependencies(m.ctx, schemagen.NoteDependenciesParams{ProjectID: tree, NoteID: textField(id)})
		if err != nil {
			return err
		}
		if len(deps) != 0 {
			refs := make([]ResourceRef, 0, len(deps))
			for _, d := range deps {
				refs = append(refs, ResourceRef{Kind: ObjectKind(d.Kind), Id: d.ID})
			}
			return blockedResearchDelete(refs)
		}
		oldLinks, err := m.q.ListNoteLinks(m.ctx, schemagen.ListNoteLinksParams{ProjectID: tree, NoteID: id})
		if err != nil {
			return err
		}
		if err := m.q.ClearNoteLinks(m.ctx, schemagen.ClearNoteLinksParams{ProjectID: tree, LinkedNoteID: id}); err != nil {
			return err
		}
		if err := m.q.RemoveNote(m.ctx, schemagen.RemoveNoteParams{ProjectID: tree, ID: id}); err != nil {
			return err
		}
		m.affected("note", id)
		for _, key := range oldLinks {
			kind, target, _ := strings.Cut(key, ":")
			m.affected(kind, target)
		}
		return nil
	})
}
