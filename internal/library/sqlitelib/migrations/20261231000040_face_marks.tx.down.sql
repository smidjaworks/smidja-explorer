-- Undoes the owner's marks on a picture's faces.
DROP TRIGGER undo_face_marks_gone;

--bun:split
DROP TRIGGER undo_face_marks_changed;

--bun:split
DROP TRIGGER undo_face_marks_new;

--bun:split
DELETE FROM undo_rows WHERE tbl = 'face_marks';

--bun:split
DROP TABLE face_marks;
