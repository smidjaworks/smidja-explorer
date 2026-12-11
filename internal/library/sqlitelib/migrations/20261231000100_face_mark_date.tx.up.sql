-- When the owner marked a face (board 212, "Marked by you, {date}"), in
-- Unix nanoseconds; 0 for a mark made before it was kept. The triggers of
-- undo keep it with the rest of the row.
ALTER TABLE face_marks ADD COLUMN marked_at INTEGER NOT NULL DEFAULT 0;

--bun:split

DROP TRIGGER undo_face_marks_new;

--bun:split

DROP TRIGGER undo_face_marks_changed;

--bun:split

DROP TRIGGER undo_face_marks_gone;

--bun:split

CREATE TRIGGER undo_face_marks_new AFTER INSERT ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'kind', NEW.kind, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'points', NEW.points, 'marked_at', NEW.marked_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_marks_changed AFTER UPDATE ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points, 'marked_at', OLD.marked_at), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points, 'marked_at', OLD.marked_at) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'kind', NEW.kind, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'points', NEW.points, 'marked_at', NEW.marked_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_face_marks_gone AFTER DELETE ON face_marks WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_marks', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'kind', OLD.kind, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'points', OLD.points, 'marked_at', OLD.marked_at), NULL FROM undo_now;
END;
