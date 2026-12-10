-- The schema of thumbs, made from the migrations before it.

CREATE TABLE thumbs (
    file_id INTEGER NOT NULL,
    size    TEXT    NOT NULL,
    version TEXT    NOT NULL,
    webp    BLOB    NOT NULL,
    PRIMARY KEY (file_id, size)
) STRICT;

--bun:split

CREATE TABLE previews (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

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

CREATE TABLE animation_pictures (
    file_id INTEGER PRIMARY KEY REFERENCES animations (file_id) ON DELETE CASCADE,
    webp    BLOB    NOT NULL
) STRICT;

--bun:split

CREATE INDEX previews_used ON previews (used);

--bun:split

CREATE INDEX animations_used ON animations (used);
