package sqlitedb_test

import (
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// runSQL runs statements on a new file at path.
func runSQL(t *testing.T, path string, statements ...string) {
	t.Helper()
	db, err := sqlitedb.Connect(path)
	dbtest.Must(t, err)
	defer db.Close()
	for _, q := range statements {
		_, err := db.ExecContext(ctx, q)
		dbtest.Must(t, err)
	}
}

// The highest file ID any table of a file keys rows by is found, and a
// restored file's sequence is raised past it, so the next file it adds
// gets a new ID (review 2026-12-04, A5).
func TestARestoredFileHandsOutNoIDTheFilesBesideItUse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	vectors := filepath.Join(dir, "vectors.db")
	runSQL(t, vectors, "CREATE TABLE vectors (file_id INTEGER)", "CREATE TABLE neighbours (file_id INTEGER)",
		"CREATE TABLE tags (tag_id INTEGER)", "INSERT INTO vectors VALUES (7)", "INSERT INTO neighbours VALUES (12)")
	high, err := sqlitedb.HighestIn(ctx, vectors, "file_id")
	dbtest.Must(t, err)
	if high != 12 {
		t.Fatalf("highest %d, want 12", high)
	}
	lib := filepath.Join(dir, "library.db")
	runSQL(t, lib, "CREATE TABLE files (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT)", "INSERT INTO files (name) VALUES ('a')")
	raised, err := sqlitedb.RaiseSequence(ctx, lib, "files", high)
	dbtest.Must(t, err)
	if !raised {
		t.Fatal("not raised")
	}
	runSQL(t, lib, "INSERT INTO files (name) VALUES ('b')")
	db, err := sqlitedb.ConnectReadOnly(lib)
	dbtest.Must(t, err)
	defer db.Close()
	var id int64
	dbtest.Must(t, db.QueryRowContext(ctx, "SELECT id FROM files WHERE name = 'b'").Scan(&id))
	if id != 13 {
		t.Errorf("the next file got %d, want 13", id)
	}
	if again, err := sqlitedb.RaiseSequence(ctx, lib, "files", 5); err != nil || again {
		t.Errorf("a lower floor raised it: %v, %v", again, err)
	}
	if none, err := sqlitedb.HighestIn(ctx, filepath.Join(dir, "none.db"), "file_id"); err != nil || none != 0 {
		t.Errorf("no file: %d, %v", none, err)
	}
}
