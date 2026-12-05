-- A person recognised by face (ADR 0065 §6, board 147). by_face is the
-- tag's switch Recognise by face, off at first, on a person only. tag_faces
-- holds the owner's answers for a face: this face is the tag's person
-- (yes) or is not (no). A face is named by its box, as fractions of the
-- oriented picture, not by a detector's number, so an answer outlives a
-- change of the detector; a file and tag have one answer for a face (the
-- store replaces one whose box overlaps by half or more). The undo log
-- follows the new column and tracks the table, a row's key holding its
-- file. A change of the switch or of an answer marks the tag due for the
-- classifier, as an example does.
ALTER TABLE tags ADD COLUMN by_face INTEGER NOT NULL DEFAULT 0 CHECK (by_face IN (0, 1));

--bun:split
DROP TRIGGER undo_tags_gone;

--bun:split
DROP TRIGGER undo_tags_changed;

--bun:split
DROP TRIGGER undo_tags_new;

--bun:split
CREATE TRIGGER undo_tags_new AFTER INSERT ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description, 'media', NEW.media, 'by_face', NEW.by_face) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_changed AFTER UPDATE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media, 'by_face', OLD.by_face), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media, 'by_face', OLD.by_face) END, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description, 'media', NEW.media, 'by_face', NEW.by_face) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_gone AFTER DELETE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description, 'media', OLD.media, 'by_face', OLD.by_face), NULL FROM undo_now;
END;

--bun:split
CREATE TABLE tag_faces (
    id      INTEGER PRIMARY KEY,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    tag_id  INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    x       REAL    NOT NULL CHECK (x >= 0 AND x <= 1),
    y       REAL    NOT NULL CHECK (y >= 0 AND y <= 1),
    w       REAL    NOT NULL CHECK (w > 0 AND w <= 1),
    h       REAL    NOT NULL CHECK (h > 0 AND h <= 1),
    answer  TEXT    NOT NULL CHECK (answer IN ('yes', 'no'))
) STRICT;

--bun:split
CREATE INDEX tag_faces_file ON tag_faces (file_id, tag_id);

--bun:split
CREATE INDEX tag_faces_tag ON tag_faces (tag_id, file_id);

--bun:split
CREATE TRIGGER undo_tag_faces_new AFTER INSERT ON tag_faces WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'answer', NEW.answer) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_faces_changed AFTER UPDATE ON tag_faces WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'answer', OLD.answer), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'answer', OLD.answer) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'answer', NEW.answer) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_faces_gone AFTER DELETE ON tag_faces WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_faces', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'answer', OLD.answer), NULL FROM undo_now;
END;

--bun:split
-- The switch changed: the tag is due.
CREATE TRIGGER classifier_by_face AFTER UPDATE OF by_face ON tags
WHEN OLD.by_face IS NOT NEW.by_face BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.id);
END;

--bun:split
-- An answer for a face is an example of the tag's.
CREATE TRIGGER classifier_face_on AFTER INSERT ON tag_faces BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
END;

--bun:split
CREATE TRIGGER classifier_face_changed AFTER UPDATE ON tag_faces BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id IN (OLD.tag_id, NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split
-- An answer taken away; not when its tag is being deleted.
CREATE TRIGGER classifier_face_off AFTER DELETE ON tag_faces BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = OLD.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;
