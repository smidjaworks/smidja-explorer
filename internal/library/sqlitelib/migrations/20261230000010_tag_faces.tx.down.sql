-- Undoes the person recognised by face: the answers for faces, the tag's
-- switch, and the undo log's rows of both.
DROP TRIGGER classifier_face_off;

--bun:split
DROP TRIGGER classifier_face_changed;

--bun:split
DROP TRIGGER classifier_face_on;

--bun:split
DROP TRIGGER classifier_by_face;

--bun:split
DROP TRIGGER undo_tag_faces_gone;

--bun:split
DROP TRIGGER undo_tag_faces_changed;

--bun:split
DROP TRIGGER undo_tag_faces_new;

--bun:split
DELETE FROM undo_rows WHERE tbl = 'tag_faces';

--bun:split
DROP TABLE tag_faces;

--bun:split
DROP TRIGGER undo_tags_gone;

--bun:split
DROP TRIGGER undo_tags_changed;

--bun:split
DROP TRIGGER undo_tags_new;

--bun:split
UPDATE undo_rows SET before = json_remove(before, '$.by_face')
WHERE tbl = 'tags' AND before IS NOT NULL;

--bun:split
UPDATE undo_rows SET after = json_remove(after, '$.by_face')
WHERE tbl = 'tags' AND after IS NOT NULL;

--bun:split
ALTER TABLE tags DROP COLUMN by_face;

--bun:split
CREATE TRIGGER undo_tags_new AFTER INSERT ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description, 'media', NEW.media) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_changed AFTER UPDATE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media) END, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description, 'media', NEW.media) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_gone AFTER DELETE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media), NULL FROM undo_now;
END;
