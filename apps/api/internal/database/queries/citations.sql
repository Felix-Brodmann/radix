-- name: CitationRecord :one
SELECT * FROM citations WHERE project_id = ? AND id = ?;

-- name: PageCitationIDs :many
SELECT id FROM citations WHERE project_id = sqlc.arg(project_id) AND id > sqlc.arg(after_id)
ORDER BY id LIMIT sqlc.arg(page_size);

-- name: PageSourceCitationIDs :many
SELECT id FROM citations
WHERE project_id = sqlc.arg(project_id) AND source_id = sqlc.arg(source_id) AND id > sqlc.arg(after_id)
ORDER BY id LIMIT sqlc.arg(page_size);

-- name: PageContextCitationIDs :many
WITH linked AS (
    SELECT x.context_citation_id AS id FROM citation_context x INDEXED BY citation_context_by_person
    WHERE sqlc.arg(target_kind) = 'person' AND x.project_id = sqlc.arg(project_id) AND x.person_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_family
    WHERE sqlc.arg(target_kind) = 'family' AND x.project_id = sqlc.arg(project_id) AND x.family_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_episode
    WHERE sqlc.arg(target_kind) = 'episode' AND x.project_id = sqlc.arg(project_id) AND x.episode_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_event
    WHERE sqlc.arg(target_kind) = 'event' AND x.project_id = sqlc.arg(project_id) AND x.event_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_place
    WHERE sqlc.arg(target_kind) = 'place' AND x.project_id = sqlc.arg(project_id) AND x.place_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_place_name
    WHERE sqlc.arg(target_kind) = 'place_name' AND x.project_id = sqlc.arg(project_id) AND x.place_name_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_place_hierarchy
    WHERE sqlc.arg(target_kind) = 'place_hierarchy' AND x.project_id = sqlc.arg(project_id) AND x.place_hierarchy_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_source
    WHERE sqlc.arg(target_kind) = 'source' AND x.project_id = sqlc.arg(project_id) AND x.source_id = sqlc.arg(target_id)
    UNION ALL SELECT x.context_citation_id FROM citation_context x INDEXED BY citation_context_by_repository
    WHERE sqlc.arg(target_kind) = 'repository' AND x.project_id = sqlc.arg(project_id) AND x.repository_id = sqlc.arg(target_id)
)
SELECT c.id FROM linked l CROSS JOIN citations c ON c.project_id = sqlc.arg(project_id) AND c.id = l.id
WHERE c.id > sqlc.arg(after_id) AND (sqlc.arg(source_filter) = '' OR c.source_id = sqlc.arg(source_filter))
ORDER BY c.id LIMIT sqlc.arg(page_size);

-- name: CitationSummaries :many
SELECT c.*,
    (SELECT count(*) FROM evidence e WHERE e.project_id = c.project_id AND e.citation_id = c.id) AS evidence_count,
    (SELECT count(*) FROM transcriptions t WHERE t.project_id = c.project_id AND t.citation_id = c.id) AS transcription_count,
    (SELECT count(DISTINCT linked_media_id) FROM media_links m WHERE m.project_id = c.project_id AND m.citation_id = c.id) AS media_count,
    (SELECT count(*) FROM citation_context x WHERE x.project_id = c.project_id AND x.context_citation_id = c.id) AS context_count
FROM citations c
WHERE c.project_id = sqlc.arg(project_id) AND c.id IN (SELECT value FROM json_each(sqlc.arg(ids)))
ORDER BY c.id;

-- name: InsertCitation :exec
INSERT INTO citations (project_id, id, source_id, holding_id, locator, access_note) VALUES (?, ?, ?, ?, ?, ?);

-- name: ReplaceCitation :exec
UPDATE citations SET holding_id = ?, locator = ?, access_note = ? WHERE project_id = ? AND id = ?;

-- name: CitationDependencies :many
WITH blockers AS (
    SELECT 'assertion' AS kind, e.assertion_id AS id FROM (
        SELECT pairs.assertion_id FROM evidence pairs
        WHERE pairs.project_id = sqlc.arg(project_id) AND pairs.citation_id = sqlc.arg(citation_id)
        ORDER BY pairs.assertion_id LIMIT 51
    ) e
    UNION SELECT 'report_group', g.id FROM report_groups g WHERE g.project_id = sqlc.arg(project_id) AND g.citation_id = sqlc.arg(citation_id)
    UNION SELECT
        CASE WHEN c.person_id IS NOT NULL THEN 'person'
             WHEN c.family_id IS NOT NULL THEN 'family'
             WHEN c.episode_id IS NOT NULL THEN 'episode'
             WHEN c.event_id IS NOT NULL THEN 'event'
             WHEN c.place_id IS NOT NULL THEN 'place'
             WHEN c.place_name_id IS NOT NULL THEN 'place_name'
             WHEN c.place_hierarchy_id IS NOT NULL THEN 'place_hierarchy'
             WHEN c.source_id IS NOT NULL THEN 'source'
             ELSE 'repository' END,
        CAST(coalesce(c.person_id, c.family_id, c.episode_id, c.event_id, c.place_id, c.place_name_id, c.place_hierarchy_id, c.source_id, c.repository_id) AS TEXT)
    FROM citation_context c WHERE c.project_id = sqlc.arg(project_id) AND c.context_citation_id = sqlc.arg(citation_id)
    UNION SELECT 'note', n.linked_note_id FROM note_links n WHERE n.project_id = sqlc.arg(project_id) AND n.citation_id = sqlc.arg(citation_id)
    UNION SELECT 'media', m.linked_media_id FROM media_links m WHERE m.project_id = sqlc.arg(project_id) AND m.citation_id = sqlc.arg(citation_id)
    UNION SELECT 'external_identifier', e.id FROM external_identifiers e WHERE e.project_id = sqlc.arg(project_id) AND e.citation_id = sqlc.arg(citation_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: CitationHasTranscriptions :one
SELECT EXISTS (SELECT 1 FROM transcriptions WHERE project_id = ? AND citation_id = ?);

-- name: RemoveCitation :exec
DELETE FROM citations WHERE project_id = ? AND id = ?;

-- name: PageTranscriptions :many
SELECT * FROM transcriptions
WHERE project_id = sqlc.arg(project_id) AND citation_id = sqlc.arg(citation_id) AND id > sqlc.arg(after_id)
ORDER BY id LIMIT sqlc.arg(page_size);

-- name: TranscriptionRecord :one
SELECT * FROM transcriptions WHERE project_id = ? AND citation_id = ? AND id = ?;

-- name: InsertTranscription :exec
INSERT INTO transcriptions (project_id, citation_id, id, body, language, script, label, kind, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ReplaceTranscription :exec
UPDATE transcriptions SET body = ?, language = ?, script = ?, label = ?, kind = ?
WHERE project_id = ? AND citation_id = ? AND id = ?;

-- name: TranscriptionDependencies :many
WITH blockers AS (
    SELECT 'assertion' AS kind, e.assertion_id AS id FROM evidence e
    WHERE e.project_id = sqlc.arg(project_id) AND e.citation_id = sqlc.arg(citation_id) AND e.transcription_id = sqlc.arg(transcription_id)
    UNION SELECT 'report_group', g.id FROM report_groups g
    WHERE g.project_id = sqlc.arg(project_id) AND g.citation_id = sqlc.arg(citation_id) AND g.transcription_id = sqlc.arg(transcription_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: RemoveTranscription :exec
DELETE FROM transcriptions WHERE project_id = ? AND citation_id = ? AND id = ?;

-- name: PageAssertionEvidence :many
SELECT e.assertion_id, e.citation_id, e.direction, e.quality, e.reason, e.excerpt_locator, e.transcription_id,
       c.locator, s.id AS source_id, s.title AS source_title
FROM evidence e
JOIN citations c ON c.project_id = e.project_id AND c.id = e.citation_id
JOIN sources s ON s.project_id = c.project_id AND s.id = c.source_id
WHERE e.project_id = sqlc.arg(project_id) AND e.assertion_id = sqlc.arg(assertion_id) AND e.citation_id > sqlc.arg(after_id)
ORDER BY e.citation_id LIMIT sqlc.arg(page_size);

-- name: PageCitationEvidence :many
SELECT e.assertion_id, e.citation_id, e.direction, e.quality, e.reason, e.excerpt_locator, e.transcription_id,
       c.locator, s.id AS source_id, s.title AS source_title
FROM evidence e
JOIN citations c ON c.project_id = e.project_id AND c.id = e.citation_id
JOIN sources s ON s.project_id = c.project_id AND s.id = c.source_id
WHERE e.project_id = sqlc.arg(project_id) AND e.citation_id = sqlc.arg(citation_id) AND e.assertion_id > sqlc.arg(after_id)
ORDER BY e.assertion_id LIMIT sqlc.arg(page_size);

-- name: EvidenceRecord :one
SELECT * FROM evidence WHERE project_id = ? AND assertion_id = ? AND citation_id = ?;

-- name: UpsertEvidence :exec
INSERT INTO evidence (project_id, assertion_id, citation_id, transcription_id, excerpt_locator, direction, quality, reason)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (project_id, assertion_id, citation_id) DO UPDATE SET
    transcription_id = excluded.transcription_id, excerpt_locator = excluded.excerpt_locator,
    direction = excluded.direction, quality = excluded.quality, reason = excluded.reason;

-- name: EvidenceReportDependencies :many
SELECT report_id FROM report_members INDEXED BY report_members_by_evidence WHERE project_id = ? AND assertion_id = ? AND citation_id = ?
ORDER BY report_id LIMIT 51;

-- name: RemoveEvidence :exec
DELETE FROM evidence WHERE project_id = ? AND assertion_id = ? AND citation_id = ?;

-- name: PageCitationContext :many
SELECT CAST(coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id,
        'place:' || place_id, 'place_name:' || place_name_id, 'place_hierarchy:' || place_hierarchy_id,
        'source:' || source_id, 'repository:' || repository_id) AS TEXT) AS target_key, original_text
FROM citation_context
WHERE project_id = sqlc.arg(project_id) AND context_citation_id = sqlc.arg(citation_id)
    AND coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id,
        'place:' || place_id, 'place_name:' || place_name_id, 'place_hierarchy:' || place_hierarchy_id,
        'source:' || source_id, 'repository:' || repository_id) > sqlc.arg(after_target)
ORDER BY coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id,
        'place:' || place_id, 'place_name:' || place_name_id, 'place_hierarchy:' || place_hierarchy_id,
        'source:' || source_id, 'repository:' || repository_id) LIMIT sqlc.arg(page_size);

-- name: UpsertCitationContext :exec
INSERT INTO citation_context (project_id, id, context_citation_id, original_text, person_id, family_id, episode_id, event_id,
    place_id, place_name_id, place_hierarchy_id, source_id, repository_id)
VALUES (sqlc.arg(project_id), sqlc.arg(id), sqlc.arg(citation_id), sqlc.narg(original_text),
    CASE WHEN sqlc.arg(target_kind) = 'person' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'family' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'episode' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'event' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'place' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'place_name' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'place_hierarchy' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'source' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'repository' THEN sqlc.arg(target_id) END)
ON CONFLICT (project_id, context_citation_id, coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id,
    'event:' || event_id, 'place:' || place_id, 'place_name:' || place_name_id, 'place_hierarchy:' || place_hierarchy_id,
    'source:' || source_id, 'repository:' || repository_id)) DO UPDATE SET original_text = excluded.original_text;

-- name: RemoveCitationContext :execrows
DELETE FROM citation_context WHERE project_id = sqlc.arg(project_id) AND context_citation_id = sqlc.arg(citation_id)
    AND coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id,
        'place:' || place_id, 'place_name:' || place_name_id, 'place_hierarchy:' || place_hierarchy_id,
        'source:' || source_id, 'repository:' || repository_id) = sqlc.arg(target_key);
