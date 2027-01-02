package httpapi

import (
	"context"
	"database/sql"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func textFieldAllowEmpty(value string) sql.NullString {
	return sql.NullString{String: value, Valid: true}
}

func familySummaries(ctx context.Context, q *schemagen.Queries, tree string, ids []string) ([]FamilySummary, error) {
	items := make([]FamilySummary, 0, len(ids))
	if len(ids) == 0 {
		return items, nil
	}
	rows, err := q.ReadFamilySummaries(ctx, schemagen.ReadFamilySummariesParams{ProjectID: tree, Ids: idsJSON(ids)})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		items = append(items, FamilySummary{Id: row.ID, Label: row.Label, EpisodeCount: int(row.EpisodeCount), AdultCount: int(row.AdultCount), ChildCount: int(row.ChildCount)})
	}
	err = populateFamilyLabels(ctx, q, tree, items)
	return items, err
}

func populateFamilyLabels(ctx context.Context, q *schemagen.Queries, tree string, items []FamilySummary) error {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if item.Label == "" {
			ids = append(ids, item.Id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.PreviewFamilyNames(ctx, schemagen.PreviewFamilyNamesParams{ProjectID: tree, Ids: idsJSON(ids)})
	if err != nil {
		return err
	}
	labels := make(map[string][]string, len(ids))
	for _, row := range rows {
		labels[row.FamilyID] = append(labels[row.FamilyID], row.Label.String)
	}
	for i := range items {
		if items[i].Label != "" {
			continue
		}
		label := strings.Join(labels[items[i].Id], " / ")
		if label == "" {
			label = "Unbenannter Familienverband"
		}
		if runes := []rune(label); len(runes) > 120 {
			label = string(runes[:119]) + "…"
		}
		items[i].Label = label
	}
	return nil
}

func relationshipPeople(ctx context.Context, q *schemagen.Queries, tree string, ids []string) (map[string]PersonSummary, error) {
	index := make(map[string]PersonSummary, len(ids))
	if len(ids) == 0 {
		return index, nil
	}
	rows, err := q.PersonSummariesByIDs(ctx, schemagen.PersonSummariesByIDsParams{ProjectID: tree, Ids: idsJSON(ids)})
	if err != nil {
		return nil, err
	}
	people := make([]PersonSummary, 0, len(rows))
	for _, row := range rows {
		people = append(people, PersonSummary{Id: row.ID, DisplayName: displayProjection(row.NameID, row.NameFull, row.Selected)})
	}
	if err := enrichPersons(ctx, q, tree, people); err != nil {
		return nil, err
	}
	for _, person := range people {
		index[person.Id] = person
	}
	return index, nil
}

func familyMemberships(ctx context.Context, q *schemagen.Queries, tree, family string, pos database.CursorPosition, size int64, alternatives bool) ([]FamilyMembership, error) {
	var role, person string
	if len(pos.Values) == 2 {
		role, person = pos.Values[0], pos.Values[1]
	}
	rows, err := q.PageFamilyMemberships(ctx, schemagen.PageFamilyMembershipsParams{
		ProjectID: tree, FamilyID: textField(family), AfterRole: role, AfterPerson: person, AfterID: pos.ID, PageSize: size, Alternatives: flagInteger(alternatives),
	})
	if err != nil {
		return nil, err
	}
	ids, dates := make([]string, 0, len(rows)), make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.PersonID.String)
		if row.DateID.Valid {
			dates = append(dates, row.DateID.String)
		}
	}
	people, err := relationshipPeople(ctx, q, tree, ids)
	if err != nil {
		return nil, err
	}
	validity, err := dateProjections(ctx, q, tree, dates)
	if err != nil {
		return nil, err
	}
	items := make([]FamilyMembership, 0, len(rows))
	for _, row := range rows {
		items = append(items, FamilyMembership{AssertionId: row.ID, QuestionId: row.QuestionID, Person: people[row.PersonID.String],
			Role: MembershipRole(row.Category), Belongs: row.FlagValue.Int64 != 0, Preferred: row.IsPreferred != 0, Validity: validity[row.DateID.String]})
	}
	return items, nil
}

func familyEpisodes(ctx context.Context, q *schemagen.Queries, tree, family, episode, after string, size int64) ([]PartnershipEpisode, error) {
	rows, err := q.PageFamilyEpisodes(ctx, schemagen.PageFamilyEpisodesParams{
		ProjectID: tree, FamilyID: family, AfterID: after, EpisodeID: episode, PageSize: size,
	})
	if err != nil {
		return nil, err
	}
	items := make([]PartnershipEpisode, 0, len(rows))
	for _, row := range rows {
		partners := make([]string, 0, 2)
		for _, id := range []sql.NullString{row.PersonValueID, row.SecondPersonID} {
			if id.Valid {
				partners = append(partners, id.String)
			}
		}
		items = append(items, PartnershipEpisode{Id: row.ID, FamilyId: row.FamilyID, PartnerIds: partners, Label: nullableText(row.Label),
			MarriageStatus: PartnershipEpisodeMarriageStatus(row.MarriageStatus), PartnerQuestionId: nullableText(row.QuestionID), PreferredAssertionId: nullableText(row.AssertionID)})
	}
	return items, nil
}
