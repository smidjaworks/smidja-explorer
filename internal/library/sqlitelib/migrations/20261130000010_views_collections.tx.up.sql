-- Saved views, favourites and collections (ADR 0046 §1, §2).

-- A view of one folder, or of a folder and below, follows the folder's row
-- as a pin does: a rename or a move in the app keeps it, and path is where
-- it was last known to be when the row goes.
ALTER TABLE saved_views ADD COLUMN dir_id INTEGER REFERENCES dirs (id) ON DELETE SET NULL;

--bun:split
ALTER TABLE saved_views ADD COLUMN path TEXT NOT NULL DEFAULT '';

--bun:split
CREATE INDEX saved_views_dir ON saved_views (dir_id) WHERE dir_id IS NOT NULL;

--bun:split
-- builtin names a collection the app makes ('favourites'); its name comes
-- from the message catalogue, and it is neither renamed nor deleted.
-- position is the owner's order, from 0; Favourites is first.
ALTER TABLE collections ADD COLUMN builtin TEXT NOT NULL DEFAULT '';

--bun:split
ALTER TABLE collections ADD COLUMN position INTEGER NOT NULL DEFAULT 0;

--bun:split
CREATE UNIQUE INDEX collections_builtin ON collections (builtin) WHERE builtin <> '';

--bun:split
-- The built-in one's name_key is its code with a character no folded name
-- has, so no collection of the owner's can take it.
INSERT INTO collections (name, name_key, builtin, position, created_at)
VALUES ('', char(1) || 'favourites', 'favourites', 0, 0);

--bun:split
-- The owner's order of the files in a collection, from 0; a file added goes
-- to the end.
ALTER TABLE collection_files ADD COLUMN position INTEGER NOT NULL DEFAULT 0;

--bun:split
CREATE INDEX collection_files_order ON collection_files (collection_id, position);
