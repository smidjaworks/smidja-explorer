-- The labelled pairs of sequences (ADR 0061 §3): each answer of the
-- owner's about a sequence (Confirm, Not a sequence, Not a step of this,
-- Add a picture, Make a sequence) as pairs of pictures, steps of one
-- piece of work or not, with what the finder read of the pair then
-- (features, JSON) and the finder at its version, kept to fit the rules'
-- weights on later. missed: the owner made a sequence of two pictures
-- the finder had not suggested together. The undo log tracks the table,
-- so undoing an answer takes its pairs away; a row's key holds its files.

CREATE TABLE sequence_labels (
    id          INTEGER PRIMARY KEY,
    file_a      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_b      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    same        INTEGER NOT NULL CHECK (same IN (0, 1)),
    source      TEXT    NOT NULL CHECK (source IN ('confirm', 'not_sequence', 'not_step', 'add', 'make')),
    missed      INTEGER NOT NULL DEFAULT 0 CHECK (missed IN (0, 1)),
    answered_at INTEGER NOT NULL,
    finder      TEXT    NOT NULL DEFAULT '',
    features    TEXT    NOT NULL DEFAULT '{}',
    CHECK (file_a < file_b)
) STRICT;

--bun:split
CREATE INDEX sequence_labels_a ON sequence_labels (file_a);

--bun:split
CREATE INDEX sequence_labels_b ON sequence_labels (file_b);

--bun:split
CREATE TRIGGER undo_sequence_labels_new AFTER INSERT ON sequence_labels WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_labels', json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b, 'same', NEW.same, 'source', NEW.source, 'missed', NEW.missed, 'answered_at', NEW.answered_at, 'finder', NEW.finder, 'features', NEW.features) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_sequence_labels_gone AFTER DELETE ON sequence_labels WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'sequence_labels', json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b, 'same', OLD.same, 'source', OLD.source, 'missed', OLD.missed, 'answered_at', OLD.answered_at, 'finder', OLD.finder, 'features', OLD.features), NULL FROM undo_now;
END;
