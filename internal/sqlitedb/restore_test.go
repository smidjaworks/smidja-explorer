package sqlitedb_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// A restore puts the copy in the file's place and keeps the file as it was,
// with its journal, as the one before-restore copy; the copy stays.
func TestARestoreKeepsTheFileAsItWas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	write(t, path, "now")
	write(t, path+"-wal", "journal")
	write(t, copyPath, "then")
	older := dbcopy.Name(path, dbcopy.BeforeRestore, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	write(t, older, "older")

	kept, err := sqlitedb.Restore(path, copyPath, time.Date(2026, 12, 4, 10, 15, 0, 0, time.UTC))
	dbtest.Must(t, err)
	if got := read(t, path); got != "then" {
		t.Errorf("the file holds %q", got)
	}
	if read(t, kept) != "now" || read(t, kept+"-wal") != "journal" || read(t, copyPath) != "then" {
		t.Error("the file as it was or the copy was not kept")
	}
	if _, err := os.Stat(older); !os.IsNotExist(err) {
		t.Errorf("the older before-restore copy stayed: %v", err)
	}
	if _, err := os.Stat(path + "-wal"); !os.IsNotExist(err) {
		t.Errorf("the old journal stayed beside the restored file: %v", err)
	}
	if n, err := sqlitedb.RemoveBeforeRestore(path); err != nil || n != 1 {
		t.Errorf("removed %d, %v", n, err)
	}
	if _, err := os.Stat(kept + "-wal"); !os.IsNotExist(err) {
		t.Errorf("its journal stayed: %v", err)
	}
}

// A restore cut short after the file was moved is finished at the next
// start; with the file in place nothing is done.
func TestARestoreCutShortIsFinished(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path+".restoring", "then")
	done, err := sqlitedb.FinishRestore(path)
	dbtest.Must(t, err)
	if !done || read(t, path) != "then" {
		t.Errorf("finished %v", done)
	}
	if done, err := sqlitedb.FinishRestore(path); err != nil || done {
		t.Errorf("again: %v, %v", done, err)
	}
}

// A copy that is not a database fails its check; a missing one too.
func TestACopyIsCheckedBeforeItIsUsed(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "library.db.scheduled-20261203T091200.000Z.bak")
	write(t, bad, "not a database at all, but long enough to be read as a header of one")
	if err := sqlitedb.CheckCopy(ctx, bad); err == nil {
		t.Error("a damaged copy passed")
	}
	if err := sqlitedb.CheckCopy(ctx, filepath.Join(dir, "none.bak")); err == nil {
		t.Error("a missing copy passed")
	}
}

