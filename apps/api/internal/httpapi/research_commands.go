package httpapi

import (
	"database/sql"
	"errors"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

type questionFields struct {
	Kind      string  `json:"kind"`
	PersonID  string  `json:"personId,omitempty"`
	EventID   string  `json:"eventId,omitempty"`
	EpisodeID string  `json:"episodeId,omitempty"`
	Category  string  `json:"category,omitempty"`
	Label     *string `json:"label,omitempty"`
}

func (m *researchWrite) insertQuestion(form questionFields) (schemagen.Question, error) {
	q := schemagen.Question{ProjectID: m.project, Kind: form.Kind, PersonID: textField(form.PersonID),
		EventID: textField(form.EventID), EpisodeID: textField(form.EpisodeID), Category: form.Category, Label: textField(valueOr(form.Label, ""))}
	kind, id := "person", form.PersonID
	if form.EventID != "" {
		kind, id = "event", form.EventID
	}
	if form.EpisodeID != "" {
		kind, id = "episode", form.EpisodeID
	}
	if err := m.checkAnchor(kind, id); err != nil {
		return q, err
	}
	if (q.Kind == "property" && q.Category == "custom" && strings.TrimSpace(q.Label.String) == "") ||
		(q.Kind == "participant" && strings.TrimSpace(q.Category) == "") {
		return q, researchValidation("Die Fachfrage benötigt eine Bezeichnung")
	}
	var err error
	q.ID, err = newResearchID()
	if err != nil {
		return q, err
	}
	switch q.Kind {
	case "occurrence", "event_date", "event_place", "partners", "bio_coverage":
		exists, err := m.q.ResearchSingletonExists(m.ctx, schemagen.ResearchSingletonExistsParams{
			ProjectID: q.ProjectID, Kind: q.Kind, PersonID: q.PersonID, EventID: q.EventID, EpisodeID: q.EpisodeID})
		if err != nil {
			return q, err
		}
		if exists {
			return q, researchConflict(ProblemCodeDuplicateQuestion, "Diese Fachfrage besteht bereits")
		}
	default:
		q.Slot = q.ID
	}
	err = m.q.InsertResearchQuestion(m.ctx, schemagen.InsertResearchQuestionParams(q))
	if err == nil {
		m.affected(kind, id)
	}
	return q, err
}

func (m *researchWrite) question(id string) (schemagen.Question, error) {
	row, err := m.q.ResearchQuestion(m.ctx, schemagen.ResearchQuestionParams{ProjectID: m.project, ID: id})
	return row, absent(err)
}

func (m *researchWrite) assertion(id string) (schemagen.Assertion, error) {
	row, err := m.q.ResearchAssertion(m.ctx, schemagen.ResearchAssertionParams{ProjectID: m.project, ID: id})
	return row, absent(err)
}

func (m *researchWrite) insertAssertion(q schemagen.Question, value AssertionValue, status, predecessor string) (string, error) {
	if predecessor != "" {
		if m.change.Reason == "" || strings.TrimSpace(m.change.Reason) == "" {
			return "", researchValidation("Eine Nachfolgerbeziehung benötigt einen Grund")
		}
		old, err := m.assertion(predecessor)
		if errors.Is(err, database.ErrNotFound) || (err == nil && old.QuestionID != q.ID) {
			return "", database.ErrReferenceConflict
		}
		if err != nil {
			return "", err
		}
	}
	fields, err := m.encodeAssertion(q, value, sql.NullString{})
	if err != nil {
		return "", err
	}
	return m.insertAssertionFields(q, fields, status, predecessor)
}

func (m *researchWrite) insertAssertionFields(q schemagen.Question, f schemagen.EditResearchAssertionParams, status, predecessor string) (string, error) {
	id, err := newResearchID()
	if err != nil {
		return "", err
	}
	a := schemagen.InsertResearchAssertionParams{ProjectID: m.project, ID: id, QuestionID: q.ID, Kind: q.Kind,
		SupersedesID: textField(predecessor), State: "active", ResearchStatus: status, CreatedAt: m.now,
		NameFull: f.NameFull, NameGiven: f.NameGiven, NameSurname: f.NameSurname, NamePrefix: f.NamePrefix,
		NameSuffix: f.NameSuffix, Language: f.Language, Script: f.Script, SearchKey: f.SearchKey, TextValue: f.TextValue,
		FlagValue: f.FlagValue, DateID: f.DateID, PersonValueID: f.PersonValueID, SecondPersonID: f.SecondPersonID,
		FamilyValueID: f.FamilyValueID, PlaceID: f.PlaceID, PlaceText: f.PlaceText, PlaceParts: f.PlaceParts,
		UnknownParentText: f.UnknownParentText}
	if q.Kind == "name" || q.Kind == "parentage" {
		a.SubjectPersonID, a.SubjectCategory = q.PersonID, textField(q.Category)
	}
	if err := m.q.InsertResearchAssertion(m.ctx, a); err != nil {
		return "", err
	}
	m.affected("question", q.ID)
	if predecessor != "" {
		m.reference("supersedesId", "assertion", "", predecessor)
		m.affected("assertion", predecessor)
	}
	return id, nil
}

type researchSelection struct {
	question string
	before   string
	after    string
}

func (m *researchWrite) choice(question, next string) (researchSelection, error) {
	change := researchSelection{question: question, after: next}
	previous, err := m.q.PreferredResearchAssertion(m.ctx, schemagen.PreferredResearchAssertionParams{ProjectID: m.project, QuestionID: question})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return change, err
	}
	change.before = previous.ID
	if next != "" {
		row, err := m.assertion(next)
		if errors.Is(err, database.ErrNotFound) || (err == nil && row.QuestionID != question) {
			return change, database.ErrReferenceConflict
		}
		if err != nil {
			return change, err
		}
		if row.State != "active" {
			return change, &researchError{problem: problem{422, ProblemCodeInvalidSelection, "Nur aktive Aussagen sind auswählbar"}}
		}

	}
	return change, nil
}

func (m *researchWrite) selectResearch(choices []researchSelection) error {
	// Only the final preferences participate in cycle and duplicate checks.
	// After all old edges are removed, each added edge is a subset of the
	// requested final graph. Every cycle closes at one of these additions.
	biology := make(map[string]bool)
	confirmed := make(map[string]bool)
	for _, c := range choices {
		if c.before == c.after || c.before == "" {
			continue
		}
		a, err := m.assertion(c.before)
		if err != nil {
			return err
		}
		if err := m.q.ClearResearchPreference(m.ctx, schemagen.ClearResearchPreferenceParams{ProjectID: m.project, QuestionID: c.question}); err != nil {
			return err
		}
		if err := m.trackPreference(a, false, biology); err != nil {
			return err
		}
	}
	for _, c := range choices {
		if c.after != "" {
			a, err := m.assertion(c.after)
			if err != nil {
				return err
			}
			if a.Kind == "bio_coverage" && a.FlagValue.Int64 == 1 {
				q, err := m.question(a.QuestionID)
				if err != nil {
					return err
				}
				biology[q.PersonID.String], confirmed[q.PersonID.String] = true, true
			}
			if c.before != c.after {
				if err := m.validateParentEdge(a); err != nil {
					return err
				}
				err := m.q.SetResearchPreference(m.ctx, schemagen.SetResearchPreferenceParams{ProjectID: m.project, ID: c.after})
				switch database.ClassifyPreferenceError(err) {
				case database.PreferenceAncestryCycle:
					return researchConflict(ProblemCodePreferenceCycle, "Die Auswahl erzeugt einen Abstammungszyklus")
				case database.PreferenceDuplicateEdge:
					return researchConflict(ProblemCodeDuplicateRelationship, "Die Auswahl wiederholt eine vorhandene Beziehung")
				}
				if err != nil {
					return err
				}
				if err := m.trackPreference(a, true, biology); err != nil {
					return err
				}
				m.affected("assertion", c.after)
			}
		}
		if c.before != c.after {
			if c.before != "" {
				m.affected("assertion", c.before)
			}
			m.affected("question", c.question)
			m.reference("preferredAssertionId", "assertion", c.before, c.after)
		}
	}
	return m.validateBiology(biology, confirmed)
}

func (m *researchWrite) trackPreference(a schemagen.Assertion, selected bool, biology map[string]bool) error {
	switch a.Kind {
	case "membership":
		if a.FlagValue.Int64 == 1 {
			m.checkFamily(a.FamilyValueID.String)
			if selected {
				m.memberships = append(m.memberships, a)
			}
		}
	case "parentage":
		m.affected("person", a.SubjectPersonID.String)
		if a.PersonValueID.Valid {
			m.affected("person", a.PersonValueID.String)
		}
		if a.SubjectCategory.String == "biological" {
			biology[a.SubjectPersonID.String] = true
		}
		families, err := m.q.FamilyIDsForParentage(m.ctx, schemagen.FamilyIDsForParentageParams{ProjectID: m.project, AssertionID: a.ID})
		if err != nil {
			return err
		}
		for _, id := range families {
			m.affected("family", id)
		}
	case "partners":
		family, err := m.q.PartnershipFamily(m.ctx, schemagen.PartnershipFamilyParams{ProjectID: m.project, ID: a.QuestionID})
		if err != nil {
			return err
		}
		m.affected("family", family)
	}
	return nil
}

func (m *researchWrite) selectOne(question, next string) error {
	change, err := m.choice(question, next)
	if err != nil {
		return err
	}
	return m.selectResearch([]researchSelection{change})
}

func (m *researchWrite) setDisplay(person, id string) error {
	if id != "" {
		a, err := m.assertion(id)
		if errors.Is(err, database.ErrNotFound) || (err == nil && (a.Kind != "name" || a.SubjectPersonID.String != person)) {
			return database.ErrReferenceConflict
		}
		if err != nil {
			return err
		}
		if a.State != "active" {
			return &researchError{problem: problem{422, ProblemCodeInvalidSelection, "Anzeigenamen benötigen eine aktive Namensaussage"}}
		}
	}
	old, err := m.q.SelectedPersonName(m.ctx, schemagen.SelectedPersonNameParams{ProjectID: m.project, SubjectPersonID: textField(person)})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if id == old {
		return nil
	}
	if old != "" {
		err := m.q.ClearPersonDisplay(m.ctx, schemagen.ClearPersonDisplayParams{ProjectID: m.project, SubjectPersonID: textField(person)})
		if err != nil {
			return err
		}
		m.affected("assertion", old)
	}
	if id != "" {
		if err := m.q.SetPersonDisplay(m.ctx, schemagen.SetPersonDisplayParams{ProjectID: m.project, ID: id}); err != nil {
			return err
		}
		m.affected("assertion", id)
	}
	m.reference("displayNameId", "assertion", old, id)
	m.affected("person", person)
	return nil
}

func (m *researchWrite) checkPersonQuestion(person string, q schemagen.Question) error {
	if q.PersonID.Valid && q.PersonID.String == person {
		return nil
	}
	if q.EventID.Valid {
		exists, err := m.q.PersonOwnsLifeEvent(m.ctx, schemagen.PersonOwnsLifeEventParams{
			ProjectID: m.project, PersonID: textField(person), ID: q.EventID.String})
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
	}
	return database.ErrReferenceConflict
}

func (m *researchWrite) withdraw(a schemagen.Assertion) error {
	if a.IsPreferred != 0 || a.IsDisplayName != 0 {
		return researchConflict(ProblemCodeAssertionLocked, "Die Aussage muss zuerst abgewählt werden")
	}
	m.affected("assertion", a.ID)
	m.affected("question", a.QuestionID)
	return m.q.WithdrawResearchAssertion(m.ctx, schemagen.WithdrawResearchAssertionParams{ProjectID: m.project, ID: a.ID})
}

func (m *researchWrite) unusedDate(id sql.NullString) error {
	if !id.Valid {
		return nil
	}
	return m.q.DeleteUnusedResearchDate(m.ctx, schemagen.DeleteUnusedResearchDateParams{ProjectID: m.project, ID: id.String})
}
