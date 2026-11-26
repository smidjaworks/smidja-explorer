-- The tag manager's "Not the same" (ADR 0045 §9, board 38): two tags the
-- owner said are not duplicates, the lower ID first. A pair goes with
-- either tag when it is deleted (here, by the foreign keys) or merged (the
-- store drops the pairs of the tag kept).
CREATE TABLE tag_not_duplicates (
    tag_a       INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    tag_b       INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    answered_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (tag_a, tag_b),
    CHECK (tag_a < tag_b)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX tag_not_duplicates_b ON tag_not_duplicates (tag_b);
