package httpapi

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

var searchKinds = []SearchProjectParamsKind{"person", "family", "place", "source", "note", "event"}

// The six item projections use their existing response models, including note
// timestamps in the same format as the note endpoint.
type projectSearchHit struct {
	Kind        SearchProjectParamsKind `json:"kind"`
	Item        any                     `json:"item"`
	MatchedText string                  `json:"matchedText"`
	id          string
}

type searchMatch struct {
	ID          string
	MatchedText string
}

func (s projectServer) SearchProject(w http.ResponseWriter, r *http.Request, tree TreeId, p SearchProjectParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "q", "kind", "limit", "cursor")
	if !ok || !researchPath(w, tree) {
		return
	}
	kind := valueOr(p.Kind, "")
	length := utf8.RuneCountInString(p.Q)
	if p.Kind != nil && !kind.Valid() || !utf8.ValidString(p.Q) || length < 2 || length > 100 {
		invalidRequest.write(w)
		return
	}
	prefix := database.NormalizeSearch(p.Q)
	if strings.ContainsRune(prefix, 0) || utf8.RuneCountInString(prefix) < 2 || utf8.RuneCountInString(prefix) > 100 {
		writeOperationError(w, researchValidation("Der normalisierte Suchpräfix benötigt 2 bis 100 Zeichen"))
		return
	}
	filters.Set("q", prefix)
	readResearchPage(s, w, r, tree, filters, limit, "kind-id", 1,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]projectSearchHit, error) {
			return readProjectSearch(ctx, q, tree, kind, prefix, pos, size)
		}, func(hit projectSearchHit) database.CursorPosition {
			return database.CursorPosition{ID: hit.id, Values: []string{string(hit.Kind)}}
		})
}

func readProjectSearch(ctx context.Context, q *schemagen.Queries, tree string, kind SearchProjectParamsKind, prefix string,
	pos database.CursorPosition, size int64) ([]projectSearchHit, error) {
	start := 0
	if pos.ID != "" {
		start = slices.Index(searchKinds, SearchProjectParamsKind(pos.Values[0]))
		if start < 0 || kind != "" && kind != searchKinds[start] {
			return nil, database.ErrInvalidCursor
		}
	}
	budget := int64(50000)
	hits := make([]projectSearchHit, 0, size)
	for i, scope := range searchKinds[start:] {
		if kind != "" && kind != scope {
			continue
		}
		after := ""
		if i == 0 {
			after = pos.ID
		}
		remaining := size - int64(len(hits))
		matches, err := findProjectSearchMatches(ctx, q, tree, scope, prefix, after, remaining, &budget)
		if err != nil {
			return nil, err
		}
		if len(matches) == 0 {
			continue
		}
		items, err := searchItems(ctx, q, tree, scope, matches)
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			hits = append(hits, projectSearchHit{Kind: scope, Item: items[match.ID], MatchedText: match.MatchedText, id: match.ID})
		}
		if int64(len(hits)) == size {
			break
		}
	}
	return hits, nil
}

func broadProjectSearch() error {
	return &researchError{problem: problem{422, ProblemCodeSearchTooBroad, "Suchpräfix benötigt die Prüfung zu vieler Kandidaten"}}
}

func findProjectSearchMatches(ctx context.Context, q *schemagen.Queries, tree string, kind SearchProjectParamsKind,
	prefix, after string, size int64, budget *int64) ([]searchMatch, error) {
	matches := make([]searchMatch, 0, size)
	end := binarySuccessor(prefix)
	switch kind {
	case "person":
		count, err := q.CountSearchPersonNames(ctx, schemagen.CountSearchPersonNamesParams{ProjectID: tree,
			Prefix: textField(prefix), PrefixEnd: textField(end), AfterID: textFieldAllowEmpty(after), CandidateBudget: *budget + 1})
		if err != nil {
			return nil, err
		}
		*budget -= count
		if *budget < 0 {
			return nil, broadProjectSearch()
		}
		rows, err := q.SearchPersonNames(ctx, schemagen.SearchPersonNamesParams{ProjectID: tree,
			Prefix: textField(prefix), PrefixEnd: textField(end), AfterID: textFieldAllowEmpty(after), PageSize: size})
		for _, row := range rows {
			matches = append(matches, searchMatch(row))
		}
		return matches, err
	case "place":
		count, err := q.CountSearchPlaceNames(ctx, schemagen.CountSearchPlaceNamesParams{ProjectID: tree,
			Prefix: prefix, PrefixEnd: end, AfterID: after, CandidateBudget: *budget + 1})
		if err != nil {
			return nil, err
		}
		*budget -= count
		if *budget < 0 {
			return nil, broadProjectSearch()
		}
		rows, err := q.SearchPlaceNames(ctx, schemagen.SearchPlaceNamesParams{ProjectID: tree,
			Prefix: prefix, PrefixEnd: end, AfterID: after, PageSize: size})
		for _, row := range rows {
			matches = append(matches, searchMatch(row))
		}
		return matches, err
	default:
		for {
			batch := min(int64(256), *budget+1)
			rows, err := q.SearchTitleCandidates(ctx, schemagen.SearchTitleCandidatesParams{
				Kind: string(kind), ProjectID: tree, AfterID: after, PageSize: batch})
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				*budget -= 1
				if *budget < 0 {
					return nil, broadProjectSearch()
				}
				after = row.ID
				if strings.HasPrefix(database.NormalizeSearch(row.MatchedText), prefix) {
					matches = append(matches, searchMatch(row))
					if int64(len(matches)) == size {
						return matches, nil
					}
				}
			}
			if int64(len(rows)) < batch {
				return matches, nil
			}
		}
	}
}

func searchItems(ctx context.Context, q *schemagen.Queries, tree string, kind SearchProjectParamsKind, matches []searchMatch) (map[string]any, error) {
	ids := make([]string, 0, len(matches))
	for _, match := range matches {
		ids = append(ids, match.ID)
	}
	items := make(map[string]any, len(ids))
	list := idsJSON(ids)
	switch kind {
	case "person":
		rows, err := relationshipPeople(ctx, q, tree, ids)
		for id, row := range rows {
			items[id] = row
		}
		return items, err
	case "family":
		rows, err := familySummaries(ctx, q, tree, ids)
		for _, row := range rows {
			items[row.Id] = row
		}
		return items, err
	case "place":
		rows, err := q.SearchPlacesByIDs(ctx, schemagen.SearchPlacesByIDsParams{ProjectID: tree, Ids: list})
		if err != nil {
			return nil, err
		}
		summaries, err := placeSummaries(ctx, q, tree, rows)
		for _, row := range summaries {
			items[row.Id] = row
		}
		return items, err
	case "source":
		rows, err := q.SourceSummaries(ctx, schemagen.SourceSummariesParams{ProjectID: tree, Ids: list})
		for _, row := range rows {
			items[row.ID] = sourceSummary(row.ID, row.Title, row.Kind, row.Author, row.CitationCount)
		}
		return items, err
	case "note":
		rows, err := q.SearchNotesByIDs(ctx, schemagen.SearchNotesByIDsParams{ProjectID: tree, Ids: list})
		for _, row := range rows {
			items[row.ID] = noteSummaryFromRow(schemagen.PageNoteCandidatesRow(row))
		}
		return items, err
	case "event":
		rows, err := q.SearchEventsByIDs(ctx, schemagen.SearchEventsByIDsParams{ProjectID: tree, Ids: list})
		if err != nil {
			return nil, err
		}
		events := make([]schemagen.PersonTimelinePreviewRow, 0, len(rows))
		for _, row := range rows {
			events = append(events, schemagen.PersonTimelinePreviewRow(row))
		}
		summaries, err := eventEntries(ctx, q, tree, events, false)
		for _, row := range summaries {
			items[row.Event.Id] = row.Event
		}
		return items, err
	default:
		return nil, database.ErrInvalidCursor
	}
}
