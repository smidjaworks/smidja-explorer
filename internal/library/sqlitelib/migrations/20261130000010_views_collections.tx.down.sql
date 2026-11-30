DROP INDEX collection_files_order;

--bun:split
ALTER TABLE collection_files DROP COLUMN position;

--bun:split
-- The earlier app knows no built-in collection.
DELETE FROM collections WHERE builtin <> '';

--bun:split
DROP INDEX collections_builtin;

--bun:split
ALTER TABLE collections DROP COLUMN position;

--bun:split
ALTER TABLE collections DROP COLUMN builtin;

--bun:split
DROP INDEX saved_views_dir;

--bun:split
ALTER TABLE saved_views DROP COLUMN path;

--bun:split
ALTER TABLE saved_views DROP COLUMN dir_id;
