-- Undoes the storage of look-alike groups.

DROP INDEX IF EXISTS lookalike_groups_file;

--bun:split
DROP INDEX IF EXISTS lookalike_groups_group;

--bun:split
DROP TABLE IF EXISTS lookalike_groups;

--bun:split
DROP INDEX IF EXISTS neighbours_file;

--bun:split
DROP TABLE IF EXISTS neighbours;

--bun:split
DROP TABLE IF EXISTS cells;
