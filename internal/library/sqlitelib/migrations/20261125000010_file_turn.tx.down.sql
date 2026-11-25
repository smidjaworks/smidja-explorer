DROP INDEX files_turned;

--bun:split
ALTER TABLE files DROP COLUMN turn;
