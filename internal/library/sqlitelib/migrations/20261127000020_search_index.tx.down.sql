-- Undoes the search index: the triggers, the marks, and the table with its
-- columns, which goes back to the empty one of the second schema.
DROP TRIGGER IF EXISTS search_source_changed;

--bun:split
DROP TRIGGER IF EXISTS search_source_unlinked;

--bun:split
DROP TRIGGER IF EXISTS search_source_moved;

--bun:split
DROP TRIGGER IF EXISTS search_source_linked;

--bun:split
DROP TRIGGER IF EXISTS search_evidence_gone;

--bun:split
DROP TRIGGER IF EXISTS search_evidence_changed;

--bun:split
DROP TRIGGER IF EXISTS search_evidence_new;

--bun:split
DROP TRIGGER IF EXISTS search_alias_gone;

--bun:split
DROP TRIGGER IF EXISTS search_alias_changed;

--bun:split
DROP TRIGGER IF EXISTS search_alias_new;

--bun:split
DROP TRIGGER IF EXISTS search_tag_renamed;

--bun:split
DROP TRIGGER IF EXISTS search_tag_off;

--bun:split
DROP TRIGGER IF EXISTS search_tag_changed;

--bun:split
DROP TRIGGER IF EXISTS search_tag_on;

--bun:split
DROP TRIGGER IF EXISTS search_file_gone;

--bun:split
DROP TRIGGER IF EXISTS search_file_changed;

--bun:split
DROP TRIGGER IF EXISTS search_file_new;

--bun:split
DROP TABLE IF EXISTS search_due;

--bun:split
DROP TABLE IF EXISTS search;

--bun:split
CREATE VIRTUAL TABLE search USING fts5 (
    note,
    caption,
    source,
    tags,
    content = '',
    contentless_delete = 1,
    tokenize = 'unicode61 remove_diacritics 2'
);
