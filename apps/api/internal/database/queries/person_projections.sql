-- name: PageResearchQuestions :many
SELECT q.*,
    CAST(COALESCE((SELECT a.id FROM assertions a WHERE a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1), '') AS TEXT) AS preferred_id,
    (SELECT count(*) FROM assertions a WHERE a.project_id = q.project_id AND a.question_id = q.id) AS assertion_count
FROM questions q
WHERE q.project_id = sqlc.arg(project_id)
    AND ((sqlc.arg(subject_kind) = 'person' AND q.person_id = sqlc.arg(subject_id))
      OR (sqlc.arg(subject_kind) = 'event' AND q.event_id = sqlc.arg(subject_id))
      OR (sqlc.arg(subject_kind) = 'episode' AND q.episode_id = sqlc.arg(subject_id)))
    AND (sqlc.arg(filter_kind) = '' OR q.kind = sqlc.arg(filter_kind)) AND q.id > sqlc.arg(after_id)
ORDER BY q.id LIMIT sqlc.arg(page_size);

-- name: PageResearchAssertions :many
SELECT a.*
FROM assertions a
WHERE a.project_id = sqlc.arg(project_id) AND a.question_id = sqlc.arg(question_id)
    AND (sqlc.arg(include_withdrawn) = 1 OR a.state = 'active')
    AND (a.is_preferred < sqlc.arg(after_preferred)
      OR (a.is_preferred = sqlc.arg(after_preferred) AND a.id > sqlc.arg(after_id)))
ORDER BY a.is_preferred DESC, a.id LIMIT sqlc.arg(page_size);

-- name: AssertionEvidenceCounts :many
SELECT e.assertion_id, count(*) AS evidence_count
FROM evidence e
WHERE e.project_id = sqlc.arg(project_id)
    AND e.assertion_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
GROUP BY e.assertion_id;

-- name: ResearchDatesByID :many
SELECT * FROM historical_dates
WHERE project_id = sqlc.arg(project_id) AND id IN (SELECT value FROM json_each(sqlc.arg(ids)));

-- name: PagePersonIdentities :many
WITH eligible AS NOT MATERIALIZED (
    SELECT p.id FROM persons p
    WHERE p.project_id = sqlc.arg(project_id)
      AND (sqlc.arg(prefix_start) = '' OR p.id IN (
          SELECT a.subject_person_id FROM assertions a
          WHERE a.project_id = sqlc.arg(project_id) AND a.state = 'active' AND a.kind = 'name'
            AND a.search_key >= sqlc.arg(prefix_start) AND a.search_key < sqlc.arg(prefix_end)))
      AND (sqlc.arg(birth_place) = '' OR p.id IN (
          SELECT e.person_id FROM assertions a INDEXED BY assertions_by_place
          CROSS JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
          CROSS JOIN events e ON e.project_id = q.project_id AND e.id = q.event_id
          WHERE a.project_id = sqlc.arg(project_id) AND a.place_id = sqlc.arg(birth_place)
            AND a.kind = 'event_place' AND a.is_preferred = 1 AND e.kind = 'birth'
            AND NOT EXISTS (
                SELECT 1 FROM questions qo JOIN assertions o ON o.project_id = qo.project_id AND o.question_id = qo.id
                WHERE qo.project_id = e.project_id AND qo.event_id = e.id AND qo.kind = 'occurrence'
                  AND o.is_preferred = 1 AND o.flag_value = 0)))
      AND (sqlc.arg(missing_date) = -1 OR sqlc.arg(missing_date) = NOT EXISTS (
          SELECT 1 FROM events e
          CROSS JOIN questions qd ON qd.project_id = e.project_id AND qd.event_id = e.id AND qd.kind = 'event_date'
          CROSS JOIN assertions a ON a.project_id = qd.project_id AND a.question_id = qd.id AND a.is_preferred = 1
          CROSS JOIN historical_dates d ON d.project_id = a.project_id AND d.id = a.date_id
          WHERE e.project_id = p.project_id AND e.person_id = p.id AND e.kind = 'birth' AND d.form <> 'unknown'
            AND NOT EXISTS (
                SELECT 1 FROM questions qo JOIN assertions o ON o.project_id = qo.project_id AND o.question_id = qo.id
                WHERE qo.project_id = e.project_id AND qo.event_id = e.id AND qo.kind = 'occurrence'
                  AND o.is_preferred = 1 AND o.flag_value = 0)))
), named AS MATERIALIZED (
    SELECT CAST(a.subject_person_id AS TEXT) AS id, CAST(a.search_key AS TEXT) AS sort_key, a.id AS name_id,
           CAST(a.name_full AS TEXT) AS name_full, a.is_display_name AS selected
    FROM assertions a INDEXED BY assertions_name_search
    WHERE a.project_id = sqlc.arg(project_id) AND a.kind = 'name' AND a.state = 'active'
      AND CAST(sqlc.arg(after_unnamed) AS INTEGER) < 1
      AND (a.search_key, a.subject_person_id) > (sqlc.arg(after_name), sqlc.arg(after_id))
      AND (sqlc.arg(prefix_start) = '' AND sqlc.arg(birth_place) = '' AND sqlc.arg(missing_date) = -1
        OR a.subject_person_id IN (SELECT eligible.id FROM eligible))
      AND (a.is_display_name = 1 OR a.id = (
          SELECT picked.id FROM questions q CROSS JOIN assertions picked
            ON picked.project_id = q.project_id AND picked.question_id = q.id
          WHERE q.project_id = a.project_id AND q.person_id = a.subject_person_id
            AND q.kind = 'name' AND picked.state = 'active'
          ORDER BY picked.is_display_name DESC, picked.is_preferred DESC, picked.id LIMIT 1))
    ORDER BY a.search_key, a.subject_person_id LIMIT sqlc.arg(page_size)
), unnamed AS MATERIALIZED (
    SELECT p.id FROM eligible p
    WHERE (CAST(sqlc.arg(after_unnamed) AS INTEGER) < 1 OR p.id > sqlc.arg(after_id))
      AND NOT EXISTS (
          SELECT 1 FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
          WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = p.id AND q.kind = 'name' AND a.state = 'active')
    ORDER BY p.id LIMIT max(0, sqlc.arg(page_size) - (SELECT count(*) FROM named))
)
SELECT n.id, n.sort_key, CAST(0 AS INTEGER) AS unnamed, n.name_id, n.name_full, n.selected FROM named n
UNION ALL
SELECT u.id, '', CAST(1 AS INTEGER), '', '', CAST(0 AS INTEGER) FROM unnamed u
ORDER BY unnamed, sort_key, id;

-- name: PagePersonIdentitiesByID :many
-- Force the UUID page boundary before projecting the display names for its members.
WITH page AS MATERIALIZED (
    SELECT p.id, p.project_id
    FROM persons p
    WHERE p.project_id = sqlc.arg(project_id)
      AND p.id > sqlc.arg(after_id)
      AND (sqlc.arg(prefix_start) = '' OR p.id IN (
          SELECT a.subject_person_id FROM assertions a
          WHERE a.project_id = sqlc.arg(project_id) AND a.state = 'active' AND a.kind = 'name'
            AND a.search_key >= sqlc.arg(prefix_start) AND a.search_key < sqlc.arg(prefix_end)))
      AND (sqlc.arg(birth_place) = '' OR EXISTS (
          SELECT 1 FROM event_facts f WHERE f.project_id = p.project_id AND f.person_id = p.id AND f.kind = 'birth'
            AND f.occurred IS NOT 0 AND f.place_id = sqlc.arg(birth_place)))
      AND (sqlc.arg(missing_date) = -1 OR sqlc.arg(missing_date) = NOT EXISTS (
          SELECT 1 FROM event_facts f JOIN historical_dates d ON d.id = f.date_id AND d.project_id = f.project_id
          WHERE f.project_id = p.project_id AND f.person_id = p.id AND f.kind = 'birth'
            AND f.occurred IS NOT 0 AND d.form <> 'unknown'))
    ORDER BY p.id LIMIT sqlc.arg(page_size)
)
SELECT p.id, COALESCE(chosen.search_key, '') AS sort_key,
    CAST(chosen.id IS NULL AS INTEGER) AS unnamed,
    COALESCE(chosen.id, '') AS name_id, COALESCE(chosen.name_full, '') AS name_full,
    CAST(COALESCE(chosen.is_display_name, 0) AS INTEGER) AS selected
FROM page p LEFT JOIN assertions chosen ON chosen.project_id = p.project_id AND chosen.id =
(SELECT a.id FROM questions q CROSS JOIN assertions a
            ON a.project_id = q.project_id AND a.question_id = q.id
         WHERE q.project_id = p.project_id AND q.person_id = p.id AND q.kind = 'name' AND a.state = 'active'
         ORDER BY a.is_display_name DESC, a.is_preferred DESC, a.id LIMIT 1)
ORDER BY p.id;

-- name: PersonSearchCandidates :one
SELECT count(*) FROM (
    SELECT a.subject_person_id FROM assertions a
    WHERE a.project_id = sqlc.arg(project_id) AND a.state = 'active' AND a.kind = 'name'
      AND a.search_key >= sqlc.arg(prefix_start) AND a.search_key < sqlc.arg(prefix_end)
    LIMIT 50001
);

-- name: PersonDisplayProjection :one
SELECT a.id, a.name_full, a.is_display_name, a.search_key
FROM questions q CROSS JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
WHERE q.project_id = ? AND q.person_id = ? AND q.kind = 'name' AND a.state = 'active'
ORDER BY a.is_display_name DESC, a.is_preferred DESC, a.id LIMIT 1;

-- name: PersonLifePage :many
SELECT e.id, e.person_id, e.kind, f.occurred, f.date_assertion_id, f.date_id, f.place_assertion_id
FROM events e JOIN event_facts f ON f.project_id = e.project_id AND f.id = e.id
WHERE e.project_id = sqlc.arg(project_id) AND e.kind IN ('birth', 'death')
    AND e.person_id IN (SELECT value FROM json_each(sqlc.arg(ids)));

-- name: PersonPortraitPage :many
WITH ranked AS (
    SELECT l.person_id, m.id AS media_id,
           row_number() OVER (PARTITION BY l.person_id ORDER BY l.is_primary DESC, m.id) AS pos
    FROM media_links l
    JOIN media m ON m.project_id = l.project_id AND m.id = l.linked_media_id
    WHERE l.project_id = sqlc.arg(project_id)
      AND l.person_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
      AND m.state = 'available'
      AND m.mime_type IN ('image/jpeg', 'image/png', 'image/webp', 'image/tiff')
)
SELECT person_id, media_id FROM ranked WHERE pos = 1;

-- name: ResearchAssertionsByID :many
SELECT * FROM assertions
WHERE project_id = sqlc.arg(project_id) AND id IN (SELECT value FROM json_each(sqlc.arg(ids)));

-- name: ResearchPlaceLabel :many
SELECT p.id, CAST(COALESCE((SELECT n.name FROM place_names n WHERE n.project_id = p.project_id
    AND n.place_id = p.id ORDER BY n.is_display DESC, n.id LIMIT 1), '') AS TEXT) AS label
FROM places p WHERE p.project_id = sqlc.arg(project_id) AND p.id IN (SELECT value FROM json_each(sqlc.arg(ids)));

-- name: ResearchQuestionCount :one
SELECT count(*) FROM questions WHERE project_id = ? AND person_id = ? AND kind = 'name';

-- name: PersonCitationSelection :one
WITH linked_citations AS (
    SELECT c.context_citation_id AS citation_key FROM citation_context c INDEXED BY citation_context_by_person
    WHERE c.project_id = sqlc.arg(project_id) AND c.person_id = sqlc.arg(person_id)
    UNION
    SELECT e.citation_id FROM questions q
    CROSS JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    CROSS JOIN evidence e ON e.project_id = a.project_id AND e.assertion_id = a.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = sqlc.arg(person_id)
    UNION
    SELECT e.citation_id FROM events anchor
    CROSS JOIN questions q ON q.project_id = anchor.project_id AND q.event_id = anchor.id
    CROSS JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    CROSS JOIN evidence e ON e.project_id = a.project_id AND e.assertion_id = a.id
    WHERE anchor.project_id = sqlc.arg(project_id) AND anchor.person_id = sqlc.arg(person_id)
)
SELECT
    CASE WHEN sqlc.arg(page_size) = 0 THEN (SELECT count(*) FROM linked_citations) ELSE 0 END AS citation_count,
    CAST((SELECT json_group_array(citation_key) FROM (
        SELECT citation_key FROM linked_citations WHERE citation_key > CAST(sqlc.arg(after_id) AS TEXT) ORDER BY citation_key LIMIT sqlc.arg(page_size)
    ) page) AS TEXT) AS ids;

-- name: PersonNoteCount :one
SELECT count(DISTINCT linked_note_id) FROM note_links WHERE project_id = ? AND person_id = ?;

-- name: PersonFamilyPreview :many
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
SELECT f.id, COALESCE(f.label, '') AS label, count(*) OVER () AS total,
    (SELECT count(*) FROM partnership_episodes e WHERE e.project_id = f.project_id AND e.family_id = f.id) AS episode_count,
    (SELECT count(DISTINCT q.person_id) FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
     WHERE a.project_id = f.project_id AND a.family_value_id = f.id AND a.is_preferred = 1 AND a.flag_value = 1 AND q.category = 'adult') AS adult_count,
    (SELECT count(DISTINCT q.person_id) FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
     WHERE a.project_id = f.project_id AND a.family_value_id = f.id AND a.is_preferred = 1 AND a.flag_value = 1 AND q.category = 'child') AS child_count
FROM related r JOIN families f ON f.project_id = sqlc.arg(project_id) AND f.id = r.id
ORDER BY f.id LIMIT 5;

-- name: PersonTimelinePreview :many
WITH related AS (
    SELECT person_event.id FROM events person_event WHERE person_event.project_id = sqlc.arg(project_id) AND person_event.person_id = sqlc.arg(person_id)
    UNION
    SELECT q.event_id FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id
    WHERE a.project_id = sqlc.arg(project_id) AND a.person_value_id = sqlc.arg(person_id)
        AND a.kind = 'participant' AND a.is_preferred = 1
)
SELECT e.id, e.kind, e.title, e.person_id, e.family_id, e.episode_id, f.occurred,
       f.date_id, f.date_assertion_id, f.place_assertion_id, count(*) OVER () AS total,
       CAST(COALESCE((SELECT a.id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = e.project_id AND q.event_id = e.id AND q.kind = 'occurrence' AND a.is_preferred = 1), '') AS TEXT) AS occurrence_assertion_id
FROM related r JOIN events e ON e.id = r.id AND e.project_id = sqlc.arg(project_id)
JOIN event_facts f ON f.project_id = e.project_id AND f.id = e.id
WHERE f.occurred IS NOT 0
ORDER BY f.sort_day IS NULL, f.sort_day DESC, e.id LIMIT 5;

-- name: PersonTimelineAlternatives :many
WITH ranked AS (
    SELECT a.id, q.event_id, count(*) OVER (PARTITION BY q.event_id) AS total,
           row_number() OVER (PARTITION BY q.event_id ORDER BY
               CASE q.kind WHEN 'event_date' THEN 0 WHEN 'event_place' THEN 1 WHEN 'occurrence' THEN 2 ELSE 3 END, a.id) AS position
    FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.event_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
        AND a.state = 'active' AND a.is_preferred = 0
)
SELECT id, event_id, total FROM ranked WHERE position <= 6 ORDER BY event_id, position;

-- name: ResearchQuestionAssertionCount :one
SELECT count(*) FROM assertions WHERE project_id = ? AND question_id = ?;

-- name: PersonTimelineReportOrigins :many
WITH selected AS (
    SELECT q.event_id, a.id AS assertion_id
    FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.kind IN ('occurrence','event_date','event_place')
      AND a.is_preferred = 1 AND q.event_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
), grouped AS (
    SELECT s.event_id, s.assertion_id, r.report_id
    FROM selected s JOIN report_members r ON r.project_id = sqlc.arg(project_id)
        AND r.event_id = s.event_id AND r.assertion_id = s.assertion_id
), known AS (
    SELECT g.event_id, count(DISTINCT g.assertion_id) AS field_count FROM grouped g GROUP BY g.event_id
), overlap AS (
    SELECT g.event_id, g.report_id, count(*) AS field_count FROM grouped g GROUP BY g.event_id, g.report_id
), ranked AS (
    SELECT g.event_id, g.assertion_id, g.report_id,
           row_number() OVER (PARTITION BY g.assertion_id ORDER BY g.report_id) AS position
    FROM grouped g
)
SELECT r.event_id, r.assertion_id, r.report_id,
    CAST(k.field_count > 1 AND NOT EXISTS (
        SELECT 1 FROM overlap o WHERE o.event_id = r.event_id AND o.field_count = k.field_count) AS INTEGER) AS mixed
FROM ranked r JOIN known k ON k.event_id = r.event_id
WHERE r.position <= 21 ORDER BY r.assertion_id, r.report_id;


-- name: PreviewFamilyNames :many
WITH family_roles AS (
    SELECT ep.family_id, a.person_value_id AS person_id, 0 AS rank
    FROM partnership_episodes ep JOIN questions q ON q.project_id = ep.project_id AND q.episode_id = ep.id AND q.kind = 'partners'
    JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
    WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
    UNION ALL
    SELECT ep.family_id, a.second_person_id, 0
    FROM partnership_episodes ep JOIN questions q ON q.project_id = ep.project_id AND q.episode_id = ep.id AND q.kind = 'partners'
    JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id AND a.is_preferred = 1
    WHERE ep.project_id = sqlc.arg(project_id) AND ep.family_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
        AND a.second_person_id IS NOT NULL
    UNION ALL
    SELECT a.family_value_id, q.person_id, 1
    FROM assertions a JOIN questions q ON q.project_id = a.project_id AND q.id = a.question_id AND q.category = 'adult'
    WHERE a.project_id = sqlc.arg(project_id) AND a.kind = 'membership' AND a.is_preferred = 1 AND a.flag_value = 1
        AND a.family_value_id IN (SELECT value FROM json_each(sqlc.arg(ids)))
), distinct_roles AS (
    SELECT fr.family_id, fr.person_id, min(fr.rank) AS rank FROM family_roles fr GROUP BY fr.family_id, fr.person_id
), named AS (
    SELECT r.family_id, chosen.name_full AS label,
        row_number() OVER (PARTITION BY r.family_id ORDER BY r.rank, r.person_id) AS position
    FROM distinct_roles r JOIN assertions chosen ON chosen.id = (
        SELECT a.id FROM questions q CROSS JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = r.person_id AND q.kind = 'name' AND a.state = 'active'
        ORDER BY a.is_display_name DESC, a.is_preferred DESC, a.id LIMIT 1
    )
)
SELECT family_id, label FROM named WHERE position <= 2 ORDER BY family_id, position;


-- name: PersonSummariesByIDs :many
-- Resolve the display assertion once per requested person. Without this boundary
-- SQLite can evaluate the correlated lookup against the project's assertion scan.
WITH picked AS MATERIALIZED (
    SELECT p.id, p.project_id, (SELECT a.id FROM questions q
        CROSS JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
        WHERE q.project_id = p.project_id AND q.person_id = p.id AND q.kind = 'name' AND a.state = 'active'
        ORDER BY a.is_display_name DESC, a.is_preferred DESC, a.id LIMIT 1) AS name_id
    FROM (SELECT DISTINCT CAST(j.value AS TEXT) AS id FROM json_each(sqlc.arg(ids)) j) requested
    CROSS JOIN persons p ON p.project_id = sqlc.arg(project_id) AND p.id = requested.id
)
SELECT p.id, COALESCE(chosen.search_key, '') AS sort_key,
    CAST(chosen.id IS NULL AS INTEGER) AS unnamed,
    COALESCE(chosen.id, '') AS name_id, COALESCE(chosen.name_full, '') AS name_full,
    CAST(COALESCE(chosen.is_display_name, 0) AS INTEGER) AS selected
FROM picked p LEFT JOIN assertions chosen ON chosen.project_id = p.project_id AND chosen.id = p.name_id
ORDER BY p.id;
