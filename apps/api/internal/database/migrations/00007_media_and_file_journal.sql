-- +goose NO TRANSACTION
-- +goose Up
-- Schema 7 (Etappe 4.8.3):
--   S-01: Persistent file_journal without ON DELETE CASCADE on project_id.
--   S-02: Extended media metadata (origin, dimensions, page_count, verified_at, supersedes_media_id + cycle guard, checksum check & index).
--   S-03: Extended media_links targets (family_id, event_id) and structured digital PDF page ranges (page_start, page_end).
--   S-04: Manual primary person portrait selection (media_links.is_primary + partial unique index).

PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

CREATE TABLE media_new (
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
    checksum TEXT CHECK (checksum IS NULL OR (length(checksum) = 64 AND checksum NOT GLOB '*[^0-9a-f]*')),
    rights_note TEXT,
    storage_path TEXT NOT NULL UNIQUE,
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'available', 'missing')),
    origin TEXT NOT NULL DEFAULT 'upload' CHECK (origin IN ('upload', 'gedcom_import', 'replacement', 'migration')),
    width INTEGER CHECK (width IS NULL OR width > 0),
    height INTEGER CHECK (height IS NULL OR height > 0),
    page_count INTEGER CHECK (page_count IS NULL OR page_count > 0),
    verified_at INTEGER,
    supersedes_media_id TEXT,
    created_at INTEGER NOT NULL DEFAULT (unixepoch() * 1000),
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, supersedes_media_id) REFERENCES media (project_id, id),
    CHECK (storage_path = 'media/' || project_id || '/' || id),
    CHECK (state <> 'available' OR byte_size IS NOT NULL),
    CHECK ((width IS NULL) = (height IS NULL)),
    CHECK (supersedes_media_id IS NULL OR supersedes_media_id <> id)
) STRICT;

INSERT INTO media_new (
    project_id, id, original_filename, title, mime_type, byte_size,
    checksum, rights_note, storage_path, state, created_at
)
SELECT
    project_id, id, original_filename, title, mime_type, byte_size,
    checksum, rights_note, storage_path, state, created_at
FROM media;

DROP TABLE media;
ALTER TABLE media_new RENAME TO media;

CREATE INDEX media_by_checksum ON media (project_id, checksum)
    WHERE checksum IS NOT NULL;

CREATE INDEX media_by_supersedes ON media (project_id, supersedes_media_id)
    WHERE supersedes_media_id IS NOT NULL;

-- +goose StatementBegin
CREATE TRIGGER media_supersedes_no_cycle_insert
BEFORE INSERT ON media
WHEN NEW.supersedes_media_id IS NOT NULL AND NEW.supersedes_media_id <> NEW.id
BEGIN
    SELECT RAISE(ABORT, 'media supersedes cycle')
    WHERE EXISTS (
        WITH RECURSIVE chain(media_id) AS (
            VALUES (NEW.supersedes_media_id)
            UNION
            SELECT m.supersedes_media_id
            FROM chain c
            CROSS JOIN media m
              ON m.project_id = NEW.project_id
             AND m.id = c.media_id
            WHERE m.supersedes_media_id IS NOT NULL
        )
        SELECT 1 FROM chain WHERE media_id = NEW.id
    );
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER media_supersedes_no_cycle_update
BEFORE UPDATE OF project_id, supersedes_media_id ON media
WHEN NEW.supersedes_media_id IS NOT NULL AND NEW.supersedes_media_id <> NEW.id
BEGIN
    SELECT RAISE(ABORT, 'media supersedes cycle')
    WHERE EXISTS (
        WITH RECURSIVE chain(media_id) AS (
            VALUES (NEW.supersedes_media_id)
            UNION
            SELECT m.supersedes_media_id
            FROM chain c
            CROSS JOIN media m
              ON m.project_id = NEW.project_id
             AND m.id = c.media_id
            WHERE m.supersedes_media_id IS NOT NULL
              AND m.id <> OLD.id
        )
        SELECT 1 FROM chain WHERE media_id = NEW.id
    );
END;
-- +goose StatementEnd

CREATE TABLE media_links_new (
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
    page_start INTEGER CHECK (page_start IS NULL OR page_start >= 1),
    page_end INTEGER CHECK (page_end IS NULL OR (page_start IS NOT NULL AND page_end >= page_start)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    person_id TEXT,
    family_id TEXT,
    event_id TEXT,
    source_id TEXT,
    citation_id TEXT,
    FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, linked_media_id) REFERENCES media (project_id, id),
    CHECK ((person_id IS NOT NULL) + (family_id IS NOT NULL) + (event_id IS NOT NULL) + (source_id IS NOT NULL) + (citation_id IS NOT NULL) = 1),
    FOREIGN KEY (project_id, person_id) REFERENCES persons (project_id, id),
    FOREIGN KEY (project_id, family_id) REFERENCES families (project_id, id),
    FOREIGN KEY (project_id, event_id) REFERENCES events (project_id, id),
    FOREIGN KEY (project_id, source_id) REFERENCES sources (project_id, id),
    FOREIGN KEY (project_id, citation_id) REFERENCES citations (project_id, id),
    CHECK (segment = '' OR citation_id IS NOT NULL),
    CHECK (page_start IS NULL OR citation_id IS NOT NULL OR source_id IS NOT NULL OR event_id IS NOT NULL),
    CHECK (is_primary = 0 OR person_id IS NOT NULL)
) STRICT;

INSERT INTO media_links_new (
    project_id, id, linked_media_id, segment, label, person_id, source_id, citation_id
)
SELECT
    project_id, id, linked_media_id, segment, label, person_id, source_id, citation_id
FROM media_links;

DROP TABLE media_links;
ALTER TABLE media_links_new RENAME TO media_links;

CREATE UNIQUE INDEX media_links_pair ON media_links (
    project_id,
    linked_media_id,
    coalesce('person:' || person_id, 'family:' || family_id, 'event:' || event_id, 'source:' || source_id, 'citation:' || citation_id),
    segment
);

CREATE INDEX media_links_by_person ON media_links (project_id, person_id)
    WHERE person_id IS NOT NULL;

CREATE INDEX media_links_by_family ON media_links (project_id, family_id)
    WHERE family_id IS NOT NULL;

CREATE INDEX media_links_by_event ON media_links (project_id, event_id)
    WHERE event_id IS NOT NULL;

CREATE INDEX media_links_by_source ON media_links (project_id, source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX media_links_by_citation ON media_links (project_id, citation_id)
    WHERE citation_id IS NOT NULL;

CREATE UNIQUE INDEX media_links_one_primary_portrait ON media_links (project_id, person_id)
    WHERE person_id IS NOT NULL AND is_primary = 1;

CREATE TABLE file_journal (
    id TEXT PRIMARY KEY NOT NULL CHECK (
        length(CAST(id AS BLOB)) = 36 AND substr(id, 9, 1) = '-' AND substr(id, 14, 1) = '-'
        AND substr(id, 19, 1) = '-' AND substr(id, 24, 1) = '-'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(id, 15, 1) = '7' AND substr(id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    project_id TEXT NOT NULL CHECK (
        length(CAST(project_id AS BLOB)) = 36 AND substr(project_id, 9, 1) = '-' AND substr(project_id, 14, 1) = '-'
        AND substr(project_id, 19, 1) = '-' AND substr(project_id, 24, 1) = '-'
        AND length(replace(project_id, '-', '')) = 32
        AND replace(project_id, '-', '') NOT GLOB '*[^0-9a-f]*'
        AND substr(project_id, 15, 1) = '7' AND substr(project_id, 20, 1) IN ('8', '9', 'a', 'b')
    ),
    op TEXT NOT NULL CHECK (op IN ('publish', 'delete_object', 'delete_prefix')),
    scope TEXT NOT NULL CHECK (scope IN ('media', 'original', 'derived', 'exchange_artifact')),
    object_key TEXT NOT NULL CHECK (
        object_key LIKE 'media/%'
        OR object_key LIKE 'originals/%'
        OR object_key LIKE 'derived/%'
    ),
    media_id TEXT,
    operation_id TEXT,
    expected_sha256 TEXT CHECK (expected_sha256 IS NULL OR (length(expected_sha256) = 64 AND expected_sha256 NOT GLOB '*[^0-9a-f]*')),
    expected_bytes INTEGER CHECK (expected_bytes IS NULL OR expected_bytes >= 0),
    state TEXT NOT NULL CHECK (state IN ('writing', 'committed', 'cleanup_pending', 'delete_pending', 'done')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT,
    lease_until INTEGER,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    CHECK (
        (op = 'delete_prefix' AND object_key IN ('media/' || project_id || '/', 'originals/' || project_id || '/', 'derived/' || project_id || '/'))
        OR (op IN ('publish', 'delete_object') AND (
            object_key LIKE 'media/' || project_id || '/%'
            OR object_key LIKE 'originals/' || project_id || '/%'
            OR object_key LIKE 'derived/' || project_id || '/%'
        ))
    )
) STRICT;

CREATE INDEX file_journal_pending ON file_journal (state, lease_until, created_at)
    WHERE state IN ('writing', 'cleanup_pending', 'delete_pending');

CREATE INDEX file_journal_by_key ON file_journal (object_key, state);

COMMIT;
PRAGMA foreign_keys = ON;

-- +goose Down
-- Destructive. Use only on disposable empty development/test databases.
DROP TABLE IF EXISTS temp.radix_down7_guard;
CREATE TEMP TABLE radix_down7_guard (is_empty INTEGER NOT NULL CHECK (is_empty = 1));
INSERT INTO radix_down7_guard
SELECT NOT EXISTS (SELECT 1 FROM projects) AND NOT EXISTS (SELECT 1 FROM users) AND NOT EXISTS (SELECT 1 FROM file_journal);
DROP TABLE radix_down7_guard;

PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

DROP TABLE file_journal;

CREATE TABLE media_links_old (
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

DROP TABLE media_links;
ALTER TABLE media_links_old RENAME TO media_links;

CREATE UNIQUE INDEX media_links_pair ON media_links (project_id, linked_media_id, coalesce('person:' || person_id, 'source:' || source_id, 'citation:' || citation_id), segment);
CREATE INDEX media_links_by_person ON media_links (project_id, person_id) WHERE person_id IS NOT NULL;
CREATE INDEX media_links_by_source ON media_links (project_id, source_id) WHERE source_id IS NOT NULL;
CREATE INDEX media_links_by_citation ON media_links (project_id, citation_id) WHERE citation_id IS NOT NULL;

CREATE TABLE media_old (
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

DROP TABLE media;
ALTER TABLE media_old RENAME TO media;

COMMIT;
PRAGMA foreign_keys = ON;
