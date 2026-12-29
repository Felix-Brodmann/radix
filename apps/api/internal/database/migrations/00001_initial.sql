-- +goose Up
-- Schema 1. Connection settings are applied before Goose opens a transaction.

CREATE TABLE users (
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    display_name TEXT NOT NULL CHECK (length(trim(display_name)) > 0),
    state TEXT NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'disabled')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000)
) STRICT;

CREATE TABLE projects (
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    description TEXT,
    focus_person_id TEXT,
    revision INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (id, focus_person_id) REFERENCES persons (project_id, id)
) STRICT;

CREATE TABLE project_members (
    project_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, user_id),
    FOREIGN KEY (user_id) REFERENCES users (id)
) STRICT;

CREATE INDEX project_members_by_user ON project_members (user_id, project_id);

CREATE TABLE persons (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id)
) STRICT;

CREATE TABLE families (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    label TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id)
) STRICT;

CREATE TABLE partnership_episodes (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    family_id TEXT NOT NULL,
    label TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id)
) STRICT;

CREATE INDEX episodes_by_family ON partnership_episodes (project_id, family_id, id);

CREATE TABLE events (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    kind TEXT NOT NULL CHECK (length(trim(kind)) > 0),
    person_id TEXT,
    family_id TEXT,
    episode_id TEXT,
    title TEXT,
    detail TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK ((person_id IS NOT NULL) + (family_id IS NOT NULL) + (episode_id IS NOT NULL) = 1),
    CHECK (kind NOT IN ('birth', 'death') OR person_id IS NOT NULL),
    CHECK (kind NOT IN ('marriage', 'divorce') OR episode_id IS NOT NULL),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, episode_id) REFERENCES partnership_episodes (project_id, id)
) STRICT;

CREATE INDEX events_by_person ON events (project_id, person_id, kind, id)
    WHERE person_id IS NOT NULL;

CREATE INDEX events_by_family ON events (project_id, family_id, kind, id)
    WHERE family_id IS NOT NULL;

CREATE INDEX events_by_episode ON events (project_id, episode_id, kind, id)
    WHERE episode_id IS NOT NULL;

CREATE UNIQUE INDEX events_one_life_anchor ON events (project_id, person_id, kind)
    WHERE kind IN ('birth', 'death');

CREATE TABLE historical_dates (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    form TEXT NOT NULL CHECK (form IN ('single', 'before', 'after', 'between', 'period', 'text', 'unknown')),
    qualifier TEXT NOT NULL DEFAULT 'unqualified' CHECK (qualifier IN ('unqualified', 'approximate', 'calculated', 'estimated')),
    original_text TEXT,
    start_calendar TEXT CHECK (length(trim(start_calendar)) > 0),
    start_year INTEGER CHECK (start_year > 0),
    start_era TEXT,
    start_month INTEGER CHECK (start_month BETWEEN 1 AND 13),
    start_day INTEGER CHECK (start_day BETWEEN 1 AND 31),
    end_calendar TEXT CHECK (length(trim(end_calendar)) > 0),
    end_year INTEGER CHECK (end_year > 0),
    end_era TEXT,
    end_month INTEGER CHECK (end_month BETWEEN 1 AND 13),
    end_day INTEGER CHECK (end_day BETWEEN 1 AND 31),
    calendar_note TEXT,
    lower_day INTEGER,
    upper_day INTEGER,
    sort_day INTEGER,
    projection_version INTEGER CHECK (projection_version > 0),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK ((start_calendar IS NOT NULL) = (start_year IS NOT NULL OR start_month IS NOT NULL)
        AND (start_day IS NULL OR start_month IS NOT NULL) AND (start_era IS NULL OR start_year IS NOT NULL)),
    CHECK ((end_calendar IS NOT NULL) = (end_year IS NOT NULL OR end_month IS NOT NULL)
        AND (end_day IS NULL OR end_month IS NOT NULL) AND (end_era IS NULL OR end_year IS NOT NULL)),
    CHECK ((form IN ('single', 'after') AND start_calendar IS NOT NULL AND end_calendar IS NULL)
        OR (form = 'before' AND start_calendar IS NULL AND end_calendar IS NOT NULL)
        OR (form = 'between' AND start_calendar IS NOT NULL AND end_calendar IS NOT NULL)
        OR (form = 'period' AND (start_calendar IS NOT NULL OR end_calendar IS NOT NULL))
        OR (form IN ('text', 'unknown') AND start_calendar IS NULL AND end_calendar IS NULL
            AND (form = 'unknown' OR original_text IS NOT NULL))),
    CHECK ((projection_version IS NOT NULL) = (lower_day IS NOT NULL OR upper_day IS NOT NULL OR sort_day IS NOT NULL)),
    CHECK (lower_day IS NULL OR upper_day IS NULL OR lower_day < upper_day),
    CHECK ((form NOT IN ('text', 'unknown') OR projection_version IS NULL)
        AND (form <> 'before' OR lower_day IS NULL) AND (form <> 'after' OR upper_day IS NULL)
        AND (form <> 'period' OR ((start_calendar IS NOT NULL OR lower_day IS NULL)
            AND (end_calendar IS NOT NULL OR upper_day IS NULL)))
        AND ((start_calendar IS NULL OR start_year IS NOT NULL) AND (end_calendar IS NULL OR end_year IS NOT NULL)
            OR projection_version IS NULL))
) STRICT;

CREATE TABLE places (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    kind TEXT,
    latitude REAL,
    longitude REAL,
    accuracy_m REAL CHECK (accuracy_m >= 0),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK ((latitude IS NULL AND longitude IS NULL AND accuracy_m IS NULL)
        OR (latitude IS NOT NULL AND longitude IS NOT NULL
            AND latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180))
) STRICT;

CREATE TABLE place_names (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    place_id TEXT NOT NULL,
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    search_key TEXT NOT NULL CHECK (length(trim(search_key)) > 0),
    kind TEXT NOT NULL DEFAULT 'variant' CHECK (kind IN ('current', 'historical', 'variant')),
    language TEXT,
    script TEXT,
    date_id TEXT,
    is_display INTEGER NOT NULL DEFAULT 0 CHECK (is_display IN (0, 1)),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, place_id) REFERENCES places (project_id, id),
    FOREIGN KEY (project_id, date_id) REFERENCES historical_dates (project_id, id)
) STRICT;

CREATE INDEX place_names_by_place ON place_names (project_id, place_id, id);

CREATE UNIQUE INDEX place_names_one_display ON place_names (project_id, place_id)
    WHERE is_display = 1;

CREATE INDEX place_names_search ON place_names (project_id, search_key, place_id);

CREATE TABLE place_hierarchies (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    child_id TEXT NOT NULL,
    parent_id TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (length(trim(kind)) > 0),
    date_id TEXT,
    state TEXT NOT NULL DEFAULT 'tentative' CHECK (state IN ('tentative', 'confirmed')),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK (parent_id <> child_id),
    FOREIGN KEY (project_id, child_id) REFERENCES places (project_id, id),
    FOREIGN KEY (project_id, parent_id) REFERENCES places (project_id, id),
    FOREIGN KEY (project_id, date_id) REFERENCES historical_dates (project_id, id)
) STRICT;

CREATE UNIQUE INDEX place_hierarchy_exact ON place_hierarchies (project_id, child_id, kind, parent_id, coalesce(date_id, ''));

CREATE INDEX place_hierarchy_by_parent ON place_hierarchies (project_id, parent_id);

CREATE TABLE questions (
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

CREATE UNIQUE INDEX questions_by_person ON questions (project_id, person_id, kind, category, slot)
    WHERE person_id IS NOT NULL;

CREATE UNIQUE INDEX questions_by_event ON questions (project_id, event_id, kind, category, slot)
    WHERE event_id IS NOT NULL;

CREATE UNIQUE INDEX questions_by_episode ON questions (project_id, episode_id, kind, category, slot)
    WHERE episode_id IS NOT NULL;

CREATE TABLE assertions (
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

CREATE TABLE parentage_family_context (
    project_id TEXT NOT NULL,
    assertion_id TEXT NOT NULL,
    family_id TEXT NOT NULL,
    assertion_kind TEXT NOT NULL DEFAULT 'parentage' CHECK (assertion_kind = 'parentage'),
    FOREIGN KEY (project_id, assertion_id, assertion_kind) REFERENCES assertions (project_id, id, kind),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, assertion_id, family_id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id)
) STRICT;

CREATE INDEX parentage_context_by_family ON parentage_family_context (project_id, family_id, assertion_id);

CREATE TABLE repositories (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    contact TEXT,
    url TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id)
) STRICT;

CREATE TABLE sources (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    kind TEXT NOT NULL CHECK (length(trim(kind)) > 0),
    author TEXT,
    description TEXT,
    url TEXT,
    date_id TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, date_id) REFERENCES historical_dates (project_id, id)
) STRICT;

CREATE INDEX sources_by_title ON sources (project_id, title, id);

CREATE TABLE holdings (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    source_id TEXT NOT NULL,
    repository_id TEXT NOT NULL,
    signature TEXT,
    collection TEXT,
    url TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, repository_id) REFERENCES repositories (project_id, id),
    UNIQUE (project_id, source_id, id)
) STRICT;

CREATE INDEX holdings_by_repository ON holdings (project_id, repository_id);

CREATE TABLE citations (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    source_id TEXT NOT NULL,
    holding_id TEXT,
    locator TEXT NOT NULL CHECK (length(trim(locator)) > 0),
    access_note TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, source_id, holding_id) REFERENCES holdings (project_id, source_id, id)
) STRICT;

CREATE INDEX citations_by_source ON citations (project_id, source_id, holding_id, id);

CREATE TABLE transcriptions (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    citation_id TEXT NOT NULL,
    body TEXT NOT NULL CHECK (length(trim(body)) > 0),
    language TEXT,
    script TEXT,
    label TEXT,
    kind TEXT NOT NULL DEFAULT 'transcription' CHECK (kind IN ('transcription', 'translation')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    UNIQUE (project_id, citation_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id) ON DELETE CASCADE
) STRICT;

CREATE TABLE evidence (
    project_id TEXT NOT NULL,
    assertion_id TEXT NOT NULL,
    citation_id TEXT NOT NULL,
    transcription_id TEXT,
    excerpt_locator TEXT,
    direction TEXT NOT NULL DEFAULT 'unassessed' CHECK (direction IN ('supports', 'contradicts', 'mixed', 'unassessed')),
    quality TEXT CHECK (quality IN ('low', 'medium', 'high')),
    reason TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, assertion_id, citation_id),
    FOREIGN KEY (project_id, assertion_id) REFERENCES assertions (project_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id),
    FOREIGN KEY (project_id, citation_id, transcription_id) REFERENCES transcriptions (project_id, citation_id, id),
    CHECK (direction <> 'mixed' OR (reason IS NOT NULL AND length(trim(reason)) > 0))
) STRICT;

CREATE INDEX evidence_by_citation ON evidence (project_id, citation_id, transcription_id, assertion_id);

CREATE TABLE report_groups (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    event_id TEXT NOT NULL,
    citation_id TEXT NOT NULL,
    transcription_id TEXT,
    locator TEXT NOT NULL CHECK (length(trim(locator)) > 0),
    label TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    UNIQUE (project_id, id, event_id, citation_id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id),
    FOREIGN KEY (project_id, citation_id, transcription_id) REFERENCES transcriptions (project_id, citation_id, id)
) STRICT;

CREATE INDEX reports_by_event ON report_groups (project_id, event_id, id);

CREATE INDEX reports_by_citation ON report_groups (project_id, citation_id, transcription_id);

CREATE TABLE report_members (
    project_id TEXT NOT NULL,
    report_id TEXT NOT NULL,
    event_id TEXT NOT NULL,
    citation_id TEXT NOT NULL,
    question_id TEXT NOT NULL,
    assertion_id TEXT NOT NULL,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, report_id, question_id),
    FOREIGN KEY (project_id, report_id, event_id, citation_id) REFERENCES report_groups (project_id, id, event_id, citation_id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, question_id, event_id) REFERENCES questions (project_id, id, event_id),
    FOREIGN KEY (project_id, question_id, assertion_id) REFERENCES assertions (project_id, question_id, id),
    FOREIGN KEY (project_id, assertion_id, citation_id) REFERENCES evidence (project_id, assertion_id, citation_id)
) STRICT;

CREATE INDEX report_members_by_evidence ON report_members (project_id, assertion_id, citation_id);

CREATE TABLE media (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    original_filename TEXT NOT NULL CHECK (length(trim(original_filename)) > 0),
    title TEXT,
    mime_type TEXT NOT NULL CHECK (length(trim(mime_type)) > 0),
    byte_size INTEGER CHECK (byte_size >= 0),
    checksum TEXT,
    rights_note TEXT,
    storage_path TEXT NOT NULL UNIQUE,
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'available', 'missing')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK (storage_path = 'media/' || project_id || '/' || id),
    CHECK (state <> 'available' OR byte_size IS NOT NULL)
) STRICT;

CREATE TABLE notes (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    body TEXT NOT NULL CHECK (length(trim(body)) > 0),
    state TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'in_progress', 'closed')),
    legacy_date TEXT,
    created_at INTEGER,
    updated_at INTEGER,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    CHECK (created_at IS NULL OR updated_at IS NULL OR updated_at >= created_at)
) STRICT;

CREATE INDEX notes_by_update ON notes (project_id, updated_at DESC, id);

CREATE TABLE citation_context (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    context_citation_id TEXT NOT NULL,
    original_text TEXT,
    person_id TEXT,
    family_id TEXT,
    episode_id TEXT,
    event_id TEXT,
    place_id TEXT,
    place_name_id TEXT,
    place_hierarchy_id TEXT,
    source_id TEXT,
    repository_id TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, context_citation_id) REFERENCES citations (project_id, id),
    CHECK ((person_id IS NOT NULL) + (family_id IS NOT NULL) + (episode_id IS NOT NULL) + (event_id IS NOT NULL) + (place_id IS NOT NULL) + (place_name_id IS NOT NULL) + (place_hierarchy_id IS NOT NULL) + (source_id IS NOT NULL) + (repository_id IS NOT NULL) = 1),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, episode_id) REFERENCES partnership_episodes (project_id, id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, place_id) REFERENCES places (project_id, id),
    FOREIGN KEY (project_id, place_name_id) REFERENCES place_names (project_id, id),
    FOREIGN KEY (project_id, place_hierarchy_id) REFERENCES place_hierarchies (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, repository_id) REFERENCES repositories (project_id, id)
) STRICT;

CREATE UNIQUE INDEX citation_context_pair ON citation_context (project_id, context_citation_id, coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id, 'place:' || place_id, 'place_name:' || place_name_id, 'place_hierarchy:' || place_hierarchy_id, 'source:' || source_id, 'repository:' || repository_id));

CREATE INDEX citation_context_by_person ON citation_context (project_id, person_id)
    WHERE person_id IS NOT NULL;

CREATE INDEX citation_context_by_family ON citation_context (project_id, family_id)
    WHERE family_id IS NOT NULL;

CREATE INDEX citation_context_by_episode ON citation_context (project_id, episode_id)
    WHERE episode_id IS NOT NULL;

CREATE INDEX citation_context_by_event ON citation_context (project_id, event_id)
    WHERE event_id IS NOT NULL;

CREATE INDEX citation_context_by_place ON citation_context (project_id, place_id)
    WHERE place_id IS NOT NULL;

CREATE INDEX citation_context_by_place_name ON citation_context (project_id, place_name_id)
    WHERE place_name_id IS NOT NULL;

CREATE INDEX citation_context_by_place_hierarchy ON citation_context (project_id, place_hierarchy_id)
    WHERE place_hierarchy_id IS NOT NULL;

CREATE INDEX citation_context_by_source ON citation_context (project_id, source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX citation_context_by_repository ON citation_context (project_id, repository_id)
    WHERE repository_id IS NOT NULL;

CREATE TABLE note_links (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    linked_note_id TEXT NOT NULL,
    person_id TEXT,
    family_id TEXT,
    episode_id TEXT,
    event_id TEXT,
    place_id TEXT,
    source_id TEXT,
    citation_id TEXT,
    assertion_id TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, linked_note_id) REFERENCES notes (project_id, id),
    CHECK ((person_id IS NOT NULL) + (family_id IS NOT NULL) + (episode_id IS NOT NULL) + (event_id IS NOT NULL) + (place_id IS NOT NULL) + (source_id IS NOT NULL) + (citation_id IS NOT NULL) + (assertion_id IS NOT NULL) = 1),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, episode_id) REFERENCES partnership_episodes (project_id, id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, place_id) REFERENCES places (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id),
    FOREIGN KEY (project_id, assertion_id) REFERENCES assertions (project_id, id)
) STRICT;

CREATE UNIQUE INDEX note_links_pair ON note_links (project_id, linked_note_id, coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id, 'place:' || place_id, 'source:' || source_id, 'citation:' || citation_id, 'assertion:' || assertion_id));

CREATE INDEX note_links_by_person ON note_links (project_id, person_id)
    WHERE person_id IS NOT NULL;

CREATE INDEX note_links_by_family ON note_links (project_id, family_id)
    WHERE family_id IS NOT NULL;

CREATE INDEX note_links_by_episode ON note_links (project_id, episode_id)
    WHERE episode_id IS NOT NULL;

CREATE INDEX note_links_by_event ON note_links (project_id, event_id)
    WHERE event_id IS NOT NULL;

CREATE INDEX note_links_by_place ON note_links (project_id, place_id)
    WHERE place_id IS NOT NULL;

CREATE INDEX note_links_by_source ON note_links (project_id, source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX note_links_by_citation ON note_links (project_id, citation_id)
    WHERE citation_id IS NOT NULL;

CREATE INDEX note_links_by_assertion ON note_links (project_id, assertion_id)
    WHERE assertion_id IS NOT NULL;

CREATE TABLE media_links (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    linked_media_id TEXT NOT NULL,
    segment TEXT NOT NULL DEFAULT '',
    label TEXT,
    person_id TEXT,
    source_id TEXT,
    citation_id TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, linked_media_id) REFERENCES media (project_id, id),
    CHECK ((person_id IS NOT NULL) + (source_id IS NOT NULL) + (citation_id IS NOT NULL) = 1),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id),
    CHECK (segment = '' OR citation_id IS NOT NULL)
) STRICT;

CREATE UNIQUE INDEX media_links_pair ON media_links (project_id, linked_media_id, coalesce('person:' || person_id, 'source:' || source_id, 'citation:' || citation_id), segment);

CREATE INDEX media_links_by_person ON media_links (project_id, person_id)
    WHERE person_id IS NOT NULL;

CREATE INDEX media_links_by_source ON media_links (project_id, source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX media_links_by_citation ON media_links (project_id, citation_id)
    WHERE citation_id IS NOT NULL;

CREATE TABLE import_runs (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    format TEXT NOT NULL CHECK (length(trim(format)) > 0),
    format_version TEXT NOT NULL CHECK (length(trim(format_version)) > 0),
    filename TEXT,
    file_digest TEXT,
    origin TEXT,
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id)
) STRICT;

CREATE TABLE external_identifiers (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    import_id TEXT NOT NULL,
    namespace TEXT NOT NULL CHECK (length(trim(namespace)) > 0),
    external_value TEXT NOT NULL CHECK (length(trim(external_value)) > 0),
    kind TEXT NOT NULL CHECK (kind IN ('xref', 'persistent', 'other')),
    record_locator TEXT NOT NULL DEFAULT '',
    original_text TEXT,
    person_id TEXT,
    family_id TEXT,
    episode_id TEXT,
    event_id TEXT,
    place_id TEXT,
    source_id TEXT,
    citation_id TEXT,
    assertion_id TEXT,
    repository_id TEXT,
    media_id TEXT,
    note_id TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, import_id) REFERENCES import_runs (project_id, id),
    CHECK ((person_id IS NOT NULL) + (family_id IS NOT NULL) + (episode_id IS NOT NULL) + (event_id IS NOT NULL) + (place_id IS NOT NULL) + (source_id IS NOT NULL) + (citation_id IS NOT NULL) + (assertion_id IS NOT NULL) + (repository_id IS NOT NULL) + (media_id IS NOT NULL) + (note_id IS NOT NULL) = 1),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, episode_id) REFERENCES partnership_episodes (project_id, id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, place_id) REFERENCES places (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id),
    FOREIGN KEY (project_id, assertion_id) REFERENCES assertions (project_id, id),
    FOREIGN KEY (project_id, repository_id) REFERENCES repositories (project_id, id),
    FOREIGN KEY (project_id, media_id) REFERENCES media (project_id, id),
    FOREIGN KEY (project_id, note_id) REFERENCES notes (project_id, id),
    CHECK (kind <> 'xref' OR namespace = 'gedcom')
) STRICT;

CREATE UNIQUE INDEX external_xref ON external_identifiers (project_id, import_id, external_value)
    WHERE kind = 'xref';

CREATE UNIQUE INDEX external_provenance ON external_identifiers (project_id, import_id, namespace, external_value, kind, record_locator, coalesce('person:' || person_id, 'family:' || family_id, 'episode:' || episode_id, 'event:' || event_id, 'place:' || place_id, 'source:' || source_id, 'citation:' || citation_id, 'assertion:' || assertion_id, 'repository:' || repository_id, 'media:' || media_id, 'note:' || note_id));

CREATE INDEX external_lookup ON external_identifiers (project_id, namespace, external_value);

CREATE INDEX external_identifiers_by_person ON external_identifiers (project_id, person_id)
    WHERE person_id IS NOT NULL;

CREATE INDEX external_identifiers_by_family ON external_identifiers (project_id, family_id)
    WHERE family_id IS NOT NULL;

CREATE INDEX external_identifiers_by_episode ON external_identifiers (project_id, episode_id)
    WHERE episode_id IS NOT NULL;

CREATE INDEX external_identifiers_by_event ON external_identifiers (project_id, event_id)
    WHERE event_id IS NOT NULL;

CREATE INDEX external_identifiers_by_place ON external_identifiers (project_id, place_id)
    WHERE place_id IS NOT NULL;

CREATE INDEX external_identifiers_by_source ON external_identifiers (project_id, source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX external_identifiers_by_citation ON external_identifiers (project_id, citation_id)
    WHERE citation_id IS NOT NULL;

CREATE INDEX external_identifiers_by_assertion ON external_identifiers (project_id, assertion_id)
    WHERE assertion_id IS NOT NULL;

CREATE INDEX external_identifiers_by_repository ON external_identifiers (project_id, repository_id)
    WHERE repository_id IS NOT NULL;

CREATE INDEX external_identifiers_by_media ON external_identifiers (project_id, media_id)
    WHERE media_id IS NOT NULL;

CREATE INDEX external_identifiers_by_note ON external_identifiers (project_id, note_id)
    WHERE note_id IS NOT NULL;

CREATE TABLE audit_log (
    project_id TEXT NOT NULL,
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    revision INTEGER NOT NULL CHECK (revision > 0),
    actor_user_id TEXT,
    action TEXT NOT NULL CHECK (length(trim(action)) > 0),
    reason TEXT,
    operation_id TEXT CHECK (operation_id IS NULL OR (
        length(CAST(operation_id AS BLOB)) = 36 AND substr(operation_id, 9, 1) = '-' AND substr(operation_id, 14, 1) = '-'
        AND substr(operation_id, 19, 1) = '-' AND substr(operation_id, 24, 1) = '-'
        AND length(replace(operation_id, '-', '')) = 32
        AND replace(operation_id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(operation_id, 15, 1) = '7' AND substr(operation_id, 20, 1) IN ('8', '9', 'a', 'b')
    )),
    affected_ids TEXT NOT NULL CHECK (CASE WHEN json_valid(affected_ids) THEN json_type(affected_ids) = 'array' ELSE 0 END),
    change_json TEXT CHECK (CASE WHEN json_valid(change_json) THEN json_type(change_json) = 'object' ELSE change_json IS NULL END),
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    UNIQUE (project_id, revision),
    UNIQUE (project_id, operation_id),
    FOREIGN KEY (actor_user_id) REFERENCES users (id)
) STRICT;

CREATE INDEX audit_by_actor ON audit_log (actor_user_id)
    WHERE actor_user_id IS NOT NULL;

CREATE TABLE person_redirects (
    project_id TEXT NOT NULL,
    old_person_id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(old_person_id AS BLOB)) = 36 AND substr(old_person_id, 9, 1) = '-' AND substr(old_person_id, 14, 1) = '-'
        AND substr(old_person_id, 19, 1) = '-' AND substr(old_person_id, 24, 1) = '-'
        AND length(replace(old_person_id, '-', '')) = 32
        AND replace(old_person_id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(old_person_id, 15, 1) = '7' AND substr(old_person_id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    target_person_id TEXT NOT NULL,
    audit_id TEXT NOT NULL,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, old_person_id),
    CHECK (old_person_id <> target_person_id),
    FOREIGN KEY (project_id, target_person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, audit_id) REFERENCES audit_log (project_id, id)
) STRICT;

CREATE INDEX person_redirects_by_target ON person_redirects (project_id, target_person_id);

CREATE INDEX person_redirects_by_audit ON person_redirects (project_id, audit_id);

CREATE INDEX assertions_by_date ON assertions (project_id, date_id)
    WHERE date_id IS NOT NULL;

CREATE INDEX assertions_by_place ON assertions (project_id, place_id)
    WHERE place_id IS NOT NULL;

CREATE INDEX place_names_by_date ON place_names (project_id, date_id)
    WHERE date_id IS NOT NULL;

CREATE INDEX place_hierarchies_by_date ON place_hierarchies (project_id, date_id)
    WHERE date_id IS NOT NULL;

CREATE INDEX sources_by_date ON sources (project_id, date_id)
    WHERE date_id IS NOT NULL;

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
    -- Keep the reached person outside the indexed lookup of outgoing edges.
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
    -- Keep the reached person outside the indexed lookup of outgoing edges.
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

-- +goose StatementBegin
CREATE TRIGGER persons_no_redirect_id
BEFORE INSERT ON persons
WHEN EXISTS (SELECT 1 FROM person_redirects WHERE old_person_id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'person ID is reserved by a redirect');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER persons_identity_immutable
BEFORE UPDATE OF id, project_id ON persons
WHEN NEW.id <> OLD.id OR NEW.project_id <> OLD.project_id
BEGIN
    SELECT RAISE(ABORT, 'person identity is immutable');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER redirect_source_must_be_retired
BEFORE INSERT ON person_redirects
WHEN EXISTS (SELECT 1 FROM persons WHERE id = NEW.old_person_id)
BEGIN
    SELECT RAISE(ABORT, 'redirect source is an active person');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER redirect_no_replace
BEFORE INSERT ON person_redirects
WHEN EXISTS (SELECT 1 FROM person_redirects WHERE old_person_id = NEW.old_person_id)
BEGIN
    SELECT RAISE(ABORT, 'redirect identity is already reserved');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER redirect_identity_immutable
BEFORE UPDATE OF old_person_id, project_id, audit_id ON person_redirects
WHEN NEW.old_person_id <> OLD.old_person_id OR NEW.project_id <> OLD.project_id OR NEW.audit_id <> OLD.audit_id
BEGIN
    SELECT RAISE(ABORT, 'redirect identity and original merge are immutable');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER redirect_delete_only_with_project
BEFORE DELETE ON person_redirects
WHEN EXISTS (SELECT 1 FROM projects WHERE id = OLD.project_id)
BEGIN
    SELECT RAISE(ABORT, 'redirect is retained for the life of the project');
END;
-- +goose StatementEnd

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

-- +goose StatementBegin
CREATE TRIGGER audit_no_update
BEFORE UPDATE ON audit_log
BEGIN
    SELECT RAISE(ABORT, 'audit is append-only');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER audit_delete_only_with_project
BEFORE DELETE ON audit_log
WHEN EXISTS (SELECT 1 FROM projects WHERE id = OLD.project_id)
BEGIN
    SELECT RAISE(ABORT, 'audit is retained for the life of the project');
END;
-- +goose StatementEnd

-- +goose Down
-- Destructive. Use only on disposable development/test databases.
CREATE TEMP TABLE radix_down_guard (is_empty INTEGER NOT NULL CHECK (is_empty = 1));
INSERT INTO radix_down_guard
SELECT NOT EXISTS (SELECT 1 FROM projects) AND NOT EXISTS (SELECT 1 FROM users);
DROP TABLE radix_down_guard;
PRAGMA defer_foreign_keys = ON;
DROP VIEW event_facts;
DROP VIEW preferred_parent_edges;

DROP TABLE person_redirects;
DROP TABLE audit_log;
DROP TABLE external_identifiers;
DROP TABLE import_runs;
DROP TABLE media_links;
DROP TABLE note_links;
DROP TABLE citation_context;
DROP TABLE notes;
DROP TABLE media;
DROP TABLE report_members;
DROP TABLE report_groups;
DROP TABLE evidence;
DROP TABLE transcriptions;
DROP TABLE citations;
DROP TABLE holdings;
DROP TABLE sources;
DROP TABLE repositories;
DROP TABLE parentage_family_context;
DROP TABLE assertions;
DROP TABLE questions;
DROP TABLE place_hierarchies;
DROP TABLE place_names;
DROP TABLE places;
DROP TABLE historical_dates;
DROP TABLE events;
DROP TABLE partnership_episodes;
DROP TABLE families;
DROP TABLE persons;
DROP TABLE project_members;
DROP TABLE projects;
DROP TABLE users;
