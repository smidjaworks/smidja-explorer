-- The metadata files the app wrote beside the pictures (ADR 0061 §5.4):
-- each by its path, with the MD5, size and changed time it had right after
-- the write, so a file of the app's own that nobody changed since is known,
-- the only kind the app writes over in place. step_id is the step of undo
-- that wrote it last and before what it held until then, when that write
-- replaced an earlier one of the app's; an undo writes it back. Times are
-- Unix nanoseconds.
CREATE TABLE written_files (
    path_key   TEXT    PRIMARY KEY,
    path       TEXT    NOT NULL,
    md5        TEXT    NOT NULL,
    size       INTEGER NOT NULL,
    modified   INTEGER NOT NULL,
    written_at INTEGER NOT NULL,
    step_id    INTEGER NOT NULL DEFAULT 0,
    before     BLOB
) STRICT, WITHOUT ROWID;
