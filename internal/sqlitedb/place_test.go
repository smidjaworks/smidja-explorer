package sqlitedb_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// The copy of an earlier update is never taken for the one of this update.
func TestOnlyACopyMadeSinceIsTheUpdatesOwn(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	if got, err := sqlitedb.BackupSince(path, ""); err != nil || got != "" {
		t.Errorf("with no copy: %q, %v", got, err)
	}
	earlier := sqlitedb.BackupName(path, time.Date(2026, 11, 25, 7, 12, 0, 0, time.UTC))
	write(t, earlier, "earlier")
	before, err := sqlitedb.NewestBackup(path)
	dbtest.Must(t, err)
	if got, err := sqlitedb.BackupSince(path, before); err != nil || got != "" {
		t.Errorf("with an earlier copy only: %q, %v", got, err)
	}
	own := sqlitedb.BackupName(path, time.Date(2026, 11, 26, 7, 12, 0, 0, time.UTC))
	write(t, own, "own")
	if got, err := sqlitedb.BackupSince(path, before); err != nil || got != own {
		t.Errorf("with the update's own: %q, %v", got, err)
	}
}

// A new database that cannot be written, as on a full disk, moves nothing
// and leaves no part of a file.
func TestADatabaseThatCannotBeWrittenLeavesTheFileInPlace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	write(t, path, "damaged")
	write(t, path+"-wal", "log")
	full := errors.New("no space left on the disk")
	_, err := sqlitedb.StartNew(path, time.Now(), func(to string) error {
		write(t, to, "a part")
		return full
	})
	if !errors.Is(err, full) {
		t.Fatalf("got %v", err)
	}
	if read(t, path) != "damaged" || read(t, path+"-wal") != "log" {
		t.Error("the file is not as it was")
	}
	if got := listing(t, dir); len(got) != 2 {
		t.Errorf("the folder holds %v", got)
	}
}

// While the copy is written the file is still in its place, and a part of a
// copy has no name a later start would put in the place of the file.
func TestAPartOfACopyNeverTakesTheFilesPlace(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path, "damaged")
	_, err := sqlitedb.StartNew(path, time.Now(), func(to string) error {
		write(t, to, "a part")
		if read(t, path) != "damaged" {
			t.Error("the file went aside before the new one was whole")
		}
		dbtest.Must(t, os.Rename(path, path+".elsewhere")) // the file gone, the app killed here
		if done, err := sqlitedb.FinishRestore(path); err != nil || done {
			t.Errorf("a part of a file was put in place: %v, %v", done, err)
		}
		return os.Rename(path+".elsewhere", path)
	})
	dbtest.Must(t, err)
}

// A copy that cannot take the file's name puts the file back.
func TestACopyThatCannotTakeThePlacePutsTheFileBack(t *testing.T) { // not parallel: it changes a rename for all
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	backup := sqlitedb.BackupName(path, time.Date(2026, 11, 26, 7, 12, 0, 0, time.UTC))
	write(t, path, "half updated")
	write(t, path+"-wal", "log")
	write(t, backup, "before")
	defer sqlitedb.FailLastRename()()
	if _, err := sqlitedb.PutCopyBack(path, backup); err == nil {
		t.Fatal("the copy took the place")
	}
	if read(t, path) != "half updated" || read(t, path+"-wal") != "log" || read(t, backup) != "before" {
		t.Error("the file and its copy are not as they were")
	}
	if got := listing(t, dir); len(got) != 3 {
		t.Errorf("the folder holds %v", got)
	}
}

// A new database goes where there is no file, too.
func TestANewDatabaseWhereThereIsNone(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "library.db")
	aside, err := sqlitedb.StartNew(path, time.Now(), func(to string) error { write(t, to, "new"); return nil })
	if err != nil || aside != "" || read(t, path) != "new" {
		t.Errorf("aside %q, %v", aside, err)
	}
}
