UPDATE models SET state_detail = CAST(queued_at * 1000000 AS TEXT)
WHERE state = 'queued';

--bun:split
ALTER TABLE models DROP COLUMN queued_at;
