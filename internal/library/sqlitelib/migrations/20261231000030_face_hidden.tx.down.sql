-- Undoes the faces of groups of strangers the owner hid.
DROP TRIGGER undo_face_hidden_gone;

--bun:split
DROP TRIGGER undo_face_hidden_changed;

--bun:split
DROP TRIGGER undo_face_hidden_new;

--bun:split
DELETE FROM undo_rows WHERE tbl = 'face_hidden';

--bun:split
DROP TABLE face_hidden;
