-- Undoes the dates given to the rows of undo of face marks: a date of 0
-- is taken out again, as those rows were before.
UPDATE undo_rows SET before = json_remove(before, '$.marked_at')
WHERE tbl = 'face_marks' AND before IS NOT NULL AND json_extract(before, '$.marked_at') = 0;

--bun:split

UPDATE undo_rows SET after = json_remove(after, '$.marked_at')
WHERE tbl = 'face_marks' AND after IS NOT NULL AND json_extract(after, '$.marked_at') = 0;
