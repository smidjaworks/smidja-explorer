-- Undoes the caches' pictures in tables of their own: the caches as they
-- were, empty.

DROP TABLE animation_pictures;

--bun:split
DROP TABLE animations;

--bun:split
DROP TABLE preview_pictures;

--bun:split
DROP TABLE previews;

--bun:split
CREATE TABLE previews (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    jpeg    BLOB    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

--bun:split
CREATE INDEX previews_used ON previews (used);

--bun:split
CREATE TABLE animations (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    webp    BLOB    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

--bun:split
CREATE INDEX animations_used ON animations (used);
