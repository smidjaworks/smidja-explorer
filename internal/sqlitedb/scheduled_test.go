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

// In a folder the owner chose, only the copies the app wrote itself are
// ever removed: another library's copies under the same name, the owner's
// files and what is in a folder used before stay. The copies of every folder
// are listed for a restore.
func TestCopiesInTheOwnersFolderRemoveOnlyTheirOwn(t *testing.T) {
	t.Parallel()
	dir, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	beside, err := sqlitedb.BackUpScheduled(ctx, db, path, 2)
	dbtest.Must(t, err)

	another := filepath.Join(first, filepath.Base(scheduledName(path, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))))
	owners := filepath.Join(first, "notes.txt")
	write(t, another, "another library's")
	write(t, owners, "mine")
	dbtest.Must(t, dbcopy.Choose(dir, first))
	var made []string
	for range 4 {
		name, err := sqlitedb.BackUpScheduled(ctx, db, path, 2)
		dbtest.Must(t, err)
		made = append(made, name)
	}
	for _, name := range made[:2] {
		if sqlitedb.Exists(name) {
			t.Errorf("%s is past the last 2 and stayed", name)
		}
	}
	for _, name := range append([]string{beside, another, owners}, made[2:]...) {
		if !sqlitedb.Exists(name) {
			t.Errorf("%s is gone", name)
		}
	}
	dbtest.Must(t, sqlitedb.QuickCheck(ctx, made[3]))

	dbtest.Must(t, dbcopy.Choose(dir, second))
	last, err := sqlitedb.BackUpScheduled(ctx, db, path, 1)
	dbtest.Must(t, err)
	all, err := sqlitedb.ScheduledCopies(path)
	dbtest.Must(t, err)
	if want := []string{another, beside, made[2], made[3], last}; !slices.Equal(all, want) {
		t.Errorf("listed %v, want %v", all, want)
	}
	if filepath.Dir(last) != second {
		t.Errorf("the copy went to %s, want %s", last, second)
	}
}

// A copy stopped half way leaves only a name the record knows; the next one
// takes it away. A record tampered with never reaches a file that is no
// scheduled copy, and one that cannot be read stops the copy.
func TestTheRecordOfCopiesIsHeldToTheNames(t *testing.T) {
	t.Parallel()
	dir, folder := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	stopped := filepath.Join(folder, filepath.Base(scheduledName(path, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))))
	owners := filepath.Join(folder, "notes.txt")
	write(t, stopped+".tmp", "half")
	write(t, owners, "mine")
	dbtest.Must(t, dbcopy.WritePlaces(dir, dbcopy.Places{Folder: folder, Wrote: []string{stopped, owners}}))
	for range 2 {
		_, err = sqlitedb.BackUpScheduled(ctx, db, path, 1)
		dbtest.Must(t, err)
	}
	if sqlitedb.Exists(stopped + ".tmp") {
		t.Error("the half-written copy stayed")
	}
	if !sqlitedb.Exists(owners) {
		t.Error("a file of the owner's was removed")
	}
	write(t, filepath.Join(dir, dbcopy.PlacesFile), "{")
	if name, err := sqlitedb.BackUpScheduled(ctx, db, path, 1); err == nil {
		t.Errorf("copied to %s with no record to read", name)
	}
}

// With the folder away the copies beside the library are still listed, and
// the copy fails without leaving one elsewhere.
func TestAFolderThatIsAwayHoldsNoCopyForNow(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	db, err := sqlitedb.Open(ctx, path, schema(true, true))
	dbtest.Must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	beside, err := sqlitedb.BackUpScheduled(ctx, db, path, 1)
	dbtest.Must(t, err)
	dbtest.Must(t, dbcopy.Choose(dir, filepath.Join(dir, "away")))
	if _, err := sqlitedb.BackUpScheduled(ctx, db, path, 1); err == nil {
		t.Error("a copy was made with the folder away")
	}
	if all, err := sqlitedb.ScheduledCopies(path); err != nil || !slices.Equal(all, []string{beside}) {
		t.Errorf("listed %v, %v; want the one beside", all, err)
	}
}

func TestAFolderTakesAFileOrSaysWhyNot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	dbtest.Must(t, sqlitedb.CanWrite(dir))
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("the check left %v, %v", left, err)
	}
	if sqlitedb.CanWrite(filepath.Join(dir, "away")) == nil {
		t.Error("a folder that is not there took a file")
	}
}
