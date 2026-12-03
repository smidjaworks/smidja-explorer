-- The owner's own description of a picture (board 96): evidence of the
-- owner (producer manual, kind owner_caption), which the search index
-- reads into its caption column in place of the models'. The triggers of
-- the evidence the index reads take it in; the descriptions' list reads
-- the descriptions by kind and producer, newest first.
DROP TRIGGER search_evidence_new;

--bun:split
DROP TRIGGER search_evidence_changed;

--bun:split
DROP TRIGGER search_evidence_gone;

--bun:split
CREATE TRIGGER search_evidence_new AFTER INSERT ON evidence
WHEN NEW.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR (NEW.producer = 'manual' AND NEW.kind = 'owner_caption') BEGIN
    DELETE FROM search_due WHERE file_id = NEW.file_id;
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
END;

--bun:split
CREATE TRIGGER search_evidence_changed AFTER UPDATE ON evidence
WHEN NEW.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR OLD.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR (NEW.producer = 'manual' AND NEW.kind = 'owner_caption')
    OR (OLD.producer = 'manual' AND OLD.kind = 'owner_caption') BEGIN
    DELETE FROM search_due WHERE file_id IN (OLD.file_id, NEW.file_id);
    INSERT INTO search_due (file_id) VALUES (NEW.file_id);
    INSERT INTO search_due (file_id) SELECT OLD.file_id WHERE OLD.file_id IS NOT NEW.file_id;
END;

--bun:split
CREATE TRIGGER search_evidence_gone AFTER DELETE ON evidence
WHEN OLD.producer IN ('sidecar', 'embedded_metadata', 'captioner')
    OR (OLD.producer = 'manual' AND OLD.kind = 'owner_caption') BEGIN
    DELETE FROM search_due WHERE file_id = OLD.file_id;
    INSERT INTO search_due (file_id) VALUES (OLD.file_id);
END;

--bun:split
CREATE INDEX evidence_described ON evidence (kind, producer, created_at);
