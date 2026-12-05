-- The animation cache (ADR 0068).
--
-- One picture per animated file for the tile that plays: the start of a
-- GIF or an animated WebP as an animated WebP of the thumbnail's size.
-- version is the file's state, the thumbnail settings and the animation's
-- caps; a read asking for another one is a miss. used orders the rows by
-- their last use, the highest last: the app removes the least recently used
-- until the table is under its cap. bytes is the length of webp, kept so
-- that summing it reads no picture.

CREATE TABLE animations (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    webp    BLOB    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

--bun:split

CREATE INDEX animations_used ON animations (used);
