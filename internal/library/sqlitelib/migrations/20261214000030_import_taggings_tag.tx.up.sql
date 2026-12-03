-- A tag a copy waits for goes with the tag (review GS-4): deleting it
-- deletes the rows that wait for it, as for every other table of tags, and
-- a merge moves them to the tag kept (MergeTags). The rows of a tag gone
-- already are dropped here.
CREATE TABLE import_taggings_new (
    path   TEXT    NOT NULL,
    tag_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (path, tag_id)
) STRICT, WITHOUT ROWID;

--bun:split
INSERT INTO import_taggings_new (path, tag_id)
SELECT path, tag_id FROM import_taggings WHERE tag_id IN (SELECT id FROM tags);

--bun:split
DROP TABLE import_taggings;

--bun:split
ALTER TABLE import_taggings_new RENAME TO import_taggings;

--bun:split
-- The delete of a tag finds its rows through this index.
CREATE INDEX import_taggings_tag ON import_taggings (tag_id);
