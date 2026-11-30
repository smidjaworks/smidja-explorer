-- Tag identity (ADR 0049 §11): the aliases' origin, site and the owner's
-- "It is the same"; the kind source of a new name in review; a character's
-- series many to many, filled from tags.parent_id, which stays unused and
-- empty (SQLite cannot drop a column a foreign key names); the name
-- census' stated kinds. The undo log follows the aliases' new columns and
-- the new table of series.
ALTER TABLE aliases ADD COLUMN origin TEXT NOT NULL DEFAULT ''; -- '' before 0049, manual, review, merge, import, split

--bun:split
ALTER TABLE aliases ADD COLUMN site TEXT NOT NULL DEFAULT ''; -- a site ID when it came from one

--bun:split
ALTER TABLE aliases ADD COLUMN checked_at INTEGER NOT NULL DEFAULT 0; -- "It is the same", Unix ns

--bun:split
ALTER TABLE review_items ADD COLUMN kind_source TEXT NOT NULL DEFAULT ''; -- stated, guessed

--bun:split
CREATE TABLE character_series (
    character_id INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    series_id    INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (character_id, series_id)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX character_series_series ON character_series (series_id);

--bun:split
INSERT INTO character_series (character_id, series_id)
SELECT id, parent_id FROM tags WHERE parent_id IS NOT NULL;

--bun:split
UPDATE tags SET parent_id = NULL WHERE parent_id IS NOT NULL;

--bun:split
-- The name census' stated kinds: on how many files a source states the
-- key (tagkey.Alias) as the kind. Replaced whole by each census.
CREATE TABLE name_kinds (
    key   TEXT    NOT NULL,
    kind  TEXT    NOT NULL,
    files INTEGER NOT NULL,
    PRIMARY KEY (key, kind)
) STRICT, WITHOUT ROWID;

--bun:split
DROP TRIGGER undo_aliases_gone;

--bun:split
DROP TRIGGER undo_aliases_changed;

--bun:split
DROP TRIGGER undo_aliases_new;

--bun:split
CREATE TRIGGER undo_aliases_new AFTER INSERT ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), NULL, json_object('text', NEW.text, 'tag_id', NEW.tag_id, 'origin', NEW.origin, 'site', NEW.site, 'checked_at', NEW.checked_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_changed AFTER UPDATE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id, 'origin', OLD.origin, 'site', OLD.site, 'checked_at', OLD.checked_at), NULL FROM undo_now
    WHERE json_object('text', OLD.text) IS NOT json_object('text', NEW.text);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), CASE WHEN json_object('text', OLD.text) IS json_object('text', NEW.text) THEN json_object('text', OLD.text, 'tag_id', OLD.tag_id, 'origin', OLD.origin, 'site', OLD.site, 'checked_at', OLD.checked_at) END, json_object('text', NEW.text, 'tag_id', NEW.tag_id, 'origin', NEW.origin, 'site', NEW.site, 'checked_at', NEW.checked_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_gone AFTER DELETE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id, 'origin', OLD.origin, 'site', OLD.site, 'checked_at', OLD.checked_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_character_series_new AFTER INSERT ON character_series WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', NEW.character_id, 'series_id', NEW.series_id), NULL, json_object('character_id', NEW.character_id, 'series_id', NEW.series_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_character_series_changed AFTER UPDATE ON character_series WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), NULL FROM undo_now
    WHERE json_object('character_id', OLD.character_id, 'series_id', OLD.series_id) IS NOT json_object('character_id', NEW.character_id, 'series_id', NEW.series_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', NEW.character_id, 'series_id', NEW.series_id), CASE WHEN json_object('character_id', OLD.character_id, 'series_id', OLD.series_id) IS json_object('character_id', NEW.character_id, 'series_id', NEW.series_id) THEN json_object('character_id', OLD.character_id, 'series_id', OLD.series_id) END, json_object('character_id', NEW.character_id, 'series_id', NEW.series_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_character_series_gone AFTER DELETE ON character_series WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'character_series', json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), json_object('character_id', OLD.character_id, 'series_id', OLD.series_id), NULL FROM undo_now;
END;

--bun:split
-- The steps logged before keep their rows in the new shape, so they are
-- undone as before: an alias with the new columns at their defaults, a
-- tag with parent_id empty, as the table now has it.
UPDATE undo_rows SET before = json_set(before, '$.origin', '', '$.site', '', '$.checked_at', 0)
WHERE tbl = 'aliases' AND before IS NOT NULL;

--bun:split
UPDATE undo_rows SET after = json_set(after, '$.origin', '', '$.site', '', '$.checked_at', 0)
WHERE tbl = 'aliases' AND after IS NOT NULL;

--bun:split
UPDATE undo_rows SET before = json_set(before, '$.parent_id', NULL)
WHERE tbl = 'tags' AND before IS NOT NULL;

--bun:split
UPDATE undo_rows SET after = json_set(after, '$.parent_id', NULL)
WHERE tbl = 'tags' AND after IS NOT NULL;
