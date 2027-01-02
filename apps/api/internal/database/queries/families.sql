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

-- name: PageBiologicalSiblings :many
WITH shared AS (
    SELECT other.child_id, count(*) AS shared_parents
    FROM preferred_parent_edges own
    JOIN preferred_parent_edges other ON other.project_id = own.project_id AND other.parent_id = own.parent_id
        AND other.kind = 'biological' AND other.child_id <> own.child_id
    WHERE own.project_id = sqlc.arg(project_id) AND own.child_id = sqlc.arg(person_id)
        AND own.kind = 'biological'
    AND other.child_id > sqlc.arg(after_id)
    GROUP BY other.child_id
    ORDER BY other.child_id LIMIT sqlc.arg(page_size)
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

-- name: PageFamilyIDs :many
SELECT f.id, COALESCE(f.label, '') AS label,
    CAST(sqlc.arg(prefix) <> '' AND (
        EXISTS (
            SELECT 1 FROM assertions a
            JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
            JOIN questions nq ON nq.project_id = q.project_id AND nq.person_id = q.person_id AND nq.kind = 'name'
            CROSS JOIN assertions n ON n.project_id = nq.project_id AND n.question_id = nq.id
            WHERE a.project_id = f.project_id AND a.family_value_id = f.id AND a.kind = 'membership' AND a.is_preferred = 1 AND a.flag_value = 1
                AND n.kind = 'name' AND n.state = 'active' AND n.search_key >= sqlc.arg(prefix) AND n.search_key < sqlc.arg(prefix_end)
        ) OR EXISTS (
            SELECT 1 FROM partnership_episodes ep
            JOIN questions q ON q.project_id = ep.project_id AND q.episode_id = ep.id AND q.kind = 'partners'
            JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
            JOIN questions nq ON nq.project_id = a.project_id AND nq.person_id IN (a.person_value_id, a.second_person_id) AND nq.kind = 'name'
            CROSS JOIN assertions n ON n.project_id = nq.project_id AND n.question_id = nq.id
            WHERE ep.project_id = f.project_id AND ep.family_id = f.id
                AND n.kind = 'name' AND n.state = 'active' AND n.search_key >= sqlc.arg(prefix) AND n.search_key < sqlc.arg(prefix_end)
        )
    ) AS INTEGER) AS name_match
FROM families f
WHERE f.project_id = sqlc.arg(project_id) AND f.id > sqlc.arg(after_id)
    AND (sqlc.arg(marriage_status) = ''
        OR EXISTS (
            SELECT 1 FROM partnership_episodes ep WHERE ep.project_id = f.project_id AND ep.family_id = f.id
                AND COALESCE((SELECT CASE
        WHEN max(f.flag_value IS 1) = 1 THEN 'affirmed'
        WHEN max(f.flag_value IS NULL) = 1 THEN 'open'
        WHEN max(f.flag_value IS 0) = 1 THEN 'denied'
        ELSE 'open' END
    FROM events e
    LEFT JOIN questions q ON q.project_id = e.project_id AND q.event_id = e.id AND q.kind = 'occurrence'
    LEFT JOIN assertions f ON f.project_id = q.project_id AND f.question_id = q.id AND f.is_preferred = 1
    WHERE e.project_id = ep.project_id AND e.episode_id = ep.id AND e.kind = 'marriage'), 'open') = sqlc.arg(marriage_status)
        ) OR (sqlc.arg(marriage_status) = 'open' AND NOT EXISTS (
            SELECT 1 FROM partnership_episodes ep WHERE ep.project_id = f.project_id AND ep.family_id = f.id
        )))
ORDER BY f.id LIMIT sqlc.arg(page_size);

-- name: ReadFamilySummaries :many
SELECT f.id, COALESCE(f.label, '') AS label,
    (SELECT count(*) FROM partnership_episodes e WHERE e.project_id = f.project_id AND e.family_id = f.id) AS episode_count,
    (SELECT count(DISTINCT q.person_id) FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
     WHERE a.project_id = f.project_id AND a.family_value_id = f.id AND a.is_preferred = 1 AND a.flag_value = 1 AND q.category = 'adult') AS adult_count,
    (SELECT count(DISTINCT q.person_id) FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
     WHERE a.project_id = f.project_id AND a.family_value_id = f.id AND a.is_preferred = 1 AND a.flag_value = 1 AND q.category = 'child') AS child_count
FROM families f WHERE f.project_id = sqlc.arg(project_id) AND f.id IN (SELECT value FROM json_each(sqlc.arg(ids)))
ORDER BY f.id;

-- name: PagePersonFamilyIDs :many
WITH related AS (
    SELECT a.family_value_id AS id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = sqlc.arg(person_id) AND q.kind = 'membership' AND a.is_preferred = 1 AND a.flag_value = 1
    UNION
    SELECT e.family_id FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
    JOIN partnership_episodes e ON e.project_id = q.project_id AND e.id = q.episode_id
    WHERE a.project_id = sqlc.arg(project_id) AND a.person_value_id = sqlc.arg(person_id)
        AND a.kind = 'partners' AND a.is_preferred = 1
    UNION
    SELECT e.family_id FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
    JOIN partnership_episodes e ON e.project_id = q.project_id AND e.id = q.episode_id
    WHERE a.project_id = sqlc.arg(project_id) AND a.second_person_id = sqlc.arg(person_id)
        AND a.kind = 'partners' AND a.is_preferred = 1
    UNION
    SELECT pc.family_id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    JOIN parentage_family_context pc ON pc.project_id = a.project_id AND pc.assertion_id = a.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = sqlc.arg(person_id) AND q.kind = 'parentage' AND a.is_preferred = 1
    UNION
    SELECT pc.family_id FROM assertions a JOIN parentage_family_context pc ON pc.project_id = a.project_id AND pc.assertion_id = a.id
    WHERE a.project_id = sqlc.arg(project_id) AND a.person_value_id = sqlc.arg(person_id) AND a.kind = 'parentage' AND a.is_preferred = 1
)
SELECT f.id FROM related r JOIN families f ON f.project_id = sqlc.arg(project_id) AND f.id = r.id
WHERE f.id > sqlc.arg(after_id) ORDER BY f.id LIMIT sqlc.arg(page_size);

-- name: PageFamilyMemberships :many
SELECT a.id, a.question_id, q.person_id, q.category, a.flag_value, a.is_preferred, a.date_id
FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
WHERE a.project_id = sqlc.arg(project_id) AND a.family_value_id = sqlc.arg(family_id) AND a.kind = 'membership'
    AND (q.category, q.person_id, a.id) > (sqlc.arg(after_role), sqlc.arg(after_person), sqlc.arg(after_id)) AND ((sqlc.arg(alternatives) = 1 AND a.state = 'active') OR (a.is_preferred = 1 AND a.flag_value = 1))
ORDER BY q.category, q.person_id, a.id LIMIT sqlc.arg(page_size);

-- name: PageFamilyParentages :many
SELECT a.id, a.question_id, a.subject_person_id, a.subject_category, a.person_value_id, a.unknown_parent_text, a.is_preferred
FROM parentage_family_context c JOIN assertions a ON a.project_id = c.project_id AND a.id = c.assertion_id
WHERE c.project_id = sqlc.arg(project_id) AND c.family_id = sqlc.arg(family_id)
    AND c.assertion_id > sqlc.arg(after_id) AND ((sqlc.arg(alternatives) = 1 AND a.state = 'active') OR a.is_preferred = 1)
ORDER BY c.assertion_id LIMIT sqlc.arg(page_size);

-- name: PageFamilyEpisodes :many
SELECT ep.id, ep.family_id, ep.label, q.id AS question_id, a.id AS assertion_id, a.person_value_id, a.second_person_id,
    CAST(COALESCE((SELECT CASE
        WHEN max(f.flag_value IS 1) = 1 THEN 'affirmed'
        WHEN max(f.flag_value IS NULL) = 1 THEN 'open'
        WHEN max(f.flag_value IS 0) = 1 THEN 'denied'
        ELSE 'open' END
    FROM events e
    LEFT JOIN questions q ON q.project_id = e.project_id AND q.event_id = e.id AND q.kind = 'occurrence'
    LEFT JOIN assertions f ON f.project_id = q.project_id AND f.question_id = q.id AND f.is_preferred = 1
    WHERE e.project_id = ep.project_id AND e.episode_id = ep.id AND e.kind = 'marriage'), 'open') AS TEXT) AS marriage_status
FROM partnership_episodes ep
LEFT JOIN questions q ON q.project_id = ep.project_id AND q.episode_id = ep.id AND q.kind = 'partners'
LEFT JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id = sqlc.arg(family_id) AND ep.id > sqlc.arg(after_id)
    AND (sqlc.arg(episode_id) = '' OR ep.id = sqlc.arg(episode_id))
ORDER BY ep.id LIMIT sqlc.arg(page_size);

-- name: FamilyDetailCounts :one
SELECT (
    SELECT count(*) FROM (
        SELECT direct.id FROM events direct WHERE direct.project_id = sqlc.arg(project_id) AND direct.family_id = sqlc.arg(family_id)
        UNION ALL
        SELECT e.id FROM partnership_episodes ep JOIN events e ON e.project_id = ep.project_id AND e.episode_id = ep.id
        WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id = sqlc.arg(family_id)
    )
) AS event_count,
(SELECT count(*) FROM parentage_family_context pc WHERE pc.project_id = sqlc.arg(project_id) AND pc.family_id = sqlc.arg(family_id)) AS context_count;

-- name: FamilyEventPreview :many
WITH related AS (
    SELECT direct.id FROM events direct WHERE direct.project_id = sqlc.arg(project_id) AND direct.family_id = sqlc.arg(family_id)
    UNION ALL
    SELECT e.id FROM partnership_episodes ep JOIN events e ON e.project_id = ep.project_id AND e.episode_id = ep.id
    WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id = sqlc.arg(family_id)
)
SELECT e.id, e.kind, e.title, e.person_id, e.family_id, e.episode_id, f.occurred,
       f.date_id, f.date_assertion_id, f.place_assertion_id, CAST(0 AS INTEGER) AS total,
       CAST(COALESCE((SELECT a.id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = e.project_id AND q.event_id = e.id AND q.kind = 'occurrence' AND a.is_preferred = 1), '') AS TEXT) AS occurrence_assertion_id
FROM related r JOIN events e ON e.id = r.id AND e.project_id = sqlc.arg(project_id)
JOIN event_facts f ON f.project_id = e.project_id AND f.id = e.id
WHERE f.occurred IS NOT 0
ORDER BY f.sort_day IS NULL, f.sort_day DESC, e.id LIMIT 5;
