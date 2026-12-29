-- Recursive SQLite reads, exercised by the schema tests.
-- name: ListAncestors :many
-- The budget counts distinct (person, depth) states including the focus.
-- Request one extra state for truncation detection before reducing the result.
WITH RECURSIVE walk(person_id, depth) AS (
    SELECT p.id, CAST(0 AS INTEGER) FROM persons p
    WHERE p.project_id = sqlc.arg(project_id) AND p.id = sqlc.arg(person_id)
    UNION
    SELECT e.parent_id, w.depth + 1
    FROM walk w
    JOIN preferred_parent_edges e ON e.project_id = sqlc.arg(project_id) AND e.child_id = w.person_id
    WHERE w.depth < sqlc.arg(max_depth)
    ORDER BY 2, 1
    LIMIT sqlc.arg(state_budget)
)
SELECT CAST(w.person_id AS TEXT) AS person_id, CAST(w.depth AS INTEGER) AS depth
FROM walk w
ORDER BY w.depth, w.person_id;

-- name: ListDescendants :many
WITH RECURSIVE walk(person_id, depth) AS (
    SELECT p.id, CAST(0 AS INTEGER) FROM persons p
    WHERE p.project_id = sqlc.arg(project_id) AND p.id = sqlc.arg(person_id)
    UNION
    SELECT e.child_id, w.depth + 1
    FROM walk w
    JOIN preferred_parent_edges e ON e.project_id = sqlc.arg(project_id) AND e.parent_id = w.person_id
    WHERE w.depth < sqlc.arg(max_depth)
    ORDER BY 2, 1
    LIMIT sqlc.arg(state_budget)
)
SELECT CAST(w.person_id AS TEXT) AS person_id, CAST(w.depth AS INTEGER) AS depth
FROM walk w
ORDER BY w.depth, w.person_id;
