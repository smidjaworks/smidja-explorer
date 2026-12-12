-- Undoes the marks NSFW: the steps of undo that hold a folder's mark go
-- whole, as a build without the column cannot turn them, then the marks. The
-- tag stays, as a tag like any other, with its files.
DELETE FROM undo_steps WHERE id IN (SELECT step_id FROM undo_rows WHERE tbl = 'dirs');

--bun:split

DROP TRIGGER undo_dirs_nsfw;

--bun:split

DROP INDEX dirs_nsfw;

--bun:split

ALTER TABLE dirs DROP COLUMN nsfw;

--bun:split

DROP INDEX tags_builtin;

--bun:split

ALTER TABLE tags DROP COLUMN builtin;
