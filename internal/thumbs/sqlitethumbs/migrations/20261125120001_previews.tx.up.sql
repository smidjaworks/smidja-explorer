-- The preview cache (ADR 0026, amended 2026-11-25).
--
-- One picture per file for the viewer, of an image the webview cannot draw:
-- a JPEG of 2,560 pixels, 0.5 to 2 MB. version is the file's state and the
-- preview's own size and quality; a read asking for another one is a miss.
-- used orders the rows by their last use, the highest last: the app removes
-- the least recently used until the table is under its cap. bytes is the
-- length of jpeg, kept so that summing it reads no picture.

CREATE TABLE previews (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    jpeg    BLOB    NOT NULL,
    bytes   INTEGER NOT NULL,
    used    INTEGER NOT NULL
) STRICT;

--bun:split

CREATE INDEX previews_used ON previews (used);
