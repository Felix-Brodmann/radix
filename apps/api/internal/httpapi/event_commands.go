package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) CreateEvent(w http.ResponseWriter, r *http.Request, tree TreeId, p CreateEventParams) {
	body, raw, ok := readResearchBody[EventCreate](w, r, "EventCreate")
	if ok {
		s.writeResearch(w, r, tree, "createEvent", p.OperationId, p.IfProjectRevision, raw, "",
			func(m *researchWrite) error { return m.createEvent(body) })
	}
}

func (m *researchWrite) createEvent(body EventCreate) error {
	kind, subject := string(body.Kind), body.Subject
	title, detail, err := eventMetadata(body.Title, body.Detail)
	if err != nil {
		return err
	}
	life := kind == "birth" || kind == "death"
	if life && subject.Kind != "person" || (kind == "marriage" || kind == "divorce") && subject.Kind != "episode" {
		return researchValidation("Ereignisart und Hauptbezug passen nicht zusammen")
	}
	if err := m.checkAnchor(string(subject.Kind), subject.Id); err != nil {
		return err
	}
	if life {
		_, err := m.q.LifeEvent(m.ctx, schemagen.LifeEventParams{ProjectID: m.project, PersonID: textField(subject.Id), Kind: kind})
		if err == nil {
			return researchConflict(ProblemCodeDuplicateEvent, "Diese Person hat bereits einen Ereignisanker dieser Art")
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	id, err := newResearchID()
	if err != nil {
		return err
	}
	p := schemagen.InsertEventParams{ProjectID: m.project, ID: id, Kind: kind, Title: title, Detail: detail}
	switch subject.Kind {
	case "person":
		p.PersonID = textField(subject.Id)
	case "family":
		p.FamilyID = textField(subject.Id)
	case "episode":
		p.EpisodeID = textField(subject.Id)
	}
	if err := m.q.InsertEvent(m.ctx, p); err != nil {
		return err
	}
	m.created("event", id, "")
	m.affected(string(subject.Kind), subject.Id)
	m.change.Location = apiPrefix + "/trees/" + m.project + "/events/" + id
	return m.recordEventFacts(id, body.Occurred, body.Date, body.Place)
}

func (m *researchWrite) recordEventFacts(event string, occurred *bool, date *HistoricalDate, place *PlaceValue) error {
	if occurred != nil {
		if err := m.recordEventValue(event, "occurrence", OccurrenceValue{Kind: "occurrence", Occurred: *occurred}); err != nil {
			return err
		}
	}
	if date != nil {
		if err := m.recordEventValue(event, "event_date", EventDateValue{Kind: "event_date", Date: *date}); err != nil {
			return err
		}
	}
	if place != nil {
		return m.recordEventValue(event, "event_place", EventPlaceValue{Kind: "event_place", Place: *place})
	}
	return nil
}

func eventMetadata(title, detail *string) (sql.NullString, sql.NullString, error) {
	for _, value := range []*string{title, detail} {
		if value != nil && strings.TrimSpace(*value) == "" {
			return sql.NullString{}, sql.NullString{}, researchValidation("Ereignismetadaten benötigen sichtbare Zeichen")
		}
	}
	return textField(valueOr(title, "")), textField(valueOr(detail, "")), nil
}

func (s projectServer) UpdateEvent(w http.ResponseWriter, r *http.Request, tree TreeId, id EventId, p UpdateEventParams) {
	if !researchPath(w, id) {
		return
	}
	body, raw, ok := readResearchBody[EventEdit](w, r, "EventEdit")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateEvent", p.OperationId, p.IfProjectRevision, raw, "",
		func(m *researchWrite) error {
			if _, err := m.q.ReadEvent(m.ctx, schemagen.ReadEventParams{ProjectID: tree, ID: id}); err != nil {
				return absent(err)
			}
			title, detail, err := eventMetadata(body.Title, body.Detail)
			if err != nil {
				return err
			}
			m.affected("event", id)
			return m.q.ReplaceEventMetadata(m.ctx, schemagen.ReplaceEventMetadataParams{ProjectID: tree, ID: id, Title: title, Detail: detail})
		})
}

func (s projectServer) DeleteEvent(w http.ResponseWriter, r *http.Request, tree TreeId, id EventId, p DeleteEventParams) {
	if !researchPath(w, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteEvent", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			if _, err := m.q.ReadEvent(m.ctx, schemagen.ReadEventParams{ProjectID: tree, ID: id}); err != nil {
				return absent(err)
			}
			deps, err := m.q.EventDependencies(m.ctx, schemagen.EventDependenciesParams{ProjectID: tree, EventID: textField(id)})
			if err != nil {
				return err
			}
			if len(deps) != 0 {
				refs := make([]ResourceRef, 0, len(deps))
				for _, d := range deps {
					refs = append(refs, ResourceRef{Kind: ObjectKind(d.Kind), Id: d.ID})
				}
				return blockedResearchDelete(refs)
			}
			m.affected("event", id)
			return m.q.RemoveEvent(m.ctx, schemagen.RemoveEventParams{ProjectID: tree, ID: id})
		})
}
