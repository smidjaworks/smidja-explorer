-- Undoes the second schema. Children go before the tables they point at.

DROP INDEX IF EXISTS files_md5;

--bun:split
DROP TABLE IF EXISTS collection_files;

--bun:split
DROP TABLE IF EXISTS collections;

--bun:split
DROP TABLE IF EXISTS saved_views;

--bun:split
DROP TABLE IF EXISTS search;

--bun:split
DROP TABLE IF EXISTS model_roles;

--bun:split
DROP TABLE IF EXISTS models;

--bun:split
DROP TABLE IF EXISTS settings;
