-- The merge of phase 3 (ADR 0045 §3, §6, §7).

-- The files whose evidence, vocabulary or rules changed since their last
-- merge. A write of evidence marks its file in the same transaction; seq
-- goes up with each mark, so the merge clears only the mark it took and a
-- file marked again meanwhile stays due. front puts a file the owner's
-- answer touched before the others.
CREATE TABLE merge_due (
    seq     INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL UNIQUE REFERENCES files (id) ON DELETE CASCADE,
    front   INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split
CREATE INDEX merge_due_take ON merge_due (front DESC, seq);

--bun:split
-- The owner's word on a name the merge drops ("Not a tag"), by key
-- (tagkey.Alias). ignored 1 drops it; ignored 0 keeps a name of the
-- built-in list of housekeeping names ("Stop ignoring"). The built-in list
-- itself is in the app (internal/merge).
CREATE TABLE ignored_names (
    key        TEXT    PRIMARY KEY,
    ignored    INTEGER NOT NULL,
    changed_at INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;

--bun:split
-- What a review item is grouped by across files: the name's key for a new
-- name, ",<tag>," for an unsure item, ",<tag>,<tag>," for a conflict (its
-- candidates by ID); and its confidence.
ALTER TABLE review_items ADD COLUMN key TEXT NOT NULL DEFAULT '';

--bun:split
ALTER TABLE review_items ADD COLUMN score REAL NOT NULL DEFAULT 0;

--bun:split
CREATE INDEX review_items_group ON review_items (kind, key);

--bun:split
-- Names and aliases keyed again with NFKC (tagkey). A key two rows would
-- share stays on the first; an alias that cannot take its key goes.
UPDATE OR IGNORE tags SET name_key = tag_fold(name);

--bun:split
UPDATE OR IGNORE aliases SET text = tag_alias(text);

--bun:split
DELETE FROM aliases WHERE text <> tag_alias(text) OR text = '';
