-- Undoes the undo log of the owner's own descriptions: its rows go, the
-- descriptions stay.
DROP TRIGGER IF EXISTS undo_evidence_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_evidence_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_evidence_new;

--bun:split

DELETE FROM undo_rows WHERE tbl = 'evidence';
