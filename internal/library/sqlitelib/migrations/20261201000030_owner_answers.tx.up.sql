-- The owner's answers of phase 4 (ADR 0047 §3, §7, §10), each one step of
-- undo through the triggers below, as duplicate_answers is (ADR 0046 §3).

-- A folder's rule for a conditional role: 'always' or 'never'; no row is
-- "as the condition finds". The nearest folder's rule counts. Stored by
-- role, not by model, so a later model in the role keeps it.
CREATE TABLE role_rules (
    dir_id INTEGER NOT NULL REFERENCES dirs (id) ON DELETE CASCADE,
    role   TEXT    NOT NULL, -- 'tagger:image:photo'
    mode   TEXT    NOT NULL CHECK (mode IN ('always', 'never')),
    PRIMARY KEY (dir_id, role)
) STRICT;

--bun:split
-- "Not alike" and "Take out" on a look-alike group: the file, with the
-- group's medoid as its anchor. File IDs, not vectors, so a model change
-- keeps the answers.
CREATE TABLE lookalike_dismissed (
    file_id   INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    anchor_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    PRIMARY KEY (file_id, anchor_id)
) STRICT;

--bun:split
CREATE INDEX lookalike_dismissed_anchor ON lookalike_dismissed (anchor_id);

--bun:split
CREATE TRIGGER undo_role_rules_new AFTER INSERT ON role_rules WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', NEW.dir_id, 'role', NEW.role), NULL, json_object('dir_id', NEW.dir_id, 'role', NEW.role, 'mode', NEW.mode) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_role_rules_changed AFTER UPDATE ON role_rules WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', OLD.dir_id, 'role', OLD.role), json_object('dir_id', OLD.dir_id, 'role', OLD.role, 'mode', OLD.mode), NULL FROM undo_now
    WHERE json_object('dir_id', OLD.dir_id, 'role', OLD.role) IS NOT json_object('dir_id', NEW.dir_id, 'role', NEW.role);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', NEW.dir_id, 'role', NEW.role), CASE WHEN json_object('dir_id', OLD.dir_id, 'role', OLD.role) IS json_object('dir_id', NEW.dir_id, 'role', NEW.role) THEN json_object('dir_id', OLD.dir_id, 'role', OLD.role, 'mode', OLD.mode) END, json_object('dir_id', NEW.dir_id, 'role', NEW.role, 'mode', NEW.mode) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_role_rules_gone AFTER DELETE ON role_rules WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'role_rules', json_object('dir_id', OLD.dir_id, 'role', OLD.role), json_object('dir_id', OLD.dir_id, 'role', OLD.role, 'mode', OLD.mode), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_lookalike_dismissed_new AFTER INSERT ON lookalike_dismissed WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id), NULL, json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_lookalike_dismissed_changed AFTER UPDATE ON lookalike_dismissed WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), NULL FROM undo_now
    WHERE json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id) IS NOT json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id), CASE WHEN json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id) IS json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id) THEN json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id) END, json_object('file_id', NEW.file_id, 'anchor_id', NEW.anchor_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_lookalike_dismissed_gone AFTER DELETE ON lookalike_dismissed WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'lookalike_dismissed', json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), json_object('file_id', OLD.file_id, 'anchor_id', OLD.anchor_id), NULL FROM undo_now;
END;
