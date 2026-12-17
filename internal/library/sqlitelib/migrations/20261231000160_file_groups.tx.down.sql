-- Undoes the file groups: the steps of undo that hold one go whole, as a
-- build without the tables cannot turn them, then the groups.
DELETE FROM undo_steps WHERE id IN (SELECT step_id FROM undo_rows WHERE tbl IN ('file_group_parts', 'file_ungrouped'));

--bun:split

DROP TABLE file_ungrouped;

--bun:split

DROP TABLE file_group_parts;
