-- The name rule the library's keys were made by (ADR 0011): fold, names
-- without regard to case as Windows compares them, or case, names as they
-- are as Linux compares them. Every library until now was made on Windows.
-- Open makes the keys again when the system's rule is the other.
CREATE TABLE name_rule (
    id   INTEGER PRIMARY KEY CHECK (id = 1),
    rule TEXT    NOT NULL CHECK (rule IN ('fold', 'case'))
) STRICT;

--bun:split

INSERT INTO name_rule (id, rule) VALUES (1, 'fold');
