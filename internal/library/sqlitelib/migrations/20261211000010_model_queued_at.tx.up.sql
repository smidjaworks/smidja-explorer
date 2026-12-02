-- The place of a queued download (ADR 0047 §4) in its own column, in Unix
-- milliseconds: 0 goes first (the download the app closed during). It was
-- kept as nanoseconds in state_detail.
ALTER TABLE models ADD COLUMN queued_at INTEGER NOT NULL DEFAULT 0;

--bun:split
UPDATE models SET queued_at = CAST(state_detail AS INTEGER) / 1000000, state_detail = ''
WHERE state = 'queued';
