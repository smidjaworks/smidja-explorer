-- The faces of groups of strangers the owner hid (ADR 0070 §4, board 151's
-- section 13). A face is named by its picture and its box, as fractions of
-- the oriented picture, as in tag_faces and face_apart, so an answer
-- outlives a change of the detector. It goes with its picture, and the undo
-- log tracks the table. Only the grouping of faces reads it: never the
-- recogniser or a person's rule.
CREATE TABLE face_hidden (
    id      INTEGER PRIMARY KEY,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    x       REAL    NOT NULL CHECK (x >= 0 AND x <= 1),
    y       REAL    NOT NULL CHECK (y >= 0 AND y <= 1),
    w       REAL    NOT NULL CHECK (w > 0 AND w <= 1),
    h       REAL    NOT NULL CHECK (h > 0 AND h <= 1)
) STRICT;

--bun:split
CREATE INDEX face_hidden_file ON face_hidden (file_id);

--bun:split
CREATE TRIGGER undo_face_hidden_new AFTER INSERT ON face_hidden WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_face_hidden_changed AFTER UPDATE ON face_hidden WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_face_hidden_gone AFTER DELETE ON face_hidden WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_hidden', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h), NULL FROM undo_now;
END;
