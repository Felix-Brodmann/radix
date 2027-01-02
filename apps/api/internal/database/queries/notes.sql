-- name: PageNoteCandidates :many
SELECT n.id, n.title, n.state, n.created_at, n.updated_at, n.legacy_date
FROM notes n
WHERE n.project_id = sqlc.arg(project_id)
    AND (sqlc.arg(status_filter) = '' OR n.state = sqlc.arg(status_filter))
    AND (
        sqlc.arg(after_id) = ''
        OR (sqlc.arg(after_null) = 0 AND (
            n.updated_at IS NULL
            OR n.updated_at < sqlc.arg(after_updated)
            OR (n.updated_at = sqlc.arg(after_updated) AND n.id > sqlc.arg(after_id))
        ))
        OR (sqlc.arg(after_null) = 1 AND n.updated_at IS NULL AND n.id > sqlc.arg(after_id))
    )
ORDER BY n.updated_at DESC, n.id ASC
LIMIT sqlc.arg(page_size);

-- name: PageLinkedNoteCandidates :many
WITH linked AS (
    SELECT l.linked_note_id AS id FROM note_links l INDEXED BY note_links_by_person
    WHERE sqlc.arg(target_kind) = 'person' AND l.project_id = sqlc.arg(project_id) AND l.person_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_family
    WHERE sqlc.arg(target_kind) = 'family' AND l.project_id = sqlc.arg(project_id) AND l.family_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_episode
    WHERE sqlc.arg(target_kind) = 'episode' AND l.project_id = sqlc.arg(project_id) AND l.episode_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_event
    WHERE sqlc.arg(target_kind) = 'event' AND l.project_id = sqlc.arg(project_id) AND l.event_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_place
    WHERE sqlc.arg(target_kind) = 'place' AND l.project_id = sqlc.arg(project_id) AND l.place_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_source
    WHERE sqlc.arg(target_kind) = 'source' AND l.project_id = sqlc.arg(project_id) AND l.source_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_citation
    WHERE sqlc.arg(target_kind) = 'citation' AND l.project_id = sqlc.arg(project_id) AND l.citation_id = sqlc.arg(target_id)
    UNION ALL SELECT l.linked_note_id FROM note_links l INDEXED BY note_links_by_assertion
    WHERE sqlc.arg(target_kind) = 'assertion' AND l.project_id = sqlc.arg(project_id) AND l.assertion_id = sqlc.arg(target_id)
)
SELECT n.id, n.title, n.state, n.created_at, n.updated_at, n.legacy_date
FROM linked l
CROSS JOIN notes n ON n.project_id = sqlc.arg(project_id) AND n.id = l.id
WHERE (sqlc.arg(status_filter) = '' OR n.state = sqlc.arg(status_filter))
    AND (
        sqlc.arg(after_id) = ''
        OR (sqlc.arg(after_null) = 0 AND (
            n.updated_at IS NULL
            OR n.updated_at < sqlc.arg(after_updated)
            OR (n.updated_at = sqlc.arg(after_updated) AND n.id > sqlc.arg(after_id))
        ))
        OR (sqlc.arg(after_null) = 1 AND n.updated_at IS NULL AND n.id > sqlc.arg(after_id))
    )
ORDER BY n.updated_at DESC, n.id ASC
LIMIT sqlc.arg(page_size);

-- name: NoteRecord :one
SELECT * FROM notes WHERE project_id = ? AND id = ?;

-- name: ListNoteLinks :many
SELECT CAST(coalesce(
    'person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id,
    'place:' || place_id, 'source:' || source_id, 'citation:' || citation_id, 'assertion:' || assertion_id
) AS TEXT) AS target_key
FROM note_links
WHERE project_id = sqlc.arg(project_id) AND linked_note_id = sqlc.arg(note_id)
ORDER BY coalesce(
    'person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id,
    'place:' || place_id, 'source:' || source_id, 'citation:' || citation_id, 'assertion:' || assertion_id
);

-- name: InsertNote :exec
INSERT INTO notes (project_id, id, title, body, state, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: ReplaceNote :exec
UPDATE notes SET title = ?, body = ?, state = ?, updated_at = ?
WHERE project_id = ? AND id = ?;

-- name: InsertNoteLink :exec
INSERT INTO note_links (project_id, id, linked_note_id, person_id, family_id, episode_id, event_id, place_id, source_id, citation_id, assertion_id)
VALUES (sqlc.arg(project_id), sqlc.arg(id), sqlc.arg(note_id),
    CASE WHEN sqlc.arg(target_kind) = 'person' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'family' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'episode' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'event' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'place' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'source' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'citation' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'assertion' THEN sqlc.arg(target_id) END);

-- name: ClearNoteLinks :exec
DELETE FROM note_links WHERE project_id = ? AND linked_note_id = ?;

-- name: NoteDependencies :many
SELECT 'external_identifier' AS kind, e.id
FROM external_identifiers e
WHERE e.project_id = sqlc.arg(project_id) AND e.note_id = sqlc.arg(note_id)
ORDER BY e.id
LIMIT 51;

-- name: RemoveNote :exec
DELETE FROM notes WHERE project_id = ? AND id = ?;
