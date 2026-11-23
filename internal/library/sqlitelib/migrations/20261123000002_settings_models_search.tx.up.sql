-- The rest of the plan's data model for library.db: settings, installed
-- models, the full-text index, saved views and collections. Nothing reads or
-- writes these tables yet; each gets its store methods with the feature that
-- uses it. Times are Unix nanoseconds, as everywhere.

-- One row per setting. The value is JSON, so a setting can be a list or a
-- structure: the library folders' exclusions and name patterns (ADR 0025),
-- the open tabs (ADR 0022), the caption server.
CREATE TABLE settings (
    key        TEXT    PRIMARY KEY,
    value      TEXT    NOT NULL,
    updated_at INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

--bun:split
-- A model that has been downloaded, with its manifest as it was installed, so
-- a changed catalogue does not change what an installed model is (ADR 0014).
CREATE TABLE models (
    id           TEXT    PRIMARY KEY, -- the manifest's ID; it includes the version
    role         TEXT    NOT NULL,
    manifest     TEXT    NOT NULL,    -- JSON: ModelManifest
    installed_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX models_role ON models (role);

--bun:split
-- The model in use for a role, and the one being switched to. Removing a
-- model empties the place it held.
CREATE TABLE model_roles (
    role       TEXT PRIMARY KEY,
    active_id  TEXT REFERENCES models (id) ON DELETE SET NULL,
    pending_id TEXT REFERENCES models (id) ON DELETE SET NULL
) STRICT, WITHOUT ROWID;

--bun:split
-- The full-text index. It holds the index only (contentless): the text stays
-- in files, evidence, sources and tags. The rowid is the file's ID. It is
-- filled when search is built in phase 3 and can always be made again.
CREATE VIRTUAL TABLE search USING fts5 (
    note,
    caption,
    source,
    tags,
    content = '',
    contentless_delete = 1,
    tokenize = 'unicode61 remove_diacritics 2'
);

--bun:split
-- A stored filter: the query of a view under a name.
CREATE TABLE saved_views (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,
    name_key   TEXT    NOT NULL UNIQUE,
    query      TEXT    NOT NULL, -- JSON: Query
    position   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
) STRICT;

--bun:split
-- A hand-picked set of files.
CREATE TABLE collections (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,
    name_key   TEXT    NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
) STRICT;

--bun:split
CREATE TABLE collection_files (
    collection_id INTEGER NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    file_id       INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    added_at      INTEGER NOT NULL,
    PRIMARY KEY (collection_id, file_id)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX collection_files_file ON collection_files (file_id);

--bun:split
-- Exact duplicates are found by content hash (phase 2).
CREATE INDEX files_md5 ON files (md5) WHERE md5 <> '';
