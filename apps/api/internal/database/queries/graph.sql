-- name: GraphParents :many
-- Keep the frontier outside the indexed lookup. LIMIT applies before any sort.
SELECT e.assertion_id, e.question_id, e.parent_id, e.child_id, e.kind
FROM json_each(sqlc.arg(ids)) AS frontier
CROSS JOIN preferred_parent_edges e ON e.project_id = sqlc.arg(project_id) AND e.child_id = frontier.value
LIMIT sqlc.arg(edge_budget);

-- name: GraphChildren :many
SELECT e.assertion_id, e.question_id, e.parent_id, e.child_id, e.kind
FROM json_each(sqlc.arg(ids)) AS frontier
CROSS JOIN preferred_parent_edges e ON e.project_id = sqlc.arg(project_id) AND e.parent_id = frontier.value
LIMIT sqlc.arg(edge_budget);

-- name: GraphPartners :many
-- The two indexed branches avoid scanning all project episodes or sorting a wide fan-out.
WITH related AS (
    SELECT a.id, a.question_id, a.person_value_id, a.second_person_id
    FROM json_each(sqlc.arg(ids)) AS frontier
    CROSS JOIN assertions a INDEXED BY assertions_person_value
      ON a.project_id = sqlc.arg(project_id) AND a.person_value_id = frontier.value AND a.kind = 'partners'
    WHERE a.is_preferred = 1 AND a.second_person_id IS NOT NULL
    UNION ALL
    SELECT a.id, a.question_id, a.person_value_id, a.second_person_id
    FROM json_each(sqlc.arg(ids)) AS frontier
    CROSS JOIN assertions a INDEXED BY assertions_second_partner
      ON a.project_id = sqlc.arg(project_id) AND a.second_person_id = frontier.value
    WHERE a.kind = 'partners' AND a.is_preferred = 1
    LIMIT sqlc.arg(edge_budget)
)
SELECT r.id AS assertion_id, e.id AS episode_id, e.family_id, r.person_value_id, r.second_person_id
FROM related r
CROSS JOIN questions q ON q.project_id = sqlc.arg(project_id) AND q.id = r.question_id
CROSS JOIN partnership_episodes e ON e.project_id = q.project_id AND e.id = q.episode_id;

-- name: GraphParentContexts :many
SELECT CAST(edge.value AS TEXT) AS assertion_id, CAST((SELECT json_group_array(family_id) FROM (
    SELECT pc.family_id FROM parentage_family_context pc
    WHERE pc.project_id = sqlc.arg(project_id) AND pc.assertion_id = edge.value
    ORDER BY pc.family_id LIMIT 21
)) AS TEXT) AS families
FROM json_each(sqlc.arg(ids)) AS edge;

-- name: GraphFamilyLabels :many
SELECT f.id, COALESCE(f.label, '') AS label FROM families f
WHERE f.project_id = sqlc.arg(project_id) AND f.id IN (SELECT value FROM json_each(sqlc.arg(ids)))
ORDER BY f.id;
