-- The tags' vectors (ADR 0036, board 111): a text model's vector of each
-- tag's passage (its name, other names and description), at half precision
-- as the vectors are, with the passage's hash so a changed one is read
-- again. Only textvectors.db fills it; in vectors.db it stays empty. It is
-- made again from library.db, so it is never backed up.

CREATE TABLE tag_vectors (
    model_id TEXT    NOT NULL,
    tag_id   INTEGER NOT NULL,
    hash     INTEGER NOT NULL,
    vector   BLOB    NOT NULL,
    PRIMARY KEY (model_id, tag_id)
) STRICT;
