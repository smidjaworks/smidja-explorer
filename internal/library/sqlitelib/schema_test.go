package sqlitelib

import (
	"testing"

	"reflib/internal/testkit"
)

// The tables of the plan's data model ("Data model", library.db), plus the
// saved views and collections of phase 3: the up scripts make each, the
// down scripts leave none (TestTheSchema).
var plannedTables = []string{
	"dirs", "files", "origins", "sources", "file_sources", "batches", "batch_files",
	"tags", "aliases", "file_tags", "review_items", "evidence", "search", "jobs",
	"sent_log", "models", "model_roles", "settings", "saved_views", "collections",
	"collection_files", "search_due", "tag_not_duplicates",
}

func TestTheSearchIndexFindsAndForgets(t *testing.T) {
	t.Parallel()
	lib := open(t)
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := lib.db.ExecContext(ctx, q, args...)
		testkit.Must(t, err)
	}
	found := func(match string) []int64 {
		t.Helper()
		var ids []int64
		testkit.Must(t, lib.db.NewRaw(`SELECT rowid FROM search WHERE search MATCH ? ORDER BY rowid`, match).Scan(ctx, &ids))
		return ids
	}
	exec(`INSERT INTO search (rowid, note, caption, tags) VALUES (7, 'hands study', 'a woman in a red café', 'cosplay')`)
	exec(`INSERT INTO search (rowid, note, tags) VALUES (9, '', 'nature')`)

	if got := found("cafe"); len(got) != 1 || got[0] != 7 {
		t.Errorf("a word without its accent found %v, want [7]", got)
	}
	if got := found("tags:nature"); len(got) != 1 || got[0] != 9 {
		t.Errorf("a search in one column found %v, want [9]", got)
	}
	exec(`DELETE FROM search WHERE rowid = 7`)
	if got := found("hands"); len(got) != 0 {
		t.Errorf("a deleted row was still found: %v", got)
	}
}
