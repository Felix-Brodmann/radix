package httpapi

import (
	"net/http"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (m *researchWrite) citation(id string) (schemagen.Citation, error) {
	row, err := m.q.CitationRecord(m.ctx, schemagen.CitationRecordParams{ProjectID: m.project, ID: id})
	return row, absent(err)
}

func (m *researchWrite) validateLocator(source, locator string, holding *UuidV7) error {
	if strings.TrimSpace(locator) == "" {
		return researchValidation("Fundstellenangabe benötigt sichtbare Zeichen")
	}
	if holding == nil {
		return nil
	}
	found, err := m.q.SourceHoldingExists(m.ctx, schemagen.SourceHoldingExistsParams{ProjectID: m.project, SourceID: source, ID: *holding})
	if err != nil {
		return err
	}
	if !found {
		return database.ErrReferenceConflict
	}
	return nil
}

func (m *researchWrite) insertCitation(body CitationInput) (string, error) {
	if _, err := m.q.SourceRecord(m.ctx, schemagen.SourceRecordParams{ProjectID: m.project, ID: body.SourceId}); err != nil {
		return "", researchReference(absent(err))
	}
	if err := m.validateLocator(body.SourceId, body.Locator, body.HoldingId); err != nil {
		return "", err
	}
	id, err := newResearchID()
	if err != nil {
		return "", err
	}
	if err := m.q.InsertCitation(m.ctx, schemagen.InsertCitationParams{ProjectID: m.project, ID: id, SourceID: body.SourceId,
		HoldingID: textField(valueOr(body.HoldingId, "")), Locator: body.Locator, AccessNote: textField(valueOr(body.AccessNote, ""))}); err != nil {
		return "", err
	}
	m.created("citation", id, "")
	m.affected("source", body.SourceId)
	return id, nil
}

func (s projectServer) CreateCitation(w http.ResponseWriter, r *http.Request, tree TreeId, p CreateCitationParams) {
	body, raw, ok := readResearchBody[CitationInput](w, r, "CitationInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createCitation", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		id, err := m.insertCitation(body)
		if err != nil {
			return err
		}
		m.change.Location = apiPrefix + "/trees/" + tree + "/citations/" + id
		return nil
	})
}

func (s projectServer) UpdateCitation(w http.ResponseWriter, r *http.Request, tree TreeId, id CitationId, p UpdateCitationParams) {
	if !researchPath(w, id) {
		return
	}
	body, raw, ok := readResearchBody[CitationEdit](w, r, "CitationEdit")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateCitation", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		row, err := m.citation(id)
		if err != nil {
			return err
		}
		if err := m.validateLocator(row.SourceID, body.Locator, body.HoldingId); err != nil {
			return err
		}
		holding := textField(valueOr(body.HoldingId, ""))
		if row.HoldingID != holding || strings.Join(strings.Fields(row.Locator), " ") != strings.Join(strings.Fields(body.Locator), " ") {
			deps, err := m.q.CitationDependencies(m.ctx, schemagen.CitationDependenciesParams{ProjectID: tree, CitationID: id})
			if err != nil {
				return err
			}
			transcribed, err := m.q.CitationHasTranscriptions(m.ctx, schemagen.CitationHasTranscriptionsParams{ProjectID: tree, CitationID: id})
			if err != nil {
				return err
			}
			if len(deps) != 0 || transcribed {
				return researchConflict(ProblemCodeCitationLocked, "Für eine fachlich andere Fundstelle ist eine neue Identität erforderlich")
			}
		}
		m.affected("citation", id)
		m.reference("holdingId", "holding", row.HoldingID.String, holding.String)
		return m.q.ReplaceCitation(m.ctx, schemagen.ReplaceCitationParams{ProjectID: tree, ID: id, HoldingID: holding,
			Locator: body.Locator, AccessNote: textField(valueOr(body.AccessNote, ""))})
	})
}

func (s projectServer) DeleteCitation(w http.ResponseWriter, r *http.Request, tree TreeId, id CitationId, p DeleteCitationParams) {
	if !researchPath(w, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteCitation", p.OperationId, p.IfProjectRevision, nil, "", func(m *researchWrite) error {
		row, err := m.citation(id)
		if err != nil {
			return err
		}
		deps, err := m.q.CitationDependencies(m.ctx, schemagen.CitationDependenciesParams{ProjectID: tree, CitationID: id})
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
		m.affected("citation", id)
		m.affected("source", row.SourceID)
		return m.q.RemoveCitation(m.ctx, schemagen.RemoveCitationParams{ProjectID: tree, ID: id})
	})
}

func (s projectServer) CreateTranscription(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, p CreateTranscriptionParams) {
	if !researchPath(w, citation) {
		return
	}
	body, raw, ok := readResearchBody[TranscriptionInput](w, r, "TranscriptionInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "createTranscription", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		if _, err := m.citation(citation); err != nil {
			return err
		}
		if strings.TrimSpace(body.Body) == "" {
			return researchValidation("Transkription benötigt sichtbare Zeichen")
		}
		id, err := newResearchID()
		if err != nil {
			return err
		}
		if err := m.q.InsertTranscription(m.ctx, schemagen.InsertTranscriptionParams{ProjectID: tree, CitationID: citation, ID: id,
			Body: body.Body, Kind: string(body.Kind), Label: textField(valueOr(body.Label, "")), CreatedAt: m.now,
			Language: textField(valueOr(body.Language, "")), Script: textField(valueOr(body.Script, ""))}); err != nil {
			return err
		}
		m.created("transcription", id, "")
		m.affected("citation", citation)
		m.change.Location = apiPrefix + "/trees/" + tree + "/citations/" + citation + "/transcriptions/" + id
		return nil
	})
}

func (s projectServer) UpdateTranscription(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, id TranscriptionId, p UpdateTranscriptionParams) {
	if !researchPath(w, citation, id) {
		return
	}
	body, raw, ok := readResearchBody[TranscriptionInput](w, r, "TranscriptionInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "updateTranscription", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		row, err := m.q.TranscriptionRecord(m.ctx, schemagen.TranscriptionRecordParams{ProjectID: tree, CitationID: citation, ID: id})
		if err != nil {
			return absent(err)
		}
		if strings.TrimSpace(body.Body) == "" {
			return researchValidation("Transkription benötigt sichtbare Zeichen")
		}
		fields := schemagen.ReplaceTranscriptionParams{ProjectID: tree, CitationID: citation, ID: id,
			Body: body.Body, Kind: string(body.Kind), Label: textField(valueOr(body.Label, "")),
			Language: textField(valueOr(body.Language, "")), Script: textField(valueOr(body.Script, ""))}
		if row.Body != fields.Body || row.Kind != fields.Kind || row.Language != fields.Language || row.Script != fields.Script {
			deps, err := m.q.TranscriptionDependencies(m.ctx, schemagen.TranscriptionDependenciesParams{ProjectID: tree, CitationID: citation, TranscriptionID: textField(id)})
			if err != nil {
				return err
			}
			if len(deps) > 0 {
				return researchConflict(ProblemCodeTranscriptionLocked, "Eine verwendete Transkription benötigt für die neue Deutung eine weitere Fassung")
			}
		}
		m.affected("transcription", id)
		m.affected("citation", citation)
		return m.q.ReplaceTranscription(m.ctx, fields)
	})
}

func (s projectServer) DeleteTranscription(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, id TranscriptionId, p DeleteTranscriptionParams) {
	if !researchPath(w, citation, id) {
		return
	}
	s.writeResearch(w, r, tree, "deleteTranscription", p.OperationId, p.IfProjectRevision, nil, "", func(m *researchWrite) error {
		if _, err := m.q.TranscriptionRecord(m.ctx, schemagen.TranscriptionRecordParams{ProjectID: tree, CitationID: citation, ID: id}); err != nil {
			return absent(err)
		}
		deps, err := m.q.TranscriptionDependencies(m.ctx, schemagen.TranscriptionDependenciesParams{ProjectID: tree, CitationID: citation, TranscriptionID: textField(id)})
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
		m.affected("transcription", id)
		m.affected("citation", citation)
		return m.q.RemoveTranscription(m.ctx, schemagen.RemoveTranscriptionParams{ProjectID: tree, CitationID: citation, ID: id})
	})
}
