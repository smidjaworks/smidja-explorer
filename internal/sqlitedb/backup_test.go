package sqlitedb_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/sqlitedb"
)

func TestBackupsAreListedOldestFirstWithTheOldNameAsTheOldest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	day := func(d int) time.Time { return time.Date(2026, 11, d, 7, 12, 0, 0, time.UTC) }
	write(t, sqlitedb.BackupName(path, day(26)), "c")
	write(t, sqlitedb.BackupName(path, day(24)), "a")
	write(t, path+".before-migration.bak", "legacy")
	write(t, filepath.Join(dir, "thumbs.db.before-migration-20261126T071200.000Z.bak"), "other file")
	write(t, filepath.Join(dir, "library.db.before-migration-garbage.bak"), "not a copy")
	write(t, sqlitedb.BackupName(path, day(25))+".tmp", "unfinished")

	got, err := sqlitedb.Backups(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{path + ".before-migration.bak", sqlitedb.BackupName(path, day(24)), sqlitedb.BackupName(path, day(26))}
	if len(got) != len(want) {
		t.Fatalf("backups %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("backup %d is %s, want %s", i, got[i], want[i])
		}
	}
	if name := filepath.Base(sqlitedb.BackupName(path, day(26))); name != "library.db.before-migration-20261126T071200.000Z.bak" {
		t.Errorf("name %s", name)
	}
}

func TestNoBackupsInAMissingFolder(t *testing.T) {
	newest, err := sqlitedb.NewestBackup(filepath.Join(t.TempDir(), "none", "library.db"))
	if err != nil || newest != "" {
		t.Errorf("newest %q, %v", newest, err)
	}
}

// Each change of the schema leaves a copy of its own; the last few are kept
// and the newest holds the state just before the last change.
func TestEachChangeKeepsItsOwnCopyAndTheLastFewStay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	steps := sqlitedb.KeepBackups + 2
	for range steps {
		if _, err := schema(true, true).Rollback(ctx, db, path); err != nil {
			t.Fatal(err)
		}
		if _, err := schema(true, true).Migrate(ctx, db, path); err != nil {
			t.Fatal(err)
		}
	}
	got, err := sqlitedb.Backups(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != sqlitedb.KeepBackups {
		t.Fatalf("%d copies kept after %d changes, want %d: %v", len(got), 2*steps, sqlitedb.KeepBackups, got)
	}
	for _, b := range got {
		if _, err := os.Stat(b + ".tmp"); err == nil {
			t.Errorf("a temporary copy was left: %s", b)
		}
	}
}
