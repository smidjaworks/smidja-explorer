DROP INDEX jobs_order;

--bun:split
CREATE INDEX jobs_order ON jobs (state, kind, suspect, priority DESC, file_created DESC, id);

--bun:split
ALTER TABLE jobs DROP COLUMN rank_in_file;

--bun:split
DROP INDEX evidence_model;

--bun:split
ALTER TABLE models DROP COLUMN labels;

--bun:split
ALTER TABLE models DROP COLUMN crashes;

--bun:split
ALTER TABLE models DROP COLUMN bytes_total;

--bun:split
ALTER TABLE models DROP COLUMN bytes_done;

--bun:split
ALTER TABLE models DROP COLUMN licence_accepted;

--bun:split
ALTER TABLE models DROP COLUMN licence_sha256;

--bun:split
ALTER TABLE models DROP COLUMN state_detail;

--bun:split
ALTER TABLE models DROP COLUMN state;
