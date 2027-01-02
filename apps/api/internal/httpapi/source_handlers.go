package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

var sourceKindPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func (s projectServer) ListSources(w http.ResponseWriter, r *http.Request, tree TreeId, p ListSourcesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "q", "kind")
	if !ok || !researchPath(w, tree) {
		return
	}
	kind := valueOr(p.Kind, "")
	if kind != "" && !sourceKindPattern.MatchString(kind) {
		invalidRequest.write(w)
		return
	}
	prefix := ""
	if p.Q != nil {
		prefix = database.NormalizeSearch(*p.Q)
		if !utf8.ValidString(*p.Q) || strings.ContainsRune(prefix, 0) || utf8.RuneCountInString(prefix) < 2 || utf8.RuneCountInString(prefix) > 100 {
			writeOperationError(w, researchValidation("Der normalisierte Suchpräfix benötigt 2 bis 100 Zeichen"))
			return
		}
		filters.Set("q", prefix)
	}
	readResearchPage(s, w, r, tree, filters, limit, "title,id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]SourceSummary, error) {
			ids, err := sourcePageIDs(ctx, q, tree, pos.ID, size, kind, prefix)
			if err != nil {
				return nil, err
			}
			rows, err := q.SourceSummaries(ctx, schemagen.SourceSummariesParams{ProjectID: tree, Ids: idsJSON(ids)})
			if err != nil {
				return nil, err
			}
			items := make([]SourceSummary, 0, len(rows))
			for _, row := range rows {
				items = append(items, sourceSummary(row.ID, row.Title, row.Kind, row.Author, row.CitationCount))
			}
			return items, nil
		}, func(item SourceSummary) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func sourcePageIDs(ctx context.Context, q *schemagen.Queries, tree, after string, size int64, kind, prefix string) ([]string, error) {
	const maxCandidates = 50000
	params := schemagen.PageSourceCandidatesParams{ProjectID: tree, AfterID: after, KindFilter: kind, PageSize: size}
	if after != "" {
		row, err := q.SourceRecord(ctx, schemagen.SourceRecordParams{ProjectID: tree, ID: after})
		if err != nil {
			return nil, absent(err)
		}
		params.AfterTitle = row.Title
	}
	if prefix != "" {
		params.PageSize = 256
	}
	ids := make([]string, 0, size)
	for seen := 0; ; {
		rows, err := q.PageSourceCandidates(ctx, params)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			seen++
			if prefix != "" && seen > maxCandidates {
				return nil, &researchError{problem: problem{422, ProblemCodeSearchTooBroad, "Suchpräfix benötigt die Prüfung zu vieler Quellen"}}
			}
			params.AfterTitle, params.AfterID = row.Title, row.ID
			if prefix == "" || strings.HasPrefix(database.NormalizeSearch(row.Title), prefix) {
				ids = append(ids, row.ID)
				if int64(len(ids)) == size {
					return ids, nil
				}
			}
		}
		if int64(len(rows)) < params.PageSize {
			return ids, nil
		}
	}
}

func sourceSummary(id, title, kind string, author sql.NullString, count int64) SourceSummary {
	return SourceSummary{Id: id, Title: title, Kind: kind, Author: nullableText(author), CitationCount: int(count)}
}

func (s projectServer) GetSource(w http.ResponseWriter, r *http.Request, tree TreeId, id SourceId) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.SourceRecord(ctx, schemagen.SourceRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		counts, err := q.SourceCounts(ctx, schemagen.SourceCountsParams{ProjectID: tree, SourceID: id})
		if err != nil {
			return nil, err
		}
		out := SourceDetail{Source: sourceSummary(id, row.Title, row.Kind, row.Author, counts.CitationCount),
			HoldingCount: int(counts.HoldingCount), MediaCount: int(counts.MediaCount),
			Description: nullableText(row.Description), Url: nullableText(row.Url)}
		if row.DateID.Valid {
			date, err := q.ResearchDate(ctx, schemagen.ResearchDateParams{ProjectID: tree, ID: row.DateID.String})
			if err != nil {
				return nil, err
			}
			period, err := dateProjection(date)
			if err != nil {
				return nil, err
			}
			out.Period = &period
		}
		return out, nil
	})
}

func (s projectServer) CreateSource(w http.ResponseWriter, r *http.Request, tree TreeId, p CreateSourceParams) {
	body, raw, ok := readResearchBody[SourceInput](w, r, "SourceInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createSource", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		if err := validateSource(body); err != nil {
			return err
		}
		id, err := newResearchID()
		if err != nil {
			return err
		}
		date, err := m.storeDate(body.Period, sql.NullString{})
		if err != nil {
			return err
		}
		if err := m.q.InsertSource(m.ctx, schemagen.InsertSourceParams{ProjectID: tree, ID: id, Title: body.Title,
			Kind: body.Kind, Author: textField(valueOr(body.Author, "")), Description: textField(valueOr(body.Description, "")),
			Url: textField(valueOr(body.Url, "")), DateID: date}); err != nil {
			return err
		}
		m.created("source", id, "")
		m.change.Location = apiPrefix + "/trees/" + tree + "/sources/" + id
		return nil
	})
}

func (s projectServer) UpdateSource(w http.ResponseWriter, r *http.Request, tree TreeId, id SourceId, p UpdateSourceParams) {
	if !researchPath(w, id) {
		return
	}
	body, raw, ok := readResearchBody[SourceInput](w, r, "SourceInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateSource", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		row, err := m.q.SourceRecord(m.ctx, schemagen.SourceRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return absent(err)
		}
		if err := validateSource(body); err != nil {
			return err
		}
		date, err := m.storeDate(body.Period, row.DateID)
		if err != nil {
			return err
		}
		if err := m.q.ReplaceSource(m.ctx, schemagen.ReplaceSourceParams{ProjectID: tree, ID: id, Title: body.Title,
			Kind: body.Kind, Author: textField(valueOr(body.Author, "")), Description: textField(valueOr(body.Description, "")),
			Url: textField(valueOr(body.Url, "")), DateID: date}); err != nil {
			return err
		}
		m.affected("source", id)
		if row.DateID != date {
			return m.unusedDate(row.DateID)
		}
		return nil
	})
}

func validateSource(body SourceInput) error {
	if strings.TrimSpace(body.Title) == "" {
		return researchValidation("Quellentitel benötigt sichtbare Zeichen")
	}
	if body.Url != nil {
		parsed, err := url.Parse(*body.Url)
		if err != nil || parsed.Hostname() == "" {
			return researchValidation("Die Quellen-URL benötigt einen Hostnamen")
		}
	}
	return nil
}

func (s projectServer) DeleteSource(w http.ResponseWriter, r *http.Request, tree TreeId, id SourceId, p DeleteSourceParams) {
	if !researchPath(w, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteSource", p.OperationId, p.IfProjectRevision, nil, "", func(m *researchWrite) error {
		row, err := m.q.SourceRecord(m.ctx, schemagen.SourceRecordParams{ProjectID: tree, ID: id})
		if err != nil {
			return absent(err)
		}
		deps, err := m.q.SourceDependencies(m.ctx, schemagen.SourceDependenciesParams{ProjectID: tree, SourceID: id})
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
		if err := m.q.RemoveSource(m.ctx, schemagen.RemoveSourceParams{ProjectID: tree, ID: id}); err != nil {
			return err
		}
		m.affected("source", id)
		return m.unusedDate(row.DateID)
	})
}
