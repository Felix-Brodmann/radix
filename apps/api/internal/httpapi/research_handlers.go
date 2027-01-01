package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) CreateQuestion(w http.ResponseWriter, r *http.Request, tree TreeId, p CreateQuestionParams) {
	body, raw, ok := readResearchBody[QuestionCreate](w, r, "QuestionCreate")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createQuestion", p.OperationId, p.IfProjectRevision, raw, valueOr(body.Reason, ""),
		func(m *researchWrite) error {
			var form questionFields
			data, err := body.Spec.MarshalJSON()
			if err != nil {
				return err
			}
			if err := json.Unmarshal(data, &form); err != nil {
				return err
			}
			if valueOr(body.PreferInitial, false) && body.InitialAssertion == nil {
				return researchValidation("Es fehlt die auszuwählende Initialaussage")
			}
			q, err := m.insertQuestion(form)
			if err != nil {
				return err
			}
			m.created("question", q.ID, "")
			m.change.Location = apiPrefix + "/trees/" + tree + "/questions/" + q.ID
			if body.InitialAssertion != nil {
				id, err := m.insertAssertion(q, *body.InitialAssertion, "open", "")
				if err != nil {
					return err
				}
				m.affected("assertion", id)
				if valueOr(body.PreferInitial, false) {
					return m.selectOne(q.ID, id)
				}
			}
			return nil
		})
}

func (s projectServer) DeleteQuestion(w http.ResponseWriter, r *http.Request, tree TreeId, id QuestionId, p DeleteQuestionParams) {
	if !researchPath(w, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteQuestion", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			q, err := m.question(id)
			if err != nil {
				return err
			}
			ids, err := m.q.QuestionDependencies(m.ctx, schemagen.QuestionDependenciesParams{ProjectID: tree, QuestionID: id})
			if err != nil {
				return err
			}
			if len(ids) > 0 {
				refs := make([]ResourceRef, 0, len(ids))
				for _, id := range ids {
					refs = append(refs, ResourceRef{Kind: "assertion", Id: id})
				}
				return blockedResearchDelete(refs)
			}
			m.affected("question", id)
			if q.PersonID.Valid {
				m.affected("person", q.PersonID.String)
			}
			if q.EventID.Valid {
				m.affected("event", q.EventID.String)
			}
			if q.EpisodeID.Valid {
				m.affected("episode", q.EpisodeID.String)
			}
			return m.q.DeleteResearchQuestion(m.ctx, schemagen.DeleteResearchQuestionParams{ProjectID: tree, ID: id})
		})
}

func (s projectServer) CreateAssertion(w http.ResponseWriter, r *http.Request, tree TreeId, question QuestionId, p CreateAssertionParams) {
	if !researchPath(w, question) {
		return
	}
	body, raw, ok := readResearchBody[AssertionCreate](w, r, "AssertionCreate")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createAssertion", p.OperationId, p.IfProjectRevision, raw, valueOr(body.Reason, ""),
		func(m *researchWrite) error {
			q, err := m.question(question)
			if err != nil {
				return err
			}
			if len(valueOr(body.Evidence, nil)) > 0 {
				return &researchError{problem: operationPending}
			}
			id, err := m.insertAssertion(q, body.Value, string(valueOr(body.ResearchStatus, "open")), valueOr(body.SupersedesId, ""))
			if err != nil {
				return err
			}
			m.created("assertion", id, "")
			m.change.Location = apiPrefix + "/trees/" + tree + "/assertions/" + id
			return nil
		})
}

func (s projectServer) UpdateAssertion(w http.ResponseWriter, r *http.Request, tree TreeId, id AssertionId, p UpdateAssertionParams) {
	if !researchPath(w, id) {
		return
	}
	body, raw, ok := readResearchBody[AssertionEdit](w, r, "AssertionEdit")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateAssertion", p.OperationId, p.IfProjectRevision, raw, body.Reason,
		func(m *researchWrite) error {
			a, err := m.assertion(id)
			if err != nil {
				return err
			}
			if body.State == "withdrawn" && (a.IsPreferred != 0 || a.IsDisplayName != 0) {
				return researchConflict(ProblemCodeAssertionLocked, "Die Aussage muss zuerst abgewählt werden")
			}
			q, err := m.question(a.QuestionID)
			if err != nil {
				return err
			}
			fields, err := m.encodeAssertion(q, body.Value, a.DateID)
			if err != nil {
				return err
			}
			old := existingResearchFields(a)
			if fields != old && !editorialResearchCorrection(old, fields) {
				deps, err := m.q.AssertionDependencies(m.ctx, schemagen.AssertionDependenciesParams{ProjectID: tree, AssertionID: textField(id)})
				if err != nil {
					return err
				}
				if a.ContentLocked != 0 || len(deps) > 0 {
					return researchConflict(ProblemCodeAssertionLocked, "Für die Inhaltsänderung ist eine Nachfolgeaussage erforderlich")
				}
			}
			fields.ProjectID, fields.ID, fields.State, fields.ResearchStatus = tree, id, string(body.State), string(body.ResearchStatus)
			if err := m.q.EditResearchAssertion(m.ctx, fields); err != nil {
				return err
			}
			if fields.DateID != a.DateID {
				if err := m.unusedDate(a.DateID); err != nil {
					return err
				}
			}
			m.affected("assertion", id)
			m.affected("question", q.ID)
			return nil
		})
}

// Space-only repairs preserve the claimed text and the typed value. Other
// changes to previously evaluated values require a variant with a predecessor.
func editorialResearchCorrection(old, next schemagen.EditResearchAssertionParams) bool {
	normalizeEditorial(&old)
	normalizeEditorial(&next)
	return old == next
}

func (s projectServer) DeleteAssertion(w http.ResponseWriter, r *http.Request, tree TreeId, id AssertionId, p DeleteAssertionParams) {
	if !researchPath(w, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteAssertion", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			a, err := m.assertion(id)
			if err != nil {
				return err
			}
			deps, err := m.q.AssertionDependencies(m.ctx, schemagen.AssertionDependenciesParams{ProjectID: tree, AssertionID: textField(id)})
			if err != nil {
				return err
			}
			refs := make([]ResourceRef, 0, len(deps)+1)
			if a.IsPreferred != 0 {
				refs = append(refs, ResourceRef{Kind: "question", Id: a.QuestionID})
			}
			if a.IsDisplayName != 0 {
				refs = append(refs, ResourceRef{Kind: "person", Id: a.SubjectPersonID.String})
			}
			for _, d := range deps {
				refs = append(refs, ResourceRef{Kind: ObjectKind(d.Kind), Id: d.ID})
			}
			if len(refs) > 0 {
				return blockedResearchDelete(refs)
			}
			if err := m.q.DeleteResearchAssertion(m.ctx, schemagen.DeleteResearchAssertionParams{ProjectID: tree, ID: id}); err != nil {
				return err
			}
			m.affected("assertion", id)
			m.affected("question", a.QuestionID)
			return m.unusedDate(a.DateID)
		})
}

func (s projectServer) ChangePreferences(w http.ResponseWriter, r *http.Request, tree TreeId, p ChangePreferencesParams) {
	body, raw, ok := readResearchBody[PreferenceChange](w, r, "PreferenceChange")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "changePreferences", p.OperationId, p.IfProjectRevision, raw, body.Reason,
		func(m *researchWrite) error {
			seen := make(map[string]bool, len(body.Choices))
			choices := make([]researchSelection, 0, len(body.Choices))
			for _, choice := range body.Choices {
				if seen[choice.QuestionId] {
					return researchValidation("Je Fachfrage ist nur eine Auswahl zulässig")
				}
				seen[choice.QuestionId] = true
				if _, err := m.question(choice.QuestionId); err != nil {
					return researchReference(err)
				}
				id, _ := choice.AssertionId.Get()
				c, err := m.choice(choice.QuestionId, id)
				if err != nil {
					return err
				}
				choices = append(choices, c)
			}
			return m.selectResearch(choices)
		})
}

func (s projectServer) GetQuestion(w http.ResponseWriter, r *http.Request, tree TreeId, id QuestionId) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		row, err := q.ResearchQuestion(ctx, schemagen.ResearchQuestionParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		count, err := q.ResearchQuestionAssertionCount(ctx, schemagen.ResearchQuestionAssertionCountParams{ProjectID: tree, QuestionID: id})
		if err != nil {
			return nil, err
		}
		preferred, err := q.PreferredResearchAssertion(ctx, schemagen.PreferredResearchAssertionParams{ProjectID: tree, QuestionID: id})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return questionProjection(row.ID, row.Kind, row.PersonID, row.EventID, row.EpisodeID, row.Category, row.Label, preferred.ID, count)
	})
}

func (s projectServer) ListQuestions(w http.ResponseWriter, r *http.Request, tree TreeId, p ListQuestionsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "subjectKind", "subjectId", "kind")
	if !ok || !researchPath(w, tree, p.SubjectId) {
		return
	}
	subject := string(p.SubjectKind)
	kind := string(valueOr(p.Kind, ""))
	switch subject {
	case "person", "episode", "event":
	default:
		invalidRequest.write(w)
		return
	}
	switch kind {
	case "", "name", "property", "occurrence", "event_date", "event_place", "participant", "membership", "partners", "parentage", "bio_coverage":
	default:
		invalidRequest.write(w)
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, snap database.Snapshot) (any, error) {
		subjectID := p.SubjectId
		if subject == "person" {
			canonical, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: subjectID})
			if err != nil {
				return nil, absent(err)
			}
			subjectID = canonical
		} else {
			found, err := q.CheckResearchAnchor(ctx, schemagen.CheckResearchAnchorParams{ProjectID: tree, SubjectKind: subject, SubjectID: subjectID})
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, database.ErrNotFound
			}
		}

		scope, pos, err := s.researchCursor(r, snap, filters, "id", 0)
		if err != nil {
			return nil, err
		}
		rows, err := q.PageResearchQuestions(ctx, schemagen.PageResearchQuestionsParams{ProjectID: tree, SubjectKind: subject,
			SubjectID: textField(subjectID), FilterKind: kind, AfterID: pos.ID, PageSize: limit + 1})
		if err != nil {
			return nil, err
		}
		page := QuestionPage{Items: make([]Question, 0, min(int(limit), len(rows)))}
		if len(rows) > int(limit) {
			rows = rows[:limit]
			cursor, err := s.store.Cursors().Encode(scope, database.CursorPosition{ID: rows[len(rows)-1].ID})
			if err != nil {
				return nil, err
			}
			page.NextCursor = &cursor
		}
		for _, row := range rows {
			item, err := pageQuestion(row)
			if err != nil {
				return nil, err
			}
			page.Items = append(page.Items, item)
		}
		return page, nil
	})
}

func pageQuestion(row schemagen.PageResearchQuestionsRow) (Question, error) {
	return questionProjection(row.ID, row.Kind, row.PersonID, row.EventID, row.EpisodeID, row.Category, row.Label, row.PreferredID, row.AssertionCount)
}

func questionProjection(id, kind string, person, event, episode sql.NullString, category string, label sql.NullString,
	preferred string, count int64) (Question, error) {
	result := Question{Id: id, AssertionCount: int(count)}
	if preferred == "" {
		result.PreferredAssertionId.SetNull()
	} else {
		result.PreferredAssertionId.Set(preferred)
	}
	err := unionValue(&result.Spec, questionFields{Kind: kind, PersonID: person.String, EventID: event.String,
		EpisodeID: episode.String, Category: category, Label: nullableText(label)})
	return result, err
}

type assertionJSON struct {
	Assertion
	CreatedAt string `json:"createdAt"`
}

func assertionProjections(ctx context.Context, q *schemagen.Queries, tree string, rows []schemagen.Assertion) ([]assertionJSON, error) {
	items := make([]assertionJSON, 0, len(rows))
	if len(rows) == 0 {
		return items, nil
	}
	dates := make([]string, 0, len(rows))
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
		if row.DateID.Valid {
			dates = append(dates, row.DateID.String)
		}
	}
	projections, err := dateProjections(ctx, q, tree, dates)
	if err != nil {
		return nil, err
	}
	counts, err := q.AssertionEvidenceCounts(ctx, schemagen.AssertionEvidenceCountsParams{ProjectID: tree, Ids: idsJSON(ids)})
	if err != nil {
		return nil, err
	}
	evidence := make(map[string]int, len(counts))
	for _, count := range counts {
		evidence[count.AssertionID] = int(count.EvidenceCount)
	}
	for _, a := range rows {
		value, err := assertionReadValue(a, projections[a.DateID.String])
		if err != nil {
			return nil, err
		}
		items = append(items, assertionJSON{CreatedAt: projectTimestamp(a.CreatedAt), Assertion: Assertion{
			Id: a.ID, QuestionId: a.QuestionID, State: AssertionState(a.State), ResearchStatus: ResearchStatus(a.ResearchStatus),
			Value: value, EvidenceCount: evidence[a.ID], SupersedesId: nullableText(a.SupersedesID),
		}})
	}
	return items, nil
}

func (s projectServer) GetAssertion(w http.ResponseWriter, r *http.Request, tree TreeId, id AssertionId) {
	if !projectPath(w, r, tree) || !researchPath(w, id) {
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		a, err := q.ResearchAssertion(ctx, schemagen.ResearchAssertionParams{ProjectID: tree, ID: id})
		if err != nil {
			return nil, absent(err)
		}
		items, err := assertionProjections(ctx, q, tree, []schemagen.Assertion{a})
		if err != nil {
			return nil, err
		}
		return items[0], nil
	})
}

func (s projectServer) ListAssertions(w http.ResponseWriter, r *http.Request, tree TreeId, question QuestionId, p ListAssertionsParams) {
	filters, limit, ok := researchQuery(w, r, p.Limit, "limit", "cursor", "includeWithdrawn")
	if !ok || !researchPath(w, tree, question) {
		return
	}
	include := int64(0)
	if raw := filters.Get("includeWithdrawn"); raw != "" {
		if raw != "true" && raw != "false" {
			invalidRequest.write(w)
			return
		}
		filters.Del("includeWithdrawn")
		if raw == "true" {
			include = 1
			filters.Set("includeWithdrawn", "true")
		}
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, snap database.Snapshot) (any, error) {
		if _, err := q.ResearchQuestion(ctx, schemagen.ResearchQuestionParams{ProjectID: tree, ID: question}); err != nil {
			return nil, absent(err)
		}
		scope, pos, err := s.researchCursor(r, snap, filters, "preferred,id", 1)
		if err != nil {
			return nil, err
		}
		after := int64(2)
		if len(pos.Values) > 0 {
			after, err = strconv.ParseInt(pos.Values[0], 10, 64)
			if err != nil || after < 0 || after > 1 {
				return nil, database.ErrInvalidCursor
			}
		}
		rows, err := q.PageResearchAssertions(ctx, schemagen.PageResearchAssertionsParams{ProjectID: tree, QuestionID: question,
			IncludeWithdrawn: include, AfterPreferred: after, AfterID: pos.ID, PageSize: limit + 1})
		if err != nil {
			return nil, err
		}
		var cursor string
		if len(rows) > int(limit) {
			rows = rows[:limit]
			last := rows[len(rows)-1]
			cursor, err = s.store.Cursors().Encode(scope, database.CursorPosition{ID: last.ID, Values: []string{strconv.FormatInt(last.IsPreferred, 10)}})
			if err != nil {
				return nil, err
			}
		}
		items, err := assertionProjections(ctx, q, tree, rows)
		if err != nil {
			return nil, err
		}
		return struct {
			Items      []assertionJSON `json:"items"`
			NextCursor string          `json:"nextCursor,omitempty"`
		}{items, cursor}, nil
	})
}
