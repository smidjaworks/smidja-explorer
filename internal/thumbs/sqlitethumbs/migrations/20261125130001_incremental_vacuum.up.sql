-- thumbs.db gives the room of deleted rows back to the disk (ADR 0031,
-- amended 2026-11-25).
--
-- With auto_vacuum INCREMENTAL, the sweep frees the pages of deleted
-- thumbnails a few megabytes at a time (PRAGMA incremental_vacuum), so no
-- thumbnail write waits long behind it. A file that already has tables
-- takes the mode only through one VACUUM, which rewrites it once; the
-- statements run on one connection, as the pragma belongs to it. It runs
-- outside a transaction, which VACUUM requires. The rewrite passes through
-- the write-ahead log; the checkpoint empties it again. On a file of 2 GB
-- it takes about half a minute, once, in the start-up window that brings
-- the databases up to date.

PRAGMA auto_vacuum = INCREMENTAL; VACUUM; PRAGMA wal_checkpoint(TRUNCATE);
