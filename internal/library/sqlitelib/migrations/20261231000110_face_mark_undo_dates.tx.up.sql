-- The rows of undo kept for face marks before a mark had its date
-- (20261231000100_face_mark_date) get the date those marks were given, 0:
-- an undo then finds them as the triggers write them now.
UPDATE undo_rows SET before = json_set(before, '$.marked_at', 0)
WHERE tbl = 'face_marks' AND before IS NOT NULL AND json_type(before, '$.marked_at') IS NULL;

--bun:split

UPDATE undo_rows SET after = json_set(after, '$.marked_at', 0)
WHERE tbl = 'face_marks' AND after IS NOT NULL AND json_type(after, '$.marked_at') IS NULL;
