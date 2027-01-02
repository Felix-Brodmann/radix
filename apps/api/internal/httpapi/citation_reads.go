package httpapi

import (
	"context"
	"net/http"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) ListCitations(w http.ResponseWriter, r *http.Request, tree TreeId, p ListCitationsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "sourceId", "targetKind", "targetId")
	if !ok || !researchPath(w, tree) {
		return
	}
	if (p.TargetId == nil) != (p.TargetKind == nil) || (p.TargetKind != nil && !p.TargetKind.Valid()) {
		invalidRequest.write(w)
		return
	}
	source, target, kind := valueOr(p.SourceId, ""), valueOr(p.TargetId, ""), string(valueOr(p.TargetKind, ""))
	if (p.SourceId != nil && !researchPath(w, source)) || (p.TargetId != nil && !researchPath(w, target)) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]Citation, error) {
			if source != "" {
				if _, err := q.SourceRecord(ctx, schemagen.SourceRecordParams{ProjectID: tree, ID: source}); err != nil {
					return nil, absent(err)
				}
			}
			ids, err := citationPageIDs(ctx, q, tree, source, kind, target, pos.ID, size)
			if err != nil {
				return nil, err
			}
			return citationSummaries(ctx, q, tree, idsJSON(ids))
		}, citationPosition)
}

func citationPageIDs(ctx context.Context, q *schemagen.Queries, tree, source, kind, target, after string, size int64) ([]string, error) {
	if kind != "" {
		if kind == "person" {
			resolved, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: target})
			if err != nil {
				return nil, absent(err)
			}
			target = resolved
		} else {
			found, err := q.CheckResearchAnchor(ctx, schemagen.CheckResearchAnchorParams{ProjectID: tree, SubjectKind: kind, SubjectID: target})
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, database.ErrNotFound
			}
		}
		return q.PageContextCitationIDs(ctx, schemagen.PageContextCitationIDsParams{ProjectID: tree, SourceFilter: source,
			TargetKind: kind, TargetID: textField(target), AfterID: after, PageSize: size})
	}
	if source != "" {
		return q.PageSourceCitationIDs(ctx, schemagen.PageSourceCitationIDsParams{ProjectID: tree, SourceID: source, AfterID: after, PageSize: size})
	}
	return q.PageCitationIDs(ctx, schemagen.PageCitationIDsParams{ProjectID: tree, AfterID: after, PageSize: size})
}

func (s projectServer) ListPersonCitations(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p ListPersonCitationsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, person) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]Citation, error) {
			canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: person})
			if err != nil {
				return nil, absent(err)
			}
			selection, err := q.PersonCitationSelection(ctx, schemagen.PersonCitationSelectionParams{
				ProjectID: tree, PersonID: textField(canonical), AfterID: pos.ID, PageSize: size,
			})
			if err != nil {
				return nil, err
			}
			return citationSummaries(ctx, q, tree, selection.Ids)
		}, citationPosition)
}

func citationPosition(item Citation) database.CursorPosition {
	return database.CursorPosition{ID: item.Id}
}

func citationSummaries(ctx context.Context, q *schemagen.Queries, tree, ids string) ([]Citation, error) {
	rows, err := q.CitationSummaries(ctx, schemagen.CitationSummariesParams{ProjectID: tree, Ids: ids})
	if err != nil {
		return nil, err
	}
	items := make([]Citation, 0, len(rows))
	for _, row := range rows {
		items = append(items, Citation{Id: row.ID, SourceId: row.SourceID, Locator: row.Locator,
			HoldingId: nullableText(row.HoldingID), AccessNote: nullableText(row.AccessNote),
			EvidenceCount: int(row.EvidenceCount), TranscriptionCount: int(row.TranscriptionCount),
			MediaCount: int(row.MediaCount), ContextCount: int(row.ContextCount)})
	}
	return items, nil
}

func (s projectServer) GetCitation(w http.ResponseWriter, r *http.Request, tree TreeId, id CitationId) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		rows, err := citationSummaries(ctx, q, tree, idsJSON([]string{id}))
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, database.ErrNotFound
		}
		return rows[0], nil
	})
}

type transcriptionJSON struct {
	Transcription
	CreatedAt string `json:"createdAt"`
}

func transcriptionProjection(row schemagen.Transcription) transcriptionJSON {
	return transcriptionJSON{
		Transcription: Transcription{Id: row.ID, CitationId: row.CitationID, Kind: TranscriptionKind(row.Kind),
			Body: row.Body, Language: nullableText(row.Language), Script: nullableText(row.Script), Label: nullableText(row.Label)},
		CreatedAt: projectTimestamp(row.CreatedAt),
	}
}

func (s projectServer) GetTranscription(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, id TranscriptionId) {
	if !projectPath(w, r, tree) || !researchPath(w, citation, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.TranscriptionRecord(ctx, schemagen.TranscriptionRecordParams{ProjectID: tree, CitationID: citation, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		return transcriptionProjection(row), nil
	})
}

func (s projectServer) ListTranscriptions(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, p ListTranscriptionsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, citation) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]transcriptionJSON, error) {
			if _, err := q.CitationRecord(ctx, schemagen.CitationRecordParams{ProjectID: tree, ID: citation}); err != nil {
				return nil, absent(err)
			}
			rows, err := q.PageTranscriptions(ctx, schemagen.PageTranscriptionsParams{ProjectID: tree, CitationID: citation, AfterID: pos.ID, PageSize: size})
			if err != nil {
				return nil, err
			}
			items := make([]transcriptionJSON, 0, len(rows))
			for _, row := range rows {
				items = append(items, transcriptionProjection(row))
			}
			return items, nil
		}, func(item transcriptionJSON) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func evidenceProjection(row schemagen.PageAssertionEvidenceRow) Evidence {
	return Evidence{AssertionId: row.AssertionID, CitationId: row.CitationID, SourceId: row.SourceID, SourceTitle: row.SourceTitle,
		Locator: row.Locator, Direction: EvidenceDirection(row.Direction), Reason: nullableText(row.Reason),
		Quality: (*EvidenceQuality)(nullableText(row.Quality)), ExcerptLocator: nullableText(row.ExcerptLocator),
		TranscriptionId: nullableText(row.TranscriptionID)}
}

func (s projectServer) ListAssertionEvidence(w http.ResponseWriter, r *http.Request, tree TreeId, id AssertionId, p ListAssertionEvidenceParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, id) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "citationId", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]Evidence, error) {
			if _, err := q.ResearchAssertion(ctx, schemagen.ResearchAssertionParams{ProjectID: tree, ID: id}); err != nil {
				return nil, absent(err)
			}
			rows, err := q.PageAssertionEvidence(ctx, schemagen.PageAssertionEvidenceParams{ProjectID: tree, AssertionID: id, AfterID: pos.ID, PageSize: size})
			if err != nil {
				return nil, err
			}
			items := make([]Evidence, 0, len(rows))
			for _, row := range rows {
				items = append(items, evidenceProjection(row))
			}
			return items, nil
		}, func(item Evidence) database.CursorPosition { return database.CursorPosition{ID: item.CitationId} })
}

func (s projectServer) ListCitationEvidence(w http.ResponseWriter, r *http.Request, tree TreeId, id CitationId, p ListCitationEvidenceParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, id) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "assertionId", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]Evidence, error) {
			if _, err := q.CitationRecord(ctx, schemagen.CitationRecordParams{ProjectID: tree, ID: id}); err != nil {
				return nil, absent(err)
			}
			rows, err := q.PageCitationEvidence(ctx, schemagen.PageCitationEvidenceParams{ProjectID: tree, CitationID: id, AfterID: pos.ID, PageSize: size})
			if err != nil {
				return nil, err
			}
			items := make([]Evidence, 0, len(rows))
			for _, row := range rows {
				items = append(items, evidenceProjection(schemagen.PageAssertionEvidenceRow(row)))
			}
			return items, nil
		}, func(item Evidence) database.CursorPosition { return database.CursorPosition{ID: item.AssertionId} })
}

func (s projectServer) ListCitationContext(w http.ResponseWriter, r *http.Request, tree TreeId, id CitationId, p ListCitationContextParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, id) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "targetKind,targetId", 1,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]CitationContext, error) {
			if _, err := q.CitationRecord(ctx, schemagen.CitationRecordParams{ProjectID: tree, ID: id}); err != nil {
				return nil, absent(err)
			}
			after := ":"
			if pos.ID != "" {
				after = pos.Values[0] + ":" + pos.ID
			}
			rows, err := q.PageCitationContext(ctx, schemagen.PageCitationContextParams{ProjectID: tree, CitationID: id, AfterTarget: textField(after), PageSize: size})
			if err != nil {
				return nil, err
			}
			items := make([]CitationContext, 0, len(rows))
			for _, row := range rows {
				kind, target, _ := strings.Cut(row.TargetKey, ":")
				items = append(items, CitationContext{CitationId: id, Target: CitationTarget{Kind: CitationTargetKind(kind), Id: target}, OriginalText: nullableText(row.OriginalText)})
			}
			return items, nil
		}, func(item CitationContext) database.CursorPosition {
			return database.CursorPosition{ID: item.Target.Id, Values: []string{string(item.Target.Kind)}}
		})
}
