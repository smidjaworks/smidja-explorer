-- What a stand-in image was (ADR 0056): for a file whose format the worker
-- does not decode, the picture an adapter gave it in place of the file:
-- where in the file it came from ("embedded-jpeg") and its size as shown,
-- to compare with the original's. Empty and 0 for a file the worker read
-- itself; cleared with the rest of the probe.
ALTER TABLE files ADD COLUMN standin_source TEXT NOT NULL DEFAULT '';

--bun:split
ALTER TABLE files ADD COLUMN standin_width INTEGER NOT NULL DEFAULT 0;

--bun:split
ALTER TABLE files ADD COLUMN standin_height INTEGER NOT NULL DEFAULT 0;
