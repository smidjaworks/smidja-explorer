ALTER TABLE dirs DROP COLUMN sort_order;

--bun:split
ALTER TABLE files DROP COLUMN ext;
