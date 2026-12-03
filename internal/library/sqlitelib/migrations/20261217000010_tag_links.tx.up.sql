-- A tag's links (ADR 0036, board 111): web pages about the tag the owner
-- keeps with it, in the owner's order, each an http or https address and a
-- title in the owner's words. The app opens one only when the owner clicks
-- it and never fetches it. The undo log tracks the table as it does tags.

CREATE TABLE tag_links (
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    url      TEXT    NOT NULL CHECK (url LIKE 'http://%' OR url LIKE 'https://%'),
    title    TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (tag_id, position)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE TRIGGER undo_tag_links_new AFTER INSERT ON tag_links WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', NEW.tag_id, 'position', NEW.position), NULL, json_object('tag_id', NEW.tag_id, 'position', NEW.position, 'url', NEW.url, 'title', NEW.title) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_links_changed AFTER UPDATE ON tag_links WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', OLD.tag_id, 'position', OLD.position), json_object('tag_id', OLD.tag_id, 'position', OLD.position, 'url', OLD.url, 'title', OLD.title), NULL FROM undo_now
    WHERE json_object('tag_id', OLD.tag_id, 'position', OLD.position) IS NOT json_object('tag_id', NEW.tag_id, 'position', NEW.position);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', NEW.tag_id, 'position', NEW.position), CASE WHEN json_object('tag_id', OLD.tag_id, 'position', OLD.position) IS json_object('tag_id', NEW.tag_id, 'position', NEW.position) THEN json_object('tag_id', OLD.tag_id, 'position', OLD.position, 'url', OLD.url, 'title', OLD.title) END, json_object('tag_id', NEW.tag_id, 'position', NEW.position, 'url', NEW.url, 'title', NEW.title) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_links_gone AFTER DELETE ON tag_links WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_links', json_object('tag_id', OLD.tag_id, 'position', OLD.position), json_object('tag_id', OLD.tag_id, 'position', OLD.position, 'url', OLD.url, 'title', OLD.title), NULL FROM undo_now;
END;
