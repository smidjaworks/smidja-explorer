-- A read takes every source and origin of a file as its own again.
ALTER TABLE origins DROP COLUMN kept;

--bun:split

ALTER TABLE file_sources DROP COLUMN kept;
