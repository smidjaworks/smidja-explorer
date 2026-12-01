package sqlitelib

import (
	"path/filepath"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// tagIdentity is the migration of ADR 0049 §11.
const tagIdentity = "20261202000010"

// oldIdentityRows are a library before tag identity: a character with a
// parent, one without, an alias, and a step of undo that made the alias.
const oldIdentityRows = `
INSERT INTO tags (id, type, name, name_key) VALUES
    (101, 'series', 'Saga', 'saga'), (102, 'series', 'Tales', 'tales'), (103, 'general', 'coat', 'coat');
INSERT INTO tags (id, type, name, name_key, parent_id) VALUES (10, 'character', 'Hero', 'hero', 101);
INSERT INTO tags (id, type, name, name_key) VALUES (11, 'character', 'Lone', 'lone');
INSERT INTO aliases (text, tag_id) VALUES ('heroic', 10);
INSERT INTO undo_steps (id, action, created_at) VALUES (1, 'tag.alias', 1);
INSERT INTO undo_rows (step_id, tbl, key, before, after) VALUES
    (1, 'aliases', '{"text":"heroic"}', NULL, '{"text":"heroic","tag_id":10}');`

// The migration moves each character's parent into character_series and
// gives the aliases their new columns; the down script gives each
// character its lowest series back and leaves the file as it was.
func TestTagIdentityMigratesUpAndDown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = dbtest.Before(t, Schema, tagIdentity).Migrate(ctx, db, path)
	must(t, err)
	exec(t, db, oldIdentityRows)

	through := dbtest.Before(t, Schema, tagIdentity+"_~") // up to tag identity; later migrations are not this test's
	ran, err := through.Migrate(ctx, db, path)
	if err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v; want the one migration", ran, err)
	}
	wantRows(t, db, "SELECT character_id || '>' || series_id FROM character_series ORDER BY 1", "10>101")
	wantRows(t, db, "SELECT count(*) FROM tags WHERE parent_id IS NOT NULL", "0")
	wantRows(t, db, "SELECT text || '|' || tag_id || '|' || origin || '|' || site || '|' || checked_at FROM aliases", "heroic|10|||0")
	wantRows(t, db, "SELECT after FROM undo_rows WHERE tbl = 'aliases'",
		`{"text":"heroic","tag_id":10,"origin":"","site":"","checked_at":0}`)
	wantRows(t, db, "SELECT count(*) FROM review_items WHERE kind_source <> ''", "0")
	wantRows(t, db, "SELECT count(*) FROM name_kinds", "0")

	exec(t, db, "INSERT INTO character_series (character_id, series_id) VALUES (10, 102), (11, 102)")
	undone, err := through.Rollback(ctx, db, path)
	if err != nil || len(undone) != 1 {
		t.Fatalf("rolled back %v, %v; want the one migration", undone, err)
	}
	wantRows(t, db, "SELECT id || '>' || parent_id FROM tags WHERE parent_id IS NOT NULL ORDER BY id", "10>101", "11>102")
	wantRows(t, db, "SELECT count(*) FROM sqlite_master WHERE name IN ('character_series', 'name_kinds')", "0")
	wantRows(t, db, "SELECT count(*) FROM pragma_table_info('aliases')", "2")
	wantRows(t, db, "SELECT after FROM undo_rows WHERE tbl = 'aliases'", `{"text":"heroic","tag_id":10}`)
	if _, err := through.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again: %v", err)
	}
}

func exec(t *testing.T, db *bun.DB, query string) {
	t.Helper()
	_, err := db.ExecContext(ctx, query)
	must(t, err)
}

// wantRows checks the one column a query gives, row by row.
func wantRows(t *testing.T, db *bun.DB, query string, want ...string) {
	t.Helper()
	var got []string
	must(t, db.NewRaw(query).Scan(ctx, &got))
	if len(got) != len(want) {
		t.Errorf("%s: %q, want %q", query, got, want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s: %q, want %q", query, got, want)
		}
	}
}

// mediumAI is the migration that seeds the medium AI-generated.
const mediumAI = "20261204000010"

// migrateMediumAI runs the migrations before mediumAI, then before, then
// mediumAI alone.
func migrateMediumAI(t *testing.T, before string) *bun.DB {
	t.Helper()
	return migrateOne(t, mediumAI, before)
}

// migrateOne runs the migrations before id with no tag due, then the
// statements before, then the migration id alone.
func migrateOne(t *testing.T, id string, before ...string) *bun.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = dbtest.Before(t, Schema, id).Migrate(ctx, db, path)
	must(t, err)
	exec(t, db, "DELETE FROM classifier_due")
	for _, q := range before {
		exec(t, db, q)
	}
	ran, err := dbtest.Before(t, Schema, id+"_~").Migrate(ctx, db, path)
	if err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v; want the one migration", ran, err)
	}
	return db
}

// An existing library gets the medium AI-generated with its phrase, due
// for the classifier; a meta tag of that name is another kind and stays.
func TestAnExistingLibraryGetsTheMediumAIGenerated(t *testing.T) {
	db := migrateMediumAI(t, "INSERT INTO tags (type, name, name_key) VALUES ('meta', 'ai-generated', 'ai-generated')")
	wantRows(t, db, "SELECT name || '|' || description FROM tags WHERE type = 'medium' AND name_key = 'ai-generated'",
		"AI-generated|an AI-generated image")
	wantRows(t, db, "SELECT t.name FROM classifier_due AS d JOIN tags AS t ON t.id = d.tag_id", "AI-generated")
	wantRows(t, db, "SELECT count(*) FROM tags WHERE name_key = 'ai-generated'", "2")
}

// A medium of that name the owner made already is kept as it is, and not
// made due.
func TestTheOwnersAIGeneratedMediumIsKept(t *testing.T) {
	db := migrateMediumAI(t, "INSERT INTO tags (type, name, name_key) VALUES ('medium', 'Ai-Generated', 'ai-generated')")
	wantRows(t, db, "SELECT name || '|' || description FROM tags WHERE type = 'medium' AND name_key = 'ai-generated'",
		"Ai-Generated|")
	wantRows(t, db, "SELECT count(*) FROM classifier_due", "0")
}

// mediaRefit is the migration that has every medium fitted again among
// the others (ADR 0047 §8).
const mediaRefit = "20261205000030"

// Every medium, the owner's too, is due once; a medium due already keeps
// its mark, and a tag of another kind is not made due.
func TestEveryMediumIsFittedAgain(t *testing.T) {
	db := migrateOne(t, mediaRefit,
		"INSERT INTO tags (type, name, name_key) VALUES ('medium', 'watercolour', 'watercolour'), ('character', 'miku', 'miku')",
		"INSERT INTO classifier_due (tag_id, seq) SELECT id, 41 FROM tags WHERE type = 'medium' AND name_key = 'photo'")
	// the seven seeded media and the owner's watercolour
	wantRows(t, db, "SELECT count(*) FROM classifier_due AS d JOIN tags AS t ON t.id = d.tag_id WHERE t.type = 'medium'", "8")
	wantRows(t, db, "SELECT count(*) FROM classifier_due AS d JOIN tags AS t ON t.id = d.tag_id WHERE t.type <> 'medium'", "0")
	wantRows(t, db, "SELECT d.seq FROM classifier_due AS d JOIN tags AS t ON t.id = d.tag_id WHERE t.type = 'medium' AND t.name_key = 'photo'", "41")
}
