-- The first schema of thumbs.db (ADR 0004, 0026, 0031).
--
-- One row per file and size. file_id is files.id in library.db; no foreign
-- key can cross the two files, so rows of deleted files are swept by the app.
-- size is 'n' (normal) or 'l' (large). version says which state of the file
-- and which thumbnail settings the bytes were made from; a read asking for
-- another version is a miss.
--
-- The table keeps its rowid on purpose: the bytes are 10 to 60 KB, far above
-- what a WITHOUT ROWID table stores well, and rows then lie in the order
-- they were written, which the first fill makes the order the grid reads.

CREATE TABLE thumbs (
    file_id INTEGER NOT NULL,
    size    TEXT    NOT NULL,
    version TEXT    NOT NULL,
    webp    BLOB    NOT NULL,
    PRIMARY KEY (file_id, size)
) STRICT;
