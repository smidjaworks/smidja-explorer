-- The picture the owner gave a tag (ADR 0078): a small copy of a square cut
-- from a file, and where it was cut. file_id is no foreign key: the copy
-- stands when the file's row is gone. cut is the copy, a WebP in base64: the
-- log of undo keeps rows as JSON, which holds no bytes. It is the last
-- column, so a read of the others does not read it.
CREATE TABLE tag_pictures (
    tag_id    INTEGER PRIMARY KEY REFERENCES tags (id) ON DELETE CASCADE,
    came_from TEXT    NOT NULL CHECK (came_from IN ('library', 'disk')),
    file_id   INTEGER NOT NULL DEFAULT 0,
    path      TEXT    NOT NULL DEFAULT '',
    x         REAL    NOT NULL,
    y         REAL    NOT NULL,
    w         REAL    NOT NULL CHECK (w > 0),
    h         REAL    NOT NULL CHECK (h > 0),
    turn      INTEGER NOT NULL DEFAULT 0 CHECK (turn BETWEEN 0 AND 3),
    set_at    INTEGER NOT NULL,
    cut       TEXT    NOT NULL CHECK (cut <> '')
) STRICT;

--bun:split

CREATE INDEX tag_pictures_file ON tag_pictures (file_id) WHERE file_id <> 0;

--bun:split

CREATE TRIGGER undo_tag_pictures_new AFTER INSERT ON tag_pictures WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_pictures', json_object('tag_id', NEW.tag_id), NULL, json_object('tag_id', NEW.tag_id, 'came_from', NEW.came_from, 'file_id', NEW.file_id, 'path', NEW.path, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'turn', NEW.turn, 'set_at', NEW.set_at, 'cut', NEW.cut) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_pictures_changed AFTER UPDATE ON tag_pictures WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_pictures', json_object('tag_id', OLD.tag_id), json_object('tag_id', OLD.tag_id, 'came_from', OLD.came_from, 'file_id', OLD.file_id, 'path', OLD.path, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'turn', OLD.turn, 'set_at', OLD.set_at, 'cut', OLD.cut), NULL FROM undo_now
    WHERE OLD.tag_id IS NOT NEW.tag_id;
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_pictures', json_object('tag_id', NEW.tag_id), CASE WHEN OLD.tag_id IS NEW.tag_id THEN json_object('tag_id', OLD.tag_id, 'came_from', OLD.came_from, 'file_id', OLD.file_id, 'path', OLD.path, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'turn', OLD.turn, 'set_at', OLD.set_at, 'cut', OLD.cut) END, json_object('tag_id', NEW.tag_id, 'came_from', NEW.came_from, 'file_id', NEW.file_id, 'path', NEW.path, 'x', NEW.x, 'y', NEW.y, 'w', NEW.w, 'h', NEW.h, 'turn', NEW.turn, 'set_at', NEW.set_at, 'cut', NEW.cut) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_tag_pictures_gone AFTER DELETE ON tag_pictures WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_pictures', json_object('tag_id', OLD.tag_id), json_object('tag_id', OLD.tag_id, 'came_from', OLD.came_from, 'file_id', OLD.file_id, 'path', OLD.path, 'x', OLD.x, 'y', OLD.y, 'w', OLD.w, 'h', OLD.h, 'turn', OLD.turn, 'set_at', OLD.set_at, 'cut', OLD.cut), NULL FROM undo_now;
END;
