package sqlitelib

import (
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// extensionTables is the migration of the extensions and what they found
// (docs/design/extensions.md §14).
const extensionTables = "20261231000070"

// The migration makes both tables on a library that has files, a result
// goes with its file, and the down script takes both away; up again
// works.
func TestExtensionsMigrateUpAndDown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = dbtest.Before(t, Schema, extensionTables).Migrate(ctx, db, path)
	must(t, err)
	exec(t, db, `
INSERT INTO dirs (id, name, path, path_key) VALUES (1, 'a', 'C:\Lib\a', 'c:\lib\a');
INSERT INTO files (id, dir_id, name, name_key, kind, size, created_at, modified_at) VALUES
    (7, 1, 'x.png', 'x.png', 'image', 30, 1, 1), (8, 1, 'y.png', 'y.png', 'image', 30, 1, 1);`)

	through := dbtest.Before(t, Schema, extensionTables+"_~")
	ran, err := through.Migrate(ctx, db, path)
	if err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v; want the one migration", ran, err)
	}
	exec(t, db, `
INSERT INTO extensions (id, form, manifest, added_at) VALUES ('dead-links', 'folder', '{}', 1);
INSERT INTO extension_results (file_id, extension_id, hook, payload, at) VALUES
    (7, 'dead-links', 'source.find', '{}', 1), (8, 'dead-links', 'source.find', '{}', 1);
DELETE FROM files WHERE id = 8;`)
	wantRows(t, db, "SELECT id || '|' || granted || '|' || scope || '|' || enabled FROM extensions", "dead-links|[]|{}|0")
	wantRows(t, db, "SELECT file_id FROM extension_results", "7")

	undone, err := through.Rollback(ctx, db, path)
	if err != nil || len(undone) != 1 {
		t.Fatalf("rolled back %v, %v; want the one migration", undone, err)
	}
	wantRows(t, db, "SELECT count(*) FROM sqlite_master WHERE name IN ('extensions', 'extension_results')", "0")
	if _, err := through.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again: %v", err)
	}
}

// extensionSource is the migration of the market source an extension was
// installed from (ADR 0076).
const extensionSource = "20261231000080"

// A row from before keeps its columns and has no source; the down script
// takes the column away and keeps the row; up again works.
func TestExtensionSourceMigratesUpAndDown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = dbtest.Before(t, Schema, extensionSource).Migrate(ctx, db, path)
	must(t, err)
	exec(t, db, `INSERT INTO extensions (id, form, manifest, signer, added_at) VALUES ('dead-links', 'archive', '{}', 'ed25519:k', 1);`)

	through := dbtest.Before(t, Schema, extensionSource+"_~")
	ran, err := through.Migrate(ctx, db, path)
	if err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v; want the one migration", ran, err)
	}
	wantRows(t, db, "SELECT id || '|' || signer || '|' || market_source FROM extensions", "dead-links|ed25519:k|")

	undone, err := through.Rollback(ctx, db, path)
	if err != nil || len(undone) != 1 {
		t.Fatalf("rolled back %v, %v; want the one migration", undone, err)
	}
	wantRows(t, db, "SELECT id || '|' || signer FROM extensions", "dead-links|ed25519:k")
	if _, err := through.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again: %v", err)
	}
}
