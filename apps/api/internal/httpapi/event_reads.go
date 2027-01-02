package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"regexp"
	"strconv"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

var eventKindPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func eventCursor(pos database.CursorPosition) (sql.NullInt64, sql.NullInt64, error) {
	if pos.ID == "" {
		return sql.NullInt64{}, sql.NullInt64{}, nil
	}
	nullClass, err := strconv.ParseInt(pos.Values[0], 10, 64)
	if err != nil || nullClass < 0 || nullClass > 1 {
		return sql.NullInt64{}, sql.NullInt64{}, database.ErrInvalidCursor
	}
	day, err := strconv.ParseInt(pos.Values[1], 10, 64)
	if err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, database.ErrInvalidCursor
	}
	return sqlDay(&nullClass), sqlDay(&day), nil
}

func eventPosition(event EventSummary) database.CursorPosition {
	if event.Date != nil && event.Date.Projection != nil && event.Date.Projection.SortDay != nil {
		return database.CursorPosition{ID: event.Id, Values: []string{"0", strconv.FormatInt(*event.Date.Projection.SortDay, 10)}}
	}
	return database.CursorPosition{ID: event.Id, Values: []string{"1", "0"}}
}

func (s projectServer) ListEvents(w http.ResponseWriter, r *http.Request, tree TreeId, p ListEventsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "kind", "subjectKind", "subjectId", "includeDenied")
	if !ok || !researchPath(w, tree) {
		return
	}
	kind := string(valueOr(p.Kind, ""))
	if p.Kind != nil && !eventKindPattern.MatchString(kind) ||
		(p.SubjectKind == nil) != (p.SubjectId == nil) ||
		p.SubjectKind != nil && !p.SubjectKind.Valid() {
		invalidRequest.write(w)
		return
	}
	if p.SubjectId != nil && !researchPath(w, *p.SubjectId) {
		return
	}
	includeDenied := valueOr(p.IncludeDenied, false)
	filters.Set("includeDenied", strconv.FormatBool(includeDenied))
	readResearchPage(s, w, r, tree, filters, limit, "historical-day-id", 2,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]EventSummary, error) {
			nullClass, day, err := eventCursor(pos)
			if err != nil {
				return nil, err
			}
			rows, err := q.PageEvents(ctx, schemagen.PageEventsParams{
				ProjectID: tree, SubjectKind: string(valueOr(p.SubjectKind, "")), SubjectID: textField(valueOr(p.SubjectId, "")),
				EventKind: kind, IncludeDenied: flagInteger(includeDenied), AfterID: pos.ID, AfterNull: nullClass, AfterDay: day, PageSize: size,
			})
			if err != nil {
				return nil, err
			}
			events := make([]schemagen.PersonTimelinePreviewRow, 0, len(rows))
			for _, row := range rows {
				events = append(events, schemagen.PersonTimelinePreviewRow(row))
			}
			items, err := eventEntries(ctx, q, tree, events, false)
			summaries := make([]EventSummary, 0, len(items))
			for _, item := range items {
				summaries = append(summaries, item.Event)
			}
			return summaries, err
		}, eventPosition)
}

func (s projectServer) GetPersonTimeline(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p GetPersonTimelineParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "includeDenied")
	if !ok || !researchPath(w, tree, person) {
		return
	}
	includeDenied := valueOr(p.IncludeDenied, false)
	filters.Set("includeDenied", strconv.FormatBool(includeDenied))
	readResearchPage(s, w, r, tree, filters, limit, "historical-day-id", 2,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]TimelineEntry, error) {
			canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: person})
			if err != nil {
				return nil, absent(err)
			}
			nullClass, day, err := eventCursor(pos)
			if err != nil {
				return nil, err
			}
			rows, err := q.PagePersonTimeline(ctx, schemagen.PagePersonTimelineParams{
				ProjectID: tree, PersonID: textField(canonical), IncludeDenied: flagInteger(includeDenied),
				AfterID: pos.ID, AfterNull: nullClass, AfterDay: day, PageSize: size,
			})
			if err != nil {
				return nil, err
			}
			events := make([]schemagen.PersonTimelinePreviewRow, 0, len(rows))
			for _, row := range rows {
				events = append(events, schemagen.PersonTimelinePreviewRow(row))
			}
			return timelineEntries(ctx, q, tree, events)
		}, func(item TimelineEntry) database.CursorPosition { return eventPosition(item.Event) })
}

func (s projectServer) GetEvent(w http.ResponseWriter, r *http.Request, tree TreeId, id EventId) {
	if !researchPath(w, tree, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		anchor, err := q.ReadEvent(ctx, schemagen.ReadEventParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		row, err := q.ReadEventProjection(ctx, schemagen.ReadEventProjectionParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, err
		}
		entries, err := timelineEntries(ctx, q, tree, []schemagen.PersonTimelinePreviewRow{schemagen.PersonTimelinePreviewRow(row)})
		if err != nil {
			return nil, err
		}
		counts, err := q.EventResearchCounts(ctx, schemagen.EventResearchCountsParams{ProjectID: tree, EventID: textField(id)})
		if err != nil {
			return nil, err
		}
		questions, err := q.EventQuestions(ctx, schemagen.EventQuestionsParams{ProjectID: tree, EventID: textField(id)})
		if err != nil {
			return nil, err
		}
		out := EventDetail{Entry: entries[0], Detail: nullableText(anchor.Detail), Questions: make([]Question, 0, len(questions)),
			QuestionCount: int(counts.QuestionCount), ReportGroupCount: int(counts.ReportGroupCount), CitationCount: int(counts.CitationCount)}
		for _, v := range questions {
			item, err := questionProjection(v.ID, v.Kind, v.PersonID, v.EventID, v.EpisodeID, v.Category, v.Label, v.PreferredID.String, v.AssertionCount)
			if err != nil {
				return nil, err
			}
			out.Questions = append(out.Questions, item)
		}
		return out, nil
	})
}
