DROP INDEX jobs_order;

--bun:split
ALTER TABLE jobs DROP COLUMN file_created;
