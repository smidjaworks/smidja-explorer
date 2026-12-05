-- The faces of the pictures (ADR 0065 §5). Only vectors.db fills these
-- tables; in textvectors.db they stay empty. They are made again from the
-- files, so they are never backed up.
--
-- faces: one row per detector, file and face. model_id is the detector's
-- ID, as vectors.model_id is an embedder's; idx is the face's number in the
-- picture, from 1, and the view_index of its vector in the table vectors
-- (view_kind 'face', under the recogniser's ID). x, y, w, h are the box as
-- fractions of the oriented picture, score the detector's, 0 to 1. points
-- is the five points, an x and a y each as IEEE 754 doubles, little endian:
-- 80 bytes.
--
-- faces_seen: one row per detector and file it has looked at, with the
-- count of faces it found, 0 too: what makes a picture done (ADR 0065 §3).
-- width and height are the oriented picture the detector read, in pixels:
-- what turns a face's fractions back into pixels.

CREATE TABLE faces (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    idx      INTEGER NOT NULL,
    x        REAL    NOT NULL,
    y        REAL    NOT NULL,
    w        REAL    NOT NULL,
    h        REAL    NOT NULL,
    score    REAL    NOT NULL,
    points   BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id, idx)
) STRICT;

--bun:split
CREATE INDEX faces_file ON faces (file_id);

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
CREATE INDEX faces_seen_file ON faces_seen (file_id);
