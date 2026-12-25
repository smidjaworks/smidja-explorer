-- The files whose vectors in vectors.db and textvectors.db are of what they
-- were (ADR 0047 §17): listed when their evidence goes, and taken off once
-- the vectors are deleted, as no transaction spans the files.
CREATE TABLE stale_vectors (
    file_id INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE
) STRICT;
