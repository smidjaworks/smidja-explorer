-- What the metadata files a step wrote again held before (ADR 0061 §5.4), by
-- the step: one kept with the file's record was lost at the next writing.
CREATE TABLE undo_held (
    step_id INTEGER NOT NULL REFERENCES undo_steps (id) ON DELETE CASCADE,
    path    TEXT    NOT NULL, -- as the step's row names it
    held    BLOB    NOT NULL,
    PRIMARY KEY (step_id, path)
) STRICT;

--bun:split

INSERT OR IGNORE INTO undo_held (step_id, path, held)
SELECT step_id, path, before FROM written_files
WHERE before IS NOT NULL AND step_id IN (SELECT id FROM undo_steps);

--bun:split

ALTER TABLE written_files DROP COLUMN before;
