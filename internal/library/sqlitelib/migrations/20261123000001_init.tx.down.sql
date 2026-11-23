-- Undoes the first schema. Children go before the tables they point at.

DROP TABLE IF EXISTS sent_log;

--bun:split
DROP TABLE IF EXISTS jobs;

--bun:split
DROP TABLE IF EXISTS review_items;

--bun:split
DROP TABLE IF EXISTS file_tags;

--bun:split
DROP TABLE IF EXISTS aliases;

--bun:split
DROP TABLE IF EXISTS tags;

--bun:split
DROP TABLE IF EXISTS evidence;

--bun:split
DROP TABLE IF EXISTS batch_files;

--bun:split
DROP TABLE IF EXISTS batches;

--bun:split
DROP TABLE IF EXISTS file_sources;

--bun:split
DROP TABLE IF EXISTS sources;

--bun:split
DROP TABLE IF EXISTS origins;

--bun:split
DROP TABLE IF EXISTS files;

--bun:split
DROP TABLE IF EXISTS dirs;
