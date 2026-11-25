-- Two partial indexes, which hold only the few rows they are for, so a
-- file without the mark costs no write in them.
--
-- The list of missing files (ADR 0024) in the default order. The term must
-- read as the query writes it (Bun writes a bool as TRUE) for SQLite to use
-- the index; without it the list read all 150,000 rows.
CREATE INDEX files_missing ON files (created_at) WHERE missing = TRUE;

--bun:split
-- The folders that hold a file with a note, which PruneVisited keeps; without
-- it every part of a prune read all the files.
CREATE INDEX files_noted ON files (dir_id) WHERE note <> '';
