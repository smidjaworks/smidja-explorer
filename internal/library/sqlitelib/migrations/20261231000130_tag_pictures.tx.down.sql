-- Undoes the pictures of tags: the steps of undo that hold one go whole, as
-- a build without the table cannot turn them, then the table.
DELETE FROM undo_steps WHERE id IN (SELECT step_id FROM undo_rows WHERE tbl = 'tag_pictures');

--bun:split

DROP TRIGGER undo_tag_pictures_new;

--bun:split

DROP TRIGGER undo_tag_pictures_changed;

--bun:split

DROP TRIGGER undo_tag_pictures_gone;

--bun:split

DROP TABLE tag_pictures;
