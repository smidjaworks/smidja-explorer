-- Duplicates (ADR 0043). What the owner answered of two files offered as
-- duplicates: 'keep_all' (copies, both kept) or 'not_same' (they only look
-- alike). A pair answered is not offered again; a group that gains a file
-- is. Rows keep their IDs when file identity gives a moved file its row
-- back, so the answers follow the file.
CREATE TABLE duplicate_answers (
    file_a      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    file_b      INTEGER NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    answer      TEXT    NOT NULL CHECK (answer IN ('keep_all', 'not_same')),
    answered_at INTEGER NOT NULL,
    PRIMARY KEY (file_a, file_b),
    CHECK (file_a < file_b)
) STRICT, WITHOUT ROWID;

--bun:split
CREATE INDEX duplicate_answers_b ON duplicate_answers (file_b);

--bun:split
-- The purge (ADR 0024) looks for rows deleted in the app long ago.
CREATE INDEX files_deleted ON files (deleted_at) WHERE deleted_at <> 0;
