-- The finders of sequences (ADR 0061 §2): each suggested sequence names
-- the finders that found it at their versions ('rules@1', or
-- 'rules@1,other@2'; '' for one the owner made), and each folder the
-- finders that last looked at it, so a finder of a new version looks at
-- every folder again. The undo log follows the new column.
ALTER TABLE sequences ADD COLUMN found_with TEXT NOT NULL DEFAULT '';

--bun:split
CREATE TABLE sequence_dirs (
    dir_id     INTEGER NOT NULL PRIMARY KEY REFERENCES dirs (id) ON DELETE CASCADE,
    found_with TEXT    NOT NULL
) STRICT, WITHOUT ROWID;

--bun:split
DROP TRIGGER undo_sequences_gone;

--bun:split
DROP TRIGGER undo_sequences_changed;

--bun:split
DROP TRIGGER undo_sequences_new;

--bun:split
CREATE TRIGGER undo_sequences_new AFTER INSERT ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_changed AFTER UPDATE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with) END, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at, 'found_with', NEW.found_with) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_gone AFTER DELETE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at, 'found_with', OLD.found_with), NULL FROM undo_now;
END;
