-- When the owner moved a file to the recycle bin in the app: Unix
-- nanoseconds, 0 for a file that was not deleted. The row stays, hidden, so a
-- file restored from the bin finds its tags and note again (ADR 0024, 0033).
ALTER TABLE files ADD COLUMN deleted_at INTEGER NOT NULL DEFAULT 0;
