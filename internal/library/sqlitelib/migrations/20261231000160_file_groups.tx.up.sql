-- File groups (ADR 0083): the parts of each group, one row per file, so a
-- file is in one group at most; the lead is in none of them. found_by is the
-- grouper at its version, or 'owner'. A part changes its lead by a delete and
-- an insert, never an update: the log of undo knows a row by both files.
CREATE TABLE file_group_parts (
    file_id  INTEGER NOT NULL PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    lead_id  INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    role     TEXT    NOT NULL CHECK (role <> ''),
    label    TEXT    NOT NULL DEFAULT '',
    found_by TEXT    NOT NULL CHECK (found_by <> ''),
    CHECK (file_id <> lead_id)
) STRICT;

--bun:split

CREATE INDEX file_group_parts_lead ON file_group_parts (lead_id);

--bun:split

-- The parts the owner took out of a group that was found: not found again.
CREATE TABLE file_ungrouped (
    lead_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    PRIMARY KEY (lead_id, file_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE INDEX file_ungrouped_file ON file_ungrouped (file_id);

--bun:split

CREATE TRIGGER undo_file_group_parts_new AFTER INSERT ON file_group_parts WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_group_parts', json_object('file_id', NEW.file_id, 'lead_id', NEW.lead_id), NULL, json_object('file_id', NEW.file_id, 'lead_id', NEW.lead_id, 'role', NEW.role, 'label', NEW.label, 'found_by', NEW.found_by) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_file_group_parts_changed AFTER UPDATE ON file_group_parts WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_group_parts', json_object('file_id', NEW.file_id, 'lead_id', NEW.lead_id), json_object('file_id', OLD.file_id, 'lead_id', OLD.lead_id, 'role', OLD.role, 'label', OLD.label, 'found_by', OLD.found_by), json_object('file_id', NEW.file_id, 'lead_id', NEW.lead_id, 'role', NEW.role, 'label', NEW.label, 'found_by', NEW.found_by) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_file_group_parts_gone AFTER DELETE ON file_group_parts WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_group_parts', json_object('file_id', OLD.file_id, 'lead_id', OLD.lead_id), json_object('file_id', OLD.file_id, 'lead_id', OLD.lead_id, 'role', OLD.role, 'label', OLD.label, 'found_by', OLD.found_by), NULL FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_file_ungrouped_new AFTER INSERT ON file_ungrouped WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_ungrouped', json_object('lead_id', NEW.lead_id, 'file_id', NEW.file_id), NULL, json_object('lead_id', NEW.lead_id, 'file_id', NEW.file_id) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_file_ungrouped_gone AFTER DELETE ON file_ungrouped WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_ungrouped', json_object('lead_id', OLD.lead_id, 'file_id', OLD.file_id), json_object('lead_id', OLD.lead_id, 'file_id', OLD.file_id), NULL FROM undo_now;
END;
