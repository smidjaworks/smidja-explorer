DROP TRIGGER undo_sequences_gone;

--bun:split
DROP TRIGGER undo_sequences_changed;

--bun:split
DROP TRIGGER undo_sequences_new;

--bun:split
UPDATE undo_rows SET before = json_remove(before, '$.maybe')
WHERE tbl = 'sequences' AND before IS NOT NULL;

--bun:split
UPDATE undo_rows SET after = json_remove(after, '$.maybe')
WHERE tbl = 'sequences' AND after IS NOT NULL;

--bun:split
ALTER TABLE sequences DROP COLUMN maybe;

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
