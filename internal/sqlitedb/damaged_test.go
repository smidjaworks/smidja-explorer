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

// wholeFile writes a closed database of many pages: rows of a table and an
// index over them.
func wholeFile(t *testing.T, path string) {
	t.Helper()
	db, err := sqlitedb.Open(ctx, path, schema(true, false))
	dbtest.Must(t, err)
	_, err = db.ExecContext(ctx, "CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT NOT NULL)")
	dbtest.Must(t, err)
	_, err = db.ExecContext(ctx, "CREATE INDEX notes_body ON notes (body)")
	dbtest.Must(t, err)
	_, err = db.ExecContext(ctx, `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 400)
		INSERT INTO notes (body) SELECT hex(randomblob(150)) || i FROM n`)
	dbtest.Must(t, err)
	dbtest.Must(t, db.Close()) // the last close folds the journal in
}

// damaged writes a whole file in dir and a damaged copy of it beside, and
// returns both paths.
func damaged(t *testing.T, dir string) (whole, broken string) {
	t.Helper()
	whole, broken = filepath.Join(dir, "whole.db"), filepath.Join(dir, "library.db")
	wholeFile(t, whole)
	dbtest.DamagedCopy(t, whole, broken)
	return whole, broken
}

func TestTheChecksFindADamagedCopyAndPassTheWholeFile(t *testing.T) {
	t.Parallel()
	whole, broken := damaged(t, t.TempDir())
	checks := map[string]func(string) error{
		"quick":           func(p string) error { return sqlitedb.QuickCheck(ctx, p) },
		"quick read only": func(p string) error { return sqlitedb.QuickCheckReadOnly(ctx, p) },
		"full":            func(p string) error { return sqlitedb.IntegrityCheck(ctx, p, func(int, int) {}) },
	}
	for name, check := range checks {
		if err := check(whole); err != nil {
			t.Errorf("%s: the whole file failed: %v", name, err)
		}
		err := check(broken)
		var d *sqlitedb.DamagedError
		if !errors.As(err, &d) || !errors.Is(err, sqlitedb.ErrDamaged) {
			t.Fatalf("%s: the damaged copy gave %v, want a DamagedError", name, err)
		}
		if d.First == "" || d.Path != broken {
			t.Errorf("%s: %+v names no problem or another file", name, d)
		}
		if sqlitedb.FirstProblem(err) != d.First {
			t.Errorf("%s: FirstProblem %q", name, sqlitedb.FirstProblem(err))
		}
	}
	if err := sqlitedb.ForeignKeyCheck(ctx, whole); err != nil {
		t.Errorf("links of the whole file: %v", err)
	}
}

func TestTheFullCheckSaysHowFarItIs(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "whole.db")
	wholeFile(t, path)
	var steps [][2]int
	dbtest.Must(t, sqlitedb.IntegrityCheck(ctx, path, func(done, total int) { steps = append(steps, [2]int{done, total}) }))
	last := steps[len(steps)-1]
	if len(steps) < 3 || last[0] != last[1] || steps[0][0] != 0 {
		t.Errorf("steps %v", steps)
	}
}

func TestForeignKeyCheckFindsARowWithoutItsParent(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "links.db")
	db, err := sqlitedb.Connect(path)
	dbtest.Must(t, err)
	for _, q := range []string{
		"CREATE TABLE parent (id INTEGER PRIMARY KEY)",
		"CREATE TABLE child (id INTEGER PRIMARY KEY, parent_id INTEGER REFERENCES parent (id))",
		"PRAGMA foreign_keys = OFF",
		"INSERT INTO child (parent_id) VALUES (7)",
	} {
		_, err := db.ExecContext(ctx, q)
		dbtest.Must(t, err)
	}
	dbtest.Must(t, db.Close())
	if err := sqlitedb.ForeignKeyCheck(ctx, path); !errors.Is(err, sqlitedb.ErrDamaged) {
		t.Errorf("a row without its parent gave %v", err)
	}
}

func TestSetAsideRenamesTheFileWithItsJournalsAndReplacesNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	at := time.Date(2026, 11, 30, 9, 12, 4, 0, time.UTC)
	for _, side := range []string{"", "-wal", "-shm"} {
		write(t, path+side, "damaged"+side)
	}
	write(t, sqlitedb.DamagedName(path, at), "set aside before") // a name taken
	aside, err := sqlitedb.SetAside(path, at)
	dbtest.Must(t, err)
	if want := path + ".damaged-20261130T091205Z"; aside != want {
		t.Errorf("set aside as %s, want %s", aside, want)
	}
	for _, side := range []string{"", "-wal", "-shm"} {
		if got, _ := os.ReadFile(aside + side); string(got) != "damaged"+side {
			t.Errorf("%s holds %q", aside+side, got)
		}
		if _, err := os.Stat(path + side); !os.IsNotExist(err) {
			t.Errorf("%s is still there", path+side)
		}
	}
	if got, _ := os.ReadFile(sqlitedb.DamagedName(path, at)); string(got) != "set aside before" {
		t.Error("the file set aside before was replaced")
	}
}

func TestUseCopyPutsTheNewestSoundCopyInPlaceAndKeepsEverything(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	whole, broken := damaged(t, dir)
	older := sqlitedb.BackupName(broken, time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC))
	newer := sqlitedb.BackupName(broken, time.Date(2026, 11, 26, 21, 14, 0, 0, time.UTC))
	copyOf(t, whole, older)
	dbtest.DamagedCopy(t, whole, newer) // the newest copy is damaged too: not offered

	got, when, err := sqlitedb.SoundBackup(ctx, broken)
	dbtest.Must(t, err)
	if got != older || !when.Equal(time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("sound copy %s of %v, want %s", got, when, older)
	}
	before := listing(t, dir)
	if len(before) != 4 {
		t.Errorf("checking the copies left files beside them: %v", before)
	}
	aside, err := sqlitedb.UseCopy(broken, got, time.Now())
	dbtest.Must(t, err)
	dbtest.Must(t, sqlitedb.QuickCheck(ctx, broken))
	for _, name := range before {
		if name == filepath.Base(broken) {
			name = filepath.Base(aside)
		}
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s is gone after the copy was used: %v", name, err)
		}
	}
}

func TestSoundBackupIsEmptyWithoutCopies(t *testing.T) {
	t.Parallel()
	got, _, err := sqlitedb.SoundBackup(ctx, filepath.Join(t.TempDir(), "library.db"))
	if err != nil || got != "" {
		t.Errorf("no copies gave %q, %v", got, err)
	}
}

func copyOf(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	dbtest.Must(t, err)
	dbtest.Must(t, os.WriteFile(to, data, 0o644))
}

// listing is the names of the files in dir.
func listing(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	dbtest.Must(t, err)
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
