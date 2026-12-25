-- Every file written back counts as the app's own again.
ALTER TABLE undo_held DROP COLUMN theirs;
