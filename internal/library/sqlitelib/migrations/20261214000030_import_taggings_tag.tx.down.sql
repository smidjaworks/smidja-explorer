CREATE TABLE import_taggings_old (
    path   TEXT    NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (path, tag_id)
) STRICT, WITHOUT ROWID;

--bun:split
INSERT INTO import_taggings_old (path, tag_id) SELECT path, tag_id FROM import_taggings;

--bun:split
DROP TABLE import_taggings;

--bun:split
ALTER TABLE import_taggings_old RENAME TO import_taggings;
