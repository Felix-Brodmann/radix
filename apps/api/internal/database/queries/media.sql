-- name: PageMedia :many
SELECT m.*
FROM media m
WHERE m.project_id = sqlc.arg(project_id)
  AND m.state IN ('available', 'missing')
  AND m.id > sqlc.arg(after_id)
ORDER BY m.id
LIMIT sqlc.arg(page_size);

-- name: PageLinkedMedia :many
WITH linked AS (
    SELECT DISTINCT l.linked_media_id AS id FROM media_links l INDEXED BY media_links_by_person
    WHERE sqlc.arg(target_kind) = 'person' AND l.project_id = sqlc.arg(project_id) AND l.person_id = sqlc.arg(target_id)
    UNION ALL
    SELECT DISTINCT l.linked_media_id FROM media_links l INDEXED BY media_links_by_family
    WHERE sqlc.arg(target_kind) = 'family' AND l.project_id = sqlc.arg(project_id) AND l.family_id = sqlc.arg(target_id)
    UNION ALL
    SELECT DISTINCT l.linked_media_id FROM media_links l INDEXED BY media_links_by_event
    WHERE sqlc.arg(target_kind) = 'event' AND l.project_id = sqlc.arg(project_id) AND l.event_id = sqlc.arg(target_id)
    UNION ALL
    SELECT DISTINCT l.linked_media_id FROM media_links l INDEXED BY media_links_by_source
    WHERE sqlc.arg(target_kind) = 'source' AND l.project_id = sqlc.arg(project_id) AND l.source_id = sqlc.arg(target_id)
    UNION ALL
    SELECT DISTINCT l.linked_media_id FROM media_links l INDEXED BY media_links_by_citation
    WHERE sqlc.arg(target_kind) = 'citation' AND l.project_id = sqlc.arg(project_id) AND l.citation_id = sqlc.arg(target_id)
)
SELECT m.*
FROM linked l
CROSS JOIN media m ON m.project_id = sqlc.arg(project_id) AND m.id = l.id
WHERE m.state IN ('available', 'missing')
  AND m.id > sqlc.arg(after_id)
ORDER BY m.id
LIMIT sqlc.arg(page_size);

-- name: MediaRecord :one
SELECT * FROM media
WHERE project_id = ? AND id = ? AND state IN ('available', 'missing');

-- name: MediaLinkCount :one
SELECT count(*) FROM media_links
WHERE project_id = ? AND linked_media_id = ?;

-- name: InsertMedia :exec
INSERT INTO media (
    project_id, id, original_filename, title, mime_type, byte_size,
    checksum, rights_note, storage_path, state, origin,
    width, height, page_count, verified_at, supersedes_media_id, created_at
) VALUES (
    ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?
);

-- name: ReplaceMediaMetadata :exec
UPDATE media
SET title = ?, rights_note = ?
WHERE project_id = ? AND id = ?;

-- name: RemoveMedia :exec
DELETE FROM media
WHERE project_id = ? AND id = ?;

-- name: MediaDependencies :many
WITH blockers AS (
    SELECT
        CASE WHEN l.person_id IS NOT NULL THEN 'person'
             WHEN l.family_id IS NOT NULL THEN 'family'
             WHEN l.event_id IS NOT NULL THEN 'event'
             WHEN l.source_id IS NOT NULL THEN 'source'
             ELSE 'citation' END AS kind,
        CAST(coalesce(l.person_id, l.family_id, l.event_id, l.source_id, l.citation_id) AS TEXT) AS id
    FROM media_links l
    WHERE l.project_id = sqlc.arg(project_id) AND l.linked_media_id = sqlc.arg(media_id)
    UNION SELECT 'external_identifier', x.id
    FROM external_identifiers x
    WHERE x.project_id = sqlc.arg(project_id) AND x.media_id = sqlc.arg(media_id)
    UNION SELECT 'media', m.id
    FROM media m
    WHERE m.project_id = sqlc.arg(project_id) AND m.supersedes_media_id = sqlc.arg(media_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: PageMediaLinks :many
SELECT
    CAST(coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id) AS TEXT) AS target_key,
    segment,
    label,
    page_start,
    page_end,
    is_primary
FROM media_links
WHERE project_id = sqlc.arg(project_id)
  AND linked_media_id = sqlc.arg(media_id)
  AND (
      coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id) > sqlc.arg(after_target)
      OR (
          coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id) = sqlc.arg(after_target)
          AND segment > sqlc.arg(after_segment)
      )
  )
ORDER BY
    coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id),
    segment
LIMIT sqlc.arg(page_size);

-- name: ClearPersonPrimaryPortrait :exec
UPDATE media_links
SET is_primary = 0
WHERE project_id = ? AND person_id = ? AND is_primary = 1;

-- name: UpsertMediaLink :exec
INSERT INTO media_links (
    project_id, id, linked_media_id, segment, label, page_start, page_end, is_primary,
    person_id, family_id, event_id, source_id, citation_id
) VALUES (
    sqlc.arg(project_id), sqlc.arg(id), sqlc.arg(media_id), sqlc.arg(segment),
    sqlc.narg(label), sqlc.narg(page_start), sqlc.narg(page_end), sqlc.arg(is_primary),
    CASE WHEN sqlc.arg(target_kind) = 'person' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'family' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'event' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'source' THEN sqlc.arg(target_id) END,
    CASE WHEN sqlc.arg(target_kind) = 'citation' THEN sqlc.arg(target_id) END
)
ON CONFLICT (
    project_id,
    linked_media_id,
    coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id),
    segment
) DO UPDATE SET
    label = excluded.label,
    page_start = excluded.page_start,
    page_end = excluded.page_end,
    is_primary = excluded.is_primary;

-- name: RemoveMediaLink :execrows
DELETE FROM media_links
WHERE project_id = sqlc.arg(project_id)
  AND linked_media_id = sqlc.arg(media_id)
  AND coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id) = sqlc.arg(target_key)
  AND segment = sqlc.arg(segment);

-- name: InsertFileJournal :exec
INSERT INTO file_journal (
    id, project_id, op, scope, object_key, media_id, operation_id,
    expected_sha256, expected_bytes, state, attempts, last_error, lease_until, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: MarkFileJournalDone :exec
UPDATE file_journal
SET state = 'done', last_error = NULL, lease_until = NULL, updated_at = ?
WHERE id = ?;

-- name: MarkFileJournalState :exec
UPDATE file_journal
SET state = ?, attempts = attempts + ?, last_error = ?, lease_until = ?, updated_at = ?
WHERE id = ?;

-- name: ListPendingFileJournal :many
SELECT * FROM file_journal
WHERE state IN ('writing', 'cleanup_pending', 'delete_pending')
  AND (
      sqlc.arg(after_id) = ''
      OR created_at > sqlc.arg(after_created_at)
      OR (created_at = sqlc.arg(after_created_at) AND id > sqlc.arg(after_id))
  )
ORDER BY created_at ASC, id ASC
LIMIT sqlc.arg(page_size);

-- name: ListProjectPendingDeletes :many
SELECT * FROM file_journal
WHERE project_id = ? AND state = 'delete_pending'
ORDER BY created_at ASC, id ASC;

-- name: GetFileJournal :one
SELECT * FROM file_journal
WHERE id = ?;

-- name: MediaExistsByStoragePath :one
SELECT EXISTS (SELECT 1 FROM media WHERE storage_path = ?);

-- name: ProjectExistsByID :one
SELECT EXISTS (SELECT 1 FROM projects WHERE id = ?);

-- name: MarkMediaState :exec
UPDATE media
SET state = ?, verified_at = ?
WHERE project_id = ? AND id = ?;

-- name: CountMedia :one
SELECT CAST(count(*) AS INTEGER) FROM media;

-- name: CountOpenFileJournal :one
SELECT CAST(count(*) AS INTEGER) FROM file_journal WHERE state <> 'done';

-- name: SampleAvailableMediaKeys :many
SELECT storage_path FROM (
    SELECT storage_path, id FROM media WHERE state = 'available' ORDER BY id ASC LIMIT 3
)
UNION
SELECT storage_path FROM (
    SELECT storage_path, id FROM media WHERE state = 'available' ORDER BY id DESC LIMIT 2
)
ORDER BY storage_path;
