package httpapi

import (
	"database/sql"
	"errors"
	"maps"
	"slices"

	"radix.local/api/internal/database/schemagen"
)

func (m *researchWrite) checkFamily(id string) {
	if m.families == nil {
		m.families = make(map[string]bool)
	}
	m.families[id] = true
	m.affected("family", id)
}

func (m *researchWrite) validateFamilies() error {
	for _, id := range slices.Sorted(maps.Keys(m.families)) {
		ok, err := m.q.FamilyHasContext(m.ctx, schemagen.FamilyHasContextParams{ProjectID: m.project, FamilyID: id})
		if err != nil {
			return err
		}
		if !ok.Bool {
			return familyConflict("Der Verband benötigt eine bestätigte Mitgliedschaft, Episode oder einen Elternschaftskontext")
		}
	}
	// Check only newly selected positive memberships. Removing a selection
	// cannot create a duplicate and each candidate sees the final preferences.
	for _, a := range m.memberships {
		rows, err := m.q.PreferredMembershipPeers(m.ctx, schemagen.PreferredMembershipPeersParams{
			ProjectID: m.project, FamilyID: a.FamilyValueID, AssertionID: a.ID, QuestionID: a.QuestionID,
		})
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			continue
		}
		dateIDs := []string{a.DateID.String}
		for _, date := range rows {
			dateIDs = append(dateIDs, date.String)
		}
		dates, err := m.q.ResearchDatesByID(m.ctx, schemagen.ResearchDatesByIDParams{ProjectID: m.project, Ids: idsJSON(dateIDs)})
		if err != nil {
			return err
		}
		index := make(map[string]schemagen.HistoricalDate, len(dates))
		for _, date := range dates {
			index[date.ID] = date
		}
		for _, other := range rows {
			if !membershipDatesDisjoint(index[a.DateID.String], index[other.String]) {
				return researchConflict(ProblemCodeDuplicateRelationship, "Die bevorzugte Mitgliedschaft dieser Person und Rolle überschneidet sich")
			}
		}
	}
	return nil
}

func (m *researchWrite) validateBiology(changed, explicit map[string]bool) error {
	// A confirmation belongs to the reviewed selection at the time it was
	// made. A changed parent selection reopens it unless explicitly confirmed
	// in the same preference bundle.
	for _, child := range slices.Sorted(maps.Keys(changed)) {
		coverage, err := m.q.PreferredBiologicalCoverage(m.ctx, schemagen.PreferredBiologicalCoverageParams{
			ProjectID: m.project, PersonID: textField(child),
		})
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if coverage.FlagValue.Int64 != 1 {
			continue
		}
		if explicit[child] {
			counts, err := m.q.PreferredBiologicalCounts(m.ctx, schemagen.PreferredBiologicalCountsParams{
				ProjectID: m.project, PersonID: textField(child),
			})
			if err != nil {
				return err
			}
			if counts.Known < 2 || counts.Unknown != 0 {
				return &researchError{problem: problem{422, ProblemCodeInvalidSelection, "Vollständige biologische Abstammung benötigt mindestens zwei bekannte und keine ausgewählten unbekannten Eltern"}}
			}
			continue
		}
		if err := m.q.ClearResearchPreference(m.ctx, schemagen.ClearResearchPreferenceParams{ProjectID: m.project, QuestionID: coverage.QuestionID}); err != nil {
			return err
		}
		m.affected("question", coverage.QuestionID)
		m.affected("assertion", coverage.ID)
		m.reference("preferredAssertionId", "assertion", coverage.ID, "")
	}
	return nil
}

func (m *researchWrite) validateParentEdge(a schemagen.Assertion) error {
	if a.Kind != "parentage" || !a.PersonValueID.Valid {
		return nil
	}
	parent, child := a.PersonValueID.String, a.SubjectPersonID.String
	if parent == child {
		return selfRelationship("Elternteil und Kind müssen verschieden sein")
	}
	duplicate, err := m.q.PreferredMatchingParentEdge(m.ctx, schemagen.PreferredMatchingParentEdgeParams{
		ProjectID: m.project, ParentID: a.PersonValueID, ChildID: a.SubjectPersonID, Kind: a.SubjectCategory,
	})
	if err != nil {
		return err
	}
	if duplicate {
		return researchConflict(ProblemCodeDuplicateRelationship, "Die Auswahl wiederholt eine vorhandene Beziehung")
	}
	reachable, err := m.q.DescendantReachable(m.ctx, m.project, child, parent)
	if err != nil || !reachable {
		return err
	}
	path, err := m.descendantPath(child, parent)
	if err != nil {
		return err
	}
	cycle := append([]CycleEdge{{AssertionId: a.ID, ParentId: parent, ChildId: child}}, path...)
	if len(cycle) > 200 {
		cycle = cycle[:200]
	}
	return &researchError{
		problem: problem{409, ProblemCodePreferenceCycle, "Die Auswahl erzeugt einen Abstammungszyklus"},
		payload: Problem{Cycle: &cycle},
	}
}

// A positive reachability check is rare. Recover a deterministic shortest
// path with a predecessor per person and one indexed lookup per frontier.
func (m *researchWrite) descendantPath(start, target string) ([]CycleEdge, error) {
	previous := map[string]CycleEdge{start: {}}
	for frontier := []string{start}; len(frontier) != 0; {
		rows, err := m.q.DescendantFrontier(m.ctx, schemagen.DescendantFrontierParams{
			ProjectID: m.project, Ids: idsJSON(frontier),
		})
		if err != nil {
			return nil, err
		}
		frontier = frontier[:0]
		for _, row := range rows {
			id := row.ChildID.String
			if _, visited := previous[id]; visited {
				continue
			}
			previous[id] = CycleEdge{AssertionId: row.AssertionID, ParentId: row.ParentID.String, ChildId: id}
			if id == target {
				var path []CycleEdge
				for id != start {
					edge := previous[id]
					path = append(path, edge)
					id = edge.ParentId
				}
				slices.Reverse(path)
				return path, nil
			}
			frontier = append(frontier, id)
		}
	}
	return nil, errors.New("Abstammungspfad im Writer nicht auffindbar")
}

// Existing normalized day bounds are half-open. For new, raw values, compare
// only bounds in the same known calendar and era. Missing precision widens the
// bound. This requires no calendar conversion or persisted date projection.
func membershipDatesDisjoint(a, b schemagen.HistoricalDate) bool {
	disjoint := func(upper, lower sql.NullInt64) bool {
		return upper.Valid && lower.Valid && upper.Int64 <= lower.Int64
	}
	if disjoint(a.UpperDay, b.LowerDay) || disjoint(b.UpperDay, a.LowerDay) {
		return true
	}
	before := func(end, start schemagen.HistoricalDate) bool {
		if end.Qualifier != "unqualified" || start.Qualifier != "unqualified" {
			return false
		}
		if end.Form == "single" {
			end.EndCalendar, end.EndEra = end.StartCalendar, end.StartEra
			end.EndYear, end.EndMonth, end.EndDay = end.StartYear, end.StartMonth, end.StartDay
		}
		if (end.EndCalendar.String != "gregorian" && end.EndCalendar.String != "julian") ||
			end.EndCalendar != start.StartCalendar || end.EndEra.Valid || start.StartEra.Valid ||
			!end.EndYear.Valid || !start.StartYear.Valid ||
			end.EndMonth.Int64 > 12 || start.StartMonth.Int64 > 12 {
			return false
		}
		endExclusive, startExclusive := end.Form == "before", start.Form == "after"
		bound := func(year, month, day sql.NullInt64, latest bool) int64 {
			m, d := month.Int64, day.Int64
			if latest {
				if !month.Valid {
					m = 12
				}
				if !day.Valid {
					d = 31
				}
			}
			return year.Int64*10000 + max(m, 1)*100 + max(d, 1)
		}
		last := bound(end.EndYear, end.EndMonth, end.EndDay, !endExclusive)
		first := bound(start.StartYear, start.StartMonth, start.StartDay, startExclusive)
		return last < first || (last == first && (endExclusive || startExclusive))
	}
	return before(a, b) || before(b, a)
}
