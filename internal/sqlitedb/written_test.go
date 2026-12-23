package sqlitedb_test

import (
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
)

// wantWritten fails unless n bytes of a scheduled copy are written so far.
func wantWritten(t *testing.T, what, path string, n int64) {
	t.Helper()
	if got := sqlitedb.WrittenSoFar(path); got != n {
		t.Errorf("%s: %d bytes written so far, want %d", what, got, n)
	}
}

// How far a scheduled copy is counts only the copy being written: not the
// ones that are whole, not the copy a database update makes, and not
// another file's.
func TestWrittenSoFarIsTheUnfinishedScheduledCopy(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	wantWritten(t, "a folder that is not there", filepath.Join(dir, "none", "library.db"), 0)
	now := time.Now()
	for _, name := range []string{
		path, path + ".tmp", scheduledName(path, now.Add(-time.Hour)), dbcopy.Name(path, dbcopy.Update, now) + ".tmp",
		scheduledName(filepath.Join(dir, "thumbs.db"), now) + ".tmp",
	} {
		write(t, name, "not of the copy")
	}
	wantWritten(t, "none being written", path, 0)
	write(t, scheduledName(path, now)+".tmp", "half")
	wantWritten(t, "one being written", path, 4)
}

// With a folder of the owner's chosen for the copies, the copy is written
// there, and that is where it is looked for.
func TestWrittenSoFarLooksInTheFolderChosenForCopies(t *testing.T) {
	t.Parallel()
	dir, chosen := t.TempDir(), t.TempDir()
	path := filepath.Join(dir, "library.db")
	unfinished := filepath.Base(scheduledName(path, time.Now())) + ".tmp"
	write(t, filepath.Join(dir, unfinished), "left beside")
	if err := dbcopy.Choose(dir, chosen); err != nil {
		t.Fatal(err)
	}
	wantWritten(t, "none in the folder chosen", path, 0)
	write(t, filepath.Join(chosen, unfinished), "half")
	wantWritten(t, "one in the folder chosen", path, 4)
}
