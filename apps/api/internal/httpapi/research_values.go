package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/histdate"
)

type historicalFields struct {
	Kind         string         `json:"kind"`
	Qualifier    string         `json:"qualifier"`
	Start        *CalendarPoint `json:"start,omitempty"`
	End          *CalendarPoint `json:"end,omitempty"`
	OriginalText *string        `json:"originalText,omitempty"`
	CalendarNote *string        `json:"calendarNote,omitempty"`
}

func researchDateFields(value *HistoricalDate) (historicalFields, error) {
	var fields historicalFields
	data, err := value.MarshalJSON()
	if err == nil {
		err = json.Unmarshal(data, &fields)
	}
	return fields, err
}

func (m *researchWrite) storeDate(value *HistoricalDate, original sql.NullString) (sql.NullString, error) {
	if value == nil {
		return sql.NullString{}, nil
	}
	fields, err := researchDateFields(value)
	if err != nil {
		return sql.NullString{}, err
	}
	if fields.Kind == "text" && strings.TrimSpace(valueOr(fields.OriginalText, "")) == "" {
		return sql.NullString{}, invalidHistoricalDate()
	}
	point := func(v *CalendarPoint) *histdate.Point {
		if v == nil {
			return nil
		}
		return &histdate.Point{Calendar: v.Calendar, Era: v.Era, Year: v.Year, Month: v.Month, Day: v.Day}
	}
	projection, err := histdate.Project(fields.Kind, fields.Qualifier, point(fields.Start), point(fields.End))
	if err != nil {
		return sql.NullString{}, invalidHistoricalDate()
	}
	if original.Valid {
		row, err := m.q.ResearchDate(m.ctx, schemagen.ResearchDateParams{ProjectID: m.project, ID: original.String})
		if err != nil {
			return sql.NullString{}, err
		}
		stored, err := dateProjection(row)
		if err != nil {
			return sql.NullString{}, err
		}
		storedFields, err := researchDateFields(&stored.Value)
		if err != nil {
			return sql.NullString{}, err
		}
		a, _ := json.Marshal(fields)
		b, _ := json.Marshal(storedFields)
		if bytes.Equal(a, b) {
			return original, nil
		}
	}
	id, err := newResearchID()
	if err != nil {
		return sql.NullString{}, err
	}
	p := schemagen.InsertResearchDateParams{ProjectID: m.project, ID: id, Form: fields.Kind, Qualifier: fields.Qualifier,
		OriginalText: textField(valueOr(fields.OriginalText, "")), CalendarNote: textField(valueOr(fields.CalendarNote, ""))}
	p.StartCalendar, p.StartYear, p.StartEra, p.StartMonth, p.StartDay = calendarColumns(fields.Start)
	p.EndCalendar, p.EndYear, p.EndEra, p.EndMonth, p.EndDay = calendarColumns(fields.End)
	p.LowerDay, p.UpperDay, p.SortDay = sqlDay(projection.Lower), sqlDay(projection.Upper), sqlDay(projection.Sort)
	if projection.Sort != nil {
		p.ProjectionVersion = sql.NullInt64{Int64: histdate.Version, Valid: true}
	}
	return textField(id), m.q.InsertResearchDate(m.ctx, p)
}

func invalidHistoricalDate() error {
	return &researchError{problem: problem{422, ProblemCodeInvalidHistoricalDate, "Ungültige historische Datumsangabe"}}
}

func sqlDay(day *int64) sql.NullInt64 {
	return sql.NullInt64{Int64: valueOr(day, 0), Valid: day != nil}
}

func calendarColumns(p *CalendarPoint) (sql.NullString, sql.NullInt64, sql.NullString, sql.NullInt64, sql.NullInt64) {
	if p == nil {
		return sql.NullString{}, sql.NullInt64{}, sql.NullString{}, sql.NullInt64{}, sql.NullInt64{}
	}
	number := func(n *int) sql.NullInt64 {
		return sql.NullInt64{Int64: int64(valueOr(n, 0)), Valid: n != nil}
	}
	return textField(p.Calendar), number(p.Year), textField(valueOr(p.Era, "")), number(p.Month), number(p.Day)
}

func dateProjection(row schemagen.HistoricalDate) (HistoricalDateRead, error) {
	point := func(calendar, era sql.NullString, year, month, day sql.NullInt64) *CalendarPoint {
		if !calendar.Valid {
			return nil
		}
		return &CalendarPoint{Calendar: calendar.String, Era: nullableText(era), Year: optionalInteger(year),
			Month: optionalInteger(month), Day: optionalInteger(day)}
	}
	fields := historicalFields{Kind: row.Form, Qualifier: row.Qualifier, OriginalText: nullableText(row.OriginalText),
		CalendarNote: nullableText(row.CalendarNote),
		Start:        point(row.StartCalendar, row.StartEra, row.StartYear, row.StartMonth, row.StartDay),
		End:          point(row.EndCalendar, row.EndEra, row.EndYear, row.EndMonth, row.EndDay)}
	var out HistoricalDateRead
	if row.ProjectionVersion.Valid {
		out.Projection = &DateProjection{Version: int(row.ProjectionVersion.Int64), LowerDay: optionalDay(row.LowerDay),
			UpperDayExclusive: optionalDay(row.UpperDay), SortDay: optionalDay(row.SortDay)}
	}
	err := unionValue(&out.Value, fields)
	return out, err
}

func optionalInteger(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	number := int(value.Int64)
	return &number
}

func optionalDay(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func unionValue(target any, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func (m *researchWrite) checkAnchor(kind, id string) error {
	if kind == "person" {
		if _, err := m.activePerson(id); errors.Is(err, database.ErrNotFound) {
			return database.ErrReferenceConflict
		} else {
			return err
		}
	}
	ok, err := m.q.CheckResearchAnchor(m.ctx, schemagen.CheckResearchAnchorParams{ProjectID: m.project, SubjectKind: kind, SubjectID: id})
	if err != nil {
		return err
	}
	if !ok {
		return database.ErrReferenceConflict
	}
	return nil
}

func (m *researchWrite) activePerson(id string) (string, error) {
	active, err := m.q.ResolvePerson(m.ctx, schemagen.ResolvePersonParams{ProjectID: m.project, PersonID: id})
	if err != nil {
		return "", absent(err)
	}
	if active != id {
		return "", &researchError{problem: problem{409, ProblemCodePersonMerged, "Person wurde zusammengeführt"},
			payload: Problem{RequestedPersonId: &id, CanonicalPersonId: &active}}
	}
	return active, nil
}

func (m *researchWrite) encodeAssertion(q schemagen.Question, value AssertionValue, originalDate sql.NullString) (schemagen.EditResearchAssertionParams, error) {
	var fields schemagen.EditResearchAssertionParams
	data, err := value.ValueByDiscriminator()
	if err != nil {
		return fields, database.ErrInvalidCommand
	}
	kind, err := value.Discriminator()
	if err != nil || kind != q.Kind {
		return fields, researchValidation("Der Aussagewert passt nicht zur Fachfrage")
	}
	var date *HistoricalDate
	var place *PlaceValue
	var person, second, family string
	switch v := data.(type) {
	case NameValue:
		name := v.Name
		key := database.NormalizeSearch(name.Full)
		if key == "" {
			return fields, researchValidation("Name enthält keine sichtbaren Zeichen")
		}
		fields.NameFull, fields.SearchKey = textField(name.Full), textField(key)
		fields.NameGiven, fields.NameSurname = textField(valueOr(name.Given, "")), textField(valueOr(name.Surname, ""))
		fields.NamePrefix, fields.NameSuffix = textField(valueOr(name.Prefix, "")), textField(valueOr(name.Suffix, ""))
		fields.Language, fields.Script = textField(valueOr(name.Language, "")), textField(valueOr(name.Script, ""))
		date = name.Validity
	case PropertyValue:
		if strings.TrimSpace(v.Text) == "" {
			return fields, researchValidation("Eigenschaft benötigt Inhalt")
		}
		fields.TextValue, date, place = textField(v.Text), v.Validity, v.Place
	case OccurrenceValue:
		fields.FlagValue = researchFlag(v.Occurred)
	case EventDateValue:
		date = &v.Date
	case EventPlaceValue:
		place = &v.Place
	case ParticipantValue:
		person = v.PersonId
	case MembershipValue:
		family, fields.FlagValue, date = v.FamilyId, researchFlag(v.Belongs), v.Validity
	case PartnersValue:
		ids := slices.Clone(v.PersonIds)
		slices.Sort(ids)
		person = ids[0]
		if len(ids) > 1 {
			second = ids[1]
		}
	case ParentageValue:
		parent, err := v.Parent.ValueByDiscriminator()
		if err != nil {
			return fields, database.ErrInvalidCommand
		}
		switch p := parent.(type) {
		case KnownParent:
			if p.PersonId == q.PersonID.String {
				return fields, &researchError{problem: problem{422, ProblemCodeSelfRelationship, "Elternteil und Kind müssen verschieden sein"}}
			}
			person = p.PersonId
		case UnknownParent:
			fields.UnknownParentText = textField(valueOr(p.OriginalText, ""))
		}
		date = v.Validity
	case BioCoverageValue:
		fields.FlagValue = researchFlag(v.Complete)
	default:
		return fields, database.ErrInvalidCommand
	}
	for _, id := range []string{person, second} {
		if id != "" {
			if err := m.checkAnchor("person", id); err != nil {
				return fields, err
			}
		}
	}
	if family != "" {
		if err := m.checkAnchor("family", family); err != nil {
			return fields, err
		}
	}
	fields.PersonValueID, fields.SecondPersonID, fields.FamilyValueID = textField(person), textField(second), textField(family)
	if place != nil {
		if place.PlaceId != nil {
			if err := m.checkAnchor("place", *place.PlaceId); err != nil {
				return fields, err
			}
		}
		if place.OriginalText != nil && strings.TrimSpace(*place.OriginalText) == "" {
			return fields, researchValidation("Ortswortlaut benötigt sichtbare Zeichen")
		}
		if place.Parts != nil {
			for _, part := range *place.Parts {
				if strings.TrimSpace(part) == "" {
					return fields, researchValidation("Ortsteile benötigen sichtbare Zeichen")
				}
			}
		}
		fields.PlaceID, fields.PlaceText = textField(valueOr(place.PlaceId, "")), textField(valueOr(place.OriginalText, ""))
		if place.Parts != nil {
			data, err := json.Marshal(place.Parts)
			if err != nil {
				return fields, err
			}
			fields.PlaceParts = textField(string(data))
		}
	}
	fields.DateID, err = m.storeDate(date, originalDate)
	return fields, err
}

func researchFlag(value bool) sql.NullInt64 {
	if value {
		return sql.NullInt64{Int64: 1, Valid: true}
	}
	return sql.NullInt64{Valid: true}
}

func existingResearchFields(a schemagen.Assertion) schemagen.EditResearchAssertionParams {
	return schemagen.EditResearchAssertionParams{
		NameFull: a.NameFull, NameGiven: a.NameGiven, NameSurname: a.NameSurname, NamePrefix: a.NamePrefix, NameSuffix: a.NameSuffix,
		Language: a.Language, Script: a.Script, SearchKey: a.SearchKey, TextValue: a.TextValue, FlagValue: a.FlagValue, DateID: a.DateID,
		PersonValueID: a.PersonValueID, SecondPersonID: a.SecondPersonID, FamilyValueID: a.FamilyValueID,
		PlaceID: a.PlaceID, PlaceText: a.PlaceText, PlaceParts: a.PlaceParts, UnknownParentText: a.UnknownParentText,
	}
}

func placeValue(a schemagen.Assertion) (PlaceValue, error) {
	place := PlaceValue{PlaceId: nullableText(a.PlaceID), OriginalText: nullableText(a.PlaceText)}
	if a.PlaceParts.Valid {
		err := json.Unmarshal([]byte(a.PlaceParts.String), &place.Parts)
		return place, err
	}
	return place, nil
}

func assertionReadValue(a schemagen.Assertion, date *HistoricalDateRead) (AssertionValueRead, error) {
	var out AssertionValueRead
	var data any
	switch a.Kind {
	case "name":
		data = NameValueRead{Kind: "name", Name: PersonNameRead{Full: a.NameFull.String, Given: nullableText(a.NameGiven),
			Surname: nullableText(a.NameSurname), Prefix: nullableText(a.NamePrefix), Suffix: nullableText(a.NameSuffix),
			Language: nullableText(a.Language), Script: nullableText(a.Script), Validity: date}}
	case "property", "event_place":
		place, err := placeValue(a)
		if err != nil {
			return out, err
		}
		if a.Kind == "event_place" {
			data = EventPlaceValue{Kind: "event_place", Place: place}
		} else {
			var value *PlaceValue
			if place.PlaceId != nil || place.OriginalText != nil || place.Parts != nil {
				value = &place
			}
			data = PropertyValueRead{Kind: "property", Text: a.TextValue.String, Validity: date, Place: value}
		}
	case "occurrence":
		data = OccurrenceValue{Kind: "occurrence", Occurred: a.FlagValue.Int64 == 1}
	case "event_date":
		if date == nil {
			return out, errors.New("Datumsaussage ohne Datumswert")
		}
		data = EventDateValueRead{Kind: "event_date", Date: *date}
	case "participant":
		data = ParticipantValue{Kind: "participant", PersonId: a.PersonValueID.String}
	case "membership":
		data = MembershipValueRead{Kind: "membership", FamilyId: a.FamilyValueID.String, Belongs: a.FlagValue.Int64 == 1, Validity: date}
	case "partners":
		people := []string{a.PersonValueID.String}
		if a.SecondPersonID.Valid {
			people = append(people, a.SecondPersonID.String)
		}
		data = PartnersValue{Kind: "partners", PersonIds: people}
	case "parentage":
		parent, err := parentProjection(a.PersonValueID, a.UnknownParentText)
		if err != nil {
			return out, err
		}
		data = ParentageValueRead{Kind: "parentage", Parent: parent, Validity: date}
	case "bio_coverage":
		data = BioCoverageValue{Kind: "bio_coverage", Complete: a.FlagValue.Int64 == 1}
	default:
		return out, errors.New("Unbekannte gespeicherte Aussageart")
	}
	err := unionValue(&out, data)
	return out, err
}

func idsJSON(ids []string) string {
	data, _ := json.Marshal(ids)
	return string(data)
}

func dateProjections(ctx context.Context, q *schemagen.Queries, project string, ids []string) (map[string]*HistoricalDateRead, error) {
	output := make(map[string]*HistoricalDateRead, len(ids))
	if len(ids) == 0 {
		return output, nil
	}
	rows, err := q.ResearchDatesByID(ctx, schemagen.ResearchDatesByIDParams{ProjectID: project, Ids: idsJSON(ids)})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		value, err := dateProjection(row)
		if err != nil {
			return nil, err
		}
		output[row.ID] = &value
	}
	return output, nil
}

func normalizeEditorial(fields *schemagen.EditResearchAssertionParams) {
	for _, name := range []*sql.NullString{&fields.NameFull, &fields.NameGiven, &fields.NameSurname, &fields.NamePrefix, &fields.NameSuffix, &fields.PlaceText, &fields.TextValue} {
		if name.Valid {
			name.String = strings.Join(strings.Fields(name.String), " ")
		}
	}
}

func parentProjection(person, original sql.NullString) (ParentValue, error) {
	var parent ParentValue
	var err error
	if person.Valid {
		err = parent.FromKnownParent(KnownParent{Kind: "known", PersonId: person.String})
	} else {
		err = parent.FromUnknownParent(UnknownParent{Kind: "unknown", OriginalText: nullableText(original)})
	}
	return parent, err
}
