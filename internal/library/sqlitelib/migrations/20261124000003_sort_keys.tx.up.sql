-- Sorting by several keys (ADR 0035). The file type is the lower-case
-- extension of the name, stored so it sorts without reading every name; the
-- store sets it on every write. The fill takes what follows the last dot:
-- rtrim drops the characters after it, replace leaves only them.
ALTER TABLE files ADD COLUMN ext TEXT NOT NULL DEFAULT '';

--bun:split
UPDATE files SET ext = lower(replace(name, rtrim(name, replace(name, '.', '')), ''))
WHERE instr(name, '.') > 0;

--bun:split
-- The order the owner picked for a folder, as JSON; empty for a folder that
-- follows the default order.
ALTER TABLE dirs ADD COLUMN sort_order TEXT NOT NULL DEFAULT '';
