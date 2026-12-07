-- The metadata files the app wrote are known by what they describe, not by
-- their path (ADR 0061 §5.4, review C22): a sidecar or an XMP file by its
-- picture, a sequence's file by the sequence's UID. A file that follows
-- its picture through a move or a rename stays the app's own; path is
-- where it was written or last followed its picture to, for an undo.
-- Records whose picture cannot be found by the path are not carried over,
-- nor those of sequences' files, whose UID the old table did not keep:
-- such a file is then anyone's, and "Write it again" skips it.
CREATE TABLE written_files_new (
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
INSERT INTO written_files_new (kind, file_id, path_key, path, md5, size, modified, written_at, step_id, before)
SELECT 'sidecar', f.id, w.path_key, w.path, w.md5, w.size, w.modified, w.written_at, w.step_id, w.before
FROM written_files AS w
JOIN dirs AS d
JOIN files AS f ON f.dir_id = d.id
WHERE w.path_key NOT LIKE '%.sequence.reflib.json'
  AND w.path_key IN (
    d.path_key || '\' || f.name_key || '.reflib.json',
    d.path_key || '/' || f.name_key || '.reflib.json',
    d.path_key || f.name_key || '.reflib.json')
GROUP BY f.id;

--bun:split
DROP TABLE written_files;

--bun:split
ALTER TABLE written_files_new RENAME TO written_files;

--bun:split
CREATE INDEX written_files_path ON written_files (path_key);
