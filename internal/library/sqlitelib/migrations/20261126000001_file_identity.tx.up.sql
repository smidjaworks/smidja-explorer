-- File identity (ADR 0043). A row the scan makes for a file it did not know
-- is new until the file's first probe gives its MD5 and the match against
-- the missing files has run. Rows not read yet may be files moved before
-- this version, so they are new too.
ALTER TABLE files ADD COLUMN fresh INTEGER NOT NULL DEFAULT 0;

--bun:split
UPDATE files SET fresh = 1 WHERE probed = 0 AND missing = 0 AND deleted_at = 0;

--bun:split
-- A new file the tie rules could not settle, with the missing files it
-- could be; the owner chooses.
CREATE TABLE identity_choices (
    file_id      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    candidate_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    PRIMARY KEY (file_id, candidate_id)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX identity_choices_candidate ON identity_choices (candidate_id);
