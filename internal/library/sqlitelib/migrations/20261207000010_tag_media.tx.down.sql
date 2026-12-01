DROP TRIGGER undo_tags_gone;

--bun:split
DROP TRIGGER undo_tags_changed;

--bun:split
DROP TRIGGER undo_tags_new;

--bun:split
UPDATE undo_rows SET before = json_remove(before, '$.media')
WHERE tbl = 'tags' AND before IS NOT NULL;

--bun:split
UPDATE undo_rows SET after = json_remove(after, '$.media')
WHERE tbl = 'tags' AND after IS NOT NULL;

--bun:split
ALTER TABLE tags DROP COLUMN media;

--bun:split
CREATE TRIGGER undo_tags_new AFTER INSERT ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_changed AFTER UPDATE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description) END, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_gone AFTER DELETE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description), NULL FROM undo_now;
END;
