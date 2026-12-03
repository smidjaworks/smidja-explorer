-- Undoes a tag's links.

DROP TRIGGER IF EXISTS undo_tag_links_gone;

--bun:split
DROP TRIGGER IF EXISTS undo_tag_links_changed;

--bun:split
DROP TRIGGER IF EXISTS undo_tag_links_new;

--bun:split
DROP TABLE IF EXISTS tag_links;
