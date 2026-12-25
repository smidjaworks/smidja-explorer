package sqlitelib

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"
)

// extensionSource is the migration of the market source an extension was
// installed from (ADR 0076).
const extensionSource = "20261231000080"

// A row from before keeps its columns and has no source; the down script
// takes the column away and keeps the row; up again works.
func TestExtensionSourceMigratesUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: extensionSource,
		row:     `INSERT INTO extensions (id, form, manifest, signer, added_at) VALUES ('dead-links', 'archive', '{}', 'ed25519:k', 1);`,
		after:   "SELECT id || '|' || signer || '|' || market_source FROM extensions",
		want:    "dead-links|ed25519:k|",
		before:  "SELECT id || '|' || signer FROM extensions",
		was:     "dead-links|ed25519:k",
	})
}

// columnMigration is a migration adding one column: the row written before
// it, and what a query reads after it ran and after it was rolled back, the
// rows joined by ";".
type columnMigration struct {
	version, row, after, want, before, was string
}

// migratesUpAndDown runs one migration over a row from before, rolls it back
// and runs it again.
func migratesUpAndDown(t *testing.T, m columnMigration) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	testkit.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = dbtest.Before(t, Schema, m.version).Migrate(ctx, db, path)
	testkit.Must(t, err)
	exec(t, db, m.row)

	through := dbtest.Before(t, Schema, m.version+"_~")
	ran, err := through.Migrate(ctx, db, path)
	if err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v; want the one migration", ran, err)
	}
	wantRows(t, db, m.after, strings.Split(m.want, ";")...)

	undone, err := through.Rollback(ctx, db, path)
	if err != nil || len(undone) != 1 {
		t.Fatalf("rolled back %v, %v; want the one migration", undone, err)
	}
	wantRows(t, db, m.before, strings.Split(m.was, ";")...)
	if _, err := through.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again: %v", err)
	}
}

// exec runs statements on the file.
func exec(t *testing.T, db *bun.DB, query string) {
	t.Helper()
	_, err := db.ExecContext(ctx, query)
	testkit.Must(t, err)
}

// wantRows checks the one column a query gives, row by row.
func wantRows(t *testing.T, db *bun.DB, query string, want ...string) {
	t.Helper()
	var got []string
	testkit.Must(t, db.NewRaw(query).Scan(ctx, &got))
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

// extensionLevel is the migration of the level a market source gave the
// version installed (ADR 0076).
const extensionLevel = "20261231000090"

// A row from before has no level; down takes the column away; up again
// works.
func TestExtensionLevelMigratesUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: extensionLevel,
		row:     `INSERT INTO extensions (id, form, manifest, market_source, added_at) VALUES ('dead-links', 'archive', '{}', 'static', 1);`,
		after:   "SELECT id || '|' || market_source || '|' || market_level FROM extensions",
		want:    "dead-links|static|",
		before:  "SELECT id || '|' || market_source FROM extensions",
		was:     "dead-links|static",
	})
}

// extensionTakenOver is the migration of whether an extension's source
// took over its updates (ADR 0076).
const extensionTakenOver = "20261231000120"

// A row from before was not taken over; down takes the column away; up
// again works.
func TestExtensionTakenOverMigratesUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: extensionTakenOver,
		row:     `INSERT INTO extensions (id, form, manifest, market_source, added_at) VALUES ('dead-links', 'archive', '{}', 'static', 1);`,
		after:   "SELECT id || '|' || market_source || '|' || market_taken_over FROM extensions",
		want:    "dead-links|static|0",
		before:  "SELECT id || '|' || market_source FROM extensions",
		was:     "dead-links|static",
	})
}

// extensionPrevious is the migration of what is remembered of the version
// kept for Go back (ADR 0072).
const extensionPrevious = "20261231000270"

// A row from before remembers no version; down takes the columns away; up
// again works.
func TestExtensionPreviousMigratesUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: extensionPrevious,
		row:     `INSERT INTO extensions (id, form, manifest, path, added_at) VALUES ('dead-links', 'archive', '{}', 'C:\x', 1);`,
		after:   "SELECT path || '|' || previous_path || '|' || previous_manifest_sha256 || '|' || previous_program_sha256 FROM extensions",
		want:    `C:\x|||`,
		before:  "SELECT id || '|' || path FROM extensions",
		was:     `dead-links|C:\x`,
	})
}
