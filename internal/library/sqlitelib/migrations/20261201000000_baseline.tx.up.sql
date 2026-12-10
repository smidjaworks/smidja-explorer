-- The schema of library, made from the migrations before it.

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
, sort_order TEXT NOT NULL DEFAULT '', excluded TEXT NOT NULL DEFAULT '', hidden INTEGER NOT NULL DEFAULT 0, shows TEXT NOT NULL DEFAULT '') STRICT;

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
    note        TEXT    NOT NULL DEFAULT '', deleted_at INTEGER NOT NULL DEFAULT 0, ext TEXT NOT NULL DEFAULT '', seen_at INTEGER NOT NULL DEFAULT 0, hidden INTEGER NOT NULL DEFAULT 0, turn INTEGER NOT NULL DEFAULT 0 CHECK (turn BETWEEN 0 AND 3), fresh INTEGER NOT NULL DEFAULT 0, missing_at INTEGER NOT NULL DEFAULT 0, standin_source TEXT NOT NULL DEFAULT '', standin_width INTEGER NOT NULL DEFAULT 0, standin_height INTEGER NOT NULL DEFAULT 0,
    UNIQUE (dir_id, name_key)
) STRICT;

--bun:split

CREATE TABLE origins (
    file_id      INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    host_url     TEXT NOT NULL DEFAULT '',
    referrer_url TEXT NOT NULL DEFAULT ''
, zone INTEGER NOT NULL DEFAULT 0) STRICT;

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

CREATE TABLE file_sources (
    file_id   INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    source_id INTEGER NOT NULL REFERENCES sources (id) ON DELETE CASCADE,
    seq       INTEGER PRIMARY KEY AUTOINCREMENT, -- the order the links were made in
    UNIQUE (file_id, source_id)
) STRICT;

--bun:split

CREATE TABLE batches (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    site       TEXT    NOT NULL DEFAULT '',
    label      TEXT    NOT NULL DEFAULT '',
    started_at INTEGER NOT NULL DEFAULT 0,
    ended_at   INTEGER NOT NULL DEFAULT 0,
    file_count INTEGER NOT NULL DEFAULT 0
, dir_id INTEGER NOT NULL DEFAULT 0) STRICT;

--bun:split

CREATE TABLE batch_files (
    file_id  INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    batch_id INTEGER NOT NULL REFERENCES batches (id) ON DELETE CASCADE
) STRICT;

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
    parent_id INTEGER REFERENCES tags (id) ON DELETE SET NULL, description TEXT NOT NULL DEFAULT '', media TEXT NOT NULL DEFAULT 'any' CHECK (media IN ('any', 'image', 'video')), by_face INTEGER NOT NULL DEFAULT 0 CHECK (by_face IN (0, 1)),
    UNIQUE (type, name_key)
) STRICT;

--bun:split

CREATE TABLE aliases (
    text   TEXT PRIMARY KEY,
    tag_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE
, origin TEXT NOT NULL DEFAULT '', site TEXT NOT NULL DEFAULT '', checked_at INTEGER NOT NULL DEFAULT 0) STRICT;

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

CREATE TABLE review_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id    INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    kind       TEXT    NOT NULL,
    type       TEXT    NOT NULL DEFAULT '',
    candidates TEXT    NOT NULL DEFAULT '[]',  -- JSON: []TagAssignment
    raw        TEXT    NOT NULL DEFAULT '[]',  -- JSON: []RawTag
    proposed   TEXT    NOT NULL DEFAULT 'null' -- JSON: Tag or null
, key TEXT NOT NULL DEFAULT '', score REAL NOT NULL DEFAULT 0, kind_source TEXT NOT NULL DEFAULT '') STRICT;

--bun:split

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
    last_error TEXT    NOT NULL DEFAULT '', file_created INTEGER NOT NULL DEFAULT 0, rank_in_file INTEGER NOT NULL DEFAULT 0, aside INTEGER NOT NULL DEFAULT 0 CHECK (aside IN (0, 1)),
    UNIQUE (file_id, kind, producer, model, arg)
) STRICT;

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

CREATE TABLE settings (
    key        TEXT    PRIMARY KEY,
    value      TEXT    NOT NULL,
    updated_at INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE models (
    id           TEXT    PRIMARY KEY, -- the manifest's ID; it includes the version
    role         TEXT    NOT NULL,
    manifest     TEXT    NOT NULL,    -- JSON: ModelManifest
    installed_at INTEGER NOT NULL
, state TEXT NOT NULL DEFAULT 'ready', state_detail TEXT NOT NULL DEFAULT '', licence_sha256 TEXT NOT NULL DEFAULT '', licence_accepted INTEGER NOT NULL DEFAULT 0, bytes_done INTEGER NOT NULL DEFAULT 0, bytes_total INTEGER NOT NULL DEFAULT 0, crashes INTEGER NOT NULL DEFAULT 0, labels TEXT NOT NULL DEFAULT '[]', queued_at INTEGER NOT NULL DEFAULT 0) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE model_roles (
    role       TEXT PRIMARY KEY,
    active_id  TEXT REFERENCES models (id) ON DELETE SET NULL,
    pending_id TEXT REFERENCES models (id) ON DELETE SET NULL
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE saved_views (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,
    name_key   TEXT    NOT NULL UNIQUE,
    query      TEXT    NOT NULL, -- JSON: Query
    position   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
, dir_id INTEGER REFERENCES dirs (id) ON DELETE SET NULL, path TEXT NOT NULL DEFAULT '') STRICT;

--bun:split

CREATE TABLE collections (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,
    name_key   TEXT    NOT NULL UNIQUE,
    created_at INTEGER NOT NULL
, builtin TEXT NOT NULL DEFAULT '', position INTEGER NOT NULL DEFAULT 0) STRICT;

--bun:split

CREATE TABLE collection_files (
    collection_id INTEGER NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    file_id       INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    added_at      INTEGER NOT NULL, position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (collection_id, file_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE pins (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    kind       TEXT    NOT NULL CHECK (kind IN ('dir', 'file')),
    dir_id     INTEGER REFERENCES dirs (id) ON DELETE SET NULL,
    file_id    INTEGER REFERENCES files (id) ON DELETE SET NULL,
    path       TEXT    NOT NULL,              -- the target's last known path
    label      TEXT    NOT NULL DEFAULT '',   -- empty shows the target's name
    icon       TEXT    NOT NULL,              -- a design-system icon name
    tint       TEXT    NOT NULL DEFAULT 'ink', -- ink, cool or warm
    position   INTEGER NOT NULL,              -- the owner's order, from 0
    created_at INTEGER NOT NULL               -- Unix nanoseconds
);

--bun:split

CREATE TABLE identity_choices (
    file_id      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    candidate_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    PRIMARY KEY (file_id, candidate_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE source_reads (
    file_id    INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    version    TEXT    NOT NULL,
    site       TEXT    NOT NULL DEFAULT '',
    confidence REAL    NOT NULL DEFAULT 0,
    read_at    INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split

CREATE TABLE duplicate_answers (
    file_a      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_b      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    answer      TEXT    NOT NULL CHECK (answer IN ('keep_all', 'not_same')),
    answered_at INTEGER NOT NULL,
    PRIMARY KEY (file_a, file_b),
    CHECK (file_a < file_b)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE merge_due (
    seq     INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL UNIQUE REFERENCES files (id) ON DELETE CASCADE,
    front   INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split

CREATE TABLE ignored_names (
    key        TEXT    PRIMARY KEY,
    ignored    INTEGER NOT NULL,
    changed_at INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

--bun:split

CREATE VIRTUAL TABLE search USING fts5 (
    name,
    note,
    tags,
    source,
    meta,
    sidecar,
    caption,
    content = '',
    contentless_delete = 1,
    tokenize = 'unicode61 remove_diacritics 2'
);

--bun:split

CREATE TABLE search_due (
    seq     INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL UNIQUE
) STRICT;

--bun:split

CREATE TABLE tag_not_duplicates (
    tag_a       INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    tag_b       INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    answered_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (tag_a, tag_b),
    CHECK (tag_a < tag_b)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE undo_steps (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    action     TEXT    NOT NULL,
    args       TEXT    NOT NULL DEFAULT '{}', -- JSON: the names and counts the label needs
    state      TEXT    NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'done', 'undone', 'blocked')),
    undoable   INTEGER NOT NULL DEFAULT 1,
    reason     TEXT    NOT NULL DEFAULT '',
    files      INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    undone_at  INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split

CREATE TABLE undo_rows (
    ord     INTEGER PRIMARY KEY,
    step_id INTEGER NOT NULL REFERENCES undo_steps (id) ON DELETE CASCADE,
    tbl     TEXT    NOT NULL,
    key     TEXT    NOT NULL,
    before  TEXT,
    after   TEXT
) STRICT;

--bun:split

CREATE TABLE undo_now (
    step_id INTEGER NOT NULL
) STRICT;

--bun:split

CREATE TABLE classifier_rules (
    tag_id    INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    model_id  TEXT    NOT NULL,
    kind      TEXT    NOT NULL, -- 'phrase', 'centroid' or 'linear'
    weights   BLOB    NOT NULL,
    bias      REAL    NOT NULL DEFAULT 0,
    calib_a   REAL    NOT NULL DEFAULT 1,
    calib_b   REAL    NOT NULL DEFAULT 0,
    positives INTEGER NOT NULL DEFAULT 0,
    negatives INTEGER NOT NULL DEFAULT 0,
    version   INTEGER NOT NULL, -- the fitting code's version
    fitted_at INTEGER NOT NULL,
    PRIMARY KEY (tag_id, model_id)
) STRICT;

--bun:split

CREATE TABLE classifier_due (
    tag_id INTEGER PRIMARY KEY REFERENCES tags (id) ON DELETE CASCADE,
    seq    INTEGER NOT NULL
) STRICT;

--bun:split

CREATE TABLE condition_scores (
    file_id  INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    model_id TEXT    NOT NULL, -- the embedding model
    score    REAL    NOT NULL,
    PRIMARY KEY (file_id, tag_id, model_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE name_census (
    key        TEXT    PRIMARY KEY, -- tagkey.Alias of the name
    files      INTEGER NOT NULL,
    counted_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE role_rules (
    dir_id INTEGER NOT NULL REFERENCES dirs (id) ON DELETE CASCADE,
    role   TEXT    NOT NULL, -- 'tagger:image:photo'
    mode   TEXT    NOT NULL CHECK (mode IN ('always', 'never')),
    PRIMARY KEY (dir_id, role)
) STRICT;

--bun:split

CREATE TABLE lookalike_dismissed (
    file_id   INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    anchor_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    PRIMARY KEY (file_id, anchor_id)
) STRICT;

--bun:split

CREATE TABLE character_series (
    character_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    series_id    INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (character_id, series_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE name_kinds (
    key   TEXT    NOT NULL,
    kind  TEXT    NOT NULL,
    files INTEGER NOT NULL,
    PRIMARY KEY (key, kind)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE import_results (
    step_id    INTEGER PRIMARY KEY REFERENCES undo_steps (id) ON DELETE CASCADE,
    json       TEXT    NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

--bun:split

CREATE TABLE palettes (
    file_id INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    version INTEGER NOT NULL
) STRICT;

--bun:split

CREATE TABLE palette_colours (
    file_id INTEGER NOT NULL REFERENCES palettes (file_id) ON DELETE CASCADE,
    rank    INTEGER NOT NULL,
    l       INTEGER NOT NULL,
    a       INTEGER NOT NULL,
    b       INTEGER NOT NULL,
    share   INTEGER NOT NULL,
    cell    INTEGER NOT NULL,
    PRIMARY KEY (file_id, rank)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE "import_taggings" (
    path   TEXT    NOT NULL,
    tag_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (path, tag_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE tag_links (
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    url      TEXT    NOT NULL CHECK (url LIKE 'http://%' OR url LIKE 'https://%'),
    title    TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (tag_id, position)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE sequences (
    id         INTEGER PRIMARY KEY,
    uid        TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL CHECK (name <> ''),
    state      TEXT    NOT NULL CHECK (state IN ('suggested', 'confirmed')),
    found_by   TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    changed_at INTEGER NOT NULL
, found_with TEXT NOT NULL DEFAULT '', confidence REAL NOT NULL DEFAULT 0, maybe INTEGER NOT NULL DEFAULT 0 CHECK (maybe IN (0, 1))) STRICT;

--bun:split

CREATE TABLE sequence_steps (
    file_id     INTEGER NOT NULL PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    sequence_id INTEGER NOT NULL REFERENCES sequences (id) ON DELETE CASCADE,
    position    INTEGER NOT NULL,
    role        TEXT    NOT NULL DEFAULT '' CHECK (role IN ('', 'sketch', 'lines', 'flats', 'shading', 'final')),
    offered     INTEGER NOT NULL DEFAULT 0 CHECK (offered IN (0, 1))
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE sequence_not (
    file_a INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_b INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    CHECK (file_a < file_b),
    PRIMARY KEY (file_a, file_b)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE sequence_dirs (
    dir_id     INTEGER NOT NULL PRIMARY KEY REFERENCES dirs (id) ON DELETE CASCADE,
    found_with TEXT    NOT NULL
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE sequence_labels (
    id          INTEGER PRIMARY KEY,
    file_a      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_b      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    same        INTEGER NOT NULL CHECK (same IN (0, 1)),
    source      TEXT    NOT NULL CHECK (source IN ('confirm', 'not_sequence', 'not_step', 'add', 'make')),
    missed      INTEGER NOT NULL DEFAULT 0 CHECK (missed IN (0, 1)),
    answered_at INTEGER NOT NULL,
    finder      TEXT    NOT NULL DEFAULT '',
    features    TEXT    NOT NULL DEFAULT '{}',
    CHECK (file_a < file_b)
) STRICT;

--bun:split

CREATE TABLE tag_faces (
    id      INTEGER PRIMARY KEY,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    tag_id  INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    x       REAL    NOT NULL CHECK (x >= 0 AND x <= 1),
    y       REAL    NOT NULL CHECK (y >= 0 AND y <= 1),
    w       REAL    NOT NULL CHECK (w > 0 AND w <= 1),
    h       REAL    NOT NULL CHECK (h > 0 AND h <= 1),
    answer  TEXT    NOT NULL CHECK (answer IN ('yes', 'no'))
) STRICT;

--bun:split

CREATE TABLE "written_files" (
    id           INTEGER PRIMARY KEY,
    kind         TEXT    NOT NULL CHECK (kind IN ('sidecar', 'xmp', 'sequence')),
    file_id      INTEGER REFERENCES files (id) ON DELETE CASCADE,
    sequence_uid TEXT,
    path_key     TEXT    NOT NULL,
    path         TEXT    NOT NULL,
    md5          TEXT    NOT NULL,
    size         INTEGER NOT NULL,
    modified     INTEGER NOT NULL,
    written_at   INTEGER NOT NULL,
    step_id      INTEGER NOT NULL DEFAULT 0,
    before       BLOB,
    CHECK ((kind = 'sequence') = (sequence_uid IS NOT NULL AND file_id IS NULL)),
    CHECK ((kind = 'sequence') <> (file_id IS NOT NULL)),
    UNIQUE (file_id, kind),
    UNIQUE (sequence_uid)
) STRICT;

--bun:split

CREATE TABLE face_apart (
    id     INTEGER PRIMARY KEY,
    file_a INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    xa     REAL    NOT NULL CHECK (xa >= 0 AND xa <= 1),
    ya     REAL    NOT NULL CHECK (ya >= 0 AND ya <= 1),
    wa     REAL    NOT NULL CHECK (wa > 0 AND wa <= 1),
    ha     REAL    NOT NULL CHECK (ha > 0 AND ha <= 1),
    file_b INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    xb     REAL    NOT NULL CHECK (xb >= 0 AND xb <= 1),
    yb     REAL    NOT NULL CHECK (yb >= 0 AND yb <= 1),
    wb     REAL    NOT NULL CHECK (wb > 0 AND wb <= 1),
    hb     REAL    NOT NULL CHECK (hb > 0 AND hb <= 1)
) STRICT;

--bun:split

CREATE TABLE face_hidden (
    id      INTEGER PRIMARY KEY,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    x       REAL    NOT NULL CHECK (x >= 0 AND x <= 1),
    y       REAL    NOT NULL CHECK (y >= 0 AND y <= 1),
    w       REAL    NOT NULL CHECK (w > 0 AND w <= 1),
    h       REAL    NOT NULL CHECK (h > 0 AND h <= 1)
) STRICT;

--bun:split

CREATE TABLE face_marks (
    id      INTEGER PRIMARY KEY,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    kind    TEXT    NOT NULL CHECK (kind IN ('not_face', 'drawn')),
    x       REAL    NOT NULL CHECK (x >= 0 AND x <= 1),
    y       REAL    NOT NULL CHECK (y >= 0 AND y <= 1),
    w       REAL    NOT NULL CHECK (w > 0 AND w <= 1),
    h       REAL    NOT NULL CHECK (h > 0 AND h <= 1),
    points  TEXT    NOT NULL DEFAULT '' CHECK (points = '' OR kind = 'drawn')
) STRICT;

--bun:split

CREATE TABLE extensions (
    id              TEXT    PRIMARY KEY,
    name            TEXT    NOT NULL DEFAULT '',
    version         TEXT    NOT NULL DEFAULT '',
    form            TEXT    NOT NULL CHECK (form IN ('folder', 'archive', 'address')),
    path            TEXT    NOT NULL DEFAULT '',
    address         TEXT    NOT NULL DEFAULT '',
    manifest        TEXT    NOT NULL CHECK (json_valid(manifest)),
    manifest_sha256 TEXT    NOT NULL DEFAULT '',
    program_sha256  TEXT    NOT NULL DEFAULT '',
    command         TEXT    NOT NULL DEFAULT '',
    granted         TEXT    NOT NULL DEFAULT '[]' CHECK (json_valid(granted)),
    scope           TEXT    NOT NULL DEFAULT '{}' CHECK (json_valid(scope)),
    enabled         INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    cap             REAL    NOT NULL DEFAULT 0 CHECK (cap >= 0 AND cap <= 1),
    call_key        TEXT    NOT NULL DEFAULT '',
    signer          TEXT    NOT NULL DEFAULT '',
    added_at        INTEGER NOT NULL,
    seen_at         INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

--bun:split

CREATE TABLE extension_results (
    file_id      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    extension_id TEXT    NOT NULL,
    hook         TEXT    NOT NULL,
    version      TEXT    NOT NULL DEFAULT '',
    payload      TEXT    NOT NULL CHECK (json_valid(payload)),
    at           INTEGER NOT NULL,
    PRIMARY KEY (file_id, extension_id, hook)
) STRICT, WITHOUT ROWID;

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (1, 'medium', 'photo', 'photo', NULL, 'a photograph', 'any', 0);

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (2, 'medium', 'illustration', 'illustration', NULL, 'a digital illustration or painting', 'any', 0);

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (3, 'medium', 'sketch', 'sketch', NULL, 'a rough pencil or ink sketch', 'any', 0);

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (4, 'medium', '3D render', '3d render', NULL, 'a 3D rendered image', 'any', 0);

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (5, 'medium', 'screenshot', 'screenshot', NULL, 'a screenshot of a computer screen, an app or a game', 'any', 0);

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (6, 'medium', 'pixel art', 'pixel art', NULL, 'pixel art', 'any', 0);

--bun:split

INSERT INTO tags (id, type, name, name_key, parent_id, description, media, by_face) VALUES (7, 'medium', 'AI-generated', 'ai-generated', NULL, 'an AI-generated image', 'any', 0);

--bun:split

INSERT INTO collections (id, name, name_key, created_at, builtin, position) VALUES (1, '', 'favourites', 0, 'favourites', 0);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (1, 1);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (2, 2);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (3, 3);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (4, 4);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (5, 5);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (6, 6);

--bun:split

INSERT INTO classifier_due (tag_id, seq) VALUES (7, 7);

--bun:split

CREATE INDEX files_created ON files (created_at, id);

--bun:split

CREATE INDEX files_dir_created ON files (dir_id, created_at, id);

--bun:split

CREATE UNIQUE INDEX sources_post ON sources (post_url, media_url) WHERE post_url <> '';

--bun:split

CREATE INDEX sources_site ON sources (site_key);

--bun:split

CREATE INDEX file_sources_source ON file_sources (source_id);

--bun:split

CREATE INDEX batch_files_batch ON batch_files (batch_id);

--bun:split

CREATE INDEX file_tags_tag ON file_tags (tag_id, state);

--bun:split

CREATE INDEX review_items_file ON review_items (file_id);

--bun:split

CREATE INDEX sent_log_file ON sent_log (file_id);

--bun:split

CREATE INDEX models_role ON models (role);

--bun:split

CREATE INDEX collection_files_file ON collection_files (file_id);

--bun:split

CREATE INDEX files_md5 ON files (md5) WHERE md5 <> '';

--bun:split

CREATE INDEX files_missing ON files (created_at) WHERE missing = TRUE;

--bun:split

CREATE INDEX files_noted ON files (dir_id) WHERE note <> '';

--bun:split

CREATE INDEX pins_dir ON pins (dir_id) WHERE dir_id IS NOT NULL;

--bun:split

CREATE INDEX pins_file ON pins (file_id) WHERE file_id IS NOT NULL;

--bun:split

CREATE INDEX files_turned ON files (dir_id) WHERE turn <> 0;

--bun:split

CREATE INDEX identity_choices_candidate ON identity_choices (candidate_id);

--bun:split

CREATE INDEX source_reads_site ON source_reads (site);

--bun:split

CREATE INDEX batches_started ON batches (started_at, id);

--bun:split

CREATE INDEX duplicate_answers_b ON duplicate_answers (file_b);

--bun:split

CREATE INDEX files_deleted ON files (deleted_at) WHERE deleted_at <> 0;

--bun:split

CREATE INDEX merge_due_take ON merge_due (front DESC, seq);

--bun:split

CREATE INDEX tag_not_duplicates_b ON tag_not_duplicates (tag_b);

--bun:split

CREATE INDEX saved_views_dir ON saved_views (dir_id) WHERE dir_id IS NOT NULL;

--bun:split

CREATE UNIQUE INDEX collections_builtin ON collections (builtin) WHERE builtin <> '';

--bun:split

CREATE INDEX collection_files_order ON collection_files (collection_id, position);

--bun:split

CREATE INDEX undo_steps_created ON undo_steps (created_at);

--bun:split

CREATE INDEX undo_rows_step ON undo_rows (step_id, tbl, key);

--bun:split

CREATE INDEX evidence_model ON evidence (model, producer, file_id);

--bun:split

CREATE INDEX jobs_order ON jobs (state, kind, suspect, priority DESC, file_created DESC, file_id DESC, rank_in_file, id);

--bun:split

CREATE INDEX classifier_due_seq ON classifier_due (seq);

--bun:split

CREATE INDEX condition_scores_tag ON condition_scores (tag_id, model_id);

--bun:split

CREATE INDEX lookalike_dismissed_anchor ON lookalike_dismissed (anchor_id);

--bun:split

CREATE INDEX character_series_series ON character_series (series_id);

--bun:split

CREATE INDEX file_tags_suggested ON file_tags (tag_id, file_id, confidence) WHERE state = 'suggested';

--bun:split

CREATE INDEX review_items_keyed ON review_items (kind, key, file_id);

--bun:split

CREATE INDEX files_unhashed ON files (size, id) WHERE md5 = '';

--bun:split

CREATE INDEX palette_colours_cell ON palette_colours (cell, share, l, a, b, file_id);

--bun:split

CREATE INDEX import_taggings_tag ON import_taggings (tag_id);

--bun:split

CREATE INDEX evidence_described ON evidence (kind, producer, created_at);

--bun:split

CREATE INDEX sent_log_at ON sent_log (at);

--bun:split

CREATE INDEX sequence_steps_sequence ON sequence_steps (sequence_id, position);

--bun:split

CREATE INDEX sequence_not_b ON sequence_not (file_b);

--bun:split

CREATE INDEX sequence_labels_a ON sequence_labels (file_a);

--bun:split

CREATE INDEX sequence_labels_b ON sequence_labels (file_b);

--bun:split

CREATE INDEX tag_faces_file ON tag_faces (file_id, tag_id);

--bun:split

CREATE INDEX tag_faces_tag ON tag_faces (tag_id, file_id);

--bun:split

CREATE INDEX written_files_path ON written_files (path_key);

--bun:split

CREATE INDEX face_apart_a ON face_apart (file_a);

--bun:split

CREATE INDEX face_apart_b ON face_apart (file_b);

--bun:split

CREATE INDEX face_hidden_file ON face_hidden (file_id);

--bun:split

CREATE INDEX face_marks_file ON face_marks (file_id);

--bun:split

CREATE INDEX aliases_tag ON aliases (tag_id);

--bun:split

CREATE INDEX tags_parent ON tags (parent_id) WHERE parent_id IS NOT NULL;

--bun:split

CREATE INDEX dirs_library ON dirs (own_library) WHERE own_library = 1;

--bun:split

CREATE INDEX dirs_parent ON dirs (parent_id, hidden, own_library, excluded);

--bun:split

CREATE INDEX extension_results_extension ON extension_results (extension_id, file_id);

--bun:split

CREATE TRIGGER search_file_new AFTER INSERT ON files BEGIN
    DELETE FROM search_due WHERE file_id = NEW.id;
    INSERT INTO search_due (file_id) VALUES (NEW.id);
END;

--bun:split

CREATE TRIGGER search_file_changed AFTER UPDATE OF name, note, dir_id ON files
WHEN OLD.name IS NOT NEW.name OR OLD.note IS NOT NEW.note OR OLD.dir_id IS NOT NEW.dir_id BEGIN
    DELETE FROM search_due WHERE file_id = NEW.id;
    INSERT INTO search_due (file_id) VALUES (NEW.id);
END;

--bun:split

CREATE TRIGGER search_file_gone AFTER DELETE ON files BEGIN
    DELETE FROM search WHERE rowid = OLD.id;
    DELETE FROM search_due WHERE file_id = OLD.id;
END;

--bun:split

CREATE TRIGGER search_tag_on AFTER INSERT ON file_tags WHEN NEW.state = 'confirmed' BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split

CREATE TRIGGER search_tag_changed AFTER UPDATE ON file_tags
WHEN (OLD.state = 'confirmed' OR NEW.state = 'confirmed')
    AND (OLD.state IS NOT NEW.state OR OLD.tag_id IS NOT NEW.tag_id OR OLD.file_id IS NOT NEW.file_id) BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split

CREATE TRIGGER search_tag_off AFTER DELETE ON file_tags WHEN OLD.state = 'confirmed' BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split

CREATE TRIGGER search_tag_renamed AFTER UPDATE OF name ON tags WHEN OLD.name IS NOT NEW.name BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_tags WHERE tag_id = NEW.id AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT file_id FROM file_tags WHERE tag_id = NEW.id AND state = 'confirmed';
END;

--bun:split

CREATE TRIGGER search_alias_new AFTER INSERT ON aliases BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_tags WHERE tag_id = NEW.tag_id AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT file_id FROM file_tags WHERE tag_id = NEW.tag_id AND state = 'confirmed';
END;

--bun:split

CREATE TRIGGER search_alias_changed AFTER UPDATE ON aliases BEGIN
    DELETE FROM search_due WHERE file_id IN
        (SELECT file_id FROM file_tags WHERE tag_id IN (OLD.tag_id, NEW.tag_id) AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT DISTINCT file_id FROM file_tags
        WHERE tag_id IN (OLD.tag_id, NEW.tag_id) AND state = 'confirmed';
END;

--bun:split

CREATE TRIGGER search_alias_gone AFTER DELETE ON aliases BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_tags WHERE tag_id = OLD.tag_id AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT file_id FROM file_tags WHERE tag_id = OLD.tag_id AND state = 'confirmed';
END;

--bun:split

CREATE TRIGGER search_source_linked AFTER INSERT ON file_sources BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split

CREATE TRIGGER search_source_moved AFTER UPDATE ON file_sources BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split

CREATE TRIGGER search_source_unlinked AFTER DELETE ON file_sources BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split

CREATE TRIGGER search_source_changed AFTER UPDATE ON sources BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_sources WHERE source_id = NEW.id);
    INSERT INTO search_due (file_id) SELECT file_id FROM file_sources WHERE source_id = NEW.id;
END;

--bun:split

CREATE TRIGGER undo_file_tags_new AFTER INSERT ON file_tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id), NULL, json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'state', NEW.state, 'confidence', NEW.confidence, 'producers', NEW.producers, 'updated_at', NEW.updated_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_file_tags_changed AFTER UPDATE ON file_tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id), json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'state', OLD.state, 'confidence', OLD.confidence, 'producers', OLD.producers, 'updated_at', OLD.updated_at), NULL FROM undo_now
    WHERE json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id) IS NOT json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id), CASE WHEN json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id) IS json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id) THEN json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'state', OLD.state, 'confidence', OLD.confidence, 'producers', OLD.producers, 'updated_at', OLD.updated_at) END, json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'state', NEW.state, 'confidence', NEW.confidence, 'producers', NEW.producers, 'updated_at', NEW.updated_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_file_tags_gone AFTER DELETE ON file_tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id), json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'state', OLD.state, 'confidence', OLD.confidence, 'producers', OLD.producers, 'updated_at', OLD.updated_at), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_ignored_names_new AFTER INSERT ON ignored_names WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', NEW.key), NULL, json_object('key', NEW.key, 'ignored', NEW.ignored, 'changed_at', NEW.changed_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_ignored_names_changed AFTER UPDATE ON ignored_names WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', OLD.key), json_object('key', OLD.key, 'ignored', OLD.ignored, 'changed_at', OLD.changed_at), NULL FROM undo_now
    WHERE json_object('key', OLD.key) IS NOT json_object('key', NEW.key);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', NEW.key), CASE WHEN json_object('key', OLD.key) IS json_object('key', NEW.key) THEN json_object('key', OLD.key, 'ignored', OLD.ignored, 'changed_at', OLD.changed_at) END, json_object('key', NEW.key, 'ignored', NEW.ignored, 'changed_at', NEW.changed_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_ignored_names_gone AFTER DELETE ON ignored_names WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', OLD.key), json_object('key', OLD.key, 'ignored', OLD.ignored, 'changed_at', OLD.changed_at), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_duplicate_answers_new AFTER INSERT ON duplicate_answers WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('file_a', NEW.file_a, 'file_b', NEW.file_b, 'answer', NEW.answer, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_duplicate_answers_changed AFTER UPDATE ON duplicate_answers WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('file_a', OLD.file_a, 'file_b', OLD.file_b, 'answer', OLD.answer, 'answered_at', OLD.answered_at), NULL FROM undo_now
    WHERE json_object('file_a', OLD.file_a, 'file_b', OLD.file_b) IS NOT json_object('file_a', NEW.file_a, 'file_b', NEW.file_b);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', NEW.file_a, 'file_b', NEW.file_b), CASE WHEN json_object('file_a', OLD.file_a, 'file_b', OLD.file_b) IS json_object('file_a', NEW.file_a, 'file_b', NEW.file_b) THEN json_object('file_a', OLD.file_a, 'file_b', OLD.file_b, 'answer', OLD.answer, 'answered_at', OLD.answered_at) END, json_object('file_a', NEW.file_a, 'file_b', NEW.file_b, 'answer', NEW.answer, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_duplicate_answers_gone AFTER DELETE ON duplicate_answers WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('file_a', OLD.file_a, 'file_b', OLD.file_b, 'answer', OLD.answer, 'answered_at', OLD.answered_at), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_not_duplicates_new AFTER INSERT ON tag_not_duplicates WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b), NULL, json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_not_duplicates_changed AFTER UPDATE ON tag_not_duplicates WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b), json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b, 'answered_at', OLD.answered_at), NULL FROM undo_now
    WHERE json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b) IS NOT json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b), CASE WHEN json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b) IS json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b) THEN json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b, 'answered_at', OLD.answered_at) END, json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_not_duplicates_gone AFTER DELETE ON tag_not_duplicates WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b), json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b, 'answered_at', OLD.answered_at), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_collections_new AFTER INSERT ON collections WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'builtin', NEW.builtin, 'position', NEW.position, 'created_at', NEW.created_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_collections_changed AFTER UPDATE ON collections WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'builtin', OLD.builtin, 'position', OLD.position, 'created_at', OLD.created_at), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'builtin', OLD.builtin, 'position', OLD.position, 'created_at', OLD.created_at) END, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'builtin', NEW.builtin, 'position', NEW.position, 'created_at', NEW.created_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_collections_gone AFTER DELETE ON collections WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'builtin', OLD.builtin, 'position', OLD.position, 'created_at', OLD.created_at), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_collection_files_new AFTER INSERT ON collection_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id), NULL, json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id, 'added_at', NEW.added_at, 'position', NEW.position) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_collection_files_changed AFTER UPDATE ON collection_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id), json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id, 'added_at', OLD.added_at, 'position', OLD.position), NULL FROM undo_now
    WHERE json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id) IS NOT json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id), CASE WHEN json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id) IS json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id) THEN json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id, 'added_at', OLD.added_at, 'position', OLD.position) END, json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id, 'added_at', NEW.added_at, 'position', NEW.position) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_collection_files_gone AFTER DELETE ON collection_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id), json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id, 'added_at', OLD.added_at, 'position', OLD.position), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_saved_views_new AFTER INSERT ON saved_views WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'query', NEW.query, 'position', NEW.position, 'created_at', NEW.created_at, 'dir_id', NEW.dir_id, 'path', NEW.path) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_saved_views_changed AFTER UPDATE ON saved_views WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'query', OLD.query, 'position', OLD.position, 'created_at', OLD.created_at, 'dir_id', OLD.dir_id, 'path', OLD.path), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'query', OLD.query, 'position', OLD.position, 'created_at', OLD.created_at, 'dir_id', OLD.dir_id, 'path', OLD.path) END, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'query', NEW.query, 'position', NEW.position, 'created_at', NEW.created_at, 'dir_id', NEW.dir_id, 'path', NEW.path) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_saved_views_gone AFTER DELETE ON saved_views WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'query', OLD.query, 'position', OLD.position, 'created_at', OLD.created_at, 'dir_id', OLD.dir_id, 'path', OLD.path), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_files_note AFTER UPDATE OF note ON files
WHEN EXISTS (SELECT 1 FROM undo_now) AND OLD.note IS NOT NEW.note BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'files', json_object('id', NEW.id), json_object('note', OLD.note), json_object('note', NEW.note) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_batches_label AFTER UPDATE OF label ON batches
WHEN EXISTS (SELECT 1 FROM undo_now) AND OLD.label IS NOT NEW.label BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batches', json_object('id', NEW.id), json_object('label', OLD.label), json_object('label', NEW.label) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_batch_files_new AFTER INSERT ON batch_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', NEW.file_id), NULL, json_object('file_id', NEW.file_id, 'batch_id', NEW.batch_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_batch_files_changed AFTER UPDATE ON batch_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'batch_id', OLD.batch_id), NULL FROM undo_now
    WHERE OLD.file_id IS NOT NEW.file_id;
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', NEW.file_id), CASE WHEN OLD.file_id IS NEW.file_id THEN json_object('file_id', OLD.file_id, 'batch_id', OLD.batch_id) END, json_object('file_id', NEW.file_id, 'batch_id', NEW.batch_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_batch_files_gone AFTER DELETE ON batch_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'batch_id', OLD.batch_id), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER classifier_example_on AFTER INSERT ON file_tags
WHEN NEW.state IN ('confirmed', 'rejected') BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_example_changed AFTER UPDATE ON file_tags
WHEN (OLD.state IN ('confirmed', 'rejected') OR NEW.state IN ('confirmed', 'rejected'))
    AND (OLD.state IS NOT NEW.state OR OLD.tag_id IS NOT NEW.tag_id OR OLD.file_id IS NOT NEW.file_id) BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id IN (OLD.tag_id, NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_example_off AFTER DELETE ON file_tags
WHEN OLD.state IN ('confirmed', 'rejected') BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = OLD.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_described AFTER UPDATE OF description ON tags
WHEN OLD.description IS NOT NEW.description BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.id);
END;

--bun:split

CREATE TRIGGER undo_role_rules_new AFTER INSERT ON role_rules WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', NEW.dir_id, 'role', NEW.role), NULL, json_object('dir_id', NEW.dir_id, 'role', NEW.role, 'mode', NEW.mode) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_role_rules_changed AFTER UPDATE ON role_rules WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', OLD.dir_id, 'role', OLD.role), json_object('dir_id', OLD.dir_id, 'role', OLD.role, 'mode', OLD.mode), NULL FROM undo_now
    WHERE json_object('dir_id', OLD.dir_id, 'role', OLD.role) IS NOT json_object('dir_id', NEW.dir_id, 'role', NEW.role);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', NEW.dir_id, 'role', NEW.role), CASE WHEN json_object('dir_id', OLD.dir_id, 'role', OLD.role) IS json_object('dir_id', NEW.dir_id, 'role', NEW.role) THEN json_object('dir_id', OLD.dir_id, 'role', OLD.role, 'mode', OLD.mode) END, json_object('dir_id', NEW.dir_id, 'role', NEW.role, 'mode', NEW.mode) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_role_rules_gone AFTER DELETE ON role_rules WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', OLD.dir_id, 'role', OLD.role), json_object('dir_id', OLD.dir_id, 'role', OLD.role, 'mode', OLD.mode), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_lookalike_dismissed_new AFTER INSERT ON lookalike_dismissed WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id), NULL, json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_lookalike_dismissed_changed AFTER UPDATE ON lookalike_dismissed WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), NULL FROM undo_now
    WHERE json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id) IS NOT json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id), CASE WHEN json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id) IS json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id) THEN json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id) END, json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_lookalike_dismissed_gone AFTER DELETE ON lookalike_dismissed WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_aliases_new AFTER INSERT ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), NULL, json_object('text', NEW.text, 'tag_id', NEW.tag_id, 'origin', NEW.origin, 'site', NEW.site, 'checked_at', NEW.checked_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_aliases_changed AFTER UPDATE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id, 'origin', OLD.origin, 'site', OLD.site, 'checked_at', OLD.checked_at), NULL FROM undo_now
    WHERE json_object('text', OLD.text) IS NOT json_object('text', NEW.text);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), CASE WHEN json_object('text', OLD.text) IS json_object('text', NEW.text) THEN json_object('text', OLD.text, 'tag_id', OLD.tag_id, 'origin', OLD.origin, 'site', OLD.site, 'checked_at', OLD.checked_at) END, json_object('text', NEW.text, 'tag_id', NEW.tag_id, 'origin', NEW.origin, 'site', NEW.site, 'checked_at', NEW.checked_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_aliases_gone AFTER DELETE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id, 'origin', OLD.origin, 'site', OLD.site, 'checked_at', OLD.checked_at), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_character_series_new AFTER INSERT ON character_series WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', NEW.character_id, 'series_id', NEW.series_id), NULL, json_object('character_id', NEW.character_id, 'series_id', NEW.series_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_character_series_changed AFTER UPDATE ON character_series WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), NULL FROM undo_now
    WHERE json_object('character_id', OLD.character_id, 'series_id', OLD.series_id) IS NOT json_object('character_id', NEW.character_id, 'series_id', NEW.series_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', NEW.character_id, 'series_id', NEW.series_id), CASE WHEN json_object('character_id', OLD.character_id, 'series_id', OLD.series_id) IS json_object('character_id', NEW.character_id, 'series_id', NEW.series_id) THEN json_object('character_id', OLD.character_id, 'series_id', OLD.series_id) END, json_object('character_id', NEW.character_id, 'series_id', NEW.series_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_character_series_gone AFTER DELETE ON character_series WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER search_evidence_new AFTER INSERT ON evidence
WHEN NEW.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR (NEW.producer = 'manual' AND NEW.kind = 'owner_caption') BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split

CREATE TRIGGER search_evidence_changed AFTER UPDATE ON evidence
WHEN NEW.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR OLD.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR (NEW.producer = 'manual' AND NEW.kind = 'owner_caption')
    OR (OLD.producer = 'manual' AND OLD.kind = 'owner_caption') BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split

CREATE TRIGGER search_evidence_gone AFTER DELETE ON evidence
WHEN OLD.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR (OLD.producer = 'manual' AND OLD.kind = 'owner_caption') BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split

CREATE TRIGGER undo_tag_links_new AFTER INSERT ON tag_links WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', NEW.tag_id, 'position', NEW.position), NULL, json_object('tag_id', NEW.tag_id, 'position', NEW.position, 'url', NEW.url, 'title', NEW.title) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_links_changed AFTER UPDATE ON tag_links WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', OLD.tag_id, 'position', OLD.position), json_object('tag_id', OLD.tag_id, 'position', OLD.position, 'url', OLD.url, 'title', OLD.title), NULL FROM undo_now
    WHERE json_object('tag_id', OLD.tag_id, 'position', OLD.position) IS NOT json_object('tag_id', NEW.tag_id, 'position', NEW.position);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', NEW.tag_id, 'position', NEW.position), CASE WHEN json_object('tag_id', OLD.tag_id, 'position', OLD.position) IS json_object('tag_id', NEW.tag_id, 'position', NEW.position) THEN json_object('tag_id', OLD.tag_id, 'position', OLD.position, 'url', OLD.url, 'title', OLD.title) END, json_object('tag_id', NEW.tag_id, 'position', NEW.position, 'url', NEW.url, 'title', NEW.title) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_links_gone AFTER DELETE ON tag_links WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', OLD.tag_id, 'position', OLD.position), json_object('tag_id', OLD.tag_id, 'position', OLD.position, 'url', OLD.url, 'title', OLD.title), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_steps_new AFTER INSERT ON sequence_steps WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', NEW.file_id), NULL, json_object('file_id', NEW.file_id, 'sequence_id', NEW.sequence_id, 'position', NEW.position, 'role', NEW.role, 'offered', NEW.offered) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_steps_changed AFTER UPDATE ON sequence_steps WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'sequence_id', OLD.sequence_id, 'position', OLD.position, 'role', OLD.role, 'offered', OLD.offered), NULL FROM undo_now
    WHERE json_object('file_id', OLD.file_id) IS NOT json_object('file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', NEW.file_id), CASE WHEN json_object('file_id', OLD.file_id) IS json_object('file_id', NEW.file_id) THEN json_object('file_id', OLD.file_id, 'sequence_id', OLD.sequence_id, 'position', OLD.position, 'role', OLD.role, 'offered', OLD.offered) END, json_object('file_id', NEW.file_id, 'sequence_id', NEW.sequence_id, 'position', NEW.position, 'role', NEW.role, 'offered', NEW.offered) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_steps_gone AFTER DELETE ON sequence_steps WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'sequence_id', OLD.sequence_id, 'position', OLD.position, 'role', OLD.role, 'offered', OLD.offered), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_not_new AFTER INSERT ON sequence_not WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_not', json_object('file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('file_a', NEW.file_a, 'file_b', NEW.file_b) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_not_gone AFTER DELETE ON sequence_not WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_not', json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_labels_new AFTER INSERT ON sequence_labels WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_labels', json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b, 'same', NEW.same, 'source', NEW.source, 'missed', NEW.missed, 'answered_at', NEW.answered_at, 'finder', NEW.finder, 'features', NEW.features) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequence_labels_gone AFTER DELETE ON sequence_labels WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_labels', json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b, 'same', OLD.same, 'source', OLD.source, 'missed', OLD.missed, 'answered_at', OLD.answered_at, 'finder', OLD.finder, 'features', OLD.features), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tags_new AFTER INSERT ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description, 'media', NEW.media, 'by_face', NEW.by_face) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tags_changed AFTER UPDATE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media, 'by_face', OLD.by_face), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media, 'by_face', OLD.by_face) END, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description, 'media', NEW.media, 'by_face', NEW.by_face) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tags_gone AFTER DELETE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media, 'by_face', OLD.by_face), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_faces_new AFTER INSERT ON tag_faces WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'answer', NEW.answer) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_faces_changed AFTER UPDATE ON tag_faces WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'answer', OLD.answer), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'answer', OLD.answer) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'answer', NEW.answer) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_faces_gone AFTER DELETE ON tag_faces WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'answer', OLD.answer), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER classifier_by_face AFTER UPDATE OF by_face ON tags
WHEN OLD.by_face IS NOT NEW.by_face BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.id);
END;

--bun:split

CREATE TRIGGER classifier_face_on AFTER INSERT ON tag_faces BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_face_changed AFTER UPDATE ON tag_faces BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id IN (OLD.tag_id, NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_face_off AFTER DELETE ON tag_faces BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = OLD.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split

CREATE TRIGGER undo_sequences_new AFTER INSERT ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with, 'confidence', NEW.confidence, 'maybe', NEW.maybe) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequences_changed AFTER UPDATE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence, 'maybe', OLD.maybe), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence, 'maybe', OLD.maybe) END, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with, 'confidence', NEW.confidence, 'maybe', NEW.maybe) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_sequences_gone AFTER DELETE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence, 'maybe', OLD.maybe), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_apart_new AFTER INSERT ON face_apart WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('id', NEW.id, 'file_a', NEW.file_a, 'xa', NEW.xa, 'ya', NEW.ya, 'wa', NEW.wa, 'ha', NEW.ha, 'file_b', NEW.file_b, 'xb', NEW.xb, 'yb', NEW.yb, 'wb', NEW.wb, 'hb', NEW.hb) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_apart_changed AFTER UPDATE ON face_apart WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('id', OLD.id, 'file_a', OLD.file_a, 'xa', OLD.xa, 'ya', OLD.ya, 'wa', OLD.wa, 'ha', OLD.ha, 'file_b', OLD.file_b, 'xb', OLD.xb, 'yb', OLD.yb, 'wb', OLD.wb, 'hb', OLD.hb), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b) IS NOT json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b), CASE WHEN json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b) IS json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b) THEN json_object('id', OLD.id, 'file_a', OLD.file_a, 'xa', OLD.xa, 'ya', OLD.ya, 'wa', OLD.wa, 'ha', OLD.ha, 'file_b', OLD.file_b, 'xb', OLD.xb, 'yb', OLD.yb, 'wb', OLD.wb, 'hb', OLD.hb) END, json_object('id', NEW.id, 'file_a', NEW.file_a, 'xa', NEW.xa, 'ya', NEW.ya, 'wa', NEW.wa, 'ha', NEW.ha, 'file_b', NEW.file_b, 'xb', NEW.xb, 'yb', NEW.yb, 'wb', NEW.wb, 'hb', NEW.hb) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_apart_gone AFTER DELETE ON face_apart WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('id', OLD.id, 'file_a', OLD.file_a, 'xa', OLD.xa, 'ya', OLD.ya, 'wa', OLD.wa, 'ha', OLD.ha, 'file_b', OLD.file_b, 'xb', OLD.xb, 'yb', OLD.yb, 'wb', OLD.wb, 'hb', OLD.hb), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_hidden_new AFTER INSERT ON face_hidden WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_hidden_changed AFTER UPDATE ON face_hidden WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_hidden_gone AFTER DELETE ON face_hidden WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_marks_new AFTER INSERT ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'kind', NEW.kind, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'points', NEW.points) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_marks_changed AFTER UPDATE ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'kind', NEW.kind, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'points', NEW.points) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_marks_gone AFTER DELETE ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points), NULL FROM undo_now;
END;
