package sqlitedb_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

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
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path, "half updated")
	write(t, path+"-wal", "log")
	older := sqlitedb.BackupName(path, time.Date(2026, 11, 25, 7, 12, 0, 0, time.UTC))
	newest := sqlitedb.BackupName(path, time.Date(2026, 11, 26, 7, 12, 0, 0, time.UTC))
	write(t, path+".before-migration.bak", "legacy")
	write(t, older, "older")
	write(t, newest, "before")

	aside, err := sqlitedb.PutCopyBack(path, newest)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "before" {
		t.Errorf("the file holds %q, want the copy", got)
	}
	if got := read(t, aside); got != "half updated" {
		t.Errorf("the failed file holds %q", got)
	}
	if got := read(t, aside+"-wal"); got != "log" {
		t.Errorf("its log holds %q", got)
	}
	if got := read(t, newest); got != "before" {
		t.Errorf("the copy holds %q", got)
	}
	if got := read(t, older); got != "older" {
		t.Errorf("an older copy holds %q", got)
	}
}

func TestPutCopyBackChangesNothingWithoutACopy(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path, "half updated")
	if _, err := sqlitedb.PutCopyBack(path, sqlitedb.BackupName(path, time.Now())); err == nil {
		t.Fatal("no error without a copy")
	}
	if got := read(t, path); got != "half updated" {
		t.Errorf("the file holds %q", got)
	}
}

func TestStateMakesNoTableOfMigrations(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlitedb.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE other (x INTEGER)"); err != nil {
		t.Fatal(err)
	}
	st, err := schema(true, true).State(ctx, path)
	if err != nil || st.Applied != 0 || st.Pending != 2 {
		t.Fatalf("state %+v, %v", st, err)
	}
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE name LIKE 'bun_%'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("reading the state made %d tables", n)
	}
}

func TestTwoFailedUpdatesInARowKeepBothFailedFiles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	backup := sqlitedb.BackupName(path, time.Date(2026, 11, 26, 7, 12, 0, 0, time.UTC))
	write(t, backup, "before")
	var asides []string
	for _, half := range []string{"first try", "second try"} {
		write(t, path, half)
		aside, err := sqlitedb.PutCopyBack(path, backup)
		if err != nil {
			t.Fatal(err)
		}
		asides = append(asides, aside)
	}
	if asides[0] == asides[1] {
		t.Fatalf("both failed files were set aside as %s", asides[0])
	}
	if got := read(t, asides[0]); got != "first try" {
		t.Errorf("the first failed file holds %q", got)
	}
	if got := read(t, asides[1]); got != "second try" {
		t.Errorf("the second failed file holds %q", got)
	}
	if got := read(t, path); got != "before" {
		t.Errorf("the file holds %q, want the copy", got)
	}
}
