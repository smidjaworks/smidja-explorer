package sqlitedb_test

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPutCopyBackSetsTheFailedFileAsideAndKeepsTheCopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path, "half updated")
	write(t, path+"-wal", "log")
	write(t, path+sqlitedb.BackupSuffix, "before")

	if err := sqlitedb.PutCopyBack(path); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "before" {
		t.Errorf("the file holds %q, want the copy", got)
	}
	if got := read(t, path+sqlitedb.FailedSuffix); got != "half updated" {
		t.Errorf("the failed file holds %q", got)
	}
	if got := read(t, path+sqlitedb.FailedSuffix+"-wal"); got != "log" {
		t.Errorf("its log holds %q", got)
	}
	if got := read(t, path+sqlitedb.BackupSuffix); got != "before" {
		t.Errorf("the copy holds %q", got)
	}
}

func TestPutCopyBackChangesNothingWithoutACopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path, "half updated")
	if err := sqlitedb.PutCopyBack(path); err == nil {
		t.Fatal("no error without a copy")
	}
	if got := read(t, path); got != "half updated" {
		t.Errorf("the file holds %q", got)
	}
}
