DROP TRIGGER undo_character_series_gone;

--bun:split
DROP TRIGGER undo_character_series_changed;

--bun:split
DROP TRIGGER undo_character_series_new;

--bun:split
DROP TRIGGER undo_aliases_gone;

--bun:split
DROP TRIGGER undo_aliases_changed;

--bun:split
DROP TRIGGER undo_aliases_new;

--bun:split
-- Each character keeps its lowest series as its one parent.
UPDATE tags SET parent_id = (SELECT MIN(s.series_id) FROM character_series AS s WHERE s.character_id = tags.id)
WHERE id IN (SELECT character_id FROM character_series);

--bun:split
DELETE FROM undo_rows WHERE tbl = 'character_series';

--bun:split
UPDATE undo_rows SET before = json_remove(before, '$.origin', '$.site', '$.checked_at')
WHERE tbl = 'aliases' AND before IS NOT NULL;

--bun:split
UPDATE undo_rows SET after = json_remove(after, '$.origin', '$.site', '$.checked_at')
WHERE tbl = 'aliases' AND after IS NOT NULL;

--bun:split
DROP TABLE name_kinds;

--bun:split
DROP TABLE character_series;

--bun:split
ALTER TABLE review_items DROP COLUMN kind_source;

--bun:split
ALTER TABLE aliases DROP COLUMN checked_at;

--bun:split
ALTER TABLE aliases DROP COLUMN site;

--bun:split
ALTER TABLE aliases DROP COLUMN origin;

--bun:split
CREATE TRIGGER undo_aliases_new AFTER INSERT ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), NULL, json_object('text', NEW.text, 'tag_id', NEW.tag_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_changed AFTER UPDATE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id), NULL FROM undo_now
    WHERE json_object('text', OLD.text) IS NOT json_object('text', NEW.text);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), CASE WHEN json_object('text', OLD.text) IS json_object('text', NEW.text) THEN json_object('text', OLD.text, 'tag_id', OLD.tag_id) END, json_object('text', NEW.text, 'tag_id', NEW.tag_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_gone AFTER DELETE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id), NULL FROM undo_now;
END;
