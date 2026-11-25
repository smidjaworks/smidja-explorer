-- The quarter turns clockwise the owner gave a file in the viewer, 0 to 3
-- (ADR 0042). Only a view: the file on disk is never written. It is drawn on
-- top of the file's own orientation, which the thumbnail and the webview
-- apply already.
ALTER TABLE files ADD COLUMN turn INTEGER NOT NULL DEFAULT 0 CHECK (turn BETWEEN 0 AND 3);

--bun:split
-- The folders that hold a turned file, which PruneVisited keeps like those
-- with a note; few rows, so a file that is not turned costs no write.
CREATE INDEX files_turned ON files (dir_id) WHERE turn <> 0;
