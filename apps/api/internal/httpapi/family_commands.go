package httpapi

import (
	"net/http"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func familyConflict(title string) error {
	return researchConflict(ProblemCodeInvalidFamilyChange, title)
}

func familyLabel(label *string) (string, error) {
	if label == nil {
		return "", nil
	}
	value := strings.TrimSpace(*label)
	if value == "" {
		return "", researchValidation("Die Bezeichnung enthält keine sichtbaren Zeichen")
	}
	return value, nil
}

func (m *researchWrite) createFamily(body FamilyCreate) error {
	label, err := familyLabel(body.Label)
	if err != nil {
		return err
	}
	id, err := newResearchID()
	if err != nil {
		return err
	}
	if err := m.q.InsertFamily(m.ctx, schemagen.InsertFamilyParams{ProjectID: m.project, ID: id, Label: textField(label)}); err != nil {
		return err
	}
	m.created("family", id, "")
	m.change.Location = apiPrefix + "/trees/" + m.project + "/families/" + id
	return m.applyFamily(id, body.Changes)
}

func (m *researchWrite) requireFamily(id string) error {
	return familyExists(m.ctx, m.q, m.project, id)
}

func (m *researchWrite) createEpisode(family string, label *string, ref string) (string, error) {
	value, err := familyLabel(label)
	if err != nil {
		return "", err
	}
	id, err := newResearchID()
	if err != nil {
		return "", err
	}
	if err := m.q.InsertEpisode(m.ctx, schemagen.InsertEpisodeParams{ProjectID: m.project, ID: id, FamilyID: family, Label: textField(value)}); err != nil {
		return "", err
	}
	m.created("episode", id, ref)
	m.affected("family", family)
	return id, nil
}

type familyBundle struct {
	*researchWrite
	id         string
	people     map[string]string
	refs       map[string]bool
	selections []researchSelection
	questions  map[string]bool
}

func (m *researchWrite) applyFamily(id string, body FamilyChangeSet) error {
	b := familyBundle{researchWrite: m, id: id, people: make(map[string]string), refs: make(map[string]bool), questions: make(map[string]bool)}
	m.checkFamily(id)
	for _, draft := range valueOr(body.NewPersons, nil) {
		if err := b.reserve(draft.Ref); err != nil {
			return err
		}
		person, err := m.createPerson(draft.Person, draft.Ref)
		if err != nil {
			return err
		}
		b.people[draft.Ref] = person
	}

	// Establish scope before interpreting selections. Keep links scheduled for
	// detachment visible until the associated choices and withdrawals are checked.
	var choices []SelectFamilyAssertion
	var withdrawals []string
	var detaches []string
	for _, change := range body.Changes {
		item, err := change.ValueByDiscriminator()
		if err != nil {
			return database.ErrInvalidCommand
		}
		switch c := item.(type) {
		case AddMembership:
			err = b.addMembership(c)
		case AddParentage:
			err = b.addParentage(c)
		case AddPartnershipEpisode:
			err = b.addEpisode(c)
		case AttachParentage:
			err = b.linkParentage(c.AssertionId, true)
		case DetachParentage:
			detaches = append(detaches, c.AssertionId)
		case SelectFamilyAssertion:
			choices = append(choices, c)
		case WithdrawFamilyAssertion:
			withdrawals = append(withdrawals, c.AssertionId)
		}
		if err != nil {
			return err
		}
	}
	for _, c := range choices {
		id, _ := c.Choice.AssertionId.Get()
		if err := b.requireScope(c.Choice.QuestionId, id); err != nil {
			return err
		}
		if err := b.choose(c.Choice.QuestionId, id); err != nil {
			return err
		}
	}
	if err := m.selectResearch(b.selections); err != nil {
		return err
	}
	for _, id := range withdrawals {
		a, err := m.assertion(id)
		if err != nil {
			return researchReference(err)
		}
		if err := b.requireScope(a.QuestionID, id); err != nil {
			return err
		}
		if err := m.withdraw(a); err != nil {
			return err
		}
	}
	for _, id := range detaches {
		if err := b.linkParentage(id, false); err != nil {
			return err
		}
	}
	return nil
}

func (b *familyBundle) reserve(ref string) error {
	if b.refs[ref] {
		return familyConflict("Lokale Referenzen müssen eindeutig sein")
	}
	b.refs[ref] = true
	return nil
}

func (b *familyBundle) person(ref PersonRef) (string, error) {
	value, err := ref.ValueByDiscriminator()
	if err != nil {
		return "", database.ErrInvalidCommand
	}
	switch v := value.(type) {
	case ExistingPersonRef:
		id, err := b.activePerson(v.PersonId)
		return id, researchReference(err)
	case NewPersonRef:
		if id := b.people[v.Ref]; id != "" {
			return id, nil
		}
		return "", familyConflict("Die lokale Personenreferenz ist unbekannt")
	}
	return "", database.ErrInvalidCommand
}

func (b *familyBundle) typedQuestion(id *string, form questionFields) (schemagen.Question, error) {
	if id == nil {
		return b.insertQuestion(form)
	}
	q, err := b.question(*id)
	if err != nil {
		return q, researchReference(err)
	}
	if q.Kind != form.Kind || q.PersonID.String != form.PersonID || q.Category != form.Category {
		return q, familyConflict("Person, Art oder Rolle passen nicht zur Fachfrage")
	}
	return q, nil
}

func (b *familyBundle) choose(question, id string) error {
	if b.questions[question] {
		return familyConflict("Je Fachfrage ist nur eine Auswahl zulässig")
	}
	c, err := b.choice(question, id)
	if err == nil {
		b.questions[question] = true
		b.selections = append(b.selections, c)
	}
	return err
}

func (b *familyBundle) addMembership(c AddMembership) error {
	person, err := b.person(c.Person)
	if err != nil {
		return err
	}
	q, err := b.typedQuestion(c.QuestionId, questionFields{Kind: "membership", PersonID: person, Category: string(c.Role)})
	if err != nil {
		return err
	}
	var value AssertionValue
	if err := value.FromMembershipValue(MembershipValue{Kind: "membership", FamilyId: b.id, Belongs: c.Belongs, Validity: c.Validity}); err != nil {
		return err
	}
	_, err = b.addAssertion(q, value, c.Prefer)
	return err
}

func (b *familyBundle) addParentage(c AddParentage) error {
	child, err := b.person(c.Child)
	if err != nil {
		return err
	}
	var parent ParentValue
	if c.Parent == nil {
		err = parent.FromUnknownParent(UnknownParent{Kind: "unknown", OriginalText: c.UnknownOriginalText})
	} else {
		if c.UnknownOriginalText != nil {
			return familyConflict("Der Wortlaut für unbekannte Eltern benötigt eine offene Elternperson")
		}
		id, refErr := b.person(*c.Parent)
		if refErr != nil {
			return refErr
		}
		err = parent.FromKnownParent(KnownParent{Kind: "known", PersonId: id})
	}
	if err != nil {
		return err
	}
	q, err := b.typedQuestion(c.QuestionId, questionFields{Kind: "parentage", PersonID: child, Category: string(c.ParentageKind)})
	if err != nil {
		return err
	}
	var value AssertionValue
	if err := value.FromParentageValue(ParentageValue{Kind: "parentage", Parent: parent, Validity: c.Validity}); err != nil {
		return err
	}
	id, err := b.addAssertion(q, value, c.Prefer)
	if err != nil {
		return err
	}
	return b.linkParentage(id, true)
}

func (b *familyBundle) addEpisode(c AddPartnershipEpisode) error {
	if err := b.reserve(c.Ref); err != nil {
		return err
	}
	partners := make([]string, 0, len(c.Partners))
	for _, ref := range c.Partners {
		person, err := b.person(ref)
		if err != nil {
			return err
		}
		if len(partners) == 1 && partners[0] == person {
			return selfRelationship("Eine Episode benötigt unterschiedliche Partner")
		}
		partners = append(partners, person)
	}
	id, err := b.createEpisode(b.id, c.Label, c.Ref)
	if err != nil || len(partners) == 0 {
		return err
	}
	q, err := b.insertQuestion(questionFields{Kind: "partners", EpisodeID: id})
	if err != nil {
		return err
	}
	var value AssertionValue
	if err := value.FromPartnersValue(PartnersValue{Kind: "partners", PersonIds: partners}); err != nil {
		return err
	}
	_, err = b.addAssertion(q, value, true)
	return err
}

func (b *familyBundle) addAssertion(q schemagen.Question, value AssertionValue, prefer bool) (string, error) {
	id, err := b.insertAssertion(q, value, "open", "")
	if err == nil {
		b.created("assertion", id, "")
		if prefer {
			err = b.choose(q.ID, id)
		}
	}
	return id, err
}

func (b *familyBundle) requireScope(question, assertion string) error {
	ok, err := b.q.FamilyQuestionScope(b.ctx, schemagen.FamilyQuestionScopeParams{
		ProjectID: b.project, FamilyID: textField(b.id), QuestionID: question, AssertionID: assertion,
	})
	if err == nil && !ok.Bool {
		return familyConflict("Die Auswahl oder Aussage hat keinen Bezug zu diesem Verband")
	}
	return err
}

func (b *familyBundle) linkParentage(id string, attach bool) error {
	a, err := b.assertion(id)
	if err != nil {
		return researchReference(err)
	}
	if a.Kind != "parentage" {
		return familyConflict("Nur Elternschaftsaussagen haben einen Elternschaftskontext")
	}
	var rows int64
	if attach {
		rows, err = b.q.LinkFamilyParentage(b.ctx, schemagen.LinkFamilyParentageParams{ProjectID: b.project, AssertionID: id, FamilyID: b.id})
	} else {
		rows, err = b.q.UnlinkFamilyParentage(b.ctx, schemagen.UnlinkFamilyParentageParams{ProjectID: b.project, AssertionID: id, FamilyID: b.id})
	}
	if err != nil {
		return err
	}
	if rows == 0 {
		if attach {
			return researchConflict(ProblemCodeDuplicateRelationship, "Dieser Elternschaftskontext besteht bereits")
		}
		return familyConflict("Der Elternschaftskontext besteht in diesem Verband nicht")
	}
	b.affected("assertion", id)
	b.affected("family", b.id)
	if attach {
		b.reference("parentageContext", "assertion", "", id)
	} else {
		b.reference("parentageContext", "assertion", id, "")
	}
	return nil
}

func selfRelationship(title string) error {
	return &researchError{problem: problem{http.StatusUnprocessableEntity, ProblemCodeSelfRelationship, title}}
}
