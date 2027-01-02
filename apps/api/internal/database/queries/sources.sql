-- name: PageSourceCandidates :many
SELECT s.id, s.title FROM sources s
WHERE s.project_id = sqlc.arg(project_id)
    AND (s.title, s.id) > (sqlc.arg(after_title), sqlc.arg(after_id))
    AND (sqlc.arg(kind_filter) = '' OR s.kind = sqlc.arg(kind_filter))
ORDER BY s.title, s.id LIMIT sqlc.arg(page_size);

-- name: SourceSummaries :many
SELECT s.id, s.title, s.kind, s.author,
    (SELECT count(*) FROM citations c WHERE c.project_id = s.project_id AND c.source_id = s.id) AS citation_count
FROM json_each(sqlc.arg(ids)) page CROSS JOIN sources s ON s.id = page.value
WHERE s.project_id = sqlc.arg(project_id)
ORDER BY s.title, s.id;

-- name: SourceRecord :one
SELECT * FROM sources WHERE project_id = ? AND id = ?;

-- name: SourceCounts :one
SELECT
    (SELECT count(*) FROM citations c WHERE c.project_id = sqlc.arg(project_id) AND c.source_id = sqlc.arg(source_id)) AS citation_count,
    (SELECT count(*) FROM holdings h WHERE h.project_id = sqlc.arg(project_id) AND h.source_id = sqlc.arg(source_id)) AS holding_count,
    (SELECT count(DISTINCT linked_media_id) FROM media_links m WHERE m.project_id = sqlc.arg(project_id) AND m.source_id = sqlc.arg(source_id)) AS media_count;

-- name: InsertSource :exec
INSERT INTO sources (project_id, id, title, kind, author, description, url, date_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ReplaceSource :exec
UPDATE sources SET title = ?, kind = ?, author = ?, description = ?, url = ?, date_id = ?
WHERE project_id = ? AND id = ?;

-- name: SourceDependencies :many
WITH blockers AS (
    SELECT 'citation' AS kind, c.id FROM (
        SELECT owned.id FROM citations owned WHERE owned.project_id = sqlc.arg(project_id) AND owned.source_id = sqlc.arg(source_id)
        ORDER BY owned.id LIMIT 51
    ) c
    UNION SELECT 'holding', h.id FROM holdings h WHERE h.project_id = sqlc.arg(project_id) AND h.source_id = sqlc.arg(source_id)
    UNION SELECT 'citation', c.context_citation_id FROM citation_context c WHERE c.project_id = sqlc.arg(project_id) AND c.source_id = sqlc.arg(source_id)
    UNION SELECT 'note', n.linked_note_id FROM note_links n WHERE n.project_id = sqlc.arg(project_id) AND n.source_id = sqlc.arg(source_id)
    UNION SELECT 'media', m.linked_media_id FROM media_links m WHERE m.project_id = sqlc.arg(project_id) AND m.source_id = sqlc.arg(source_id)
    UNION SELECT 'external_identifier', e.id FROM external_identifiers e WHERE e.project_id = sqlc.arg(project_id) AND e.source_id = sqlc.arg(source_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: RemoveSource :exec
DELETE FROM sources WHERE project_id = ? AND id = ?;

-- name: SourceHoldingExists :one
SELECT EXISTS (SELECT 1 FROM holdings WHERE project_id = ? AND source_id = ? AND id = ?);
