-- Phase 4 (ADR 0047 §10): a model's state, its licence acceptance, its
-- download progress, its crashes and its labels. A row is written when a
-- download starts; the runtime pack is a row with the role 'runtime'.
-- state is 'downloading', 'paused', 'checking', 'ready', 'failed_check',
-- 'failed' or 'disabled'; state_detail a code (the worst cosine, a hash
-- that differs). licence_accepted is when, Unix nanoseconds as every time
-- here, 0 for not accepted. labels is JSON, [[name, ns, [series...]], ...]
-- in the model's output order: a label_scores payload indexes them.
ALTER TABLE models ADD COLUMN state TEXT NOT NULL DEFAULT 'ready';

--bun:split
ALTER TABLE models ADD COLUMN state_detail TEXT NOT NULL DEFAULT '';

--bun:split
ALTER TABLE models ADD COLUMN licence_sha256 TEXT NOT NULL DEFAULT '';

--bun:split
ALTER TABLE models ADD COLUMN licence_accepted INTEGER NOT NULL DEFAULT 0;

--bun:split
ALTER TABLE models ADD COLUMN bytes_done INTEGER NOT NULL DEFAULT 0;

--bun:split
ALTER TABLE models ADD COLUMN bytes_total INTEGER NOT NULL DEFAULT 0;

--bun:split
ALTER TABLE models ADD COLUMN crashes INTEGER NOT NULL DEFAULT 0;

--bun:split
ALTER TABLE models ADD COLUMN labels TEXT NOT NULL DEFAULT '[]';

--bun:split
-- A model's evidence, for its progress, its removal and the backlog's
-- question "which files have none of it yet" (ADR 0047 §17).
CREATE INDEX evidence_model ON evidence (model, producer, file_id);

--bun:split
-- The order of one file's jobs of a kind: the embedding first, then the
-- taggers in role order (ADR 0047 §17). The take order keeps a file's
-- jobs together, so the worker decodes the file once.
ALTER TABLE jobs ADD COLUMN rank_in_file INTEGER NOT NULL DEFAULT 0;

--bun:split
DROP INDEX jobs_order;

--bun:split
CREATE INDEX jobs_order ON jobs (state, kind, suspect, priority DESC, file_created DESC, file_id DESC, rank_in_file, id);
