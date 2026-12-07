-- Undoes the owner's answers that two faces are not the same person.
DROP TRIGGER undo_face_apart_gone;

--bun:split
DROP TRIGGER undo_face_apart_changed;

--bun:split
DROP TRIGGER undo_face_apart_new;

--bun:split
DELETE FROM undo_rows WHERE tbl = 'face_apart';

--bun:split
DROP TABLE face_apart;
