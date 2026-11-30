-- The classifier's rules and what is due for it, the photo tagger's
-- condition scores, and the census of the taggers' names (ADR 0047 §3,
-- §8, §10). All of it is made again from what is: neither undo nor the
-- export covers it.

-- A tag's rule for one embedding model. model_id has no foreign key: a
-- rule outlives a removed model's row until it is dropped. weights are
-- float32, little endian, the model's dim long.
CREATE TABLE classifier_rules (
    tag_id    INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    model_id  TEXT    NOT NULL,
    kind      TEXT    NOT NULL, -- 'phrase', 'centroid' or 'linear'
    weights   BLOB    NOT NULL,
    bias      REAL    NOT NULL DEFAULT 0,
    calib_a   REAL    NOT NULL DEFAULT 1,
    calib_b   REAL    NOT NULL DEFAULT 0,
    positives INTEGER NOT NULL DEFAULT 0,
    negatives INTEGER NOT NULL DEFAULT 0,
    version   INTEGER NOT NULL, -- the fitting code's version
    fitted_at INTEGER NOT NULL,
    PRIMARY KEY (tag_id, model_id)
) STRICT;

--bun:split
-- The tags whose examples or description changed since their last fit. As
-- merge_due: seq goes up with each mark, so a fit clears only the mark it
-- took, and a mark made during a fit keeps the tag due.
CREATE TABLE classifier_due (
    tag_id INTEGER PRIMARY KEY REFERENCES tags (id) ON DELETE CASCADE,
    seq    INTEGER NOT NULL
) STRICT;

--bun:split
CREATE INDEX classifier_due_seq ON classifier_due (seq);

--bun:split
-- A confirm or a reject is an example: its tag is due.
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
-- An example taken away; not when its tag is being deleted.
CREATE TRIGGER classifier_example_off AFTER DELETE ON file_tags
WHEN OLD.state IN ('confirmed', 'rejected') BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = OLD.tag_id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT OLD.tag_id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = OLD.tag_id)
        AND EXISTS (SELECT 1 FROM tags WHERE id = OLD.tag_id);
END;

--bun:split
-- A description is a phrase rule (ADR 0047 §8).
CREATE TRIGGER classifier_described AFTER UPDATE OF description ON tags
WHEN OLD.description IS NOT NEW.description BEGIN
    UPDATE classifier_due SET seq = (SELECT MAX(seq) + 1 FROM classifier_due) WHERE tag_id = NEW.id;
    INSERT INTO classifier_due (tag_id, seq)
    SELECT NEW.id, (SELECT COALESCE(MAX(seq), 0) + 1 FROM classifier_due)
    WHERE NOT EXISTS (SELECT 1 FROM classifier_due WHERE tag_id = NEW.id);
END;

--bun:split
-- The classifier's score of a file for a tag a role's condition names,
-- high or low: no row is "not scored yet" (ADR 0047 §3).
CREATE TABLE condition_scores (
    file_id  INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    model_id TEXT    NOT NULL, -- the embedding model
    score    REAL    NOT NULL,
    PRIMARY KEY (file_id, tag_id, model_id)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX condition_scores_tag ON condition_scores (tag_id, model_id);

--bun:split
-- How many files the taggers give a name's key at 0.5 or more: the 20-file
-- gate of new names, counted by the census (ADR 0047 §3).
CREATE TABLE name_census (
    key        TEXT    PRIMARY KEY, -- tagkey.Alias of the name
    files      INTEGER NOT NULL,
    counted_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;
