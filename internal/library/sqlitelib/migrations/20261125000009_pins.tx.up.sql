-- The pins at the top of the sidebar (ADR 0041): folders and files the
-- owner keeps at hand, in their order, with a name and an icon of their
-- own. A pin follows the row of its folder or file, so a rename or a move
-- made in the app keeps it; when that row goes, the pin stays with the
-- last path known. Exactly one of dir_id and file_id is set while the
-- target has a row.
CREATE TABLE pins (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    kind       TEXT    NOT NULL CHECK (kind IN ('dir', 'file')),
    dir_id     INTEGER REFERENCES dirs (id) ON DELETE SET NULL,
    file_id    INTEGER REFERENCES files (id) ON DELETE SET NULL,
    path       TEXT    NOT NULL,              -- the target's last known path
    label      TEXT    NOT NULL DEFAULT '',   -- empty shows the target's name
    icon       TEXT    NOT NULL,              -- a design-system icon name
    tint       TEXT    NOT NULL DEFAULT 'ink', -- ink, cool or warm
    position   INTEGER NOT NULL,              -- the owner's order, from 0
    created_at INTEGER NOT NULL               -- Unix nanoseconds
);

--bun:split
-- A folder or file deleted (by pruning, by removing missing files) sets its
-- pins' column to NULL; these keep that from reading the whole table.
CREATE INDEX pins_dir ON pins (dir_id) WHERE dir_id IS NOT NULL;

--bun:split
CREATE INDEX pins_file ON pins (file_id) WHERE file_id IS NOT NULL;
