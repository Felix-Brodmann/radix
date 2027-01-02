-- name: ListPersons :many
-- A stable UUID cursor. An empty cursor starts the list.
SELECT p.id, a.name_full
FROM persons p
LEFT JOIN assertions a ON a.project_id = p.project_id
    AND a.subject_person_id = p.id AND a.is_display_name = 1
WHERE p.project_id = sqlc.arg(project_id) AND p.id > sqlc.arg(after_id)
ORDER BY p.id
LIMIT sqlc.arg(page_size);

-- name: SearchPersons :many
-- Go supplies a normalized prefix and its exclusive binary successor.
SELECT DISTINCT p.id, display_name.name_full
FROM assertions a
JOIN persons p ON p.project_id = a.project_id AND p.id = a.subject_person_id
LEFT JOIN assertions display_name ON display_name.project_id = p.project_id
    AND display_name.subject_person_id = p.id AND display_name.is_display_name = 1
WHERE a.project_id = sqlc.arg(project_id) AND a.kind = 'name' AND a.state = 'active'
    AND a.search_key >= sqlc.arg(prefix_start) AND a.search_key < sqlc.arg(prefix_end)
ORDER BY p.id
LIMIT sqlc.arg(page_size);

-- name: PreferredLifeFacts :many
SELECT f.id, f.kind, f.occurred, f.date_assertion_id, f.date_id, f.date_text,
       f.lower_day, f.upper_day, f.place_assertion_id, f.place_id, f.place_text
FROM event_facts f
WHERE f.project_id = sqlc.arg(project_id) AND f.person_id = sqlc.arg(person_id)
    AND f.kind IN ('birth', 'death') AND (f.occurred IS NULL OR f.occurred = 1)
ORDER BY f.kind;

-- name: ListQuestionAssertions :many
SELECT a.*
FROM assertions a
WHERE a.project_id = sqlc.arg(project_id) AND a.question_id = sqlc.arg(question_id)
ORDER BY a.is_preferred DESC, a.id;

-- name: ResolvePerson :one
SELECT p.id
FROM persons p
WHERE p.project_id = sqlc.arg(project_id) AND p.id = sqlc.arg(person_id)
UNION ALL
SELECT r.target_person_id
FROM person_redirects r
WHERE r.project_id = sqlc.arg(project_id) AND r.old_person_id = sqlc.arg(person_id);

-- name: ResolvePersonPortrait :one
-- Primary person portrait selection (S-04) with deterministic lowest-UUID image fallback (F-06).
SELECT m.id
FROM media_links l
JOIN media m ON m.project_id = l.project_id AND m.id = l.linked_media_id
WHERE l.project_id = sqlc.arg(project_id) AND l.person_id = sqlc.arg(person_id)
    AND m.state = 'available'
    AND m.mime_type IN ('image/jpeg', 'image/png', 'image/webp', 'image/tiff')
ORDER BY l.is_primary DESC, m.id
LIMIT 1;
