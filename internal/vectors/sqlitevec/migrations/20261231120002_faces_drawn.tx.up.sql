-- A face the owner drew by hand (ADR 0065 §8, board 156): kept among the
-- detector's faces of its picture, numbered after them, so it is read and
-- matched as a found face is. drawn is 1 for such a face, 0 for one the
-- detector found. The face itself is the owner's work and lives in
-- library.db (face_marks); this row is made again from it.
ALTER TABLE faces ADD COLUMN drawn INTEGER NOT NULL DEFAULT 0 CHECK (drawn IN (0, 1));
