-- name: InsertFamily :exec
INSERT INTO families (project_id, id, label) VALUES (?, ?, ?);

-- name: EditFamily :exec
UPDATE families SET label = ? WHERE project_id = ? AND id = ?;

-- name: DeleteFamilyRecord :exec
DELETE FROM families WHERE project_id = ? AND id = ?;

-- name: InsertEpisode :exec
INSERT INTO partnership_episodes (project_id, id, family_id, label) VALUES (?, ?, ?, ?);

-- name: GetEpisodeRecord :one
SELECT * FROM partnership_episodes WHERE project_id = ? AND family_id = ? AND id = ?;

-- name: EditEpisode :exec
UPDATE partnership_episodes SET label = ? WHERE project_id = ? AND id = ?;

-- name: DeleteEpisode :exec
DELETE FROM partnership_episodes WHERE project_id = ? AND id = ?;

-- name: FamilyHasContext :one
SELECT EXISTS (SELECT 1 FROM partnership_episodes e WHERE e.project_id = sqlc.arg(project_id) AND e.family_id = sqlc.arg(family_id))
    OR EXISTS (SELECT 1 FROM assertions a WHERE a.project_id = sqlc.arg(project_id) AND a.family_value_id = sqlc.arg(family_id)
        AND a.kind = 'membership' AND a.is_preferred = 1 AND a.flag_value = 1)
    OR EXISTS (SELECT 1 FROM parentage_family_context c WHERE c.project_id = sqlc.arg(project_id) AND c.family_id = sqlc.arg(family_id));

-- name: LinkFamilyParentage :execrows
INSERT INTO parentage_family_context (project_id, assertion_id, family_id) VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: UnlinkFamilyParentage :execrows
DELETE FROM parentage_family_context WHERE project_id = ? AND assertion_id = ? AND family_id = ?;

-- name: FamilyQuestionScope :one
SELECT EXISTS (
    SELECT 1 FROM assertions a
    WHERE a.project_id = sqlc.arg(project_id) AND a.question_id = sqlc.arg(question_id)
    AND (a.id = sqlc.arg(assertion_id) OR sqlc.arg(assertion_id) = '')
    AND (a.family_value_id = sqlc.arg(family_id)
        OR EXISTS (SELECT 1 FROM parentage_family_context c WHERE c.project_id = a.project_id AND c.assertion_id = a.id AND c.family_id = sqlc.arg(family_id)))
) OR EXISTS (
    SELECT 1 FROM questions q JOIN partnership_episodes e ON e.project_id = q.project_id AND e.id = q.episode_id
    WHERE q.project_id = sqlc.arg(project_id) AND q.id = sqlc.arg(question_id) AND e.family_id = sqlc.arg(family_id)
    AND (sqlc.arg(assertion_id) = '' OR EXISTS (SELECT 1 FROM assertions a WHERE a.project_id = q.project_id AND a.question_id = q.id AND a.id = sqlc.arg(assertion_id)))
);

-- name: FamilyDependencies :many
SELECT 'assertion' AS kind, id FROM assertions AS assertions_ref WHERE assertions_ref.project_id = sqlc.arg(project_id) AND assertions_ref.family_value_id = sqlc.arg(family_id)
UNION SELECT 'assertion', assertion_id FROM parentage_family_context AS parentage_family_context_ref WHERE parentage_family_context_ref.project_id = sqlc.arg(project_id) AND parentage_family_context_ref.family_id = sqlc.arg(family_id)
UNION SELECT 'event', id FROM events AS events_ref WHERE events_ref.project_id = sqlc.arg(project_id) AND events_ref.family_id = sqlc.arg(family_id)
UNION SELECT 'citation', context_citation_id FROM citation_context AS citation_context_ref WHERE citation_context_ref.project_id = sqlc.arg(project_id) AND citation_context_ref.family_id = sqlc.arg(family_id)
UNION SELECT 'note', linked_note_id FROM note_links AS note_links_ref WHERE note_links_ref.project_id = sqlc.arg(project_id) AND note_links_ref.family_id = sqlc.arg(family_id)
UNION SELECT 'media', linked_media_id FROM media_links AS media_links_ref WHERE media_links_ref.project_id = sqlc.arg(project_id) AND media_links_ref.family_id = sqlc.arg(family_id)
UNION SELECT 'external_identifier', id FROM external_identifiers AS external_identifiers_ref WHERE external_identifiers_ref.project_id = sqlc.arg(project_id) AND external_identifiers_ref.family_id = sqlc.arg(family_id)
UNION SELECT 'episode', ep.id FROM partnership_episodes ep
WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id = sqlc.arg(family_id) AND (
    ep.label IS NOT NULL
    OR EXISTS (SELECT 1 FROM questions q WHERE q.project_id = ep.project_id AND q.episode_id = ep.id)
    OR EXISTS (SELECT 1 FROM events e WHERE e.project_id = ep.project_id AND e.episode_id = ep.id)
    OR EXISTS (SELECT 1 FROM citation_context c WHERE c.project_id = ep.project_id AND c.episode_id = ep.id)
    OR EXISTS (SELECT 1 FROM note_links n WHERE n.project_id = ep.project_id AND n.episode_id = ep.id)
    OR EXISTS (SELECT 1 FROM external_identifiers x WHERE x.project_id = ep.project_id AND x.episode_id = ep.id)
)
ORDER BY 1, 2 LIMIT 51;

-- name: FamilyEpisodeIDs :many
SELECT id FROM partnership_episodes WHERE project_id = ? AND family_id = ? ORDER BY id;

-- name: EpisodeDependencies :many
SELECT 'question' AS kind, id FROM questions AS questions_ref WHERE questions_ref.project_id = sqlc.arg(project_id) AND questions_ref.episode_id = sqlc.arg(episode_id)
UNION SELECT 'event', id FROM events AS events_ref WHERE events_ref.project_id = sqlc.arg(project_id) AND events_ref.episode_id = sqlc.arg(episode_id)
UNION SELECT 'citation', context_citation_id FROM citation_context AS citation_context_ref WHERE citation_context_ref.project_id = sqlc.arg(project_id) AND citation_context_ref.episode_id = sqlc.arg(episode_id)
UNION SELECT 'note', linked_note_id FROM note_links AS note_links_ref WHERE note_links_ref.project_id = sqlc.arg(project_id) AND note_links_ref.episode_id = sqlc.arg(episode_id)
UNION SELECT 'external_identifier', id FROM external_identifiers AS external_identifiers_ref WHERE external_identifiers_ref.project_id = sqlc.arg(project_id) AND external_identifiers_ref.episode_id = sqlc.arg(episode_id)
ORDER BY 1, 2 LIMIT 51;

-- name: PreferredMembershipPeers :many
SELECT a.date_id
FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
JOIN questions subject ON subject.project_id = a.project_id AND subject.id = sqlc.arg(question_id)
WHERE a.project_id = sqlc.arg(project_id) AND a.family_value_id = sqlc.arg(family_id)
    AND a.kind = 'membership' AND a.is_preferred = 1 AND a.flag_value = 1 AND a.id <> sqlc.arg(assertion_id)
    AND q.person_id = subject.person_id AND q.category = subject.category
ORDER BY a.id;

-- name: PreferredBiologicalCoverage :one
SELECT a.id, a.flag_value, q.id AS question_id
FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
WHERE q.project_id = ? AND q.person_id = ? AND q.kind = 'bio_coverage';

-- name: PreferredBiologicalCounts :one
SELECT count(a.person_value_id) AS known, count(*) - count(a.person_value_id) AS unknown
FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
WHERE q.project_id = ? AND q.person_id = ? AND q.kind = 'parentage' AND q.category = 'biological';

-- name: PreferredMatchingParentEdge :one
SELECT EXISTS (
    SELECT 1 FROM preferred_parent_edges e
    WHERE e.project_id = ? AND e.parent_id = ? AND e.child_id = ? AND e.kind = ?
);

-- name: DeleteFamilyEpisodes :exec
DELETE FROM partnership_episodes WHERE project_id = ? AND family_id = ?;

-- name: DescendantFrontier :many
SELECT e.assertion_id, e.parent_id, e.child_id
FROM json_each(sqlc.arg(ids)) f
CROSS JOIN preferred_parent_edges e ON e.project_id = sqlc.arg(project_id) AND e.parent_id = f.value
ORDER BY e.parent_id, e.child_id, e.assertion_id;

-- name: FamilyIDsForParentage :many
SELECT family_id FROM parentage_family_context WHERE project_id = ? AND assertion_id = ? ORDER BY family_id;

-- name: PartnershipFamily :one
SELECT ep.family_id FROM questions q
JOIN partnership_episodes ep ON ep.project_id = q.project_id AND ep.id = q.episode_id
WHERE q.project_id = ? AND q.id = ?;
