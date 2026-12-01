-- What each import from a folder did (ADR 0052): its FolderImportResult as
-- JSON, kept with the step of undo the import made and removed with it.
-- created_at is Unix nanoseconds.
CREATE TABLE import_results (
    step_id    INTEGER PRIMARY KEY REFERENCES undo_steps (id) ON DELETE CASCADE,
    json       TEXT    NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;
