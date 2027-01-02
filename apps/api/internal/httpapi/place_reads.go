package httpapi

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func placeExists(ctx context.Context, q *schemagen.Queries, tree, place string) error {
	_, err := q.ReadPlace(ctx, schemagen.ReadPlaceParams{ProjectID: tree, ID: place})
	return absent(err)
}

func (s projectServer) ListPlaces(w http.ResponseWriter, r *http.Request, tree TreeId, p ListPlacesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "q")
	if !ok || !researchPath(w, tree) {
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
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]PlaceSummary, error) {
			var rows []schemagen.Place
			var err error
			if prefix == "" {
				rows, err = q.PagePlaces(ctx, schemagen.PagePlacesParams{ProjectID: tree, AfterID: pos.ID, PageSize: size})
			} else {
				rows, err = q.SearchPlaces(ctx, schemagen.SearchPlacesParams{
					ProjectID: tree, Prefix: prefix, PrefixEnd: binarySuccessor(prefix), AfterID: pos.ID, PageSize: size,
				})
			}
			if err != nil {
				return nil, err
			}
			return placeSummaries(ctx, q, tree, rows)
		}, func(item PlaceSummary) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func placeSummaries(ctx context.Context, q *schemagen.Queries, tree string, rows []schemagen.Place) ([]PlaceSummary, error) {
	items := make([]PlaceSummary, 0, len(rows))
	if len(rows) == 0 {
		return items, nil
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	labels, err := q.ResearchPlaceLabel(ctx, schemagen.ResearchPlaceLabelParams{ProjectID: tree, Ids: idsJSON(ids)})
	if err != nil {
		return nil, err
	}
	byID := make(map[string]string, len(labels))
	for _, label := range labels {
		byID[label.ID] = label.Label
	}
	for _, row := range rows {
		label := byID[row.ID]
		if label == "" {
			label = "Unbenannter Ort"
		}
		item := PlaceSummary{Id: row.ID, Kind: nullableText(row.Kind), DisplayName: label}
		if row.Latitude.Valid && row.Longitude.Valid {
			item.Coordinates = &Coordinates{Latitude: float32(row.Latitude.Float64), Longitude: float32(row.Longitude.Float64)}
			if row.AccuracyM.Valid {
				value := float32(row.AccuracyM.Float64)
				item.Coordinates.AccuracyMeters = &value
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func (s projectServer) GetPlace(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId) {
	if !researchPath(w, tree, place) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.ReadPlace(ctx, schemagen.ReadPlaceParams{ProjectID: tree, ID: place})
		if err != nil {
			return nil, absent(err)
		}
		items, err := placeSummaries(ctx, q, tree, []schemagen.Place{row})
		if err != nil {
			return nil, err
		}
		counts, err := q.PlaceCounts(ctx, schemagen.PlaceCountsParams{ProjectID: tree, PlaceID: place})
		return PlaceDetail{Place: items[0], NameCount: int(counts.NameCount), HierarchyCount: int(counts.HierarchyCount)}, err
	})
}

func placeNames(ctx context.Context, q *schemagen.Queries, tree string, rows []schemagen.PlaceName) ([]PlaceName, error) {
	items := make([]PlaceName, 0, len(rows))
	dates := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.DateID.Valid {
			dates = append(dates, row.DateID.String)
		}
	}
	projected, err := dateProjections(ctx, q, tree, dates)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		items = append(items, PlaceName{Id: row.ID, IsDisplay: row.IsDisplay != 0, Name: row.Name,
			Kind: PlaceNameKind(row.Kind), Language: nullableText(row.Language), Script: nullableText(row.Script), Validity: projected[row.DateID.String]})
	}
	return items, nil
}

func (s projectServer) ListPlaceNames(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, p ListPlaceNamesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, place) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]PlaceName, error) {
			if err := placeExists(ctx, q, tree, place); err != nil {
				return nil, err
			}
			rows, err := q.PagePlaceNames(ctx, schemagen.PagePlaceNamesParams{ProjectID: tree, PlaceID: place, AfterID: pos.ID, PageSize: size})
			if err != nil {
				return nil, err
			}
			return placeNames(ctx, q, tree, rows)
		}, func(item PlaceName) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func (s projectServer) GetPlaceName(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, id PlaceNameId) {
	if !researchPath(w, tree, place, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.ReadPlaceName(ctx, schemagen.ReadPlaceNameParams{ProjectID: tree, PlaceID: place, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		items, err := placeNames(ctx, q, tree, []schemagen.PlaceName{row})
		if err != nil {
			return nil, err
		}
		return items[0], nil
	})
}
