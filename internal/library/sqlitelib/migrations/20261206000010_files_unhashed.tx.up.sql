-- The files with no MD5, by size and ID: the hasher reads the library's
-- a page at a time from where it left off, and the new ones with a
-- missing file's size by their size (ADR 0043). Hashed files leave it.
-- The term must read as the queries write it (md5 = '') for SQLite to
-- use the index.
CREATE INDEX files_unhashed ON files (size, id) WHERE md5 = '';
