-- The owner's marks on a picture's faces (ADR 0065 §8, board 156): kind
-- 'not_face', a face the detector found that is not one, and kind 'drawn',
-- a face the owner drew where the detector found none. A face is named by
-- its picture and its box, as fractions of the oriented picture, as in
-- tag_faces, so a mark outlives a change of the detector. points is a face
-- drawn's five points as the detector found them inside its box, a JSON
-- list of ten numbers (x, y of each), or '' when it found none and the face
-- is read by its box alone. A mark goes with its picture, and the undo log
-- tracks the table.
CREATE TABLE face_marks (
    id      INTEGER PRIMARY KEY,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    kind    TEXT    NOT NULL CHECK (kind IN ('not_face', 'drawn')),
    x       REAL    NOT NULL CHECK (x >= 0 AND x <= 1),
    y       REAL    NOT NULL CHECK (y >= 0 AND y <= 1),
    w       REAL    NOT NULL CHECK (w > 0 AND w <= 1),
    h       REAL    NOT NULL CHECK (h > 0 AND h <= 1),
    points  TEXT    NOT NULL DEFAULT '' CHECK (points = '' OR kind = 'drawn')
) STRICT;

--bun:split
CREATE INDEX face_marks_file ON face_marks (file_id);

--bun:split
CREATE TRIGGER undo_face_marks_new AFTER INSERT ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'kind', NEW.kind, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'points', NEW.points) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_face_marks_changed AFTER UPDATE ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'kind', NEW.kind, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'points', NEW.points) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_face_marks_gone AFTER DELETE ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points), NULL FROM undo_now;
END;
