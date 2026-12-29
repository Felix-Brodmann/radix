-- name: ListAssertionEvidence :many
SELECT e.citation_id, e.direction, e.quality, e.reason, e.excerpt_locator, e.transcription_id,
       c.locator, s.id AS source_id, s.title
FROM evidence e
JOIN citations c ON c.project_id = e.project_id AND c.id = e.citation_id
JOIN sources s ON s.project_id = c.project_id AND s.id = c.source_id
WHERE e.project_id = sqlc.arg(project_id) AND e.assertion_id = sqlc.arg(assertion_id)
ORDER BY e.citation_id;

-- name: ListEventReports :many
SELECT r.id, r.citation_id, r.locator, r.label, r.transcription_id, m.question_id, m.assertion_id,
       a.kind, a.is_preferred, e.direction
FROM report_groups r
LEFT JOIN report_members m ON m.project_id = r.project_id AND m.report_id = r.id
LEFT JOIN assertions a ON a.project_id = m.project_id AND a.id = m.assertion_id
LEFT JOIN evidence e ON e.project_id = m.project_id AND e.assertion_id = m.assertion_id AND e.citation_id = m.citation_id
WHERE r.project_id = sqlc.arg(project_id) AND r.event_id = sqlc.arg(event_id)
ORDER BY r.id, m.question_id;

-- name: ListPersonTimeline :many
WITH relevant AS (
    SELECT e.id FROM events e
    WHERE e.project_id = sqlc.arg(project_id) AND e.person_id = sqlc.arg(person_id)
    UNION
    SELECT q.event_id
    FROM assertions a
    JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
    WHERE a.project_id = sqlc.arg(project_id) AND a.person_value_id = sqlc.arg(person_id)
        AND a.kind = 'participant' AND a.is_preferred = 1
)
SELECT f.id, f.kind, f.title, f.occurred, f.date_id, f.date_text, f.sort_day, f.place_id, f.place_text
FROM relevant r
JOIN event_facts f ON f.project_id = sqlc.arg(project_id) AND f.id = r.id
WHERE f.occurred IS NULL OR f.occurred = 1
ORDER BY f.sort_day NULLS LAST, f.id
LIMIT sqlc.arg(page_size);

-- name: ListSources :many
SELECT s.id, s.title, s.kind, (
    SELECT count(*) FROM citations c WHERE c.project_id = s.project_id AND c.source_id = s.id
) AS citation_count
FROM sources s
WHERE s.project_id = sqlc.arg(project_id) AND (s.title, s.id) > (sqlc.arg(after_title), sqlc.arg(after_id))
ORDER BY s.title, s.id
LIMIT sqlc.arg(page_size);

-- name: ListResearchNotes :many
SELECT n.id, n.title, n.state, n.created_at, n.updated_at, n.legacy_date
FROM notes n
WHERE n.project_id = sqlc.arg(project_id)
ORDER BY n.updated_at DESC, n.id
LIMIT sqlc.arg(page_size);

-- name: ListPersonResearchNotes :many
SELECT n.id, n.title, n.state, n.created_at, n.updated_at, n.legacy_date
FROM note_links l
JOIN notes n ON n.project_id = l.project_id AND n.id = l.linked_note_id
WHERE l.project_id = sqlc.arg(project_id) AND l.person_id = sqlc.arg(person_id)
ORDER BY n.updated_at DESC, n.id
LIMIT sqlc.arg(page_size);

-- name: FindAuditByOperationId :one
-- Installation-wide replay lookup using partial unique index audit_by_operation_id (F-04).
SELECT a.project_id, a.id, a.revision, a.actor_user_id, a.action, a.reason, a.operation_id, a.affected_ids, a.change_json, a.created_at
FROM audit_log a
WHERE a.operation_id = sqlc.arg(operation_id);
