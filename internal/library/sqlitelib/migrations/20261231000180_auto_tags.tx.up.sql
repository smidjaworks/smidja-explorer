-- The owner's rules that put a tag on by the classifier's score (ADR 0085),
-- and the files each tagged, by the run's time: a file is tagged by a rule
-- once, so what the owner took back is not put on again.
CREATE TABLE auto_rules (
    tag_id  INTEGER PRIMARY KEY REFERENCES tags (id) ON DELETE CASCADE,
    percent INTEGER NOT NULL CHECK (percent BETWEEN 50 AND 99),
    active  INTEGER NOT NULL CHECK (active IN (0, 1))
) STRICT;

--bun:split

CREATE TABLE auto_tagged (
    tag_id  INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    file_id INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    run     INTEGER NOT NULL,
    PRIMARY KEY (tag_id, file_id)
) STRICT, WITHOUT ROWID;

--bun:split

CREATE INDEX auto_tagged_file ON auto_tagged (file_id);

--bun:split

CREATE INDEX auto_tagged_run ON auto_tagged (tag_id, run);

--bun:split

-- A tag a rule put on is no example: it marks the tag's fit due only once
-- the owner answers for it (ProducerManual joins the producers).
DROP TRIGGER classifier_example_on;

--bun:split

DROP TRIGGER classifier_example_changed;

--bun:split

DROP TRIGGER classifier_example_off;

--bun:split

CREATE TRIGGER classifier_example_on AFTER INSERT ON file_tags
WHEN (NEW.state = 'rejected' OR (NEW.state = 'confirmed'
    AND (instr(NEW.producers, '"auto_tag"') = 0 OR instr(NEW.producers, '"manual"') > 0))) BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.tag_id);
END;

--bun:split

CREATE TRIGGER classifier_example_changed AFTER UPDATE ON file_tags
WHEN ((OLD.state = 'rejected' OR (OLD.state = 'confirmed'
    AND (instr(OLD.producers, '"auto_tag"') = 0 OR instr(OLD.producers, '"manual"') > 0)))
    OR (NEW.state = 'rejected' OR (NEW.state = 'confirmed'
    AND (instr(NEW.producers, '"auto_tag"') = 0 OR instr(NEW.producers, '"manual"') > 0))))
    AND (OLD.state IS NOT NEW.state OR (OLD.state = 'rejected' OR (OLD.state = 'confirmed'
    AND (instr(OLD.producers, '"auto_tag"') = 0 OR instr(OLD.producers, '"manual"') > 0))) <> (NEW.state = 'rejected' OR (NEW.state = 'confirmed'
    AND (instr(NEW.producers, '"auto_tag"') = 0 OR instr(NEW.producers, '"manual"') > 0))) OR OLD.tag_id IS NOT NEW.tag_id OR OLD.file_id IS NOT NEW.file_id) BEGIN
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
WHEN (OLD.state = 'rejected' OR (OLD.state = 'confirmed'
    AND (instr(OLD.producers, '"auto_tag"') = 0 OR instr(OLD.producers, '"manual"') > 0))) BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = OLD.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;
