-- When the file went missing: Unix nanoseconds, the same for every row one
-- marking found gone, and 0 while the file is on disk. File identity takes
-- the candidate that went missing most recently (ADR 0043). A file missing
-- before this column has 0: unknown, older than any time known.
ALTER TABLE files ADD COLUMN missing_at INTEGER NOT NULL DEFAULT 0;
