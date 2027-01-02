package httpapi

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) CreatePlace(w http.ResponseWriter, r *http.Request, tree TreeId, p CreatePlaceParams) {
	body, raw, ok := readResearchBody[PlaceCreate](w, r, "PlaceCreate")
	if ok {
		s.writeResearch(w, r, tree, "createPlace", p.OperationId, p.IfProjectRevision, raw, "",
			func(m *researchWrite) error { return m.createPlace(body) })
	}
}

func (m *researchWrite) createPlace(body PlaceCreate) error {
	index := valueOr(body.DisplayNameIndex, -1)
	if index >= len(body.Names) {
		return researchValidation("Anzeigenamensindex liegt außerhalb der Namensliste")
	}
	fields, err := placeMetadata(body.Kind, body.Coordinates)
	if err != nil {
		return err
	}
	id, err := newResearchID()
	if err != nil {
		return err
	}
	fields.ProjectID, fields.ID = m.project, id
	if err := m.q.InsertPlace(m.ctx, fields); err != nil {
		return err
	}
	m.created("place", id, "")
	m.change.Location = apiPrefix + "/trees/" + m.project + "/places/" + id
	for i, name := range body.Names {
		nameID, err := m.createPlaceName(id, name)
		if err != nil {
			return err
		}
		if i == index {
			if err := m.setPlaceNameDisplay(id, nameID); err != nil {
				return err
			}
		}
	}
	return nil
}

func placeMetadata(kind *string, coordinates *Coordinates) (schemagen.InsertPlaceParams, error) {
	out := schemagen.InsertPlaceParams{Kind: textField(valueOr(kind, ""))}
	if kind != nil && strings.TrimSpace(*kind) == "" {
		return out, researchValidation("Ortsart benötigt sichtbare Zeichen")
	}
	if coordinates == nil {
		return out, nil
	}
	latitude, longitude := float64(coordinates.Latitude), float64(coordinates.Longitude)
	accuracy := float64(valueOr(coordinates.AccuracyMeters, 0))
	if !(latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180 && accuracy >= 0) || math.IsInf(accuracy, 0) {
		return out, researchValidation("Ortskoordinaten liegen außerhalb des gültigen Bereichs")
	}
	out.Latitude = sql.NullFloat64{Float64: latitude, Valid: true}
	out.Longitude = sql.NullFloat64{Float64: longitude, Valid: true}
	out.AccuracyM = sql.NullFloat64{Float64: accuracy, Valid: coordinates.AccuracyMeters != nil}
	return out, nil
}

func (s projectServer) UpdatePlace(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, p UpdatePlaceParams) {
	if !researchPath(w, place) {
		return
	}
	body, raw, ok := readResearchBody[PlaceInput](w, r, "PlaceInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updatePlace", p.OperationId, p.IfProjectRevision, raw, "",
		func(m *researchWrite) error {
			if err := placeExists(m.ctx, m.q, tree, place); err != nil {
				return err
			}
			fields, err := placeMetadata(body.Kind, body.Coordinates)
			if err != nil {
				return err
			}
			m.affected("place", place)
			return m.q.ReplacePlace(m.ctx, schemagen.ReplacePlaceParams{
				ProjectID: tree, ID: place, Kind: fields.Kind, Latitude: fields.Latitude, Longitude: fields.Longitude, AccuracyM: fields.AccuracyM,
			})
		})
}

func (s projectServer) DeletePlace(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, p DeletePlaceParams) {
	if !researchPath(w, place) {
		return
	}
	s.writeResearch(w, r, tree, "deletePlace", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			if err := placeExists(m.ctx, m.q, tree, place); err != nil {
				return err
			}
			deps, err := m.q.PlaceDependencies(m.ctx, schemagen.PlaceDependenciesParams{ProjectID: tree, PlaceID: textField(place)})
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
			m.affected("place", place)
			return m.q.RemovePlace(m.ctx, schemagen.RemovePlaceParams{ProjectID: tree, ID: place})
		})
}

func (m *researchWrite) createPlaceName(place string, body PlaceNameInput) (string, error) {
	id, err := newResearchID()
	if err != nil {
		return "", err
	}
	fields, err := m.placeNameFields(place, id, body, sql.NullString{})
	if err != nil {
		return "", err
	}
	err = m.q.InsertPlaceName(m.ctx, schemagen.InsertPlaceNameParams{
		ProjectID: m.project, PlaceID: place, ID: id, Name: fields.Name, SearchKey: fields.SearchKey,
		Kind: fields.Kind, Language: fields.Language, Script: fields.Script, DateID: fields.DateID,
	})
	if err != nil {
		return "", err
	}
	m.created("place_name", id, "")
	m.affected("place", place)
	return id, nil
}

func (m *researchWrite) placeNameFields(place, id string, body PlaceNameInput, original sql.NullString) (schemagen.ReplacePlaceNameParams, error) {
	key := database.NormalizeSearch(body.Name)
	if key == "" || strings.ContainsRune(key, 0) {
		return schemagen.ReplacePlaceNameParams{}, researchValidation("Ortsname benötigt sichtbare Zeichen")
	}
	date, err := m.storeDate(body.Validity, original)
	return schemagen.ReplacePlaceNameParams{
		ProjectID: m.project, PlaceID: place, ID: id, Name: body.Name, SearchKey: key, Kind: string(body.Kind),
		Language: textField(valueOr(body.Language, "")), Script: textField(valueOr(body.Script, "")), DateID: date,
	}, err
}

func (s projectServer) CreatePlaceName(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, p CreatePlaceNameParams) {
	if !researchPath(w, place) {
		return
	}
	body, raw, ok := readResearchBody[PlaceNameInput](w, r, "PlaceNameInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createPlaceName", p.OperationId, p.IfProjectRevision, raw, "",
		func(m *researchWrite) error {
			if err := placeExists(m.ctx, m.q, tree, place); err != nil {
				return err
			}
			id, err := m.createPlaceName(place, body)
			if err == nil {
				m.change.Location = apiPrefix + "/trees/" + tree + "/places/" + place + "/names/" + id
			}
			return err
		})
}

func (s projectServer) UpdatePlaceName(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, id PlaceNameId, p UpdatePlaceNameParams) {
	if !researchPath(w, place, id) {
		return
	}
	body, raw, ok := readResearchBody[PlaceNameInput](w, r, "PlaceNameInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updatePlaceName", p.OperationId, p.IfProjectRevision, raw, "",
		func(m *researchWrite) error {
			old, err := m.q.ReadPlaceName(m.ctx, schemagen.ReadPlaceNameParams{ProjectID: tree, PlaceID: place, ID: id})
			if err != nil {
				return absent(err)
			}
			fields, err := m.placeNameFields(place, id, body, old.DateID)
			if err != nil {
				return err
			}
			if err := m.q.ReplacePlaceName(m.ctx, fields); err != nil {
				return err
			}
			m.affected("place", place)
			m.affected("place_name", id)
			return m.unusedDate(old.DateID)
		})
}

func (s projectServer) DeletePlaceName(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, id PlaceNameId, p DeletePlaceNameParams) {
	if !researchPath(w, place, id) {
		return
	}
	s.writeResearch(w, r, tree, "deletePlaceName", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			old, err := m.q.ReadPlaceName(m.ctx, schemagen.ReadPlaceNameParams{ProjectID: tree, PlaceID: place, ID: id})
			if err != nil {
				return absent(err)
			}
			deps, err := m.q.PlaceNameDependencies(m.ctx, schemagen.PlaceNameDependenciesParams{ProjectID: tree, PlaceNameID: textField(id)})
			if err != nil {
				return err
			}
			refs := make([]ResourceRef, 0, len(deps)+1)
			if old.IsDisplay != 0 {
				refs = append(refs, ResourceRef{Kind: "place", Id: place})
			}
			for _, citation := range deps {
				refs = append(refs, ResourceRef{Kind: "citation", Id: citation})
			}
			if len(refs) != 0 {
				return blockedResearchDelete(refs)
			}
			if err := m.q.RemovePlaceName(m.ctx, schemagen.RemovePlaceNameParams{ProjectID: tree, PlaceID: place, ID: id}); err != nil {
				return err
			}
			m.affected("place", place)
			m.affected("place_name", id)
			return m.unusedDate(old.DateID)
		})
}

func (s projectServer) SetPlaceDisplayName(w http.ResponseWriter, r *http.Request, tree TreeId, place PlaceId, p SetPlaceDisplayNameParams) {
	if !researchPath(w, place) {
		return
	}
	body, raw, ok := readResearchBody[PlaceDisplayNameInput](w, r, "PlaceDisplayNameInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "setPlaceDisplayName", p.OperationId, p.IfProjectRevision, raw, "",
		func(m *researchWrite) error {
			if err := placeExists(m.ctx, m.q, tree, place); err != nil {
				return err
			}
			id, _ := body.PlaceNameId.Get()
			if id != "" {
				if _, err := m.q.ReadPlaceName(m.ctx, schemagen.ReadPlaceNameParams{ProjectID: tree, PlaceID: place, ID: id}); err != nil {
					return researchReference(absent(err))
				}
			}
			return m.setPlaceNameDisplay(place, id)
		})
}

func (m *researchWrite) setPlaceNameDisplay(place, id string) error {
	old, err := m.q.CurrentPlaceNameDisplay(m.ctx, schemagen.CurrentPlaceNameDisplayParams{ProjectID: m.project, PlaceID: place})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	m.affected("place", place)
	m.reference("displayName", "place_name", old, id)
	if old == id {
		return nil
	}
	if err := m.q.ClearPlaceNameDisplay(m.ctx, schemagen.ClearPlaceNameDisplayParams{ProjectID: m.project, PlaceID: place}); err != nil {
		return err
	}
	if id == "" {
		return nil
	}
	return m.q.SetPlaceNameDisplay(m.ctx, schemagen.SetPlaceNameDisplayParams{ProjectID: m.project, PlaceID: place, ID: id})
}
