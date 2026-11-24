-- When the file of a job was created, copied from files: the queue hands out
-- the newest file first, and with the date beside the job an index gives
-- that order without sorting the whole queue at every take (ADR 0026).
ALTER TABLE jobs ADD COLUMN file_created INTEGER NOT NULL DEFAULT 0;

--bun:split
UPDATE jobs SET file_created = COALESCE((SELECT f.created_at FROM files AS f WHERE f.id = jobs.file_id), 0);

--bun:split
CREATE INDEX jobs_order ON jobs (state, kind, suspect, priority DESC, file_created DESC, id);
