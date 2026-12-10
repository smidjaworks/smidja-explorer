-- The schema of vectors, made from the migrations before it.

CREATE TABLE vectors (
    model_id   TEXT    NOT NULL,
    file_id    INTEGER NOT NULL,
    view_kind  TEXT    NOT NULL,
    view_index INTEGER NOT NULL,
    time_ms    INTEGER NOT NULL DEFAULT 0,
    vec        BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id, view_kind, view_index)
) STRICT;

--bun:split

CREATE TABLE cells (
    model_id TEXT    NOT NULL,
    cell     INTEGER NOT NULL,
    centre   BLOB    NOT NULL,
    PRIMARY KEY (model_id, cell)
) STRICT;

--bun:split

CREATE TABLE neighbours (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    cell     INTEGER NOT NULL,
    list     BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id)
) STRICT;

--bun:split

CREATE TABLE lookalike_groups (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    group_id INTEGER NOT NULL, alike REAL NOT NULL DEFAULT 0, tau REAL NOT NULL DEFAULT 0,
    PRIMARY KEY (model_id, file_id)
) STRICT;

--bun:split

CREATE TABLE tag_vectors (
    model_id TEXT    NOT NULL,
    tag_id   INTEGER NOT NULL,
    hash     INTEGER NOT NULL,
    vector   BLOB    NOT NULL,
    PRIMARY KEY (model_id, tag_id)
) STRICT;

--bun:split

CREATE TABLE faces (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    idx      INTEGER NOT NULL,
    x        REAL    NOT NULL,
    y        REAL    NOT NULL,
    w        REAL    NOT NULL,
    h        REAL    NOT NULL,
    score    REAL    NOT NULL,
    points   BLOB    NOT NULL, drawn INTEGER NOT NULL DEFAULT 0 CHECK (drawn IN (0, 1)),
    PRIMARY KEY (model_id, file_id, idx)
) STRICT;

--bun:split

CREATE TABLE faces_seen (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    width    INTEGER NOT NULL,
    height   INTEGER NOT NULL,
    count    INTEGER NOT NULL,
    PRIMARY KEY (model_id, file_id)
) STRICT;

--bun:split

CREATE TABLE face_neighbours (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    idx      INTEGER NOT NULL,
    list     BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id, idx)
) STRICT;

--bun:split

CREATE TABLE face_groups (
    model_id   TEXT    NOT NULL,
    file_id    INTEGER NOT NULL,
    idx        INTEGER NOT NULL,
    group_file INTEGER NOT NULL,
    group_idx  INTEGER NOT NULL,
    alike      REAL    NOT NULL,
    PRIMARY KEY (model_id, file_id, idx)
) STRICT;

--bun:split

CREATE INDEX vectors_file ON vectors (file_id);

--bun:split

CREATE INDEX neighbours_file ON neighbours (file_id);

--bun:split

CREATE INDEX lookalike_groups_file ON lookalike_groups (file_id);

--bun:split

CREATE INDEX faces_file ON faces (file_id);

--bun:split

CREATE INDEX faces_seen_file ON faces_seen (file_id);

--bun:split

CREATE INDEX face_neighbours_file ON face_neighbours (file_id);

--bun:split

CREATE INDEX face_groups_file ON face_groups (file_id);

--bun:split

CREATE INDEX face_groups_group ON face_groups (group_file);

--bun:split

CREATE INDEX lookalike_groups_group ON lookalike_groups (model_id, group_id, file_id);
