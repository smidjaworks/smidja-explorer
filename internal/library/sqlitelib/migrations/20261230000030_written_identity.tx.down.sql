-- Undoes the record of the metadata files by what they describe: back to
-- a record by path. Two records at one path keep the newest.
CREATE TABLE written_files_old (
    path_key   TEXT    PRIMARY KEY,
    path       TEXT    NOT NULL,
    md5        TEXT    NOT NULL,
    size       INTEGER NOT NULL,
    modified   INTEGER NOT NULL,
    written_at INTEGER NOT NULL,
    step_id    INTEGER NOT NULL DEFAULT 0,
    before     BLOB
) STRICT, WITHOUT ROWID;

--bun:split
INSERT OR REPLACE INTO written_files_old (path_key, path, md5, size, modified, written_at, step_id, before)
SELECT path_key, path, md5, size, modified, written_at, step_id, before FROM written_files ORDER BY written_at;

--bun:split
DROP TABLE written_files;

--bun:split
ALTER TABLE written_files_old RENAME TO written_files;
