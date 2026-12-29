-- name: ListFamilies :many
SELECT f.id, f.label
FROM families f
WHERE f.project_id = sqlc.arg(project_id) AND f.id > sqlc.arg(after_id)
ORDER BY f.id
LIMIT sqlc.arg(page_size);

-- name: ListFamilyMembers :many
SELECT q.person_id, q.category, a.id AS assertion_id, a.date_id
FROM assertions a
JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
WHERE a.project_id = sqlc.arg(project_id) AND a.family_value_id = sqlc.arg(family_id)
    AND a.kind = 'membership' AND a.is_preferred = 1 AND a.flag_value = 1
ORDER BY q.category, q.person_id, a.id;

-- name: ListPartnershipEpisodes :many
SELECT ep.id, ep.label, a.id AS assertion_id, a.person_value_id, a.second_person_id
FROM partnership_episodes ep
LEFT JOIN questions q ON q.project_id = ep.project_id AND q.episode_id = ep.id AND q.kind = 'partners'
LEFT JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id = sqlc.arg(family_id)
ORDER BY ep.id;

-- name: ListParents :many
SELECT e.assertion_id, e.parent_id, e.kind
FROM preferred_parent_edges e
WHERE e.project_id = sqlc.arg(project_id) AND e.child_id = sqlc.arg(person_id)
ORDER BY e.kind, e.parent_id;

-- name: ListChildren :many
SELECT e.assertion_id, e.child_id, e.kind
FROM preferred_parent_edges e
WHERE e.project_id = sqlc.arg(project_id) AND e.parent_id = sqlc.arg(person_id)
ORDER BY e.child_id, e.kind;

-- name: ListBiologicalSiblings :many
WITH shared AS (
    SELECT other.child_id, count(*) AS shared_parents
    FROM preferred_parent_edges own
    JOIN preferred_parent_edges other ON other.project_id = own.project_id AND other.parent_id = own.parent_id
        AND other.kind = 'biological' AND other.child_id <> own.child_id
    WHERE own.project_id = sqlc.arg(project_id) AND own.child_id = sqlc.arg(person_id)
        AND own.kind = 'biological'
    GROUP BY other.child_id
)
SELECT s.child_id, s.shared_parents,
    CAST(CASE
        WHEN (
            SELECT count(*) FROM preferred_parent_edges e
            WHERE e.project_id = sqlc.arg(project_id) AND e.child_id = sqlc.arg(person_id) AND e.kind = 'biological'
        ) = 2 AND (
            SELECT count(*) FROM preferred_parent_edges e
            WHERE e.project_id = sqlc.arg(project_id) AND e.child_id = s.child_id AND e.kind = 'biological'
        ) = 2 AND (
            SELECT count(*) FROM questions q
            JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
            WHERE q.project_id = sqlc.arg(project_id) AND q.person_id IN (sqlc.arg(person_id), s.child_id)
                AND q.kind = 'bio_coverage' AND a.flag_value = 1
        ) = 2
        THEN CASE s.shared_parents WHEN 2 THEN 'full' ELSE 'half' END
        ELSE 'shared_parent'
    END AS TEXT) AS relationship
FROM shared s
ORDER BY s.child_id;
