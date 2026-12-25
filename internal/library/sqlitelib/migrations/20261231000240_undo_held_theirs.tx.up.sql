-- Whether the file a step wrote again was another program's (ADR 0061 §5.4):
-- an undo that writes it back leaves it no file of the app's own.
ALTER TABLE undo_held ADD COLUMN theirs INTEGER NOT NULL DEFAULT 0 CHECK (theirs IN (0, 1));
