-- How sure the finders were of a suggested sequence (ADR 0061 §2, board
-- 125): the Sequences tab lists the suggestions the surest first and names
-- how sure in a word; 0 for one the owner made. Every folder is looked at
-- again, so the suggestions there get theirs. The undo log follows the new
-- column.
ALTER TABLE sequences ADD COLUMN confidence REAL NOT NULL DEFAULT 0;

--bun:split
DELETE FROM sequence_dirs;

--bun:split
DROP TRIGGER undo_sequences_gone;

--bun:split
DROP TRIGGER undo_sequences_changed;

--bun:split
DROP TRIGGER undo_sequences_new;

--bun:split
CREATE TRIGGER undo_sequences_new AFTER INSERT ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with, 'confidence', NEW.confidence) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_changed AFTER UPDATE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence) END, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with, 'confidence', NEW.confidence) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_gone AFTER DELETE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence), NULL FROM undo_now;
END;
