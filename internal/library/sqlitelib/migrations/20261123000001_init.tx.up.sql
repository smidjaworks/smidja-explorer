-- The first schema of library.db (ADR 0003, 0029).
--
-- Every time is an INTEGER of Unix nanoseconds; 0 means "not set".
-- Every *_key column is the lower-case form the app compares by.
-- Lists and structured values are JSON in TEXT columns.

CREATE TABLE dirs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id   INTEGER REFERENCES dirs (id) ON DELETE CASCADE, -- NULL for a drive root
    name        TEXT    NOT NULL,
    path        TEXT    NOT NULL,
    path_key    TEXT    NOT NULL UNIQUE,
    own_library INTEGER NOT NULL DEFAULT 0, -- set on this folder itself; folders below inherit it
    denied      INTEGER NOT NULL DEFAULT 0,
    missing     INTEGER NOT NULL DEFAULT 0,
    listed_at   INTEGER NOT NULL DEFAULT 0,
    visited_at  INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split
CREATE INDEX dirs_parent ON dirs (parent_id);

--bun:split
CREATE TABLE files (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    dir_id      INTEGER NOT NULL REFERENCES dirs (id) ON DELETE CASCADE,
    name        TEXT    NOT NULL,
    name_key    TEXT    NOT NULL,
    kind        TEXT    NOT NULL,
    size        INTEGER NOT NULL,
    created_at  INTEGER NOT NULL,
    modified_at INTEGER NOT NULL,
    width       INTEGER NOT NULL DEFAULT 0,
    height      INTEGER NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    md5         TEXT    NOT NULL DEFAULT '',
    phash       INTEGER NOT NULL DEFAULT 0,
    format      TEXT    NOT NULL DEFAULT '',
    probed      INTEGER NOT NULL DEFAULT 0,
    missing     INTEGER NOT NULL DEFAULT 0,
    note        TEXT    NOT NULL DEFAULT '',
    UNIQUE (dir_id, name_key)
) STRICT;

--bun:split
-- One index per sort of the grid; the folder views filter by dir_id first.
CREATE INDEX files_created ON files (created_at, id);

--bun:split
CREATE INDEX files_dir_created ON files (dir_id, created_at, id);

--bun:split
CREATE TABLE origins (
    file_id      INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    host_url     TEXT NOT NULL DEFAULT '',
    referrer_url TEXT NOT NULL DEFAULT ''
) STRICT;

--bun:split
CREATE TABLE sources (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    site          TEXT    NOT NULL DEFAULT '',
    site_key      TEXT    NOT NULL DEFAULT '',
    post_url      TEXT    NOT NULL DEFAULT '',
    media_url     TEXT    NOT NULL DEFAULT '',
    author        TEXT    NOT NULL DEFAULT '',
    author_handle TEXT    NOT NULL DEFAULT '',
    caption       TEXT    NOT NULL DEFAULT '',
    hashtags      TEXT    NOT NULL DEFAULT '[]', -- JSON: []string
    site_tags     TEXT    NOT NULL DEFAULT '[]', -- JSON: []RawTag
    posted_at     INTEGER NOT NULL DEFAULT 0,
    fetched_at    INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split
-- A post is stored once. Sources without a post URL are never merged.
CREATE UNIQUE INDEX sources_post ON sources (post_url, media_url) WHERE post_url <> '';

--bun:split
CREATE INDEX sources_site ON sources (site_key);

--bun:split
CREATE TABLE file_sources (
    file_id   INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    source_id INTEGER NOT NULL REFERENCES sources (id) ON DELETE CASCADE,
    seq       INTEGER PRIMARY KEY AUTOINCREMENT, -- the order the links were made in
    UNIQUE (file_id, source_id)
) STRICT;

--bun:split
CREATE INDEX file_sources_source ON file_sources (source_id);

--bun:split
CREATE TABLE batches (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    site       TEXT    NOT NULL DEFAULT '',
    label      TEXT    NOT NULL DEFAULT '',
    started_at INTEGER NOT NULL DEFAULT 0,
    ended_at   INTEGER NOT NULL DEFAULT 0,
    file_count INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split
-- A file is in at most one batch: the last one it was put in.
CREATE TABLE batch_files (
    file_id  INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    batch_id INTEGER NOT NULL REFERENCES batches (id) ON DELETE CASCADE
) STRICT;

--bun:split
CREATE INDEX batch_files_batch ON batch_files (batch_id);

--bun:split
CREATE TABLE evidence (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    view_kind    TEXT    NOT NULL DEFAULT '',
    view_index   INTEGER NOT NULL DEFAULT 0,
    view_time_ms INTEGER NOT NULL DEFAULT 0,
    producer     TEXT    NOT NULL,
    model        TEXT    NOT NULL DEFAULT '',
    kind         TEXT    NOT NULL,
    source_id    INTEGER NOT NULL DEFAULT 0, -- 0 unless the evidence belongs to one post
    payload      TEXT    NOT NULL DEFAULT '', -- JSON; its shape depends on kind
    created_at   INTEGER NOT NULL,
    UNIQUE (file_id, view_kind, view_index, view_time_ms, producer, model, kind, source_id)
) STRICT;

--bun:split
CREATE TABLE tags (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    type      TEXT    NOT NULL,
    name      TEXT    NOT NULL,
    name_key  TEXT    NOT NULL,
    parent_id INTEGER REFERENCES tags (id) ON DELETE SET NULL,
    UNIQUE (type, name_key)
) STRICT;

--bun:split
CREATE TABLE aliases (
    text   TEXT PRIMARY KEY,
    tag_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE
) STRICT;

--bun:split
CREATE TABLE file_tags (
    file_id    INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    tag_id     INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    state      TEXT    NOT NULL,
    confidence REAL    NOT NULL DEFAULT 0,
    producers  TEXT    NOT NULL DEFAULT '[]', -- JSON: []string
    updated_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (file_id, tag_id)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX file_tags_tag ON file_tags (tag_id, state);

--bun:split
CREATE TABLE review_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id    INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    kind       TEXT    NOT NULL,
    type       TEXT    NOT NULL DEFAULT '',
    candidates TEXT    NOT NULL DEFAULT '[]',  -- JSON: []TagAssignment
    raw        TEXT    NOT NULL DEFAULT '[]',  -- JSON: []RawTag
    proposed   TEXT    NOT NULL DEFAULT 'null' -- JSON: Tag or null
) STRICT;

--bun:split
CREATE INDEX review_items_file ON review_items (file_id);

--bun:split
-- Done jobs are deleted, so this table holds only what is still to do.
-- file_id is 0 for a capture job, so it carries no foreign key; the store
-- deletes a file's jobs with the file.
CREATE TABLE jobs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id    INTEGER NOT NULL DEFAULT 0,
    kind       TEXT    NOT NULL,
    producer   TEXT    NOT NULL DEFAULT '',
    model      TEXT    NOT NULL DEFAULT '',
    arg        TEXT    NOT NULL DEFAULT '',
    priority   INTEGER NOT NULL DEFAULT 0,
    state      TEXT    NOT NULL DEFAULT 'pending',
    attempts   INTEGER NOT NULL DEFAULT 0,
    not_before INTEGER NOT NULL DEFAULT 0,
    suspect    INTEGER NOT NULL DEFAULT 0,
    last_error TEXT    NOT NULL DEFAULT '',
    UNIQUE (file_id, kind, producer, model, arg)
) STRICT;

--bun:split
CREATE INDEX jobs_take ON jobs (state, kind, priority);

--bun:split
CREATE TABLE sent_log (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id  INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    producer TEXT    NOT NULL DEFAULT '',
    host     TEXT    NOT NULL DEFAULT '',
    what     TEXT    NOT NULL DEFAULT '',
    at       INTEGER NOT NULL
) STRICT;

--bun:split
CREATE INDEX sent_log_file ON sent_log (file_id);
