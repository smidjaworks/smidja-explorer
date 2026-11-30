-- Undo and redo (ADR 0046 §3). One row per action of the owner's; state is
-- 'open' until a change is written with it, then 'done', 'undone' or
-- 'blocked'. The id is the order. undoable 0 with reason records an action
-- that cannot be undone. Times are Unix nanoseconds.
CREATE TABLE undo_steps (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    action     TEXT    NOT NULL,
    args       TEXT    NOT NULL DEFAULT '{}', -- JSON: the names and counts the label needs
    state      TEXT    NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'done', 'undone', 'blocked')),
    undoable   INTEGER NOT NULL DEFAULT 1,
    reason     TEXT    NOT NULL DEFAULT '',
    files      INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    undone_at  INTEGER NOT NULL DEFAULT 0
) STRICT;

--bun:split
CREATE INDEX undo_steps_created ON undo_steps (created_at);

--bun:split
-- What one step changed, one row per row of a table it wrote, in the order
-- written (ord): the row's key, and its columns before and after as JSON,
-- NULL for no row. tbl 'path' is a file or folder a file operation changed
-- on disk, which the app undoes.
CREATE TABLE undo_rows (
    ord     INTEGER PRIMARY KEY,
    step_id INTEGER NOT NULL REFERENCES undo_steps (id) ON DELETE CASCADE,
    tbl     TEXT    NOT NULL,
    key     TEXT    NOT NULL,
    before  TEXT,
    after   TEXT
) STRICT;

--bun:split
CREATE INDEX undo_rows_step ON undo_rows (step_id, tbl, key);

--bun:split
-- The step being written: one row, only inside the transaction of a change
-- that is a step. The triggers below write undo_rows while it is there, so
-- every row a step changes is logged, the ones a foreign key removes too.
CREATE TABLE undo_now (
    step_id INTEGER NOT NULL
) STRICT;

--bun:split
CREATE TRIGGER undo_file_tags_new AFTER INSERT ON file_tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id), NULL, json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'state', NEW.state, 'confidence', NEW.confidence, 'producers', NEW.producers, 'updated_at', NEW.updated_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_file_tags_changed AFTER UPDATE ON file_tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id), json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'state', OLD.state, 'confidence', OLD.confidence, 'producers', OLD.producers, 'updated_at', OLD.updated_at), NULL FROM undo_now
    WHERE json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id) IS NOT json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id), CASE WHEN json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id) IS json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id) THEN json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'state', OLD.state, 'confidence', OLD.confidence, 'producers', OLD.producers, 'updated_at', OLD.updated_at) END, json_object('file_id', NEW.file_id, 'tag_id', NEW.tag_id, 'state', NEW.state, 'confidence', NEW.confidence, 'producers', NEW.producers, 'updated_at', NEW.updated_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_file_tags_gone AFTER DELETE ON file_tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'file_tags', json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id), json_object('file_id', OLD.file_id, 'tag_id', OLD.tag_id, 'state', OLD.state, 'confidence', OLD.confidence, 'producers', OLD.producers, 'updated_at', OLD.updated_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_new AFTER INSERT ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_changed AFTER UPDATE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description) END, json_object('id', NEW.id, 'type', NEW.type, 'name', NEW.name, 'name_key', NEW.name_key, 'parent_id', NEW.parent_id, 'description', NEW.description) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tags_gone AFTER DELETE ON tags WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tags', json_object('id', OLD.id), json_object('id', OLD.id, 'type', OLD.type, 'name', OLD.name, 'name_key', OLD.name_key, 'parent_id', OLD.parent_id, 'description', OLD.description), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_new AFTER INSERT ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), NULL, json_object('text', NEW.text, 'tag_id', NEW.tag_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_changed AFTER UPDATE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id), NULL FROM undo_now
    WHERE json_object('text', OLD.text) IS NOT json_object('text', NEW.text);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', NEW.text), CASE WHEN json_object('text', OLD.text) IS json_object('text', NEW.text) THEN json_object('text', OLD.text, 'tag_id', OLD.tag_id) END, json_object('text', NEW.text, 'tag_id', NEW.tag_id) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_aliases_gone AFTER DELETE ON aliases WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'aliases', json_object('text', OLD.text), json_object('text', OLD.text, 'tag_id', OLD.tag_id), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_ignored_names_new AFTER INSERT ON ignored_names WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', NEW.key), NULL, json_object('key', NEW.key, 'ignored', NEW.ignored, 'changed_at', NEW.changed_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_ignored_names_changed AFTER UPDATE ON ignored_names WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', OLD.key), json_object('key', OLD.key, 'ignored', OLD.ignored, 'changed_at', OLD.changed_at), NULL FROM undo_now
    WHERE json_object('key', OLD.key) IS NOT json_object('key', NEW.key);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', NEW.key), CASE WHEN json_object('key', OLD.key) IS json_object('key', NEW.key) THEN json_object('key', OLD.key, 'ignored', OLD.ignored, 'changed_at', OLD.changed_at) END, json_object('key', NEW.key, 'ignored', NEW.ignored, 'changed_at', NEW.changed_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_ignored_names_gone AFTER DELETE ON ignored_names WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'ignored_names', json_object('key', OLD.key), json_object('key', OLD.key, 'ignored', OLD.ignored, 'changed_at', OLD.changed_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_duplicate_answers_new AFTER INSERT ON duplicate_answers WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', NEW.file_a, 'file_b', NEW.file_b), NULL, json_object('file_a', NEW.file_a, 'file_b', NEW.file_b, 'answer', NEW.answer, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_duplicate_answers_changed AFTER UPDATE ON duplicate_answers WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('file_a', OLD.file_a, 'file_b', OLD.file_b, 'answer', OLD.answer, 'answered_at', OLD.answered_at), NULL FROM undo_now
    WHERE json_object('file_a', OLD.file_a, 'file_b', OLD.file_b) IS NOT json_object('file_a', NEW.file_a, 'file_b', NEW.file_b);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', NEW.file_a, 'file_b', NEW.file_b), CASE WHEN json_object('file_a', OLD.file_a, 'file_b', OLD.file_b) IS json_object('file_a', NEW.file_a, 'file_b', NEW.file_b) THEN json_object('file_a', OLD.file_a, 'file_b', OLD.file_b, 'answer', OLD.answer, 'answered_at', OLD.answered_at) END, json_object('file_a', NEW.file_a, 'file_b', NEW.file_b, 'answer', NEW.answer, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_duplicate_answers_gone AFTER DELETE ON duplicate_answers WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'duplicate_answers', json_object('file_a', OLD.file_a, 'file_b', OLD.file_b), json_object('file_a', OLD.file_a, 'file_b', OLD.file_b, 'answer', OLD.answer, 'answered_at', OLD.answered_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_not_duplicates_new AFTER INSERT ON tag_not_duplicates WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b), NULL, json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_not_duplicates_changed AFTER UPDATE ON tag_not_duplicates WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b), json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b, 'answered_at', OLD.answered_at), NULL FROM undo_now
    WHERE json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b) IS NOT json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b), CASE WHEN json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b) IS json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b) THEN json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b, 'answered_at', OLD.answered_at) END, json_object('tag_a', NEW.tag_a, 'tag_b', NEW.tag_b, 'answered_at', NEW.answered_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_tag_not_duplicates_gone AFTER DELETE ON tag_not_duplicates WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'tag_not_duplicates', json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b), json_object('tag_a', OLD.tag_a, 'tag_b', OLD.tag_b, 'answered_at', OLD.answered_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_collections_new AFTER INSERT ON collections WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'builtin', NEW.builtin, 'position', NEW.position, 'created_at', NEW.created_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_collections_changed AFTER UPDATE ON collections WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'builtin', OLD.builtin, 'position', OLD.position, 'created_at', OLD.created_at), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'builtin', OLD.builtin, 'position', OLD.position, 'created_at', OLD.created_at) END, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'builtin', NEW.builtin, 'position', NEW.position, 'created_at', NEW.created_at) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_collections_gone AFTER DELETE ON collections WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collections', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'builtin', OLD.builtin, 'position', OLD.position, 'created_at', OLD.created_at), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_collection_files_new AFTER INSERT ON collection_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id), NULL, json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id, 'added_at', NEW.added_at, 'position', NEW.position) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_collection_files_changed AFTER UPDATE ON collection_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id), json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id, 'added_at', OLD.added_at, 'position', OLD.position), NULL FROM undo_now
    WHERE json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id) IS NOT json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id), CASE WHEN json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id) IS json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id) THEN json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id, 'added_at', OLD.added_at, 'position', OLD.position) END, json_object('collection_id', NEW.collection_id, 'file_id', NEW.file_id, 'added_at', NEW.added_at, 'position', NEW.position) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_collection_files_gone AFTER DELETE ON collection_files WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'collection_files', json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id), json_object('collection_id', OLD.collection_id, 'file_id', OLD.file_id, 'added_at', OLD.added_at, 'position', OLD.position), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_saved_views_new AFTER INSERT ON saved_views WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'query', NEW.query, 'position', NEW.position, 'created_at', NEW.created_at, 'dir_id', NEW.dir_id, 'path', NEW.path) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_saved_views_changed AFTER UPDATE ON saved_views WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'query', OLD.query, 'position', OLD.position, 'created_at', OLD.created_at, 'dir_id', OLD.dir_id, 'path', OLD.path), NULL FROM undo_now
    WHERE json_object('id', OLD.id) IS NOT json_object('id', NEW.id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', NEW.id), CASE WHEN json_object('id', OLD.id) IS json_object('id', NEW.id) THEN json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'query', OLD.query, 'position', OLD.position, 'created_at', OLD.created_at, 'dir_id', OLD.dir_id, 'path', OLD.path) END, json_object('id', NEW.id, 'name', NEW.name, 'name_key', NEW.name_key, 'query', NEW.query, 'position', NEW.position, 'created_at', NEW.created_at, 'dir_id', NEW.dir_id, 'path', NEW.path) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_saved_views_gone AFTER DELETE ON saved_views WHEN EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'saved_views', json_object('id', OLD.id), json_object('id', OLD.id, 'name', OLD.name, 'name_key', OLD.name_key, 'query', OLD.query, 'position', OLD.position, 'created_at', OLD.created_at, 'dir_id', OLD.dir_id, 'path', OLD.path), NULL FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_files_note AFTER UPDATE OF note ON files
WHEN EXISTS (SELECT 1 FROM undo_now) AND OLD.note IS NOT NEW.note BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'files', json_object('id', NEW.id), json_object('note', OLD.note), json_object('note', NEW.note) FROM undo_now;
END;

--bun:split
CREATE TRIGGER undo_batches_label AFTER UPDATE OF label ON batches
WHEN EXISTS (SELECT 1 FROM undo_now) AND OLD.label IS NOT NEW.label BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'batches', json_object('id', NEW.id), json_object('label', OLD.label), json_object('label', NEW.label) FROM undo_now;
END;
