-- The copies an import from a folder made that wait for their tags (ADR
-- 0052 §3): a row per copy and tag, written as the copy lands and removed
-- once its folder is tagged, so a stop of the app before then leaves them
-- to tag at the next start. A tag removed meanwhile is skipped then.
CREATE TABLE import_taggings (
    path   TEXT    NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (path, tag_id)
) STRICT, WITHOUT ROWID;
