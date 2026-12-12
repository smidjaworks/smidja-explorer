-- Files and folders marked NSFW (ADR 0079). A folder's mark is one value on
-- its row; a file's is the tag NSFW, which comes with the app and is found
-- by tags.builtin, never by its name.
ALTER TABLE dirs ADD COLUMN nsfw INTEGER NOT NULL DEFAULT 0 CHECK (nsfw IN (0, 1));

--bun:split

CREATE INDEX dirs_nsfw ON dirs (nsfw) WHERE nsfw = 1;

--bun:split

CREATE TRIGGER undo_dirs_nsfw AFTER UPDATE OF nsfw ON dirs
WHEN EXISTS (SELECT 1 FROM undo_now) AND OLD.nsfw IS NOT NEW.nsfw BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'dirs', json_object('id', NEW.id), json_object('nsfw', OLD.nsfw), json_object('nsfw', NEW.nsfw) FROM undo_now;
END;

--bun:split

ALTER TABLE tags ADD COLUMN builtin TEXT NOT NULL DEFAULT '';

--bun:split

CREATE UNIQUE INDEX tags_builtin ON tags (builtin) WHERE builtin <> '';

--bun:split

-- A tag that has the name already becomes it, the one of kind meta before
-- any other, then the first made.
UPDATE tags SET builtin = 'nsfw', type = 'meta', name = 'NSFW' WHERE id = (
    SELECT id FROM tags WHERE name_key = 'nsfw' ORDER BY type <> 'meta', id LIMIT 1
);

--bun:split

INSERT INTO tags (type, name, name_key, description, media, by_face, builtin)
SELECT 'meta', 'NSFW', 'nsfw', '', 'any', 0, 'nsfw' WHERE NOT EXISTS (SELECT 1 FROM tags WHERE builtin = 'nsfw');

--bun:split

-- Tags of other kinds with the name stay; the files they are confirmed on
-- are marked too, so none of them shows while such files are hidden.
INSERT INTO file_tags (file_id, tag_id, state, confidence, producers, updated_at)
SELECT a.file_id, b.id, 'confirmed', 1, '["manual"]', MAX(a.updated_at)
FROM file_tags AS a JOIN tags AS t ON t.id = a.tag_id JOIN tags AS b ON b.builtin = 'nsfw'
WHERE t.name_key = 'nsfw' AND t.builtin = '' AND a.state = 'confirmed'
GROUP BY a.file_id, b.id
ON CONFLICT (file_id, tag_id) DO UPDATE SET state = 'confirmed', producers = EXCLUDED.producers, updated_at = EXCLUDED.updated_at
WHERE file_tags.state <> 'confirmed';

--bun:split

-- The word names this tag alone.
DELETE FROM aliases WHERE text = 'nsfw';

--bun:split

-- An undo kept from before that made, renamed or deleted the tag would
-- take it from the app.
DELETE FROM undo_steps WHERE id IN (
    SELECT r.step_id FROM undo_rows AS r JOIN tags AS t ON t.id = json_extract(r.key, '$.id')
    WHERE r.tbl = 'tags' AND t.builtin <> ''
);
