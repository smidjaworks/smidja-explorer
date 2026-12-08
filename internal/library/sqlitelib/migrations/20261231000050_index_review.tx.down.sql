-- Undoes the indexes of the review of the keys and the queries.
CREATE INDEX jobs_take ON jobs (state, kind, priority);

--bun:split
DROP INDEX dirs_parent;

--bun:split
CREATE INDEX dirs_parent ON dirs (parent_id);

--bun:split
DROP INDEX dirs_library;

--bun:split
DROP INDEX tags_parent;

--bun:split
DROP INDEX aliases_tag;
