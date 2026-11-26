-- Full-text search (ADR 0045). The index is made again with its columns; it
-- held nothing. It stays contentless: the text stays in files, tags,
-- aliases, evidence and sources, and the indexer writes each library file's
-- row from there. The rowid is the file's ID.
DROP TABLE search;

--bun:split
CREATE VIRTUAL TABLE search USING fts5 (
    name,
    note,
    tags,
    source,
    meta,
    sidecar,
    caption,
    content = '',
    contentless_delete = 1,
    tokenize = 'unicode61 remove_diacritics 2'
);

--bun:split
-- The files whose row is to be written again, or to go. seq says when a
-- file was marked: a mark made while the indexer wrote the row keeps the
-- file due. No foreign key: a trigger on a table that a file's delete
-- cascades to may mark the file while it goes; the indexer drops a mark of
-- a file that no longer exists.
CREATE TABLE search_due (
    seq     INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL UNIQUE
) STRICT;

--bun:split
-- Every file is due once: the indexer writes the library's rows and drops
-- the marks of the others.
INSERT INTO search_due (file_id) SELECT id FROM files ORDER BY id;

--bun:split
-- The triggers mark a file due in the transaction that changes its indexed
-- text. A mark is taken off and made again, so its seq is new whatever
-- conflict clause the statement that fired it has.
CREATE TRIGGER search_file_new AFTER INSERT ON files BEGIN
    DELETE FROM search_due WHERE file_id = NEW.id;
    INSERT INTO search_due (file_id) VALUES (NEW.id);
END;

--bun:split
-- A new name, a new note, or a new folder, which may be in the library or not.
CREATE TRIGGER search_file_changed AFTER UPDATE OF name, note, dir_id ON files
WHEN OLD.name IS NOT NEW.name OR OLD.note IS NOT NEW.note OR OLD.dir_id IS NOT NEW.dir_id BEGIN
    DELETE FROM search_due WHERE file_id = NEW.id;
    INSERT INTO search_due (file_id) VALUES (NEW.id);
END;

--bun:split
-- A purge deletes the row with the file.
CREATE TRIGGER search_file_gone AFTER DELETE ON files BEGIN
    DELETE FROM search WHERE rowid = OLD.id;
    DELETE FROM search_due WHERE file_id = OLD.id;
END;

--bun:split
CREATE TRIGGER search_tag_on AFTER INSERT ON file_tags WHEN NEW.state = 'confirmed' BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split
CREATE TRIGGER search_tag_changed AFTER UPDATE ON file_tags
WHEN (OLD.state = 'confirmed' OR NEW.state = 'confirmed')
    AND (OLD.state IS NOT NEW.state OR OLD.tag_id IS NOT NEW.tag_id OR OLD.file_id IS NOT NEW.file_id) BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split
CREATE TRIGGER search_tag_off AFTER DELETE ON file_tags WHEN OLD.state = 'confirmed' BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split
-- A tag's new name: every file it is confirmed on.
CREATE TRIGGER search_tag_renamed AFTER UPDATE OF name ON tags WHEN OLD.name IS NOT NEW.name BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_tags WHERE tag_id = NEW.id AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT file_id FROM file_tags WHERE tag_id = NEW.id AND state = 'confirmed';
END;

--bun:split
CREATE TRIGGER search_alias_new AFTER INSERT ON aliases BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_tags WHERE tag_id = NEW.tag_id AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT file_id FROM file_tags WHERE tag_id = NEW.tag_id AND state = 'confirmed';
END;

--bun:split
CREATE TRIGGER search_alias_changed AFTER UPDATE ON aliases BEGIN
    DELETE FROM search_due WHERE file_id IN
        (SELECT file_id FROM file_tags WHERE tag_id IN (OLD.tag_id, NEW.tag_id) AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT DISTINCT file_id FROM file_tags
        WHERE tag_id IN (OLD.tag_id, NEW.tag_id) AND state = 'confirmed';
END;

--bun:split
CREATE TRIGGER search_alias_gone AFTER DELETE ON aliases BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_tags WHERE tag_id = OLD.tag_id AND state = 'confirmed');
    INSERT INTO search_due (file_id) SELECT file_id FROM file_tags WHERE tag_id = OLD.tag_id AND state = 'confirmed';
END;

--bun:split
-- The evidence the index reads: the sidecar files, the probe's metadata,
-- the captioner (phase 5).
CREATE TRIGGER search_evidence_new AFTER INSERT ON evidence
WHEN NEW.producer IN ('sidecar', 'embedded_metadata', 'captioner') BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split
CREATE TRIGGER search_evidence_changed AFTER UPDATE ON evidence
WHEN NEW.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR OLD.producer IN ('sidecar', 'embedded_metadata', 'captioner') BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split
CREATE TRIGGER search_evidence_gone AFTER DELETE ON evidence
WHEN OLD.producer IN ('sidecar', 'embedded_metadata', 'captioner') BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split
CREATE TRIGGER search_source_linked AFTER INSERT ON file_sources BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split
CREATE TRIGGER search_source_moved AFTER UPDATE ON file_sources BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split
CREATE TRIGGER search_source_unlinked AFTER DELETE ON file_sources BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split
-- A post's new text: every file linked to it.
CREATE TRIGGER search_source_changed AFTER UPDATE ON sources BEGIN
    DELETE FROM search_due WHERE file_id IN (SELECT file_id FROM file_sources WHERE source_id = NEW.id);
    INSERT INTO search_due (file_id) SELECT file_id FROM file_sources WHERE source_id = NEW.id;
END;
