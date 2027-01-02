package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func (s projectServer) SetEvidence(w http.ResponseWriter, r *http.Request, tree TreeId, assertion AssertionId, citation CitationId, p SetEvidenceParams) {
	if !researchPath(w, assertion, citation) {
		return
	}
	body, raw, ok := readResearchBody[EvidenceInput](w, r, "EvidenceInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "setEvidence", p.OperationId, p.IfProjectRevision, raw, valueOr(body.Reason, ""), func(m *researchWrite) error {
		a, err := m.assertion(assertion)
		if err != nil {
			return err
		}
		if err := m.setEvidence(assertion, citation, body, false); err != nil {
			return err
		}
		m.affected("question", a.QuestionID)
		return nil
	})
}

func (m *researchWrite) setEvidence(assertion, citation string, body EvidenceInput, initial bool) error {
	if body.Direction == "mixed" && strings.TrimSpace(valueOr(body.Reason, "")) == "" {
		return researchValidation("Eine gemischte Belegbewertung benötigt eine Begründung")
	}
	if _, err := m.citation(citation); err != nil {
		return researchReference(err)
	}
	if body.TranscriptionId != nil {
		_, err := m.q.TranscriptionRecord(m.ctx, schemagen.TranscriptionRecordParams{
			ProjectID: m.project, CitationID: citation, ID: *body.TranscriptionId,
		})
		if err != nil {
			return researchReference(absent(err))
		}
	}
	old, err := m.q.EvidenceRecord(m.ctx, schemagen.EvidenceRecordParams{ProjectID: m.project, AssertionID: assertion, CitationID: citation})
	existed := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if initial && existed {
		return researchConflict(ProblemCodeReferenceConflict, "Die Fundstelle darf nur einmal je Aussage bewertet werden")
	}
	nextTranscription := valueOr(body.TranscriptionId, "")
	if err := m.q.UpsertEvidence(m.ctx, schemagen.UpsertEvidenceParams{ProjectID: m.project, AssertionID: assertion, CitationID: citation,
		Direction: string(body.Direction), Quality: textField(string(valueOr(body.Quality, ""))), Reason: textField(valueOr(body.Reason, "")),
		ExcerptLocator: textField(valueOr(body.ExcerptLocator, "")), TranscriptionID: textField(nextTranscription)}); err != nil {
		return err
	}
	m.affected("assertion", assertion)
	m.affected("citation", citation)
	if !existed {
		m.reference("evidenceCitationId", "citation", "", citation)
	}
	m.reference("transcriptionId", "transcription", old.TranscriptionID.String, nextTranscription)
	return nil
}

func (m *researchWrite) initialEvidence(assertion string, rows []InitialEvidence) error {
	for _, row := range rows {
		data, err := row.ValueByDiscriminator()
		if err != nil {
			return err
		}
		switch value := data.(type) {
		case ExistingInitialEvidence:
			if err := m.setEvidence(assertion, value.CitationId, value.Assessment, true); err != nil {
				return err
			}
		case NewInitialEvidence:
			citation, err := m.insertCitation(value.Citation)
			if err != nil {
				return err
			}
			if err := m.setEvidence(assertion, citation, value.Assessment, true); err != nil {
				return err
			}
		default:
			return researchValidation("Unbekannte Fundstellenart beim Initialbeleg")
		}
	}
	return nil
}

func (s projectServer) RemoveEvidence(w http.ResponseWriter, r *http.Request, tree TreeId, assertion AssertionId, citation CitationId, p RemoveEvidenceParams) {
	if !researchPath(w, assertion, citation) {
		return
	}
	s.writeResearch(w, r, tree, "removeEvidence", p.OperationId, p.IfProjectRevision, nil, "", func(m *researchWrite) error {
		old, err := m.q.EvidenceRecord(m.ctx, schemagen.EvidenceRecordParams{ProjectID: tree, AssertionID: assertion, CitationID: citation})
		if err != nil {
			return absent(err)
		}
		groups, err := m.q.EvidenceReportDependencies(m.ctx, schemagen.EvidenceReportDependenciesParams{ProjectID: tree, AssertionID: assertion, CitationID: citation})
		if err != nil {
			return err
		}
		if len(groups) != 0 {
			refs := make([]ResourceRef, 0, len(groups))
			for _, id := range groups {
				refs = append(refs, ResourceRef{Kind: "report_group", Id: id})
			}
			return blockedResearchDelete(refs)
		}
		a, err := m.assertion(assertion)
		if err != nil {
			return err
		}
		m.affected("assertion", assertion)
		m.affected("question", a.QuestionID)
		m.affected("citation", citation)
		m.reference("evidenceCitationId", "citation", citation, "")
		m.reference("transcriptionId", "transcription", old.TranscriptionID.String, "")
		return m.q.RemoveEvidence(m.ctx, schemagen.RemoveEvidenceParams{ProjectID: tree, AssertionID: assertion, CitationID: citation})
	})
}

func (s projectServer) SetCitationContext(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, kind SetCitationContextParamsTargetKind, target TargetId, p SetCitationContextParams) {
	if !researchPath(w, citation, target) {
		return
	}
	if !kind.Valid() {
		invalidRequest.write(w)
		return
	}
	body, raw, ok := readResearchBody[CitationContextInput](w, r, "CitationContextInput")
	if !ok {
		return
	}
	s.writeResearch(w, r, tree, "setCitationContext", p.OperationId, p.IfProjectRevision, raw, "", func(m *researchWrite) error {
		if _, err := m.citation(citation); err != nil {
			return err
		}
		if err := m.checkAnchor(string(kind), target); err != nil {
			return err
		}
		id, err := newResearchID()
		if err != nil {
			return err
		}
		m.affected("citation", citation)
		m.affected(string(kind), target)
		return m.q.UpsertCitationContext(m.ctx, schemagen.UpsertCitationContextParams{ProjectID: tree, ID: id, CitationID: citation,
			OriginalText: textField(valueOr(body.OriginalText, "")), TargetKind: string(kind), TargetID: target})
	})
}

func (s projectServer) RemoveCitationContext(w http.ResponseWriter, r *http.Request, tree TreeId, citation CitationId, kind RemoveCitationContextParamsTargetKind, target TargetId, p RemoveCitationContextParams) {
	if !researchPath(w, citation, target) {
		return
	}
	if !kind.Valid() {
		invalidRequest.write(w)
		return
	}
	s.writeResearch(w, r, tree, "removeCitationContext", p.OperationId, p.IfProjectRevision, nil, "", func(m *researchWrite) error {
		removed, err := m.q.RemoveCitationContext(m.ctx, schemagen.RemoveCitationContextParams{ProjectID: tree, CitationID: citation, TargetKey: textField(string(kind) + ":" + target)})
		if err != nil {
			return err
		}
		if removed == 0 {
			return database.ErrNotFound
		}
		m.affected("citation", citation)
		m.affected(string(kind), target)
		return nil
	})
}
