-- A suggestion found only by a look the owner asked for ("Look for
-- sequences here", ADR 0061 §2, board 126), below the confidence the
-- background suggests at: the Sequences tab names it Maybe, the tiles and
-- the viewer leave it out, and a background pass keeps it until one of its
-- pictures is in a sequence it finds. The undo log follows the new column.
ALTER TABLE sequences ADD COLUMN maybe INTEGER NOT NULL DEFAULT 0 CHECK (maybe IN (0, 1));

--bun:split
DROP TRIGGER undo_sequences_gone;

--bun:split
DROP TRIGGER undo_sequences_changed;

--bun:split
DROP TRIGGER undo_sequences_new;

--bun:split
CREATE TRIGGER undo_sequences_new AFTER INSERT ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with, 'confidence', NEW.confidence, 'maybe', NEW.maybe) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_changed AFTER UPDATE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence, 'maybe', OLD.maybe), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence, 'maybe', OLD.maybe) END, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with, 'confidence', NEW.confidence, 'maybe', NEW.maybe) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_gone AFTER DELETE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with, 'confidence', OLD.confidence, 'maybe', OLD.maybe), NULL FROM undo_now;
END;
