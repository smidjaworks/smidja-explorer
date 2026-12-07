-- The owner's answers that two faces are not the same person (ADR 0070 §4).
-- A face is named by its picture and its box, as fractions of the oriented
-- picture, as in tag_faces, so an answer outlives a change of the detector.
-- A pair is kept one way round: (file_a, ya, xa) before (file_b, yb, xb).
-- It goes with either picture, and the undo log tracks the table, a row's
-- key holding both files. Only the grouping of faces reads it.
CREATE TABLE face_apart (
    id     INTEGER PRIMARY KEY,
    file_a INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    xa     REAL    NOT NULL CHECK (xa >= 0 AND xa <= 1),
    ya     REAL    NOT NULL CHECK (ya >= 0 AND ya <= 1),
    wa     REAL    NOT NULL CHECK (wa > 0 AND wa <= 1),
    ha     REAL    NOT NULL CHECK (ha > 0 AND ha <= 1),
    file_b INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    xb     REAL    NOT NULL CHECK (xb >= 0 AND xb <= 1),
    yb     REAL    NOT NULL CHECK (yb >= 0 AND yb <= 1),
    wb     REAL    NOT NULL CHECK (wb > 0 AND wb <= 1),
    hb     REAL    NOT NULL CHECK (hb > 0 AND hb <= 1)
) STRICT;

--bun:split
CREATE INDEX face_apart_a ON face_apart (file_a);

--bun:split
CREATE INDEX face_apart_b ON face_apart (file_b);

--bun:split
CREATE TRIGGER undo_face_apart_new AFTER INSERT ON face_apart WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('id', NEW.id, 'file_a', NEW.file_a, 'xa', NEW.xa, 'ya', NEW.ya, 'wa', NEW.wa, 'ha', NEW.ha, 'file_b', NEW.file_b, 'xb', NEW.xb, 'yb', NEW.yb, 'wb', NEW.wb, 'hb', NEW.hb) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_face_apart_changed AFTER UPDATE ON face_apart WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('id', OLD.id, 'file_a', OLD.file_a, 'xa', OLD.xa, 'ya', OLD.ya, 'wa', OLD.wa, 'ha', OLD.ha, 'file_b', OLD.file_b, 'xb', OLD.xb, 'yb', OLD.yb, 'wb', OLD.wb, 'hb', OLD.hb), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b) IS NOT json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b), CASE WHEN json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b) IS json_object('id', NEW.id, 'file_a', NEW.file_a, 'file_b', NEW.file_b) THEN json_object('id', OLD.id, 'file_a', OLD.file_a, 'xa', OLD.xa, 'ya', OLD.ya, 'wa', OLD.wa, 'ha', OLD.ha, 'file_b', OLD.file_b, 'xb', OLD.xb, 'yb', OLD.yb, 'wb', OLD.wb, 'hb', OLD.hb) END, json_object('id', NEW.id, 'file_a', NEW.file_a, 'xa', NEW.xa, 'ya', NEW.ya, 'wa', NEW.wa, 'ha', NEW.ha, 'file_b', NEW.file_b, 'xb', NEW.xb, 'yb', NEW.yb, 'wb', NEW.wb, 'hb', NEW.hb) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_face_apart_gone AFTER DELETE ON face_apart WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'face_apart', json_object('id', OLD.id, 'file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('id', OLD.id, 'file_a', OLD.file_a, 'xa', OLD.xa, 'ya', OLD.ya, 'wa', OLD.wa, 'ha', OLD.ha, 'file_b', OLD.file_b, 'xb', OLD.xb, 'yb', OLD.yb, 'wb', OLD.wb, 'hb', OLD.hb), NULL FROM undo_now;
END;
