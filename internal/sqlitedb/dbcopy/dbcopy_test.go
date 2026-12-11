package dbcopy_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/sqlitedb/dbcopy"
)

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Every kind is listed by the time in its name, each with its size; a
// copy of another file, an unfinished copy and a journal are not.
func TestTheCopiesAreListedByKindAndTime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	day := func(d int) time.Time { return time.Date(2026, 12, d, 9, 12, 0, 0, time.UTC) }
	write(t, dbcopy.Name(path, dbcopy.Scheduled, day(3)), "s3")
	write(t, dbcopy.Name(path, dbcopy.Update, day(2)), "u2!")
	write(t, dbcopy.Name(path, dbcopy.BeforeRestore, day(4)), "r4")
	write(t, dbcopy.Name(path, dbcopy.BeforeRestore, day(4))+"-wal", "journal")
	write(t, dbcopy.Name(path, dbcopy.Scheduled, day(1))+".tmp", "unfinished")
	write(t, dbcopy.Name(filepath.Join(dir, "thumbs.db"), dbcopy.Scheduled, day(1)), "other file")

	all, err := dbcopy.List(path, dbcopy.Kinds...)
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{}
	for _, c := range all {
		kinds = append(kinds, c.Kind)
	}
	if !slices.Equal(kinds, []string{dbcopy.Update, dbcopy.Scheduled, dbcopy.BeforeRestore}) {
		t.Fatalf("kinds %v", kinds)
	}
	if all[0].Bytes != 3 || !all[1].Made.Equal(day(3)) {
		t.Errorf("first %+v, second %+v", all[0], all[1])
	}
	if only, _ := dbcopy.List(path, dbcopy.Scheduled); len(only) != 1 {
		t.Errorf("scheduled only: %+v", only)
	}
	if c, ok := dbcopy.Of(path, all[1].Path, dbcopy.Scheduled); !ok || c.Kind != dbcopy.Scheduled {
		t.Errorf("of: %+v, %v", c, ok)
	}
	if _, ok := dbcopy.Of(path, filepath.Join(dir, "notes.txt"), dbcopy.Kinds...); ok {
		t.Error("a file that is no copy was taken for one")
	}
	if name := filepath.Base(dbcopy.Name(path, dbcopy.Scheduled, day(3))); name != "library.db.scheduled-20261203T091200.000Z.bak" {
		t.Errorf("name %s", name)
	}
}

// A restore written is read back; the zero record cancels it, and a record
// that does not parse holds none.
func TestARestoreWaitsInItsRecord(t *testing.T) {
	dir := t.TempDir()
	if p, err := dbcopy.ReadPending(dir); err != nil || p.Waiting() {
		t.Fatalf("none yet: %+v, %v", p, err)
	}
	want := dbcopy.Pending{Path: filepath.Join(dir, "library.db.scheduled-20261203T091200.000Z.bak"), AskedMs: 7}
	if err := dbcopy.WritePending(dir, want); err != nil {
		t.Fatal(err)
	}
	if got, err := dbcopy.ReadPending(dir); err != nil || got != want {
		t.Errorf("read %+v, %v", got, err)
	}
	if err := dbcopy.WritePending(dir, dbcopy.Pending{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := dbcopy.ReadPending(dir); got.Waiting() {
		t.Errorf("cancelled, still %+v", got)
	}
	write(t, filepath.Join(dir, dbcopy.PendingFile), "{cut")
	if got, err := dbcopy.ReadPending(dir); err != nil || got.Waiting() {
		t.Errorf("cut short: %+v, %v", got, err)
	}
}

// smidja restore names a copy by its time in the local zone or by its file;
// a time two copies share is refused, as one no copy has.
func TestACopyIsFoundByItsTimeOrItsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	at := time.Date(2026, 12, 3, 9, 12, 0, 0, time.Local)
	scheduled := dbcopy.Name(path, dbcopy.Scheduled, at)
	write(t, scheduled, "s")
	write(t, dbcopy.Name(path, dbcopy.Update, at.Add(30*time.Second)), "u")
	if c, err := dbcopy.Find(path, "2026-12-03T09:12:00"); err != nil || c.Path != scheduled {
		t.Errorf("by the second: %+v, %v", c, err)
	}
	if c, err := dbcopy.Find(path, filepath.Base(scheduled)); err != nil || c.Path != scheduled {
		t.Errorf("by its name: %+v, %v", c, err)
	}
	if _, err := dbcopy.Find(path, "2026-12-03 09:12"); !errors.Is(err, dbcopy.ErrSeveral) {
		t.Errorf("two in one minute: %v", err)
	}
	if _, err := dbcopy.Find(path, "2026-12-01T00:00"); !errors.Is(err, dbcopy.ErrNoCopy) {
		t.Errorf("none: %v", err)
	}
	dbOK := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	dbOK(dbcopy.WritePending(filepath.Dir(path), dbcopy.Pending{Path: scheduled}))
	got, err := dbcopy.Shaped(path)
	dbOK(err)
	if len(got.Copies) != 2 || got.Copies[0].Kind != dbcopy.Update || got.Pending == nil || got.Pending.FullPath != scheduled {
		t.Errorf("shaped %+v", got)
	}
}
