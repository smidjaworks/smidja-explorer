-- The recorded security zone (ADR 0009), which the first schema left out.
ALTER TABLE origins ADD COLUMN zone INTEGER NOT NULL DEFAULT 0;

--bun:split
-- What the last read of a file's sources settled on (ADR 0043): the site
-- and how sure it is, and the version of the reading and the site list it
-- was made with. A file read with another version is read again.
CREATE TABLE source_reads (
    file_id    INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    version    TEXT    NOT NULL,
    site       TEXT    NOT NULL DEFAULT '',
    confidence REAL    NOT NULL DEFAULT 0,
    read_at    INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split
CREATE INDEX source_reads_site ON source_reads (site);

--bun:split
-- The folder a batch's files are in: a batch never spans two.
ALTER TABLE batches ADD COLUMN dir_id INTEGER NOT NULL DEFAULT 0;

--bun:split
CREATE INDEX batches_started ON batches (started_at, id);
