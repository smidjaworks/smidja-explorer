-- The modified time of a folder on disk, as a listing last saw it, for the
-- details view (ADR 0020). 0 for one no listing has seen since: the next
-- listing of the folder, or of the one above it, fills it.
ALTER TABLE dirs ADD COLUMN modified_at INTEGER NOT NULL DEFAULT 0;
