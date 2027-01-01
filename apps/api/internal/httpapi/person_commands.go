package httpapi

import (
	"database/sql"
	"errors"
	"net/http"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) CreatePerson(w http.ResponseWriter, r *http.Request, tree TreeId, p CreatePersonParams) {
	body, raw, ok := readResearchBody[PersonCreate](w, r, "PersonCreate")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createPerson", p.OperationId, p.IfProjectRevision, raw, "",
		func(m *researchWrite) error {
			person, err := newResearchID()
			if err != nil {
				return err
			}
			if err := m.q.InsertPersonRecord(m.ctx, schemagen.InsertPersonRecordParams{ProjectID: tree, ID: person, CreatedAt: m.now}); err != nil {
				return err
			}
			m.created("person", person, "")
			m.change.Location = apiPrefix + "/trees/" + tree + "/persons/" + person
			names := make(map[string]string, len(body.Names))
			for _, name := range body.Names {
				if names[name.Ref] != "" {
					return researchValidation("Namensreferenzen müssen eindeutig sein")
				}
				q, err := m.insertQuestion(questionFields{Kind: "name", PersonID: person, Category: string(name.Kind)})
				if err != nil {
					return err
				}
				id, err := m.addName(q, name.Name, name.Ref, string(valueOr(name.ResearchStatus, "open")), "", true)
				if err != nil {
					return err
				}
				names[name.Ref] = id
			}
			if body.DisplayNameRef != nil {
				id, ok := names[*body.DisplayNameRef]
				if !ok {
					return researchValidation("Namensreferenz für den Anzeigenamen ist unbekannt")
				}
				return m.setDisplay(person, id)
			}
			return nil
		})
}

func (m *researchWrite) addName(q schemagen.Question, name PersonName, ref, status, predecessor string, prefer bool) (string, error) {
	var value AssertionValue
	if err := value.FromNameValue(NameValue{Kind: "name", Name: name}); err != nil {
		return "", err
	}
	id, err := m.insertAssertion(q, value, status, predecessor)
	if err != nil {
		return "", err
	}
	m.created("assertion", id, ref)
	if prefer {
		err = m.selectOne(q.ID, id)
	}
	return id, err
}

func (s projectServer) SetPersonDisplayName(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p SetPersonDisplayNameParams) {
	if !researchPath(w, person) {
		return
	}
	body, raw, ok := readResearchBody[DisplayNameInput](w, r, "DisplayNameInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "setPersonDisplayName", p.OperationId, p.IfProjectRevision, raw, body.Reason,
		func(m *researchWrite) error {
			if _, err := m.activePerson(person); err != nil {
				return err
			}
			id, _ := body.AssertionId.Get()
			m.affected("person", person)
			return m.setDisplay(person, id)
		})
}

func (s projectServer) ApplyPersonChanges(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p ApplyPersonChangesParams) {
	if !researchPath(w, person) {
		return
	}
	body, raw, ok := readResearchBody[PersonChangeSet](w, r, "PersonChangeSet")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "applyPersonChanges", p.OperationId, p.IfProjectRevision, raw, body.Reason,
		func(m *researchWrite) error {
			if _, err := m.activePerson(person); err != nil {
				return err
			}
			changes := make([]any, 0, len(body.Changes))
			names := personChangeNames{byRef: make(map[string]string)}
			for _, change := range body.Changes {
				data, err := change.ValueByDiscriminator()
				if err != nil {
					return database.ErrInvalidCommand
				}
				if name, ok := data.(AddPersonName); ok {
					if _, duplicate := names.byRef[name.Ref]; duplicate {
						return researchValidation("Namensreferenzen müssen eindeutig sein")
					}
					names.byRef[name.Ref] = ""
				}
				changes = append(changes, data)
			}
			m.affected("person", person)
			for _, change := range changes {
				if err := m.applyPersonChange(person, change, &names); err != nil {
					return err
				}
			}

			return nil
		})
}

type personChangeNames struct {
	byRef          map[string]string
	pendingDisplay string
}

func (m *researchWrite) applyPersonChange(person string, change any, names *personChangeNames) error {
	switch c := change.(type) {
	case AddPersonName:
		var q schemagen.Question
		var err error
		if c.QuestionId != nil {
			q, err = m.question(*c.QuestionId)
			if errors.Is(err, database.ErrNotFound) || (err == nil && (q.Kind != "name" || q.PersonID.String != person)) {
				return database.ErrReferenceConflict
			}
		} else {
			q, err = m.insertQuestion(questionFields{Kind: "name", PersonID: person, Category: string(valueOr(c.NameKind, ""))})
		}
		if err != nil {
			return err
		}
		id, err := m.addName(q, c.Name, c.Ref, "open", valueOr(c.SupersedesId, ""), c.Prefer)
		if err != nil {
			return err
		}
		names.byRef[c.Ref] = id
		if names.pendingDisplay == c.Ref {
			names.pendingDisplay = ""
			return m.setDisplay(person, id)
		}
		return nil
	case DisplayExistingPersonName:
		names.pendingDisplay = ""
		id, _ := c.AssertionId.Get()
		return m.setDisplay(person, id)
	case DisplayNewPersonName:
		id, ok := names.byRef[c.Ref]
		if !ok {
			return researchValidation("Namensreferenz für den Anzeigenamen ist unbekannt")
		}
		names.pendingDisplay = ""
		if id == "" {
			// The current display is released at this step. The new name
			// takes its place when the referenced addition is applied.
			names.pendingDisplay = c.Ref
		}
		return m.setDisplay(person, id)
	case RecordLifeFact:
		return m.recordLife(person, c)
	case SelectPersonAssertion:
		q, err := m.question(c.Choice.QuestionId)
		if err != nil {
			return researchReference(err)
		}
		if err := m.checkPersonQuestion(person, q); err != nil {
			return err
		}
		id, _ := c.Choice.AssertionId.Get()
		return m.selectOne(q.ID, id)
	case WithdrawPersonAssertion:
		a, err := m.assertion(c.AssertionId)
		if err != nil {
			return researchReference(err)
		}
		q, err := m.question(a.QuestionID)
		if err != nil {
			return err
		}
		if err := m.checkPersonQuestion(person, q); err != nil {
			return err
		}
		return m.withdraw(a)
	default:
		return database.ErrInvalidCommand
	}
}

func (m *researchWrite) recordLife(person string, c RecordLifeFact) error {
	event, err := m.q.LifeEvent(m.ctx, schemagen.LifeEventParams{ProjectID: m.project, PersonID: textField(person), Kind: string(c.EventKind)})
	if errors.Is(err, sql.ErrNoRows) {
		event.ID, err = newResearchID()
		if err != nil {
			return err
		}
		err = m.q.InsertLifeEvent(m.ctx, schemagen.InsertLifeEventParams{ProjectID: m.project, ID: event.ID, PersonID: textField(person), Kind: string(c.EventKind)})
	}
	if err != nil {
		return err
	}
	m.affected("event", event.ID)
	if c.Occurred != nil {
		if err := m.recordLifeValue(event.ID, "occurrence", OccurrenceValue{Kind: "occurrence", Occurred: *c.Occurred}); err != nil {
			return err
		}
	}
	if c.Date != nil {
		if err := m.recordLifeValue(event.ID, "event_date", EventDateValue{Kind: "event_date", Date: *c.Date}); err != nil {
			return err
		}
	}
	if c.Place != nil {
		return m.recordLifeValue(event.ID, "event_place", EventPlaceValue{Kind: "event_place", Place: *c.Place})
	}
	return nil
}

func (m *researchWrite) recordLifeValue(event, kind string, typed any) error {
	q, err := m.q.LifeQuestion(m.ctx, schemagen.LifeQuestionParams{ProjectID: m.project, EventID: textField(event), Kind: kind})
	if errors.Is(err, sql.ErrNoRows) {
		q, err = m.insertQuestion(questionFields{Kind: kind, EventID: event})
	}
	if err != nil {
		return err
	}
	old, err := m.q.PreferredResearchAssertion(m.ctx, schemagen.PreferredResearchAssertionParams{ProjectID: m.project, QuestionID: q.ID})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var value AssertionValue
	if err := unionValue(&value, typed); err != nil {
		return err
	}
	fields, err := m.encodeAssertion(q, value, old.DateID)
	if err != nil {
		return err
	}
	if old.ID != "" && fields == existingResearchFields(old) {
		return nil
	}
	id, err := m.insertAssertionFields(q, fields, "open", old.ID)
	if err != nil {
		return err
	}
	return m.selectOne(q.ID, id)
}

func (s projectServer) DeletePerson(w http.ResponseWriter, r *http.Request, tree TreeId, person PersonId, p DeletePersonParams) {
	if !researchPath(w, person) {
		return
	}
	s.writeResearch(w, r, tree, "deletePerson", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			if _, err := m.activePerson(person); err != nil {
				return err
			}
			deps, err := m.q.PersonDependencies(m.ctx, schemagen.PersonDependenciesParams{ProjectID: tree, PersonID: textField(person)})
			if err != nil {
				return err
			}
			if len(deps) > 0 {
				refs := make([]ResourceRef, 0, len(deps))
				for _, d := range deps {
					refs = append(refs, ResourceRef{Kind: ObjectKind(d.Kind), Id: d.ID})
				}
				return blockedResearchDelete(refs)
			}
			dates, err := m.q.PersonPrivateAssertionDates(m.ctx, schemagen.PersonPrivateAssertionDatesParams{ProjectID: tree, PersonID: textField(person)})
			if err != nil {
				return err
			}
			if err := m.q.DeletePersonPrivateAssertions(m.ctx, schemagen.DeletePersonPrivateAssertionsParams{ProjectID: tree, PersonID: textField(person)}); err != nil {
				return err
			}
			if err := m.q.DeletePersonPrivateQuestions(m.ctx, schemagen.DeletePersonPrivateQuestionsParams{ProjectID: tree, PersonID: textField(person)}); err != nil {
				return err
			}
			for _, date := range dates {
				if err := m.unusedDate(date); err != nil {
					return err
				}
			}
			cleared, err := m.q.ClearDeletedPersonFocus(m.ctx, schemagen.ClearDeletedPersonFocusParams{ID: tree, FocusPersonID: textField(person)})
			if err != nil {
				return err
			}
			if cleared != 0 {
				m.reference("focusPersonId", "person", person, "")
				m.affected("project", tree)
			}
			m.affected("person", person)
			return m.q.DeletePersonRecord(m.ctx, schemagen.DeletePersonRecordParams{ProjectID: tree, ID: person})
		})
}
