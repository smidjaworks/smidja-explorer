CREATE INDEX review_items_group ON review_items (kind, key);

--bun:split
DROP INDEX review_items_keyed;

--bun:split
DROP INDEX file_tags_suggested;
