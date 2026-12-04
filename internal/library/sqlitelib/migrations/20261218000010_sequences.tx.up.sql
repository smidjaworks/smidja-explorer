-- Sequences (ADR 0061): two or more pictures that are the steps of one
-- piece of work, in order, each with an optional role; a picture is a step
-- of one sequence at most. The app suggests them, the owner confirms,
-- edits or makes them. sequence_not holds the owner's "Not a sequence" and
-- "Not a step of this": two files never suggested together again. A step
-- is keyed by its file, so an undo that puts steps back in another order
-- never meets a taken position. The undo log tracks the three tables.

CREATE TABLE sequences (
    id         INTEGER PRIMARY KEY,
    uid        TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL CHECK (name <> ''),
    state      TEXT    NOT NULL CHECK (state IN ('suggested', 'confirmed')),
    found_by   TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    changed_at INTEGER NOT NULL
) STRICT;

--bun:split
CREATE TABLE sequence_steps (
    file_id     INTEGER NOT NULL PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    sequence_id INTEGER NOT NULL REFERENCES sequences (id) ON DELETE CASCADE,
    position    INTEGER NOT NULL,
    role        TEXT    NOT NULL DEFAULT '' CHECK (role IN ('', 'sketch', 'lines', 'flats', 'shading', 'final')),
    offered     INTEGER NOT NULL DEFAULT 0 CHECK (offered IN (0, 1))
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX sequence_steps_sequence ON sequence_steps (sequence_id, position);

--bun:split
CREATE TABLE sequence_not (
    file_a INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_b INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    CHECK (file_a < file_b),
    PRIMARY KEY (file_a, file_b)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX sequence_not_b ON sequence_not (file_b);

--bun:split
CREATE TRIGGER undo_sequences_new AFTER INSERT ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_changed AFTER UPDATE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at) END, json_object('id', NEW.id, 'uid', NEW.uid, 'name', NEW.name, 'state', NEW.state, 'found_by', NEW.found_by, 'created_at', NEW.created_at, 'changed_at', NEW.changed_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequences_gone AFTER DELETE ON sequences WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequences', json_object('id', OLD.id), json_object('id', OLD.id, 'uid', OLD.uid, 'name', OLD.name, 'state', OLD.state, 'found_by', OLD.found_by, 'created_at', OLD.created_at, 'changed_at', OLD.changed_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequence_steps_new AFTER INSERT ON sequence_steps WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', NEW.file_id), NULL, json_object('file_id', NEW.file_id, 'sequence_id', NEW.sequence_id, 'position', NEW.position, 'role', NEW.role, 'offered', NEW.offered) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequence_steps_changed AFTER UPDATE ON sequence_steps WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'sequence_id', OLD.sequence_id, 'position', OLD.position, 'role', OLD.role, 'offered', OLD.offered), NULL FROM undo_now
    WHERE json_object('file_id', OLD.file_id) IS NOT json_object('file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', NEW.file_id), CASE WHEN json_object('file_id', OLD.file_id) IS json_object('file_id', NEW.file_id) THEN json_object('file_id', OLD.file_id, 'sequence_id', OLD.sequence_id, 'position', OLD.position, 'role', OLD.role, 'offered', OLD.offered) END, json_object('file_id', NEW.file_id, 'sequence_id', NEW.sequence_id, 'position', NEW.position, 'role', NEW.role, 'offered', NEW.offered) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequence_steps_gone AFTER DELETE ON sequence_steps WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_steps', json_object('file_id', OLD.file_id), json_object('file_id', OLD.file_id, 'sequence_id', OLD.sequence_id, 'position', OLD.position, 'role', OLD.role, 'offered', OLD.offered), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequence_not_new AFTER INSERT ON sequence_not WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_not', json_object('file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('file_a', NEW.file_a, 'file_b', NEW.file_b) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequence_not_gone AFTER DELETE ON sequence_not WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_not', json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), NULL FROM undo_now;
END;
