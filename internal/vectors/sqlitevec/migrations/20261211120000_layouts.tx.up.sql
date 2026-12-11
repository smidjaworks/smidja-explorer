-- The pictures' layouts (ADR 0077): 256 bytes of internal/layout per file,
-- of one definition (version), of no model.

CREATE TABLE layouts (
    file_id INTEGER NOT NULL PRIMARY KEY,
    version INTEGER NOT NULL,
    cells   BLOB    NOT NULL
) STRICT;
