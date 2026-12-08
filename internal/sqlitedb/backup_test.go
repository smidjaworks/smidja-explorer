package sqlitedb_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// scheduledName is the name of a scheduled copy.
func scheduledName(path string, at time.Time) string { return dbcopy.Name(path, dbcopy.Scheduled, at) }

// kindOf is the kind of a copy; "" for the legacy copy.
func kindOf(path, name string) string {
	kind, _, _ := dbcopy.Parse(path, name)
	return kind
}

func TestBackupsAreListedOldestFirstWithTheOldNameAsTheOldest(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	newest, err := sqlitedb.NewestBackup(filepath.Join(t.TempDir(), "none", "library.db"))
	if err != nil || newest != "" {
		t.Errorf("newest %q, %v", newest, err)
	}
}

// Each change of the schema leaves a copy of its own; the last few are kept
// and the newest holds the state just before the last change.
func TestEachChangeKeepsItsOwnCopyAndTheLastFewStay(t *testing.T) {
	t.Parallel()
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

// Both kinds of copy are listed together by the time in their names; the
// newest before a schema change is still the one a failed update puts back.
func TestScheduledCopiesAreListedWithTheCopiesBeforeAChange(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	day := func(d int) time.Time { return time.Date(2026, 11, d, 7, 12, 0, 0, time.UTC) }
	write(t, scheduledName(path, day(27)), "s27")
	write(t, sqlitedb.BackupName(path, day(26)), "b26")
	write(t, scheduledName(path, day(25)), "s25")
	write(t, path+".before-migration.bak", "legacy")
	write(t, filepath.Join(dir, "thumbs.db.scheduled-20261126T071200.000Z.bak"), "other file")

	got, err := sqlitedb.Backups(path)
	dbtest.Must(t, err)
	want := []string{
		path + ".before-migration.bak", scheduledName(path, day(25)),
		sqlitedb.BackupName(path, day(26)), scheduledName(path, day(27)),
	}
	if !slices.Equal(got, want) {
		t.Errorf("copies %v, want %v", got, want)
	}
	if newest, _ := sqlitedb.NewestBackup(path); newest != sqlitedb.BackupName(path, day(26)) {
		t.Errorf("newest copy before a change %s", newest)
	}
	if name := filepath.Base(scheduledName(path, day(27))); name != "library.db.scheduled-20261127T071200.000Z.bak" {
		t.Errorf("name %s", name)
	}
	if kindOf(path, want[3]) != dbcopy.Scheduled || kindOf(path, want[2]) != dbcopy.Update || kindOf(path, want[0]) != "" {
		t.Error("the kinds of copy are told apart wrongly")
	}
}

// A scheduled copy is whole, the last few are kept, and the copies made
// before a schema change are kept apart: the schedule never drops one.
func TestScheduledCopiesKeepTheirOwnCount(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = schema(true, true).Rollback(ctx, db, path)
	dbtest.Must(t, err)
	var last string
	for range 4 {
		last, err = sqlitedb.BackUpAs(ctx, db, path, dbcopy.Scheduled, 2)
		dbtest.Must(t, err)
	}
	scheduled, err := sqlitedb.ScheduledCopies(path)
	dbtest.Must(t, err)
	if len(scheduled) != 2 || scheduled[1] != last {
		t.Errorf("scheduled copies %v, want 2 ending in %s", scheduled, last)
	}
	if before, _ := sqlitedb.NewestBackup(path); before == "" {
		t.Error("the copy made before the change was dropped")
	}
	if sound, _, err := sqlitedb.SoundBackup(ctx, path); err != nil || sound != last {
		t.Errorf("the sound copy offered is %s, %v; want the newest scheduled %s", sound, err, last)
	}
	dbtest.Must(t, sqlitedb.QuickCheck(ctx, last))
	if _, err := os.Stat(last + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("a temporary copy was left: %v", err)
	}
}

// Keeping none still keeps the copy just made.
func TestAScheduledCopyIsKeptWhateverTheCount(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	name, err := sqlitedb.BackUpAs(ctx, db, path, dbcopy.Scheduled, 0)
	dbtest.Must(t, err)
	if all, _ := sqlitedb.ScheduledCopies(path); !slices.Equal(all, []string{name}) {
		t.Errorf("copies %v, want %s", all, name)
	}
}

// The scheduled copy a restore waits for is never pruned, however many
// newer ones are made (review 2026-12-04, A2).
func TestPruningKeepsTheCopyARestoreWaitsFor(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	chosen, err := sqlitedb.BackUpAs(ctx, db, path, dbcopy.Scheduled, 2)
	dbtest.Must(t, err)
	dbtest.Must(t, dbcopy.WritePending(filepath.Dir(path), dbcopy.Pending{Path: chosen}))
	for range 3 {
		_, err = sqlitedb.BackUpAs(ctx, db, path, dbcopy.Scheduled, 2)
		dbtest.Must(t, err)
	}
	all, err := sqlitedb.ScheduledCopies(path)
	dbtest.Must(t, err)
	if len(all) != 2 || all[0] != chosen {
		t.Errorf("copies %v, want the chosen %s and the newest", all, chosen)
	}
}
