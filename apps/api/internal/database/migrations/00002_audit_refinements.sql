-- +goose NO TRANSACTION
-- +goose Up
-- Schema 2 (Etappe 4.0):
--   F-01: Referentially enforced assertions.supersedes_id (same project & question, no self-ref, no cycles).
--   F-04: Installation-wide unique index on audit_log(operation_id) and removal of redundant
--         UNIQUE(project_id, id) on questions (not referenced by any FK; covered by (project_id, id, kind)).

PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

DROP VIEW event_facts;
DROP VIEW preferred_parent_edges;

-- F-04: Rebuild questions without the unreferenced UNIQUE(project_id, id) autoindex.
CREATE TABLE questions_new (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    kind TEXT NOT NULL CHECK (kind IN ('name', 'property', 'occurrence', 'event_date', 'event_place', 'participant', 'membership', 'partners', 'parentage', 'bio_coverage')),
    person_id TEXT,
    event_id TEXT,
    episode_id TEXT,
    category TEXT NOT NULL DEFAULT '',
    slot TEXT NOT NULL DEFAULT '',
    label TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    CHECK ((kind IN ('name', 'property', 'membership', 'parentage', 'bio_coverage')
            AND person_id IS NOT NULL AND event_id IS NULL AND episode_id IS NULL)
        OR (kind IN ('occurrence', 'event_date', 'event_place', 'participant')
            AND person_id IS NULL AND event_id IS NOT NULL AND episode_id IS NULL)
        OR (kind = 'partners' AND person_id IS NULL AND event_id IS NULL AND episode_id IS NOT NULL)),
    CHECK ((kind = 'name' AND category IN ('birth', 'married', 'given', 'alias', 'other'))
        OR (kind = 'property' AND category IN ('occupation', 'education', 'affiliation', 'recorded_sex', 'custom'))
        OR (kind = 'membership' AND category IN ('adult', 'child', 'other'))
        OR (kind = 'parentage' AND category IN ('biological', 'adoptive', 'social', 'unclassified'))
        OR (kind = 'participant' AND length(trim(category)) > 0)
        OR (kind IN ('occurrence', 'event_date', 'event_place', 'partners', 'bio_coverage') AND category = '' AND slot = '')),
    CHECK (category <> 'custom' OR kind <> 'property' OR (label IS NOT NULL AND length(trim(label)) > 0)),
    UNIQUE (project_id, id, kind),
    UNIQUE (project_id, id, person_id, category),
    UNIQUE (project_id, id, event_id),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, episode_id) REFERENCES partnership_episodes (project_id, id)
) STRICT;

INSERT INTO questions_new (project_id, id, kind, person_id, event_id, episode_id, category, slot, label)
SELECT project_id, id, kind, person_id, event_id, episode_id, category, slot, label
FROM questions;

DROP TABLE questions;
ALTER TABLE questions_new RENAME TO questions;

CREATE UNIQUE INDEX questions_by_person ON questions (project_id, person_id, kind, category, slot)
    WHERE person_id IS NOT NULL;

CREATE UNIQUE INDEX questions_by_event ON questions (project_id, event_id, kind, category, slot)
    WHERE event_id IS NOT NULL;

CREATE UNIQUE INDEX questions_by_episode ON questions (project_id, episode_id, kind, category, slot)
    WHERE episode_id IS NOT NULL;

-- F-01: Rebuild assertions with referentially enforced supersedes_id (same project and question).
CREATE TABLE assertions_new (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    question_id TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('name', 'property', 'occurrence', 'event_date', 'event_place', 'participant', 'membership', 'partners', 'parentage', 'bio_coverage')),
    subject_person_id TEXT,
    subject_category TEXT,
    supersedes_id TEXT,
    state TEXT NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'withdrawn')),
    research_status TEXT NOT NULL DEFAULT 'open' CHECK (research_status IN ('open', 'provisional', 'reviewed')),
    is_preferred INTEGER NOT NULL DEFAULT 0 CHECK (is_preferred IN (0, 1)),
    is_display_name INTEGER NOT NULL DEFAULT 0 CHECK (is_display_name IN (0, 1)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    name_full TEXT,
    name_given TEXT,
    name_surname TEXT,
    name_prefix TEXT,
    name_suffix TEXT,
    language TEXT,
    script TEXT,
    search_key TEXT,
    text_value TEXT,
    flag_value INTEGER CHECK (flag_value IN (0, 1)),
    date_id TEXT,
    person_value_id TEXT,
    second_person_id TEXT,
    family_value_id TEXT,
    place_id TEXT,
    place_text TEXT,
    place_parts TEXT CHECK (CASE WHEN json_valid(place_parts) THEN json_type(place_parts) = 'array' ELSE place_parts IS NULL END),
    unknown_parent_text TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, question_id, kind) REFERENCES questions (project_id, id, kind),
    FOREIGN KEY (project_id, question_id, subject_person_id, subject_category) REFERENCES questions (project_id, id, person_id, category) ON UPDATE CASCADE,
    FOREIGN KEY (project_id, question_id, supersedes_id) REFERENCES assertions (project_id, question_id, id),
    UNIQUE (project_id, question_id, id),
    UNIQUE (project_id, id, kind),
    CHECK (supersedes_id IS NULL OR supersedes_id <> id),
    CHECK ((kind IN ('name', 'parentage') AND subject_person_id IS NOT NULL AND subject_category IS NOT NULL)
        OR (kind NOT IN ('name', 'parentage') AND subject_person_id IS NULL AND subject_category IS NULL)),
    CHECK (is_preferred = 0 OR state = 'active'),
    CHECK (is_display_name = 0 OR (kind = 'name' AND state = 'active')),
    CHECK ((kind = 'name' AND name_full IS NOT NULL AND length(trim(name_full)) > 0
            AND search_key IS NOT NULL AND length(search_key) > 0)
        OR (kind <> 'name' AND name_full IS NULL AND name_given IS NULL AND name_surname IS NULL
            AND name_prefix IS NULL AND name_suffix IS NULL AND language IS NULL AND script IS NULL AND search_key IS NULL)),
    CHECK ((kind = 'property' AND text_value IS NOT NULL AND length(trim(text_value)) > 0)
        OR (kind <> 'property' AND text_value IS NULL)),
    CHECK ((kind IN ('occurrence', 'membership', 'bio_coverage')) = (flag_value IS NOT NULL)),
    CHECK ((kind = 'event_date' AND date_id IS NOT NULL)
        OR kind IN ('name', 'property', 'membership', 'parentage')
        OR (kind <> 'event_date' AND date_id IS NULL)),
    CHECK ((kind IN ('participant', 'partners') AND person_value_id IS NOT NULL)
        OR kind = 'parentage' OR (kind NOT IN ('participant', 'partners') AND person_value_id IS NULL)),
    CHECK (second_person_id IS NULL OR (kind = 'partners' AND person_value_id < second_person_id)),
    CHECK (kind <> 'parentage' OR person_value_id IS NULL OR person_value_id <> subject_person_id),
    CHECK (unknown_parent_text IS NULL OR (kind = 'parentage' AND person_value_id IS NULL)),
    CHECK ((kind = 'membership') = (family_value_id IS NOT NULL)),
    CHECK ((kind = 'event_place' AND (place_id IS NOT NULL OR place_text IS NOT NULL OR place_parts IS NOT NULL))
        OR kind = 'property'
        OR (kind <> 'event_place' AND place_id IS NULL AND place_text IS NULL AND place_parts IS NULL)),
    FOREIGN KEY (project_id, date_id) REFERENCES historical_dates (project_id, id),
    FOREIGN KEY (project_id, person_value_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, second_person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_value_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, place_id) REFERENCES places (project_id, id)
) STRICT;

INSERT INTO assertions_new (
    project_id, id, question_id, kind, subject_person_id, subject_category,
    state, research_status, is_preferred, is_display_name, created_at,
    name_full, name_given, name_surname, name_prefix, name_suffix, language, script, search_key,
    text_value, flag_value, date_id, person_value_id, second_person_id, family_value_id,
    place_id, place_text, place_parts, unknown_parent_text
)
SELECT
    project_id, id, question_id, kind, subject_person_id, subject_category,
    state, research_status, is_preferred, is_display_name, created_at,
    name_full, name_given, name_surname, name_prefix, name_suffix, language, script, search_key,
    text_value, flag_value, date_id, person_value_id, second_person_id, family_value_id,
    place_id, place_text, place_parts, unknown_parent_text
FROM assertions;

DROP TABLE assertions;
ALTER TABLE assertions_new RENAME TO assertions;

CREATE INDEX assertions_by_question ON assertions (project_id, question_id, is_preferred DESC, id);

CREATE UNIQUE INDEX assertions_one_preferred ON assertions (project_id, question_id)
    WHERE is_preferred = 1;

CREATE UNIQUE INDEX assertions_one_display_name ON assertions (project_id, subject_person_id)
    WHERE is_display_name = 1;

CREATE INDEX assertions_name_search ON assertions (project_id, search_key, subject_person_id)
    WHERE kind = 'name' AND state = 'active';

CREATE INDEX assertions_person_value ON assertions (project_id, person_value_id, kind)
    WHERE person_value_id IS NOT NULL;

CREATE INDEX assertions_second_partner ON assertions (project_id, second_person_id)
    WHERE second_person_id IS NOT NULL;

CREATE INDEX assertions_family_value ON assertions (project_id, family_value_id)
    WHERE family_value_id IS NOT NULL;

CREATE UNIQUE INDEX parent_edges_by_parent ON assertions (project_id, person_value_id, subject_person_id, subject_category)
    WHERE kind = 'parentage' AND is_preferred = 1 AND person_value_id IS NOT NULL;

CREATE INDEX parent_edges_by_child ON assertions (project_id, subject_person_id, subject_category, person_value_id)
    WHERE kind = 'parentage' AND is_preferred = 1 AND person_value_id IS NOT NULL;

CREATE INDEX assertions_by_date ON assertions (project_id, date_id)
    WHERE date_id IS NOT NULL;

CREATE INDEX assertions_by_place ON assertions (project_id, place_id)
    WHERE place_id IS NOT NULL;

CREATE INDEX assertions_by_supersedes ON assertions (project_id, supersedes_id)
    WHERE supersedes_id IS NOT NULL;

-- Recreate views referencing assertions and questions.
CREATE VIEW preferred_parent_edges AS
SELECT project_id, id AS assertion_id, question_id,
       person_value_id AS parent_id, subject_person_id AS child_id, subject_category AS kind
FROM assertions
WHERE kind = 'parentage' AND is_preferred = 1 AND person_value_id IS NOT NULL;

CREATE VIEW event_facts AS
SELECT e.project_id, e.id, e.kind, e.person_id, e.family_id, e.episode_id, e.title,
       occurs.flag_value AS occurred, ad.id AS date_assertion_id, d.original_text AS date_text,
       d.id AS date_id, d.sort_day, d.lower_day, d.upper_day,
       ap.id AS place_assertion_id, ap.place_id, ap.place_text
FROM events e
LEFT JOIN questions qo ON qo.project_id = e.project_id AND qo.event_id = e.id AND qo.kind = 'occurrence'
LEFT JOIN assertions occurs ON occurs.project_id = qo.project_id AND occurs.question_id = qo.id AND occurs.is_preferred = 1
LEFT JOIN questions qd ON qd.project_id = e.project_id AND qd.event_id = e.id AND qd.kind = 'event_date'
LEFT JOIN assertions ad ON ad.project_id = qd.project_id AND ad.question_id = qd.id AND ad.is_preferred = 1
LEFT JOIN historical_dates d ON d.project_id = ad.project_id AND d.id = ad.date_id
LEFT JOIN questions qp ON qp.project_id = e.project_id AND qp.event_id = e.id AND qp.kind = 'event_place'
LEFT JOIN assertions ap ON ap.project_id = qp.project_id AND ap.question_id = qp.id AND ap.is_preferred = 1;

-- Recreate preferred ancestry triggers on assertions.
-- +goose StatementBegin
CREATE TRIGGER preferred_ancestry_insert
BEFORE INSERT ON assertions
WHEN NEW.kind = 'parentage' AND NEW.is_preferred = 1 AND NEW.person_value_id IS NOT NULL
BEGIN
    SELECT RAISE(ABORT, 'preferred ancestry cycle')
    WHERE EXISTS (
        WITH RECURSIVE reachable(person_id) AS (
            VALUES (NEW.subject_person_id)
            UNION
            SELECT a.subject_person_id
            FROM reachable r
            CROSS JOIN assertions a ON a.project_id = NEW.project_id AND a.person_value_id = r.person_id
            WHERE a.kind = 'parentage' AND a.is_preferred = 1 AND a.person_value_id IS NOT NULL
        )
        SELECT 1 FROM reachable WHERE person_id = NEW.person_value_id
    );
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER preferred_ancestry_update
BEFORE UPDATE OF kind, is_preferred, project_id, person_value_id, subject_person_id ON assertions
WHEN NEW.kind = 'parentage' AND NEW.is_preferred = 1 AND NEW.person_value_id IS NOT NULL
BEGIN
    SELECT RAISE(ABORT, 'preferred ancestry cycle')
    WHERE EXISTS (
        WITH RECURSIVE reachable(person_id) AS (
            VALUES (NEW.subject_person_id)
            UNION
            SELECT a.subject_person_id
            FROM reachable r
            CROSS JOIN assertions a ON a.project_id = NEW.project_id AND a.person_value_id = r.person_id
            WHERE a.kind = 'parentage' AND a.is_preferred = 1 AND a.person_value_id IS NOT NULL
              AND a.id <> OLD.id
        )
        SELECT 1 FROM reachable WHERE person_id = NEW.person_value_id
    );
END;
-- +goose StatementEnd

-- F-01: Prevent cyclic supersession chains on assertions.
-- +goose StatementBegin
CREATE TRIGGER assertions_supersedes_no_cycle_insert
BEFORE INSERT ON assertions
WHEN NEW.supersedes_id IS NOT NULL AND NEW.supersedes_id <> NEW.id
BEGIN
    SELECT RAISE(ABORT, 'assertion supersedes cycle')
    WHERE EXISTS (
        WITH RECURSIVE chain(assertion_id) AS (
            VALUES (NEW.supersedes_id)
            UNION
            SELECT a.supersedes_id
            FROM chain c
            CROSS JOIN assertions a
              ON a.project_id = NEW.project_id
             AND a.question_id = NEW.question_id
             AND a.id = c.assertion_id
            WHERE a.supersedes_id IS NOT NULL
        )
        SELECT 1 FROM chain WHERE assertion_id = NEW.id
    );
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER assertions_supersedes_no_cycle_update
BEFORE UPDATE OF project_id, question_id, supersedes_id ON assertions
WHEN NEW.supersedes_id IS NOT NULL AND NEW.supersedes_id <> NEW.id
BEGIN
    SELECT RAISE(ABORT, 'assertion supersedes cycle')
    WHERE EXISTS (
        WITH RECURSIVE chain(assertion_id) AS (
            VALUES (NEW.supersedes_id)
            UNION
            SELECT a.supersedes_id
            FROM chain c
            CROSS JOIN assertions a
              ON a.project_id = NEW.project_id
             AND a.question_id = NEW.question_id
             AND a.id = c.assertion_id
            WHERE a.supersedes_id IS NOT NULL
              AND a.id <> OLD.id
        )
        SELECT 1 FROM chain WHERE assertion_id = NEW.id
    );
END;
-- +goose StatementEnd

-- F-04: Installation-wide unique index on audit_log(operation_id) and updated append-only guard.
CREATE UNIQUE INDEX audit_by_operation_id ON audit_log (operation_id)
    WHERE operation_id IS NOT NULL;

DROP TRIGGER audit_no_replace;

-- +goose StatementBegin
CREATE TRIGGER audit_no_replace
BEFORE INSERT ON audit_log
WHEN EXISTS (
    SELECT 1 FROM audit_log
    WHERE id = NEW.id
       OR (project_id = NEW.project_id AND revision = NEW.revision)
       OR (NEW.operation_id IS NOT NULL AND operation_id = NEW.operation_id)
)
BEGIN
    SELECT RAISE(ABORT, 'audit is append-only');
END;
-- +goose StatementEnd

COMMIT;
PRAGMA foreign_keys = ON;

-- +goose Down
-- Destructive. Use only on disposable empty development/test databases.
DROP TABLE IF EXISTS temp.radix_down2_guard;
CREATE TEMP TABLE radix_down2_guard (is_empty INTEGER NOT NULL CHECK (is_empty = 1));
INSERT INTO radix_down2_guard
SELECT NOT EXISTS (SELECT 1 FROM projects) AND NOT EXISTS (SELECT 1 FROM users);
DROP TABLE radix_down2_guard;

PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

DROP INDEX audit_by_operation_id;
DROP TRIGGER audit_no_replace;

-- +goose StatementBegin
CREATE TRIGGER audit_no_replace
BEFORE INSERT ON audit_log
WHEN EXISTS (
    SELECT 1 FROM audit_log
    WHERE id = NEW.id OR (project_id = NEW.project_id
        AND (revision = NEW.revision OR operation_id = NEW.operation_id))
)
BEGIN
    SELECT RAISE(ABORT, 'audit is append-only');
END;
-- +goose StatementEnd

DROP VIEW event_facts;
DROP VIEW preferred_parent_edges;

CREATE TABLE questions_old (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    kind TEXT NOT NULL CHECK (kind IN ('name', 'property', 'occurrence', 'event_date', 'event_place', 'participant', 'membership', 'partners', 'parentage', 'bio_coverage')),
    person_id TEXT,
    event_id TEXT,
    episode_id TEXT,
    category TEXT NOT NULL DEFAULT '',
    slot TEXT NOT NULL DEFAULT '',
    label TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK ((kind IN ('name', 'property', 'membership', 'parentage', 'bio_coverage')
            AND person_id IS NOT NULL AND event_id IS NULL AND episode_id IS NULL)
        OR (kind IN ('occurrence', 'event_date', 'event_place', 'participant')
            AND person_id IS NULL AND event_id IS NOT NULL AND episode_id IS NULL)
        OR (kind = 'partners' AND person_id IS NULL AND event_id IS NULL AND episode_id IS NOT NULL)),
    CHECK ((kind = 'name' AND category IN ('birth', 'married', 'given', 'alias', 'other'))
        OR (kind = 'property' AND category IN ('occupation', 'education', 'affiliation', 'recorded_sex', 'custom'))
        OR (kind = 'membership' AND category IN ('adult', 'child', 'other'))
        OR (kind = 'parentage' AND category IN ('biological', 'adoptive', 'social', 'unclassified'))
        OR (kind = 'participant' AND length(trim(category)) > 0)
        OR (kind IN ('occurrence', 'event_date', 'event_place', 'partners', 'bio_coverage') AND category = '' AND slot = '')),
    CHECK (category <> 'custom' OR kind <> 'property' OR (label IS NOT NULL AND length(trim(label)) > 0)),
    UNIQUE (project_id, id, kind),
    UNIQUE (project_id, id, person_id, category),
    UNIQUE (project_id, id, event_id),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, episode_id) REFERENCES partnership_episodes (project_id, id)
) STRICT;

DROP TABLE questions;
ALTER TABLE questions_old RENAME TO questions;

CREATE UNIQUE INDEX questions_by_person ON questions (project_id, person_id, kind, category, slot)
    WHERE person_id IS NOT NULL;

CREATE UNIQUE INDEX questions_by_event ON questions (project_id, event_id, kind, category, slot)
    WHERE event_id IS NOT NULL;

CREATE UNIQUE INDEX questions_by_episode ON questions (project_id, episode_id, kind, category, slot)
    WHERE episode_id IS NOT NULL;

CREATE TABLE assertions_old (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    question_id TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('name', 'property', 'occurrence', 'event_date', 'event_place', 'participant', 'membership', 'partners', 'parentage', 'bio_coverage')),
    subject_person_id TEXT,
    subject_category TEXT,
    state TEXT NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'withdrawn')),
    research_status TEXT NOT NULL DEFAULT 'open' CHECK (research_status IN ('open', 'provisional', 'reviewed')),
    is_preferred INTEGER NOT NULL DEFAULT 0 CHECK (is_preferred IN (0, 1)),
    is_display_name INTEGER NOT NULL DEFAULT 0 CHECK (is_display_name IN (0, 1)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    name_full TEXT,
    name_given TEXT,
    name_surname TEXT,
    name_prefix TEXT,
    name_suffix TEXT,
    language TEXT,
    script TEXT,
    search_key TEXT,
    text_value TEXT,
    flag_value INTEGER CHECK (flag_value IN (0, 1)),
    date_id TEXT,
    person_value_id TEXT,
    second_person_id TEXT,
    family_value_id TEXT,
    place_id TEXT,
    place_text TEXT,
    place_parts TEXT CHECK (CASE WHEN json_valid(place_parts) THEN json_type(place_parts) = 'array' ELSE place_parts IS NULL END),
    unknown_parent_text TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, question_id, kind) REFERENCES questions (project_id, id, kind),
    FOREIGN KEY (project_id, question_id, subject_person_id, subject_category) REFERENCES questions (project_id, id, person_id, category) ON UPDATE CASCADE,
    UNIQUE (project_id, question_id, id),
    UNIQUE (project_id, id, kind),
    CHECK ((kind IN ('name', 'parentage') AND subject_person_id IS NOT NULL AND subject_category IS NOT NULL)
        OR (kind NOT IN ('name', 'parentage') AND subject_person_id IS NULL AND subject_category IS NULL)),
    CHECK (is_preferred = 0 OR state = 'active'),
    CHECK (is_display_name = 0 OR (kind = 'name' AND state = 'active')),
    CHECK ((kind = 'name' AND name_full IS NOT NULL AND length(trim(name_full)) > 0
            AND search_key IS NOT NULL AND length(search_key) > 0)
        OR (kind <> 'name' AND name_full IS NULL AND name_given IS NULL AND name_surname IS NULL
            AND name_prefix IS NULL AND name_suffix IS NULL AND language IS NULL AND script IS NULL AND search_key IS NULL)),
    CHECK ((kind = 'property' AND text_value IS NOT NULL AND length(trim(text_value)) > 0)
        OR (kind <> 'property' AND text_value IS NULL)),
    CHECK ((kind IN ('occurrence', 'membership', 'bio_coverage')) = (flag_value IS NOT NULL)),
    CHECK ((kind = 'event_date' AND date_id IS NOT NULL)
        OR kind IN ('name', 'property', 'membership', 'parentage')
        OR (kind <> 'event_date' AND date_id IS NULL)),
    CHECK ((kind IN ('participant', 'partners') AND person_value_id IS NOT NULL)
        OR kind = 'parentage' OR (kind NOT IN ('participant', 'partners') AND person_value_id IS NULL)),
    CHECK (second_person_id IS NULL OR (kind = 'partners' AND person_value_id < second_person_id)),
    CHECK (kind <> 'parentage' OR person_value_id IS NULL OR person_value_id <> subject_person_id),
    CHECK (unknown_parent_text IS NULL OR (kind = 'parentage' AND person_value_id IS NULL)),
    CHECK ((kind = 'membership') = (family_value_id IS NOT NULL)),
    CHECK ((kind = 'event_place' AND (place_id IS NOT NULL OR place_text IS NOT NULL OR place_parts IS NOT NULL))
        OR kind = 'property'
        OR (kind <> 'event_place' AND place_id IS NULL AND place_text IS NULL AND place_parts IS NULL)),
    FOREIGN KEY (project_id, date_id) REFERENCES historical_dates (project_id, id),
    FOREIGN KEY (project_id, person_value_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, second_person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_value_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, place_id) REFERENCES places (project_id, id)
) STRICT;

DROP TABLE assertions;
ALTER TABLE assertions_old RENAME TO assertions;

CREATE INDEX assertions_by_question ON assertions (project_id, question_id, is_preferred DESC, id);
CREATE UNIQUE INDEX assertions_one_preferred ON assertions (project_id, question_id) WHERE is_preferred = 1;
CREATE UNIQUE INDEX assertions_one_display_name ON assertions (project_id, subject_person_id) WHERE is_display_name = 1;
CREATE INDEX assertions_name_search ON assertions (project_id, search_key, subject_person_id) WHERE kind = 'name' AND state = 'active';
CREATE INDEX assertions_person_value ON assertions (project_id, person_value_id, kind) WHERE person_value_id IS NOT NULL;
CREATE INDEX assertions_second_partner ON assertions (project_id, second_person_id) WHERE second_person_id IS NOT NULL;
CREATE INDEX assertions_family_value ON assertions (project_id, family_value_id) WHERE family_value_id IS NOT NULL;
CREATE UNIQUE INDEX parent_edges_by_parent ON assertions (project_id, person_value_id, subject_person_id, subject_category) WHERE kind = 'parentage' AND is_preferred = 1 AND person_value_id IS NOT NULL;
CREATE INDEX parent_edges_by_child ON assertions (project_id, subject_person_id, subject_category, person_value_id) WHERE kind = 'parentage' AND is_preferred = 1 AND person_value_id IS NOT NULL;
CREATE INDEX assertions_by_date ON assertions (project_id, date_id) WHERE date_id IS NOT NULL;
CREATE INDEX assertions_by_place ON assertions (project_id, place_id) WHERE place_id IS NOT NULL;

CREATE VIEW preferred_parent_edges AS
SELECT project_id, id AS assertion_id, question_id,
       person_value_id AS parent_id, subject_person_id AS child_id, subject_category AS kind
FROM assertions
WHERE kind = 'parentage' AND is_preferred = 1 AND person_value_id IS NOT NULL;

CREATE VIEW event_facts AS
SELECT e.project_id, e.id, e.kind, e.person_id, e.family_id, e.episode_id, e.title,
       occurs.flag_value AS occurred, ad.id AS date_assertion_id, d.original_text AS date_text,
       d.id AS date_id, d.sort_day, d.lower_day, d.upper_day,
       ap.id AS place_assertion_id, ap.place_id, ap.place_text
FROM events e
LEFT JOIN questions qo ON qo.project_id = e.project_id AND qo.event_id = e.id AND qo.kind = 'occurrence'
LEFT JOIN assertions occurs ON occurs.project_id = qo.project_id AND occurs.question_id = qo.id AND occurs.is_preferred = 1
LEFT JOIN questions qd ON qd.project_id = e.project_id AND qd.event_id = e.id AND qd.kind = 'event_date'
LEFT JOIN assertions ad ON ad.project_id = qd.project_id AND ad.question_id = qd.id AND ad.is_preferred = 1
LEFT JOIN historical_dates d ON d.project_id = ad.project_id AND d.id = ad.date_id
LEFT JOIN questions qp ON qp.project_id = e.project_id AND qp.event_id = e.id AND qp.kind = 'event_place'
LEFT JOIN assertions ap ON ap.project_id = qp.project_id AND ap.question_id = qp.id AND ap.is_preferred = 1;

-- +goose StatementBegin
CREATE TRIGGER preferred_ancestry_insert
BEFORE INSERT ON assertions
WHEN NEW.kind = 'parentage' AND NEW.is_preferred = 1 AND NEW.person_value_id IS NOT NULL
BEGIN
    SELECT RAISE(ABORT, 'preferred ancestry cycle')
    WHERE EXISTS (
        WITH RECURSIVE reachable(person_id) AS (
            VALUES (NEW.subject_person_id)
            UNION
            SELECT a.subject_person_id
            FROM reachable r
            CROSS JOIN assertions a ON a.project_id = NEW.project_id AND a.person_value_id = r.person_id
            WHERE a.kind = 'parentage' AND a.is_preferred = 1 AND a.person_value_id IS NOT NULL
        )
        SELECT 1 FROM reachable WHERE person_id = NEW.person_value_id
    );
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER preferred_ancestry_update
BEFORE UPDATE OF kind, is_preferred, project_id, person_value_id, subject_person_id ON assertions
WHEN NEW.kind = 'parentage' AND NEW.is_preferred = 1 AND NEW.person_value_id IS NOT NULL
BEGIN
    SELECT RAISE(ABORT, 'preferred ancestry cycle')
    WHERE EXISTS (
        WITH RECURSIVE reachable(person_id) AS (
            VALUES (NEW.subject_person_id)
            UNION
            SELECT a.subject_person_id
            FROM reachable r
            CROSS JOIN assertions a ON a.project_id = NEW.project_id AND a.person_value_id = r.person_id
            WHERE a.kind = 'parentage' AND a.is_preferred = 1 AND a.person_value_id IS NOT NULL
              AND a.id <> OLD.id
        )
        SELECT 1 FROM reachable WHERE person_id = NEW.person_value_id
    );
END;
-- +goose StatementEnd

COMMIT;
PRAGMA foreign_keys = ON;
