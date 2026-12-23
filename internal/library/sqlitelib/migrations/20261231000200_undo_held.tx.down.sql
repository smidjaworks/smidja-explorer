-- What a file held goes back to its record: that of the step that wrote it last.
ALTER TABLE written_files ADD COLUMN before BLOB;

--bun:split

UPDATE written_files SET before = (
    SELECT h.held FROM undo_held AS h WHERE h.step_id = written_files.step_id AND h.path = written_files.path
);

--bun:split

DROP TABLE undo_held;
