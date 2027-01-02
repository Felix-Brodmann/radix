package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

type researchPage[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *Cursor `json:"nextCursor,omitempty"`
}

func readResearchPage[T any](s projectServer, w http.ResponseWriter, r *http.Request, tree string, filters url.Values, limit int64, sort string, keys int,
	read func(context.Context, *schemagen.Queries, database.CursorPosition, int64) ([]T, error), position func(T) database.CursorPosition) {
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, snap database.Snapshot) (any, error) {
		scope, pos, err := s.researchCursor(r, snap, filters, sort, keys)
		if err != nil {
			return nil, err
		}
		items, err := read(ctx, q, pos, limit+1)
		if err != nil {
			return nil, err
		}
		if items == nil {
			items = []T{}
		}
		page := researchPage[T]{Items: items}
		if int64(len(items)) > limit {
			page.Items = items[:limit]
			cursor, err := s.store.Cursors().Encode(scope, position(items[limit-1]))
			if err != nil {
				return nil, err
			}
			page.NextCursor = &cursor
		}
		return page, nil
	})
}

func (s projectServer) ListFamilies(w http.ResponseWriter, r *http.Request, tree TreeId, p ListFamiliesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "q", "marriageStatus")
	if !ok || !researchPath(w, tree) {
		return
	}
	status := string(valueOr(p.MarriageStatus, ""))
	if status != "" && !PartnershipEpisodeMarriageStatus(status).Valid() {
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
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]FamilySummary, error) {
			ids, err := findFamilyIDs(ctx, q, tree, pos.ID, size, prefix, status)
			if err != nil {
				return nil, err
			}
			return familySummaries(ctx, q, tree, ids)
		}, func(item FamilySummary) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func findFamilyIDs(ctx context.Context, q *schemagen.Queries, tree, after string, size int64, prefix, status string) ([]string, error) {
	const maxCandidates = 50000
	batch := size
	if prefix != "" {
		batch = 256
	}
	ids := make([]string, 0, size)
	for seen := 0; ; {
		rows, err := q.PageFamilyIDs(ctx, schemagen.PageFamilyIDsParams{ProjectID: tree, AfterID: after, PageSize: batch,
			Prefix: prefix, PrefixEnd: textField(binarySuccessor(prefix)), MarriageStatus: status})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			seen++
			if prefix != "" && seen > maxCandidates {
				return nil, &researchError{problem: problem{422, ProblemCodeSearchTooBroad, "Suchpräfix benötigt die Prüfung zu vieler Familienverbände"}}
			}
			after = row.ID
			if prefix == "" || row.NameMatch != 0 || strings.HasPrefix(database.NormalizeSearch(row.Label), prefix) {
				ids = append(ids, row.ID)
				if int64(len(ids)) == size {
					return ids, nil
				}
			}
		}
		if int64(len(rows)) < batch {
			return ids, nil
		}
	}
}

func (s projectServer) ListPersonFamilies(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p ListPersonFamiliesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, person) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]FamilySummary, error) {
			canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: person})
			if err != nil {
				return nil, absent(err)
			}
			ids, err := q.PagePersonFamilyIDs(ctx, schemagen.PagePersonFamilyIDsParams{ProjectID: tree, PersonID: textField(canonical), AfterID: pos.ID, PageSize: size})
			if err != nil {
				return nil, err
			}
			return familySummaries(ctx, q, tree, ids)
		}, func(item FamilySummary) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func (s projectServer) ListPersonSiblings(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p ListPersonSiblingsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, person) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]Sibling, error) {
			canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: person})
			if err != nil {
				return nil, absent(err)
			}
			rows, err := q.PageBiologicalSiblings(ctx, schemagen.PageBiologicalSiblingsParams{
				ProjectID: tree, PersonID: textField(canonical), AfterID: textFieldAllowEmpty(pos.ID), PageSize: size,
			})
			if err != nil {
				return nil, err
			}
			ids := make([]string, 0, len(rows))
			for _, row := range rows {
				ids = append(ids, row.ChildID.String)
			}
			people, err := relationshipPeople(ctx, q, tree, ids)
			if err != nil {
				return nil, err
			}
			items := make([]Sibling, 0, len(rows))
			for _, row := range rows {
				items = append(items, Sibling{Person: people[row.ChildID.String], Relationship: SiblingRelationship(row.Relationship), SharedParents: int(row.SharedParents)})
			}
			return items, nil
		}, func(item Sibling) database.CursorPosition { return database.CursorPosition{ID: item.Person.Id} })
}

func (s projectServer) GetFamily(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId) {
	if !researchPath(w, tree, family) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		summaries, err := familySummaries(ctx, q, tree, []string{family})
		if err != nil {
			return nil, err
		}
		if len(summaries) == 0 {
			return nil, database.ErrNotFound
		}
		counts, err := q.FamilyDetailCounts(ctx, schemagen.FamilyDetailCountsParams{ProjectID: tree, FamilyID: textField(family)})
		if err != nil {
			return nil, err
		}
		members, err := familyMemberships(ctx, q, tree, family, database.CursorPosition{}, 10, false)
		if err != nil {
			return nil, err
		}
		episodes, err := familyEpisodes(ctx, q, tree, family, "", "", 10)
		if err != nil {
			return nil, err
		}
		rows, err := q.FamilyEventPreview(ctx, schemagen.FamilyEventPreviewParams{ProjectID: tree, FamilyID: textField(family)})
		if err != nil {
			return nil, err
		}
		events := make([]schemagen.PersonTimelinePreviewRow, 0, len(rows))
		for _, row := range rows {
			events = append(events, schemagen.PersonTimelinePreviewRow(row))
		}
		timeline, err := timelineEntries(ctx, q, tree, events)
		return FamilyDetail{Family: summaries[0], EventCount: int(counts.EventCount), ContextParentageCount: int(counts.ContextCount),
			Memberships: members, Episodes: episodes, RecentEvents: timeline}, err
	})
}

func (s projectServer) ListFamilyMemberships(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p ListFamilyMembershipsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "includeAlternatives")
	if !ok || !researchPath(w, tree, family) {
		return
	}
	alternatives := valueOr(p.IncludeAlternatives, false)
	filters.Set("includeAlternatives", fmt.Sprint(alternatives))
	readResearchPage(s, w, r, tree, filters, limit, "role-person-id", 2,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]FamilyMembership, error) {
			if err := familyExists(ctx, q, tree, family); err != nil {
				return nil, err
			}
			return familyMemberships(ctx, q, tree, family, pos, size, alternatives)
		}, func(item FamilyMembership) database.CursorPosition {
			return database.CursorPosition{ID: item.AssertionId, Values: []string{string(item.Role), item.Person.Id}}
		})
}

func (s projectServer) ListFamilyParentages(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p ListFamilyParentagesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "includeAlternatives")
	if !ok || !researchPath(w, tree, family) {
		return
	}
	alternatives := valueOr(p.IncludeAlternatives, false)
	filters.Set("includeAlternatives", fmt.Sprint(alternatives))
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]ParentageContext, error) {
			if err := familyExists(ctx, q, tree, family); err != nil {
				return nil, err
			}
			rows, err := q.PageFamilyParentages(ctx, schemagen.PageFamilyParentagesParams{
				ProjectID: tree, FamilyID: family, AfterID: pos.ID, PageSize: size, Alternatives: flagInteger(alternatives),
			})
			if err != nil {
				return nil, err
			}
			items := make([]ParentageContext, 0, len(rows))
			for _, row := range rows {
				parent, err := parentProjection(row.PersonValueID, row.UnknownParentText)
				if err != nil {
					return nil, err
				}
				items = append(items, ParentageContext{AssertionId: row.ID, QuestionId: row.QuestionID, ChildId: row.SubjectPersonID.String,
					Kind: ParentageKind(row.SubjectCategory.String), Parent: parent, Preferred: row.IsPreferred != 0})
			}
			return items, nil
		}, func(item ParentageContext) database.CursorPosition {
			return database.CursorPosition{ID: item.AssertionId}
		})
}

func (s projectServer) ListPartnershipEpisodes(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p ListPartnershipEpisodesParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor")
	if !ok || !researchPath(w, tree, family) {
		return
	}
	readResearchPage(s, w, r, tree, filters, limit, "id", 0,
		func(ctx context.Context, q *schemagen.Queries, pos database.CursorPosition, size int64) ([]PartnershipEpisode, error) {
			if err := familyExists(ctx, q, tree, family); err != nil {
				return nil, err
			}
			return familyEpisodes(ctx, q, tree, family, "", pos.ID, size)
		}, func(item PartnershipEpisode) database.CursorPosition { return database.CursorPosition{ID: item.Id} })
}

func (s projectServer) GetPartnershipEpisode(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, episode EpisodeId) {
	if !researchPath(w, tree, family, episode) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		items, err := familyEpisodes(ctx, q, tree, family, episode, "", 1)
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return nil, database.ErrNotFound
		}
		return items[0], nil
	})
}

func flagInteger(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
