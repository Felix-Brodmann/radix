-- name: CountSearchPersonNames :one
SELECT count(*) FROM (
    SELECT 1 FROM assertions a INDEXED BY assertions_name_search
    WHERE a.project_id = sqlc.arg(project_id) AND a.state = 'active' AND a.kind = 'name'
      AND a.search_key >= sqlc.arg(prefix) AND a.search_key < sqlc.arg(prefix_end)
      AND a.subject_person_id > sqlc.arg(after_id)
    LIMIT sqlc.arg(candidate_budget)
);

-- name: SearchPersonNames :many
WITH ranked AS (
    SELECT a.subject_person_id AS id, a.name_full AS matched_text,
        row_number() OVER (PARTITION BY a.subject_person_id ORDER BY
            a.search_key = sqlc.arg(prefix) DESC, a.is_display_name DESC, a.is_preferred DESC, a.id) AS rank
    FROM assertions a INDEXED BY assertions_name_search
    WHERE a.project_id = sqlc.arg(project_id) AND a.state = 'active' AND a.kind = 'name'
      AND a.search_key >= sqlc.arg(prefix) AND a.search_key < sqlc.arg(prefix_end)
      AND a.subject_person_id > sqlc.arg(after_id)
)
SELECT CAST(id AS TEXT) AS id, CAST(matched_text AS TEXT) AS matched_text
FROM ranked WHERE rank = 1 ORDER BY id LIMIT sqlc.arg(page_size);

-- name: CountSearchPlaceNames :one
SELECT count(*) FROM (
    SELECT 1 FROM place_names n INDEXED BY place_names_search
    WHERE n.project_id = sqlc.arg(project_id) AND n.search_key >= sqlc.arg(prefix)
      AND n.search_key < sqlc.arg(prefix_end) AND n.place_id > sqlc.arg(after_id)
    LIMIT sqlc.arg(candidate_budget)
);

-- name: SearchPlaceNames :many
WITH ranked AS (
    SELECT n.place_id AS id, n.name AS matched_text, row_number() OVER (PARTITION BY n.place_id
        ORDER BY n.search_key = sqlc.arg(prefix) DESC, n.is_display DESC, n.id) AS rank
    FROM place_names n INDEXED BY place_names_search
    WHERE n.project_id = sqlc.arg(project_id) AND n.search_key >= sqlc.arg(prefix)
      AND n.search_key < sqlc.arg(prefix_end) AND n.place_id > sqlc.arg(after_id)
)
SELECT CAST(id AS TEXT) AS id, CAST(matched_text AS TEXT) AS matched_text
FROM ranked WHERE rank = 1 ORDER BY id LIMIT sqlc.arg(page_size);

-- name: SearchTitleCandidates :many
SELECT f.id, COALESCE(f.label, '') AS matched_text FROM families f
WHERE sqlc.arg(kind) = 'family' AND f.project_id = sqlc.arg(project_id) AND f.id > sqlc.arg(after_id)
UNION ALL
SELECT s.id, s.title AS matched_text FROM sources s
WHERE sqlc.arg(kind) = 'source' AND s.project_id = sqlc.arg(project_id) AND s.id > sqlc.arg(after_id)
UNION ALL
SELECT n.id, n.title AS matched_text FROM notes n
WHERE sqlc.arg(kind) = 'note' AND n.project_id = sqlc.arg(project_id) AND n.id > sqlc.arg(after_id)
UNION ALL
SELECT e.id, COALESCE(e.title, '') AS matched_text FROM events e
WHERE sqlc.arg(kind) = 'event' AND e.project_id = sqlc.arg(project_id) AND e.id > sqlc.arg(after_id)
ORDER BY id LIMIT sqlc.arg(page_size);

-- name: SearchPlacesByIDs :many
SELECT * FROM places WHERE project_id = sqlc.arg(project_id) AND id IN (SELECT value FROM json_each(sqlc.arg(ids)));

-- name: SearchNotesByIDs :many
SELECT id, title, state, created_at, updated_at, legacy_date FROM notes
WHERE project_id = sqlc.arg(project_id) AND id IN (SELECT value FROM json_each(sqlc.arg(ids)));

-- name: SearchEventsByIDs :many
SELECT e.id, e.kind, e.title, e.person_id, e.family_id, e.episode_id, f.occurred,
       f.date_id, f.date_assertion_id, f.place_assertion_id, CAST(0 AS INTEGER) AS total,
       CAST(COALESCE((SELECT a.id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = e.project_id AND q.event_id = e.id AND q.kind = 'occurrence' AND a.is_preferred = 1), '') AS TEXT) AS occurrence_assertion_id
FROM events e JOIN event_facts f ON f.project_id = e.project_id AND f.id = e.id
WHERE e.project_id = sqlc.arg(project_id) AND e.id IN (SELECT value FROM json_each(sqlc.arg(ids)));
