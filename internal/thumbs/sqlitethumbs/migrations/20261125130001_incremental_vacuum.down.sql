-- thumbs.db no longer gives the room of deleted rows back to the disk.

PRAGMA auto_vacuum = NONE; VACUUM; PRAGMA wal_checkpoint(TRUNCATE);
