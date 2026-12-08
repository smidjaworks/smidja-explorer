-- The indexes of the review of the keys and the queries (2026-12-08).
--
-- aliases_tag and tags_parent: the columns that point at a tag had no
-- index, so deleting a tag (and merging one, which deletes it) read every
-- alias and every tag for its ON DELETE actions, and a tag's aliases were
-- found by reading them all. tags_parent holds only the tags with a parent:
-- the action's parent_id = ? implies it.
CREATE INDEX aliases_tag ON aliases (tag_id);

--bun:split
CREATE INDEX tags_parent ON tags (parent_id) WHERE parent_id IS NOT NULL;

--bun:split
-- dirs_library: the folders marked as a library, where every walk of the
-- library folders starts (inLibraries), found without reading every
-- folder. The walk asks for own_library = 1, the index's own condition:
-- SQLite uses a partial index only for a term that is its WHERE.
CREATE INDEX dirs_library ON dirs (own_library) WHERE own_library = 1;

--bun:split
-- dirs_parent holds what the walks down the tree test of each folder, so a
-- step reads the index alone, not each folder's row with its path.
DROP INDEX dirs_parent;

--bun:split
CREATE INDEX dirs_parent ON dirs (parent_id, hidden, own_library, excluded);

--bun:split
-- jobs_take (state, kind, priority) is served by the prefix (state, kind)
-- of jobs_order; every write of a job kept both.
DROP INDEX jobs_take;
