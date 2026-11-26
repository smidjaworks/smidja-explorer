DROP INDEX batches_started;

--bun:split
ALTER TABLE batches DROP COLUMN dir_id;

--bun:split
DROP INDEX source_reads_site;

--bun:split
DROP TABLE source_reads;

--bun:split
ALTER TABLE origins DROP COLUMN zone;
