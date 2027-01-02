-- name: InsertPersonRecord :exec
INSERT INTO persons (project_id, id, created_at) VALUES (?, ?, ?);

-- name: PersonRecord :one
SELECT * FROM persons WHERE project_id = ? AND id = ?;

-- name: CheckResearchAnchor :one
SELECT EXISTS (
    SELECT 1 FROM persons anchor WHERE sqlc.arg(subject_kind) = 'person' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM events anchor WHERE sqlc.arg(subject_kind) = 'event' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM partnership_episodes anchor WHERE sqlc.arg(subject_kind) = 'episode' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM families anchor WHERE sqlc.arg(subject_kind) = 'family' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM places anchor WHERE sqlc.arg(subject_kind) = 'place' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM place_names anchor WHERE sqlc.arg(subject_kind) = 'place_name' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM place_hierarchies anchor WHERE sqlc.arg(subject_kind) = 'place_hierarchy' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM sources anchor WHERE sqlc.arg(subject_kind) = 'source' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM repositories anchor WHERE sqlc.arg(subject_kind) = 'repository' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM citations anchor WHERE sqlc.arg(subject_kind) = 'citation' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
    UNION ALL SELECT 1 FROM assertions anchor WHERE sqlc.arg(subject_kind) = 'assertion' AND anchor.project_id = sqlc.arg(project_id) AND anchor.id = sqlc.arg(subject_id)
);

-- name: InsertResearchQuestion :exec
INSERT INTO questions (project_id, id, kind, person_id, event_id, episode_id, category, slot, label)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ResearchQuestion :one
SELECT * FROM questions WHERE project_id = ? AND id = ?;

-- name: LifeQuestion :one
SELECT * FROM questions WHERE project_id = ? AND event_id = ? AND kind = ?;

-- name: LifeEvent :one
SELECT * FROM events WHERE project_id = ? AND person_id = ? AND kind = ?;

-- name: InsertLifeEvent :exec
INSERT INTO events (project_id, id, kind, person_id) VALUES (?, ?, ?, ?);

-- name: ResearchAssertion :one
SELECT * FROM assertions WHERE project_id = ? AND id = ?;

-- name: PreferredResearchAssertion :one
SELECT * FROM assertions WHERE project_id = ? AND question_id = ? AND is_preferred = 1;

-- name: ClearResearchPreference :exec
UPDATE assertions SET is_preferred = 0 WHERE project_id = ? AND question_id = ? AND is_preferred = 1;

-- name: SetResearchPreference :exec
UPDATE assertions SET is_preferred = 1 WHERE project_id = ? AND id = ?;

-- name: SelectedPersonName :one
SELECT id FROM assertions WHERE project_id = ? AND subject_person_id = ? AND is_display_name = 1;

-- name: ClearPersonDisplay :exec
UPDATE assertions SET is_display_name = 0 WHERE project_id = ? AND subject_person_id = ? AND is_display_name = 1;

-- name: SetPersonDisplay :exec
UPDATE assertions SET is_display_name = 1 WHERE project_id = ? AND id = ?;

-- name: WithdrawResearchAssertion :exec
UPDATE assertions SET state = 'withdrawn' WHERE project_id = ? AND id = ?;

-- name: DeleteResearchAssertion :exec
DELETE FROM assertions WHERE project_id = ? AND id = ?;

-- name: DeleteResearchQuestion :exec
DELETE FROM questions WHERE project_id = ? AND id = ?;

-- name: ClearDeletedPersonFocus :execrows
UPDATE projects SET focus_person_id = NULL WHERE id = ? AND focus_person_id = ?;

-- name: DeletePersonRecord :exec
DELETE FROM persons WHERE project_id = ? AND id = ?;

-- name: DeletePersonPrivateAssertions :exec
DELETE FROM assertions WHERE assertions.project_id = sqlc.arg(project_id) AND assertions.question_id IN (
    SELECT q.id FROM questions q WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = sqlc.arg(person_id)
        AND q.kind IN ('name', 'property')
);

-- name: DeletePersonPrivateQuestions :exec
DELETE FROM questions WHERE project_id = ? AND person_id = ? AND kind IN ('name', 'property');

-- name: ResearchDate :one
SELECT * FROM historical_dates WHERE project_id = ? AND id = ?;

-- name: DeleteUnusedResearchDate :exec
DELETE FROM historical_dates AS d WHERE d.project_id = sqlc.arg(project_id) AND d.id = sqlc.arg(id)
    AND NOT EXISTS (SELECT 1 FROM assertions a WHERE a.project_id = d.project_id AND a.date_id = d.id)
    AND NOT EXISTS (SELECT 1 FROM place_names n WHERE n.project_id = d.project_id AND n.date_id = d.id)
    AND NOT EXISTS (SELECT 1 FROM place_hierarchies h WHERE h.project_id = d.project_id AND h.date_id = d.id)
    AND NOT EXISTS (SELECT 1 FROM sources s WHERE s.project_id = d.project_id AND s.date_id = d.id);

-- name: InsertResearchAssertion :exec
INSERT INTO assertions (
    project_id, id, question_id, kind, subject_person_id, subject_category,
    supersedes_id, state, research_status, created_at, name_full, name_given,
    name_surname, name_prefix, name_suffix, language, script, search_key,
    text_value, flag_value, date_id, person_value_id, second_person_id, family_value_id,
    place_id, place_text, place_parts, unknown_parent_text
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?
);

-- name: InsertResearchDate :exec
INSERT INTO historical_dates (
    project_id, id, form, qualifier, original_text, start_calendar,
    start_year, start_era, start_month, start_day, end_calendar, end_year,
    end_era, end_month, end_day, calendar_note, lower_day, upper_day, sort_day, projection_version
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: EditResearchAssertion :exec
UPDATE assertions SET
    state = ?, research_status = ?, name_full = ?, name_given = ?,
    name_surname = ?, name_prefix = ?, name_suffix = ?, language = ?,
    script = ?, search_key = ?, text_value = ?, flag_value = ?,
    date_id = ?, person_value_id = ?, second_person_id = ?, family_value_id = ?,
    place_id = ?, place_text = ?, place_parts = ?, unknown_parent_text = ?
WHERE project_id = ? AND id = ?;

-- name: AssertionDependencies :many
WITH blockers AS (
    SELECT 'citation' AS kind, e.citation_id AS id FROM evidence e WHERE e.project_id = sqlc.arg(project_id) AND e.assertion_id = sqlc.arg(assertion_id)
    UNION SELECT 'report_group', r.report_id FROM report_members r WHERE r.project_id = sqlc.arg(project_id) AND r.assertion_id = sqlc.arg(assertion_id)
    UNION SELECT 'note', n.linked_note_id FROM note_links n WHERE n.project_id = sqlc.arg(project_id) AND n.assertion_id = sqlc.arg(assertion_id)
    UNION SELECT 'external_identifier', e.id FROM external_identifiers e WHERE e.project_id = sqlc.arg(project_id) AND e.assertion_id = sqlc.arg(assertion_id)
    UNION SELECT 'assertion', a.id FROM assertions a WHERE a.project_id = sqlc.arg(project_id) AND a.supersedes_id = sqlc.arg(assertion_id)
    UNION SELECT 'family', c.family_id FROM parentage_family_context c WHERE c.project_id = sqlc.arg(project_id) AND c.assertion_id = sqlc.arg(assertion_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: QuestionDependencies :many
SELECT id FROM assertions WHERE project_id = ? AND question_id = ? ORDER BY id LIMIT 51;

-- name: PersonDependencies :many
WITH owned AS (
    SELECT a.id, a.content_locked
    FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
    WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = sqlc.arg(person_id) AND q.kind IN ('name','property')
), blockers AS (
    SELECT 'event' AS kind, e.id FROM events e WHERE e.project_id = sqlc.arg(project_id) AND e.person_id = sqlc.arg(person_id)
    UNION SELECT 'question', q.id FROM questions q WHERE q.project_id = sqlc.arg(project_id) AND q.person_id = sqlc.arg(person_id) AND q.kind NOT IN ('name','property')
    UNION SELECT 'assertion', a.id FROM assertions a WHERE a.project_id = sqlc.arg(project_id)
        AND (a.person_value_id = sqlc.arg(person_id) OR a.second_person_id = sqlc.arg(person_id))
    UNION SELECT 'assertion', o.id FROM owned o WHERE o.content_locked = 1
    UNION SELECT 'assertion', a.id FROM assertions a JOIN owned o ON o.id = a.supersedes_id WHERE a.project_id = sqlc.arg(project_id)
    UNION SELECT 'person_redirect', r.old_person_id FROM person_redirects r WHERE r.project_id = sqlc.arg(project_id) AND r.target_person_id = sqlc.arg(person_id)
    UNION SELECT 'citation', c.context_citation_id FROM citation_context c WHERE c.project_id = sqlc.arg(project_id) AND c.person_id = sqlc.arg(person_id)
    UNION SELECT 'citation', e.citation_id FROM evidence e JOIN owned o ON o.id = e.assertion_id WHERE e.project_id = sqlc.arg(project_id)
    UNION SELECT 'report_group', r.report_id FROM report_members r JOIN owned o ON o.id = r.assertion_id WHERE r.project_id = sqlc.arg(project_id)
    UNION SELECT 'note', n.linked_note_id FROM note_links n WHERE n.project_id = sqlc.arg(project_id)
        AND (n.person_id = sqlc.arg(person_id) OR n.assertion_id IN (SELECT id FROM owned))
    UNION SELECT 'media', m.linked_media_id FROM media_links m WHERE m.project_id = sqlc.arg(project_id) AND m.person_id = sqlc.arg(person_id)
    UNION SELECT 'external_identifier', x.id FROM external_identifiers x WHERE x.project_id = sqlc.arg(project_id)
        AND (x.person_id = sqlc.arg(person_id) OR x.assertion_id IN (SELECT id FROM owned))
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: PersonPrivateAssertionDates :many
SELECT DISTINCT a.date_id FROM questions q JOIN assertions a ON a.project_id = q.project_id AND a.question_id = q.id
WHERE q.project_id = ? AND q.person_id = ? AND q.kind IN ('name','property') AND a.date_id IS NOT NULL;

-- name: ResearchSingletonExists :one
SELECT EXISTS (SELECT 1 FROM questions q WHERE q.project_id = sqlc.arg(project_id) AND q.kind = sqlc.arg(kind)
    AND q.slot = '' AND (q.person_id = sqlc.narg(person_id) OR q.event_id = sqlc.narg(event_id) OR q.episode_id = sqlc.narg(episode_id)));

-- name: PersonOwnsLifeEvent :one
SELECT EXISTS (SELECT 1 FROM events WHERE project_id = ? AND person_id = ? AND id = ? AND kind IN ('birth','death'));
