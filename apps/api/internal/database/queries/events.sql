-- name: InsertEvent :exec
INSERT INTO events (project_id, id, kind, person_id, family_id, episode_id, title, detail)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ReadEvent :one
SELECT * FROM events WHERE project_id = ? AND id = ?;

-- name: ReplaceEventMetadata :exec
UPDATE events SET title = ?, detail = ? WHERE project_id = ? AND id = ?;

-- name: RemoveEvent :exec
DELETE FROM events WHERE project_id = ? AND id = ?;

-- name: EventDependencies :many
WITH blockers AS (
    SELECT 'question' AS kind, q.id FROM questions q WHERE q.project_id = sqlc.arg(project_id) AND q.event_id = sqlc.arg(event_id)
    UNION SELECT 'report_group', g.id FROM report_groups g WHERE g.project_id = sqlc.arg(project_id) AND g.event_id = sqlc.arg(event_id)
    UNION SELECT 'citation', c.context_citation_id FROM citation_context c WHERE c.project_id = sqlc.arg(project_id) AND c.event_id = sqlc.arg(event_id)
    UNION SELECT 'note', n.linked_note_id FROM note_links n WHERE n.project_id = sqlc.arg(project_id) AND n.event_id = sqlc.arg(event_id)
    UNION SELECT 'media', m.linked_media_id FROM media_links m WHERE m.project_id = sqlc.arg(project_id) AND m.event_id = sqlc.arg(event_id)
    UNION SELECT 'external_identifier', x.id FROM external_identifiers x WHERE x.project_id = sqlc.arg(project_id) AND x.event_id = sqlc.arg(event_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: EventResearchCounts :one
WITH linked AS (
    SELECT c.context_citation_id AS id FROM citation_context c INDEXED BY citation_context_by_event WHERE c.project_id = sqlc.arg(project_id) AND c.event_id = sqlc.arg(event_id)
    UNION
    SELECT e.citation_id FROM questions q
    CROSS JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    CROSS JOIN evidence e ON e.project_id = a.project_id AND e.assertion_id = a.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.event_id = sqlc.arg(event_id)
    UNION
    SELECT g.citation_id FROM report_groups g INDEXED BY reports_by_event WHERE g.project_id = sqlc.arg(project_id) AND g.event_id = sqlc.arg(event_id)
)
SELECT (SELECT count(*) FROM questions q WHERE q.project_id = sqlc.arg(project_id) AND q.event_id = sqlc.arg(event_id)) AS question_count,
       (SELECT count(*) FROM report_groups g WHERE g.project_id = sqlc.arg(project_id) AND g.event_id = sqlc.arg(event_id)) AS report_group_count,
       (SELECT count(*) FROM linked) AS citation_count;

-- name: EventQuestions :many
SELECT q.*, a.id AS preferred_id,
       (SELECT count(*) FROM assertions aa WHERE aa.project_id = q.project_id AND aa.question_id = q.id) AS assertion_count
FROM questions q LEFT JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
WHERE q.project_id = sqlc.arg(project_id) AND q.event_id = sqlc.arg(event_id)
ORDER BY q.id LIMIT 10;

-- name: ReadEventProjection :one
SELECT f.id, f.kind, f.title, f.person_id, f.family_id, f.episode_id, f.occurred, f.date_id,
       f.date_assertion_id, f.place_assertion_id, CAST(0 AS INTEGER) AS total,
       CAST(COALESCE((SELECT a.id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = f.project_id AND q.event_id = f.id AND q.kind = 'occurrence' AND a.is_preferred = 1), '') AS TEXT) AS occurrence_assertion_id
FROM event_facts f WHERE f.project_id = ? AND f.id = ?;

-- name: PageEvents :many
WITH related AS (
    SELECT e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND sqlc.arg(subject_kind) = ''
        AND sqlc.arg(event_kind) = ''
    UNION ALL
    SELECT e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND sqlc.arg(subject_kind) = ''
        AND e.kind = sqlc.arg(event_kind)
    UNION ALL
    SELECT e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND sqlc.arg(subject_kind) = 'person' AND e.person_id = sqlc.narg(subject_id)
        AND (sqlc.arg(event_kind) = '' OR e.kind = sqlc.arg(event_kind))
    UNION ALL
    SELECT e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND sqlc.arg(subject_kind) = 'family' AND e.family_id = sqlc.narg(subject_id)
        AND (sqlc.arg(event_kind) = '' OR e.kind = sqlc.arg(event_kind))
    UNION ALL
    SELECT e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND sqlc.arg(subject_kind) = 'episode' AND e.episode_id = sqlc.narg(subject_id)
        AND (sqlc.arg(event_kind) = '' OR e.kind = sqlc.arg(event_kind))
),
-- Select the page on narrow sort fields before projecting place and origins.
page AS MATERIALIZED (
    SELECT r.id, d.sort_day
    FROM related r
    LEFT JOIN questions qo ON qo.project_id = sqlc.arg(project_id) AND qo.event_id = r.id AND qo.kind = 'occurrence'
    LEFT JOIN assertions occurs ON occurs.project_id = qo.project_id AND occurs.question_id = qo.id AND occurs.is_preferred = 1
    LEFT JOIN questions qd ON qd.project_id = sqlc.arg(project_id) AND qd.event_id = r.id AND qd.kind = 'event_date'
    LEFT JOIN assertions ad ON ad.project_id = qd.project_id AND ad.question_id = qd.id AND ad.is_preferred = 1
    LEFT JOIN historical_dates d ON d.project_id = ad.project_id AND d.id = ad.date_id
    WHERE (sqlc.arg(include_denied) = 1 OR occurs.flag_value IS NOT 0)
      AND (sqlc.arg(after_id) = '' OR (d.sort_day IS NULL, COALESCE(d.sort_day, 0), r.id) >
            (sqlc.arg(after_null), sqlc.arg(after_day), sqlc.arg(after_id)))
    ORDER BY d.sort_day IS NULL, COALESCE(d.sort_day, 0), r.id LIMIT sqlc.arg(page_size)
)
SELECT f.id, f.kind, f.title, f.person_id, f.family_id, f.episode_id, f.occurred, f.date_id,
       f.date_assertion_id, f.place_assertion_id, CAST(0 AS INTEGER) AS total,
       CAST(COALESCE((SELECT a.id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = f.project_id AND q.event_id = f.id AND q.kind = 'occurrence' AND a.is_preferred = 1), '') AS TEXT) AS occurrence_assertion_id
FROM page p JOIN event_facts f ON f.project_id = sqlc.arg(project_id) AND f.id = p.id
ORDER BY p.sort_day IS NULL, COALESCE(p.sort_day, 0), p.id;

-- name: PagePersonTimeline :many
WITH related AS (
    SELECT e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND e.person_id = sqlc.arg(person_id)
    UNION
    SELECT q.event_id FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
    WHERE a.project_id = sqlc.arg(project_id) AND a.person_value_id = sqlc.arg(person_id)
      AND a.kind = 'participant' AND a.is_preferred = 1
)
SELECT f.id, f.kind, f.title, f.person_id, f.family_id, f.episode_id, f.occurred, f.date_id,
       f.date_assertion_id, f.place_assertion_id, CAST(0 AS INTEGER) AS total,
       CAST(COALESCE((SELECT a.id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = f.project_id AND q.event_id = f.id AND q.kind = 'occurrence' AND a.is_preferred = 1), '') AS TEXT) AS occurrence_assertion_id
FROM related r JOIN event_facts f ON f.project_id = sqlc.arg(project_id) AND f.id = r.id
WHERE (sqlc.arg(include_denied) = 1 OR f.occurred IS NOT 0)
  AND (sqlc.arg(after_id) = '' OR (f.sort_day IS NULL, COALESCE(f.sort_day, 0), f.id) >
        (sqlc.arg(after_null), sqlc.arg(after_day), sqlc.arg(after_id)))
ORDER BY f.sort_day IS NULL, COALESCE(f.sort_day, 0), f.id LIMIT sqlc.arg(page_size);
