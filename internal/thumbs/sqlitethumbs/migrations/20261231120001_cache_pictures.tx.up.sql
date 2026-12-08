-- The pictures of the two caches, the viewer's previews (ADR 0026) and the
-- tiles' animations (ADR 0068), in tables of their own.
--
-- previews and animations kept bytes and used after the picture, at the
-- end of its chain of overflow pages: the sum of bytes and the trim went
-- down every picture's chain to read two numbers, and marking a picture
-- used rewrote the whole picture, 0.5 to 2 MB for a preview, at each read.
-- Now previews and animations keep only the small row that the use, the
-- sum and the trim read and write; preview_pictures and
-- animation_pictures hold each picture, written once, and go with their
-- row. Both are caches: they start empty again and fill as pictures are
-- shown.

DROP TABLE previews;

--bun:split
DROP TABLE animations;

--bun:split
CREATE TABLE previews (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

--bun:split
CREATE INDEX previews_used ON previews (used);

--bun:split
CREATE TABLE preview_pictures (
    file_id INTEGER PRIMARY KEY REFERENCES previews (file_id) ON DELETE CASCADE,
    jpeg    BLOB    NOT NULL
) STRICT;

--bun:split
CREATE TABLE animations (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

--bun:split
CREATE INDEX animations_used ON animations (used);

--bun:split
CREATE TABLE animation_pictures (
    file_id INTEGER PRIMARY KEY REFERENCES animations (file_id) ON DELETE CASCADE,
    webp    BLOB    NOT NULL
) STRICT;
