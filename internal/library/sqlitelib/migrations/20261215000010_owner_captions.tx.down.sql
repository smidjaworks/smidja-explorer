DROP INDEX evidence_described;

--bun:split
DELETE FROM evidence WHERE producer = 'manual' AND kind = 'owner_caption';

--bun:split
DROP TRIGGER search_evidence_new;

--bun:split
DROP TRIGGER search_evidence_changed;

--bun:split
DROP TRIGGER search_evidence_gone;

--bun:split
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
