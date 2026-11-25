-- Whether the file or folder is hidden or a system one on disk (ADR 0020,
-- 0025): the listing of its folder sets it. Rows with the mark, and with
-- Recursive everything below a marked folder, are left out of queries
-- unless the setting shows them. Turning the setting off hides the rows
-- instead of marking them missing: their tags and notes stay.
ALTER TABLE files ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;
ALTER TABLE dirs ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;
