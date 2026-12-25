package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/instance"
	"reflib/internal/platform"
	"reflib/internal/sqlitedb"
)

func TestFlagsStandBeforeOrAfterTheCommand(t *testing.T) {
	cases := map[string]options{
		"status":                           {store: "library", command: "status"},
		"-store thumbs status":             {store: "thumbs", command: "status"},
		"migrate -store vectors -db x.db":  {store: "vectors", path: "x.db", command: "migrate"},
		"new -store thumbs add_something":  {store: "thumbs", command: "new", name: "add_something"},
		"new add_something -store vectors": {store: "vectors", command: "new", name: "add_something"},
		"-db x.db new add_something":       {store: "library", path: "x.db", command: "new", name: "add_something"},
		"":                                 {store: "library"},
	}
	for line, want := range cases {
		got, err := parse(strings.Fields(line))
		if err != nil || got != want {
			t.Errorf("%q: %+v, %v; want %+v", line, got, err, want)
		}
	}
}

// Every store's schema can be applied, listed and undone through the tool,
// and only the library is copied first.
func TestEveryStore(t *testing.T) {
	for name, st := range stores {
		path := filepath.Join(t.TempDir(), st.fileName)
		for _, command := range []string{"migrate", "status", "rollback", "status"} {
			if err := run(context.Background(), []string{"-store", name, "-db", path, command}); err != nil {
				t.Errorf("%s %s: %v", name, command, err)
			}
		}
		backup, err := sqlitedb.NewestBackup(path)
		if copied := err == nil && backup != ""; copied != (name == "library") {
			t.Errorf("%s: copied before the rollback: %v", name, copied)
		}
	}
}

func TestAnUnknownCommandOrStoreOpensNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "x.db")
	for _, line := range []string{"-db " + path, "-db " + path + " bogus", "-db " + path + " -store nope status"} {
		if err := run(context.Background(), strings.Fields(line)); err == nil {
			t.Errorf("%q: no error", line)
		}
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		t.Errorf("a folder was made for a command that was refused")
	}
}

func TestStatusRefusesAMissingFileAndCreatesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "library.db")
	if err := run(context.Background(), []string{"-db", path, "status"}); err == nil {
		t.Fatal("status of a missing file: no error")
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		t.Errorf("status made a folder")
	}
}

// rollback of a mistyped path makes no file of it.
func TestRollbackRefusesAMissingFileAndCreatesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "library.db")
	if err := run(context.Background(), []string{"-db", path, "rollback"}); err == nil {
		t.Fatal("rollback of a missing file: no error")
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		t.Errorf("rollback made a folder")
	}
}

// migrate and rollback leave a file alone while a copy of the app serves its
// folder, named by -db or by REFLIB_DATA; status reads it all the same, and
// a file of another folder may be changed.
func TestAFileOfARunningAppIsNotChanged(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	t.Setenv("REFLIB_DATA", dir)
	path := filepath.Join(dir, stores["library"].fileName)
	try := func(args ...string) error { return run(context.Background(), args) }
	if err := try("migrate"); err != nil {
		t.Fatal(err)
	}
	app, err := platform.New().ListenLocal(instance.PipeName(dir))
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan struct{})
	go func() {
		defer close(served)
		for {
			conn, err := app.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	for _, args := range [][]string{{"rollback"}, {"migrate"}, {"-db", path, "rollback"}, {"-db", path, "migrate"}} {
		if err := try(args...); err == nil || !strings.Contains(err.Error(), "the app runs on") {
			t.Errorf("%v while the app runs: %v", args, err)
		}
	}
	if err := try("status"); err != nil {
		t.Errorf("status while the app runs: %v", err)
	}
	if err := try("-db", filepath.Join(other, "library.db"), "migrate"); err != nil {
		t.Errorf("a file of another folder: %v", err)
	}
	_ = app.Close()
	<-served
	if err := try("rollback"); err != nil {
		t.Errorf("rollback once the app quit: %v", err)
	}
}

// status of a file without the table of migrations lists everything as
// pending and leaves the file as it was.
func TestStatusOnlyReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	db, err := sqlitedb.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE other (x INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"-db", path, "status"}); err != nil {
		t.Fatal(err)
	}
	db, err = sqlitedb.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE name LIKE 'bun_%'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("status made %d tables of migrations", n)
	}
}

// Without -db the tool works on the data folder the app uses: the one
// REFLIB_DATA names, as the app reads it.
func TestTheDefaultFileIsInTheDataFolderTheAppUses(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("REFLIB_DATA", dir)
	got, err := defaultPath(stores["thumbs"])
	if err != nil || got != filepath.Join(dir, stores["thumbs"].fileName) {
		t.Errorf("defaultPath = %q, %v; want it in %s", got, err, dir)
	}
}

// A new migration comes after every one in the folder, also when those are
// numbered past today.
func TestANewMigrationComesAfterTheNewest(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC)
	next := func(want int64) {
		t.Helper()
		if got, err := nextStamp(dir, now); err != nil || got != want {
			t.Errorf("nextStamp = %d, %v; want %d", got, err, want)
		}
	}
	put := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put("20261201000000_baseline.tx.up.sql")
	next(20261221103000)
	put("20261231000170_name_rule.tx.up.sql")
	next(20261231000180)

	schema := sqlitedb.Schema{Dir: dir}
	if err := create(schema, "add_something"); err != nil {
		t.Fatal(err)
	}
	made, _ := filepath.Glob(filepath.Join(dir, "*_add_something.tx.*.sql"))
	if len(made) != 2 {
		t.Errorf("created %v, want an up and a down script", made)
	}
	if err := create(schema, "Not A Name"); err == nil {
		t.Error("a name with spaces was taken")
	}
}
