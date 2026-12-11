-- Undoes the date of a face's mark: the triggers of undo as before, then
-- the column dropped.
DROP TRIGGER undo_face_marks_new;

--bun:split

DROP TRIGGER undo_face_marks_changed;

--bun:split

DROP TRIGGER undo_face_marks_gone;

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

--bun:split

ALTER TABLE face_marks DROP COLUMN marked_at;
