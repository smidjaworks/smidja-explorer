-- An import puts files in batches as part of its one step of undo (ADR 0046
-- §5): which batch a file is in is logged as the other tracked tables are.

CREATE TRIGGER undo_batch_files_new AFTER INSERT ON batch_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', NEW.file_id), NULL, json_object('file_id', NEW.file_id, 'batch_id', NEW.batch_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_batch_files_changed AFTER UPDATE ON batch_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'batch_id', OLD.batch_id), NULL FROM undo_now
    WHERE OLD.file_id IS NOT NEW.file_id;
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', NEW.file_id), CASE WHEN OLD.file_id IS NEW.file_id THEN json_object('file_id', OLD.file_id, 'batch_id', OLD.batch_id) END, json_object('file_id', NEW.file_id, 'batch_id', NEW.batch_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_batch_files_gone AFTER DELETE ON batch_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batch_files', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'batch_id', OLD.batch_id), NULL FROM undo_now;
END;
