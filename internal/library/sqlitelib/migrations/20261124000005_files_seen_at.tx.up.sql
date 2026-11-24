-- When a listing last found the file on disk: Unix nanoseconds. The list of
-- missing files shows it as "Last seen" and is ordered by it (ADR 0024). A
-- file already stored was seen when its folder was last listed.
ALTER TABLE files ADD COLUMN seen_at INTEGER NOT NULL DEFAULT 0;
UPDATE files SET seen_at = (SELECT d.listed_at FROM dirs AS d WHERE d.id = files.dir_id);
