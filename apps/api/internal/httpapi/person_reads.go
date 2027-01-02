package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) ListPersons(w http.ResponseWriter, r *http.Request, tree TreeId, p ListPersonsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "q", "birthPlaceId", "missingBirthDate", "sort")
	if !ok || !researchPath(w, tree) {
		return
	}
	sort := string(valueOr(p.Sort, "id"))
	sortName := 0
	switch sort {
	case "id":
	case "name":
		sortName = 1
	default:
		invalidRequest.write(w)
		return
	}
	filters.Del("sort")
	prefix := ""
	if p.Q != nil {
		prefix = database.NormalizeSearch(*p.Q)
		if !utf8.ValidString(*p.Q) || strings.ContainsRune(prefix, 0) || utf8.RuneCountInString(prefix) < 2 || utf8.RuneCountInString(prefix) > 100 {
			writeOperationError(w, researchValidation("Der normalisierte Suchpräfix benötigt 2 bis 100 Zeichen"))
			return
		}
		filters.Set("q", prefix)
	}
	birthPlace := valueOr(p.BirthPlaceId, "")
	if birthPlace != "" && !researchPath(w, birthPlace) {
		return
	}
	missing := -1
	switch filters.Get("missingBirthDate") {
	case "":
	case "true":
		missing = 1
	case "false":
		missing = 0
	default:
		invalidRequest.write(w)
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, snap database.Snapshot) (any, error) {
		scope, pos, err := s.researchCursor(r, snap, filters, sort, 0)
		if err != nil {
			return nil, err
		}
		afterUnnamed, afterName := int64(-1), ""
		if sortName == 1 && pos.ID != "" {
			// The cursor already pins the snapshot revision. Re-read the
			// key in that snapshot so even a long decomposed Unicode name
			// fits the cursor's size limit and stays out of the token.
			last, err := q.PersonDisplayProjection(ctx, schemagen.PersonDisplayProjectionParams{
				ProjectID: tree, PersonID: textField(pos.ID),
			})
			switch {
			case errors.Is(err, sql.ErrNoRows):
				afterUnnamed = 1
			case err != nil:
				return nil, err
			default:
				afterUnnamed, afterName = 0, last.SearchKey.String
			}
		}

		end := textField(binarySuccessor(prefix))
		if prefix != "" {
			candidates, err := q.PersonSearchCandidates(ctx, schemagen.PersonSearchCandidatesParams{
				ProjectID: tree, PrefixStart: textField(prefix), PrefixEnd: end,
			})
			if err != nil {
				return nil, err
			}
			if candidates > 50000 {
				return nil, &researchError{problem: problem{422, ProblemCodeSearchTooBroad, "Suchpräfix trifft zu viele Namensangaben"}}
			}
		}
		var rows []schemagen.PagePersonIdentitiesRow
		if sortName == 1 {
			rows, err = q.PagePersonIdentities(ctx, schemagen.PagePersonIdentitiesParams{
				ProjectID: tree, AfterID: textFieldAllowEmpty(pos.ID), PrefixStart: prefix, PrefixEnd: end,
				BirthPlace: birthPlace, MissingDate: missing, AfterUnnamed: afterUnnamed, AfterName: textFieldAllowEmpty(afterName), PageSize: limit + 1,
			})
		} else {
			var byID []schemagen.PagePersonIdentitiesByIDRow
			byID, err = q.PagePersonIdentitiesByID(ctx, schemagen.PagePersonIdentitiesByIDParams{
				ProjectID: tree, AfterID: pos.ID, PrefixStart: prefix, PrefixEnd: end,
				BirthPlace: birthPlace, MissingDate: missing, PageSize: limit + 1,
			})
			for _, row := range byID {
				rows = append(rows, schemagen.PagePersonIdentitiesRow(row))
			}
		}
		if err != nil {
			return nil, err
		}

		page := PersonPage{Items: make([]PersonSummary, 0, min(int(limit), len(rows)))}
		if len(rows) > int(limit) {
			rows = rows[:limit]
			cursor, err := s.store.Cursors().Encode(scope, database.CursorPosition{ID: rows[len(rows)-1].ID})
			if err != nil {
				return nil, err
			}
			page.NextCursor = &cursor
		}
		for _, row := range rows {
			page.Items = append(page.Items, PersonSummary{Id: row.ID, DisplayName: displayProjection(row.NameID, row.NameFull, row.Selected)})
		}
		if err := enrichPersons(ctx, q, tree, page.Items); err != nil {
			return nil, err
		}
		return page, nil
	})
}

// SQLite compares the index keys using BINARY. The exclusive upper bound is
// used solely as a byte string in that comparison and never emitted as text.
func binarySuccessor(prefix string) string {
	if prefix == "" {
		return ""
	}
	end := []byte(prefix)
	end[len(end)-1]++
	return string(end)
}

func displayProjection(id, name string, selected int64) DisplayName {
	if id == "" {
		return DisplayName{Label: "Unbenannte Person", Selection: "unnamed"}
	}
	selection := DisplayNameSelection("suggested")
	if selected != 0 {
		selection = "selected"
	}
	return DisplayName{AssertionId: &id, Label: name, Selection: selection}
}

func lifeOccurrence(value sql.NullInt64) LifeFactOccurrence {
	if !value.Valid {
		return "open"
	}
	if value.Int64 == 1 {
		return "affirmed"
	}
	return "denied"
}

type lifeProjection struct {
	dates  map[string]*HistoricalDateRead
	places map[string]*ResolvedPlaceValue
}

func loadLifeProjection(ctx context.Context, q *schemagen.Queries, tree string, dateIDs, placeAssertions []string) (lifeProjection, error) {
	projection := lifeProjection{places: make(map[string]*ResolvedPlaceValue)}
	dates, err := dateProjections(ctx, q, tree, dateIDs)
	if err != nil {
		return projection, err
	}
	projection.dates = dates
	if len(placeAssertions) == 0 {
		return projection, nil
	}
	rows, err := q.ResearchAssertionsByID(ctx, schemagen.ResearchAssertionsByIDParams{ProjectID: tree, Ids: idsJSON(placeAssertions)})
	if err != nil {
		return projection, err
	}
	placeIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		place, err := placeValue(row)
		if err != nil {
			return projection, err
		}
		if row.PlaceID.Valid {
			placeIDs = append(placeIDs, row.PlaceID.String)
		}
		projection.places[row.ID] = &ResolvedPlaceValue{Value: place}
	}
	if len(placeIDs) == 0 {
		return projection, nil
	}
	labels, err := q.ResearchPlaceLabel(ctx, schemagen.ResearchPlaceLabelParams{ProjectID: tree, Ids: idsJSON(placeIDs)})
	if err != nil {
		return projection, err
	}
	byID := make(map[string]string, len(labels))
	for _, item := range labels {
		byID[item.ID] = item.Label
	}
	for _, place := range projection.places {
		if label := byID[valueOr(place.Value.PlaceId, "")]; label != "" {
			place.DisplayName = &label
		}
	}
	return projection, nil
}

func enrichPersons(ctx context.Context, q *schemagen.Queries, tree string, people []PersonSummary) error {
	if len(people) == 0 {
		return nil
	}
	ids := make([]string, 0, len(people))
	index := make(map[string]*PersonSummary, len(people))
	for i := range people {
		ids = append(ids, people[i].Id)
		index[people[i].Id] = &people[i]
	}
	list := idsJSON(ids)
	events, err := q.PersonLifePage(ctx, schemagen.PersonLifePageParams{ProjectID: tree, Ids: list})
	if err != nil {
		return err
	}
	dateIDs, placeIDs := make([]string, 0, len(events)), make([]string, 0, len(events))
	for _, event := range events {
		if lifeOccurrence(event.Occurred) == "denied" {
			continue
		}
		if event.DateID.Valid {
			dateIDs = append(dateIDs, event.DateID.String)
		}
		if event.PlaceAssertionID.Valid {
			placeIDs = append(placeIDs, event.PlaceAssertionID.String)
		}
	}
	projection, err := loadLifeProjection(ctx, q, tree, dateIDs, placeIDs)
	if err != nil {
		return err
	}
	for _, event := range events {
		person := index[event.PersonID.String]
		fact := &LifeFact{EventId: event.ID, Occurrence: lifeOccurrence(event.Occurred)}
		if fact.Occurrence != "denied" {
			fact.Date, fact.DateAssertionId = projection.dates[event.DateID.String], nullableText(event.DateAssertionID)
			fact.Place, fact.PlaceAssertionId = projection.places[event.PlaceAssertionID.String], nullableText(event.PlaceAssertionID)
		}
		if event.Kind == "birth" {
			person.Birth = fact
		} else {
			person.Death = fact
		}
	}
	portraits, err := q.PersonPortraitPage(ctx, schemagen.PersonPortraitPageParams{ProjectID: tree, Ids: list})
	if err != nil {
		return err
	}
	for _, row := range portraits {
		index[row.PersonID.String].PortraitMediaId = &row.MediaID
	}
	return nil
}

func (s projectServer) GetPerson(w http.ResponseWriter, r *http.Request, tree TreeId, requested PersonId) {
	if !projectPath(w, r, tree) || !researchPath(w, requested) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		person, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: requested})
		if err != nil {
			return nil, absent(err)
		}
		row, err := q.PersonRecord(ctx, schemagen.PersonRecordParams{ProjectID: tree, ID: person})
		if err != nil {
			return nil, absent(err)
		}
		name, err := q.PersonDisplayProjection(ctx, schemagen.PersonDisplayProjectionParams{ProjectID: tree, PersonID: textField(person)})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		people := []PersonSummary{{Id: person, DisplayName: displayProjection(name.ID, name.NameFull.String, name.IsDisplayName)}}
		if err := enrichPersons(ctx, q, tree, people); err != nil {
			return nil, err
		}
		resolution := PersonResolution{RequestedPersonId: requested, CanonicalPersonId: person, Kind: "active"}
		if requested != person {
			resolution.Kind = "merged"
		}
		profile := PersonDetail{Person: people[0], Resolution: resolution}
		nameQuestions, err := q.PageResearchQuestions(ctx, schemagen.PageResearchQuestionsParams{
			ProjectID: tree, SubjectKind: "person", SubjectID: textField(person), FilterKind: "name", PageSize: 10})
		if err != nil {
			return nil, err
		}
		profile.NameQuestions = make([]Question, 0, len(nameQuestions))
		for _, name := range nameQuestions {
			item, err := pageQuestion(name)
			if err != nil {
				return nil, err
			}
			profile.NameQuestions = append(profile.NameQuestions, item)
		}
		nameCount, err := q.ResearchQuestionCount(ctx, schemagen.ResearchQuestionCountParams{ProjectID: tree, PersonID: textField(person)})
		if err != nil {
			return nil, err
		}
		profile.NameQuestionCount = int(nameCount)
		noteCount, err := q.PersonNoteCount(ctx, schemagen.PersonNoteCountParams{ProjectID: tree, PersonID: textField(person)})
		if err != nil {
			return nil, err
		}
		citations, err := q.PersonCitationSelection(ctx, schemagen.PersonCitationSelectionParams{ProjectID: tree, PersonID: textField(person), PageSize: int64(0)})
		if err != nil {
			return nil, err
		}
		profile.NoteCount, profile.CitationCount = int(noteCount), int(citations.CitationCount)
		profile.Families, profile.FamilyCount, err = familyPreview(ctx, q, tree, person)
		if err != nil {
			return nil, err
		}
		profile.RecentEvents, profile.TimelineCount, err = timelinePreview(ctx, q, tree, person)
		if err != nil {
			return nil, err
		}
		return struct {
			PersonDetail
			CreatedAt string `json:"createdAt"`
		}{profile, projectTimestamp(row.CreatedAt)}, nil
	})
}

func familyPreview(ctx context.Context, q *schemagen.Queries, tree, person string) ([]FamilySummary, int, error) {
	rows, err := q.PersonFamilyPreview(ctx, schemagen.PersonFamilyPreviewParams{ProjectID: tree, PersonID: textField(person)})
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []FamilySummary{}, 0, nil
	}
	items := make([]FamilySummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, FamilySummary{Id: row.ID, Label: row.Label, EpisodeCount: int(row.EpisodeCount), AdultCount: int(row.AdultCount), ChildCount: int(row.ChildCount)})
	}
	err = populateFamilyLabels(ctx, q, tree, items)
	return items, int(rows[0].Total), err
}

func timelinePreview(ctx context.Context, q *schemagen.Queries, tree, person string) ([]TimelineEntry, int, error) {
	events, err := q.PersonTimelinePreview(ctx, schemagen.PersonTimelinePreviewParams{ProjectID: tree, PersonID: textField(person)})
	if err != nil {
		return nil, 0, err
	}
	items, err := timelineEntries(ctx, q, tree, events)
	if len(events) == 0 {
		return items, 0, err
	}
	return items, int(events[0].Total), err
}

func timelineEntries(ctx context.Context, q *schemagen.Queries, tree string, events []schemagen.PersonTimelinePreviewRow) ([]TimelineEntry, error) {
	return eventEntries(ctx, q, tree, events, true)
}

func eventEntries(ctx context.Context, q *schemagen.Queries, tree string, events []schemagen.PersonTimelinePreviewRow, includeAlternatives bool) ([]TimelineEntry, error) {
	items := make([]TimelineEntry, 0, len(events))
	if len(events) == 0 {
		return items, nil
	}
	eventIDs, dateIDs, placeIDs := make([]string, 0, len(events)), make([]string, 0, len(events)), make([]string, 0, len(events))
	for _, e := range events {
		eventIDs = append(eventIDs, e.ID)
		if e.DateID.Valid {
			dateIDs = append(dateIDs, e.DateID.String)
		}
		if e.PlaceAssertionID.Valid {
			placeIDs = append(placeIDs, e.PlaceAssertionID.String)
		}
	}
	projection, err := loadLifeProjection(ctx, q, tree, dateIDs, placeIDs)
	if err != nil {
		return nil, err
	}
	alternatives, err := q.PersonTimelineAlternatives(ctx, schemagen.PersonTimelineAlternativesParams{ProjectID: tree, Ids: idsJSON(eventIDs)})
	if err != nil {
		return nil, err
	}
	type alternativePage struct {
		items []TimelineAlternative
		total int
	}
	byEvent := make(map[string]alternativePage, len(events))
	if includeAlternatives && len(alternatives) > 0 {
		ids := make([]string, 0, len(alternatives))
		for _, a := range alternatives {
			ids = append(ids, a.ID)
		}
		rows, err := q.ResearchAssertionsByID(ctx, schemagen.ResearchAssertionsByIDParams{ProjectID: tree, Ids: idsJSON(ids)})
		if err != nil {
			return nil, err
		}
		values, err := assertionProjections(ctx, q, tree, rows)
		if err != nil {
			return nil, err
		}
		index := make(map[string]Assertion, len(values))
		for _, v := range values {
			index[v.Id] = v.Assertion
		}
		for _, ref := range alternatives {
			v := index[ref.ID]
			p := byEvent[ref.EventID.String]
			p.total = int(ref.Total)
			p.items = append(p.items, TimelineAlternative{AssertionId: v.Id, QuestionId: v.QuestionId, Value: v.Value, ResearchStatus: v.ResearchStatus, EvidenceCount: v.EvidenceCount})
			byEvent[ref.EventID.String] = p
		}
	}
	if !includeAlternatives {
		for _, ref := range alternatives {
			byEvent[ref.EventID.String] = alternativePage{total: int(ref.Total)}
		}
	}
	groupRows, err := q.PersonTimelineReportOrigins(ctx, schemagen.PersonTimelineReportOriginsParams{
		ProjectID: tree, Ids: idsJSON(eventIDs),
	})
	if err != nil {
		return nil, err
	}
	origins := make(map[string]*ReportOrigins)
	mixed := make(map[string]bool)
	for _, row := range groupRows {
		group := origins[row.AssertionID]
		if group == nil {
			group = &ReportOrigins{}
			origins[row.AssertionID] = group
		}
		if len(group.GroupIds) < 20 {
			group.GroupIds = append(group.GroupIds, row.ReportID)
		} else {
			group.MoreGroups = true
		}
		mixed[row.EventID.String] = row.Mixed != 0
	}
	for _, e := range events {
		target := EventTarget{Kind: "person", Id: e.PersonID.String}
		if e.FamilyID.Valid {
			target = EventTarget{Kind: "family", Id: e.FamilyID.String}
		}
		if e.EpisodeID.Valid {
			target = EventTarget{Kind: "episode", Id: e.EpisodeID.String}
		}
		p := byEvent[e.ID]
		if p.items == nil {
			p.items = []TimelineAlternative{}
		}
		items = append(items, TimelineEntry{Alternatives: p.items, MoreAlternatives: p.total > len(p.items), Event: EventSummary{
			Id: e.ID, Subject: target, Title: nullableText(e.Title), Kind: EventKind(e.Kind), Occurrence: EventSummaryOccurrence(lifeOccurrence(e.Occurred)),
			OccurrenceAssertionId: nullableText(textField(e.OccurrenceAssertionID)), Date: projection.dates[e.DateID.String],
			DateAssertionId: nullableText(e.DateAssertionID), Place: projection.places[e.PlaceAssertionID.String],
			PlaceAssertionId: nullableText(e.PlaceAssertionID), AlternativeCount: p.total,
			DateOrigins: origins[e.DateAssertionID.String], PlaceOrigins: origins[e.PlaceAssertionID.String],
			OccurrenceOrigins: origins[e.OccurrenceAssertionID], MixedReportOrigins: mixed[e.ID],
		}})
	}
	return items, nil
}
