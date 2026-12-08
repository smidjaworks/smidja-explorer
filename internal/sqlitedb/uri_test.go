package sqlitedb

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A folder whose name holds what a URI reads as its own ('#', '%', '?' is
// no name's on Windows) still has the file opened inside it, by its name.
func TestAFileInAFolderWithAHashOrAPercentIsOpenedThere(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "art #1 %41")
	path := filepath.Join(dir, "a.db")
	db, err := Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(context.Background(), "CREATE TABLE t (x)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the file is not where it was asked for: %v", err)
	}
}
