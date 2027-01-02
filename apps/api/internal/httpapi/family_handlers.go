package httpapi

import (
	"context"
	"net/http"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

func familyExists(ctx context.Context, q *schemagen.Queries, project, family string) error {
	found, err := q.CheckResearchAnchor(ctx, schemagen.CheckResearchAnchorParams{ProjectID: project, SubjectKind: "family", SubjectID: family})
	if err == nil && !found {
		return database.ErrNotFound
	}
	return err
}

func (s projectServer) CreateFamily(w http.ResponseWriter, r *http.Request, tree TreeId, p CreateFamilyParams) {
	body, raw, ok := readResearchBody[FamilyCreate](w, r, "FamilyCreate")
	if ok {
		s.writeResearch(w, r, tree, "createFamily", p.OperationId, p.IfProjectRevision, raw, body.Changes.Reason,
			func(m *researchWrite) error { return m.createFamily(body) })
	}
}

func (s projectServer) ApplyFamilyChanges(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p ApplyFamilyChangesParams) {
	if !researchPath(w, family) {
		return
	}
	body, raw, ok := readResearchBody[FamilyChangeSet](w, r, "FamilyChangeSet")
	if ok {
		s.writeResearch(w, r, tree, "applyFamilyChanges", p.OperationId, p.IfProjectRevision, raw, body.Reason,
			func(m *researchWrite) error {
				if err := m.requireFamily(family); err != nil {
					return err
				}
				return m.applyFamily(family, body)
			})
	}
}

func (s projectServer) UpdateFamily(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p UpdateFamilyParams) {
	if !researchPath(w, family) {
		return
	}
	body, raw, ok := readResearchBody[FamilyEdit](w, r, "FamilyEdit")
	if ok {
		s.writeResearch(w, r, tree, "updateFamily", p.OperationId, p.IfProjectRevision, raw, "",
			func(m *researchWrite) error {
				if err := m.requireFamily(family); err != nil {
					return err
				}
				label, err := familyLabel(body.Label)
				if err != nil {
					return err
				}
				m.checkFamily(family)
				return m.q.EditFamily(m.ctx, schemagen.EditFamilyParams{ProjectID: tree, ID: family, Label: textField(label)})
			})
	}
}

func (s projectServer) DeleteFamily(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p DeleteFamilyParams) {
	if !researchPath(w, family) {
		return
	}
	s.writeResearch(w, r, tree, "deleteFamily", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			if err := m.requireFamily(family); err != nil {
				return err
			}
			deps, err := m.q.FamilyDependencies(m.ctx, schemagen.FamilyDependenciesParams{ProjectID: tree, FamilyID: textField(family)})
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
			episodes, err := m.q.FamilyEpisodeIDs(m.ctx, schemagen.FamilyEpisodeIDsParams{ProjectID: tree, FamilyID: family})
			if err != nil {
				return err
			}
			for _, id := range episodes {
				m.affected("episode", id)
			}
			if err := m.q.DeleteFamilyEpisodes(m.ctx, schemagen.DeleteFamilyEpisodesParams{ProjectID: tree, FamilyID: family}); err != nil {
				return err
			}
			m.affected("family", family)
			return m.q.DeleteFamilyRecord(m.ctx, schemagen.DeleteFamilyRecordParams{ProjectID: tree, ID: family})
		})
}

func (s projectServer) CreatePartnershipEpisode(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, p CreatePartnershipEpisodeParams) {
	if !researchPath(w, family) {
		return
	}
	body, raw, ok := readResearchBody[EpisodeInput](w, r, "EpisodeInput")
	if ok {
		s.writeResearch(w, r, tree, "createPartnershipEpisode", p.OperationId, p.IfProjectRevision, raw, "",
			func(m *researchWrite) error {
				if err := m.requireFamily(family); err != nil {
					return err
				}
				id, err := m.createEpisode(family, body.Label, "")
				if err == nil {
					m.change.Location = apiPrefix + "/trees/" + tree + "/families/" + family + "/episodes/" + id
					m.checkFamily(family)
				}
				return err
			})
	}
}

func (s projectServer) UpdatePartnershipEpisode(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, episode EpisodeId, p UpdatePartnershipEpisodeParams) {
	if !researchPath(w, family, episode) {
		return
	}
	body, raw, ok := readResearchBody[EpisodeInput](w, r, "EpisodeInput")
	if ok {
		s.writeResearch(w, r, tree, "updatePartnershipEpisode", p.OperationId, p.IfProjectRevision, raw, "",
			func(m *researchWrite) error {
				if err := m.requireEpisode(family, episode); err != nil {
					return err
				}
				label, err := familyLabel(body.Label)
				if err != nil {
					return err
				}
				m.affected("episode", episode)
				m.checkFamily(family)
				return m.q.EditEpisode(m.ctx, schemagen.EditEpisodeParams{ProjectID: tree, ID: episode, Label: textField(label)})
			})
	}
}

func (s projectServer) DeletePartnershipEpisode(w http.ResponseWriter, r *http.Request, tree TreeId, family FamilyId, episode EpisodeId, p DeletePartnershipEpisodeParams) {
	if !researchPath(w, family, episode) {
		return
	}
	s.writeResearch(w, r, tree, "deletePartnershipEpisode", p.OperationId, p.IfProjectRevision, nil, "",
		func(m *researchWrite) error {
			if err := m.requireEpisode(family, episode); err != nil {
				return err
			}
			deps, err := m.q.EpisodeDependencies(m.ctx, schemagen.EpisodeDependenciesParams{ProjectID: tree, EpisodeID: textField(episode)})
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
			m.affected("episode", episode)
			m.checkFamily(family)
			return m.q.DeleteEpisode(m.ctx, schemagen.DeleteEpisodeParams{ProjectID: tree, ID: episode})
		})
}

func (m *researchWrite) requireEpisode(family, episode string) error {
	_, err := m.q.GetEpisodeRecord(m.ctx, schemagen.GetEpisodeRecordParams{ProjectID: m.project, FamilyID: family, ID: episode})
	return absent(err)
}
