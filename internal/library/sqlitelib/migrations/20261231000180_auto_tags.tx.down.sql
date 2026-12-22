-- Undoes the rules that put tags on. The tags they put on go back to the
-- merge as suggestions: a build without the rules would read them as the
-- owner's answers.
DROP TRIGGER classifier_example_on;

--bun:split

DROP TRIGGER classifier_example_changed;

--bun:split

DROP TRIGGER classifier_example_off;

--bun:split

UPDATE file_tags SET state = 'suggested'
WHERE state = 'confirmed' AND instr(producers, '"auto_tag"') > 0 AND instr(producers, '"manual"') = 0;

--bun:split

CREATE TRIGGER classifier_example_on AFTER INSERT ON file_tags
WHEN NEW.state IN ('confirmed', 'rejected') BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_example_changed AFTER UPDATE ON file_tags
WHEN (OLD.state IN ('confirmed', 'rejected') OR NEW.state IN ('confirmed', 'rejected'))
    AND (OLD.state IS NOT NEW.state OR OLD.tag_id IS NOT NEW.tag_id OR OLD.file_id IS NOT NEW.file_id) BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id IN (OLD.tag_id, NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_example_off AFTER DELETE ON file_tags
WHEN OLD.state IN ('confirmed', 'rejected') BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = OLD.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split

DROP TABLE auto_tagged;

--bun:split

DROP TABLE auto_rules;
