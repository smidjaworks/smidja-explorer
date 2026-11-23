package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
		_, err := os.Stat(path + sqlitedb.BackupSuffix)
		if copied := err == nil; copied != (name == "library") {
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
