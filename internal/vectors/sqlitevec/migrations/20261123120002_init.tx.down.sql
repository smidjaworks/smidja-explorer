-- Undoes the first schema of vectors.db.

DROP INDEX IF EXISTS vectors_file;

--bun:split
DROP TABLE IF EXISTS vectors;
