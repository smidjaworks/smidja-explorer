package sqlitelib

import (
	"path/filepath"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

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

// exec runs statements on the file.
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
