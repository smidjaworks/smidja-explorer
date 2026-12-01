-- Indexes for the review screen and its counts on a large library (the
-- measured paths, docs/measured-targets.md, 2026-12-01).
--
-- The suggestions alone, by tag: the count of what waits and the groups
-- of suggestions read these few rows, not every tag of every file. The
-- term must read as the queries write it (Bun writes the state as
-- 'suggested') for SQLite to use the index.
CREATE INDEX file_tags_suggested ON file_tags (tag_id, file_id, confidence) WHERE state = 'suggested';

--bun:split
-- The review items by kind and key with their file: the counts and the
-- groups read the index alone. It takes the place of review_items_group,
-- (kind, key), which it begins with.
CREATE INDEX review_items_keyed ON review_items (kind, key, file_id);

--bun:split
DROP INDEX review_items_group;
