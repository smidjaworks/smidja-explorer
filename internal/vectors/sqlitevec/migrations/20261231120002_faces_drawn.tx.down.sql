-- Undoes the faces drawn by hand: their rows go, the column with them.
DELETE FROM faces WHERE drawn = 1;

--bun:split
ALTER TABLE faces DROP COLUMN drawn;
