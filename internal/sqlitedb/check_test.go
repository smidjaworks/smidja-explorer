package sqlitedb_test

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
)

func TestQuickCheckPassesAWholeFileAndNothingElse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	whole := filepath.Join(dir, "whole.db")
	db, err := sqlitedb.Open(ctx, whole, schema(true, false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO one (id) VALUES (1), (2)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err := sqlitedb.QuickCheck(ctx, whole); err != nil {
		t.Errorf("a whole file: %v", err)
	}

	junk := filepath.Join(dir, "junk.db")
	if err := os.WriteFile(junk, []byte("this is not a database, only some text of some length"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := sqlitedb.QuickCheck(ctx, junk); err == nil {
		t.Error("a file that is not a database passed")
	}

	gone := filepath.Join(dir, "gone.db")
	if err := sqlitedb.QuickCheck(ctx, gone); err == nil {
		t.Error("a missing file passed")
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Errorf("checking a missing file made it: %v", err)
	}
}
