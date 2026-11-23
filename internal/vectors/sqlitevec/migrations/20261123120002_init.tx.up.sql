-- The first schema of vectors.db (ADR 0027, 0031).
--
-- One row per model, file and view. file_id is files.id in library.db; no
-- foreign key can cross the two files, so rows of deleted files are swept by
-- the app. A view is its kind ('image' or 'text') and its index (0 = the
-- whole file, 1.. = frame, page or chunk); time_ms is where a video frame
-- is and is not part of the key.
--
-- vec is the embedding as IEEE 754 half-precision numbers (float16), little
-- endian, two bytes per dimension: a 768-number vector is 1,536 bytes.
--
-- The table keeps its rowid on purpose: a WITHOUT ROWID table would push
-- every vector to an overflow page, and reading a whole model would follow
-- one page chain per row.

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
CREATE INDEX vectors_file ON vectors (file_id);
