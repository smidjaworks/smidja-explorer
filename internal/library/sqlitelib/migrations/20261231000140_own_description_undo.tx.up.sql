-- The owner's own descriptions (evidence of kind owner_caption) are logged
-- for undo as the other tracked tables are (ADR 0046 section 3): an import
-- writes them in its step, so undoing it takes them back. The other rows of
-- evidence are the models' and the sources', which no step logs.
CREATE TRIGGER undo_evidence_new AFTER INSERT ON evidence
WHEN NEW.producer = 'manual' AND NEW.kind = 'owner_caption' AND EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'evidence', json_object('id', NEW.id, 'file_id', NEW.file_id), NULL, json_object('id', NEW.id, 'file_id', NEW.file_id, 'view_kind', NEW.view_kind, 'view_index', NEW.view_index, 'view_time_ms', NEW.view_time_ms, 'producer', NEW.producer, 'model', NEW.model, 'kind', NEW.kind, 'source_id', NEW.source_id, 'payload', NEW.payload, 'created_at', NEW.created_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_evidence_changed AFTER UPDATE ON evidence
WHEN NEW.producer = 'manual' AND NEW.kind = 'owner_caption' AND EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'evidence', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'view_kind', OLD.view_kind, 'view_index', OLD.view_index, 'view_time_ms', OLD.view_time_ms, 'producer', OLD.producer, 'model', OLD.model, 'kind', OLD.kind, 'source_id', OLD.source_id, 'payload', OLD.payload, 'created_at', OLD.created_at), NULL FROM undo_now
    WHERE json_object('id', OLD.id, 'file_id', OLD.file_id) IS NOT json_object('id', NEW.id, 'file_id', NEW.file_id);
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'evidence', json_object('id', NEW.id, 'file_id', NEW.file_id), CASE WHEN json_object('id', OLD.id, 'file_id', OLD.file_id) IS json_object('id', NEW.id, 'file_id', NEW.file_id) THEN json_object('id', OLD.id, 'file_id', OLD.file_id, 'view_kind', OLD.view_kind, 'view_index', OLD.view_index, 'view_time_ms', OLD.view_time_ms, 'producer', OLD.producer, 'model', OLD.model, 'kind', OLD.kind, 'source_id', OLD.source_id, 'payload', OLD.payload, 'created_at', OLD.created_at) END, json_object('id', NEW.id, 'file_id', NEW.file_id, 'view_kind', NEW.view_kind, 'view_index', NEW.view_index, 'view_time_ms', NEW.view_time_ms, 'producer', NEW.producer, 'model', NEW.model, 'kind', NEW.kind, 'source_id', NEW.source_id, 'payload', NEW.payload, 'created_at', NEW.created_at) FROM undo_now;
END;

--bun:split

CREATE TRIGGER undo_evidence_gone AFTER DELETE ON evidence
WHEN OLD.producer = 'manual' AND OLD.kind = 'owner_caption' AND EXISTS (SELECT 1 FROM undo_now) BEGIN
    INSERT INTO undo_rows (step_id, tbl, key, before, after)
    SELECT step_id, 'evidence', json_object('id', OLD.id, 'file_id', OLD.file_id), json_object('id', OLD.id, 'file_id', OLD.file_id, 'view_kind', OLD.view_kind, 'view_index', OLD.view_index, 'view_time_ms', OLD.view_time_ms, 'producer', OLD.producer, 'model', OLD.model, 'kind', OLD.kind, 'source_id', OLD.source_id, 'payload', OLD.payload, 'created_at', OLD.created_at), NULL FROM undo_now;
END;
