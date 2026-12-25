package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/shape"
	"reflib/internal/sqlitedb/dbcopy"
)

// With the app running, smidja restore asks it.
func TestRestoreAsksTheRunningApp(t *testing.T) {
	t.Parallel()
	copies := shape.Copies{Copies: []shape.Copy{{Made: "2026-12-03T08:12:00Z", Kind: "scheduled", Bytes: 3 << 20}}}
	code, out, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: copies}, "", "restore", "2026-12-03T09:12")
	if code != exitOK || req.Command != instance.CmdRestore || req.Query != "2026-12-03T09:12" {
		t.Fatalf("code %d, %q, %+v", code, errs, req)
	}
	if strings.Contains(out, "3 MB") {
		t.Errorf("a restore printed the list: %q", out)
	}
}

// With no app running, smidja restore reads and writes the data folder and
// never starts the app.
func TestRestoreWithoutTheAppWritesTheDataFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lib := filepath.Join(dir, "library.db")
	at := time.Date(2026, 12, 3, 9, 12, 0, 0, time.Local)
	folder := t.TempDir() // the copies go to a folder of the owner's
	if err := dbcopy.Choose(dir, folder); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(folder, filepath.Base(dbcopy.Name(lib, dbcopy.Scheduled, at)))
	if err := os.WriteFile(copyPath, []byte("copy"), 0o644); err != nil {
		t.Fatal(err)
	}
	started := false
	r := reach{
		dataDir: func() (string, error) { return dir, nil },
		dial:    func(string) (io.ReadWriteCloser, error) { return nil, contracts.ErrNoListener },
		start:   func() error { started = true; return nil },
	}
	smidja := func(args ...string) (int, string) {
		var out, errs bytes.Buffer
		code := run(args, strings.NewReader(""), &out, &errs, r)
		return code, out.String() + errs.String()
	}
	if code, out := smidja("restore", "--list"); code != exitOK || !strings.Contains(out, "2026-12-03T09:12:00  scheduled") {
		t.Errorf("list: %d, %q", code, out)
	}
	if code, _ := smidja("restore", "--list", "2026-12-03T09:12"); code != exitUsage {
		t.Errorf("a list with a time: %d", code)
	}
	if p, _ := dbcopy.ReadPending(dir); p.Waiting() {
		t.Errorf("a list set a restore: %+v", p)
	}
	if code, out := smidja("restore", "2026-12-03 09:12"); code != exitOK || !strings.Contains(out, "next start") {
		t.Errorf("restore: %d, %q", code, out)
	}
	if p, _ := dbcopy.ReadPending(dir); p.Path != copyPath {
		t.Errorf("the record holds %+v", p)
	}
	for _, args := range [][]string{{"restore", "--list", "2026-12-03T09:12"}, {"restore", "--list", "--cancel"}} {
		if code, out := smidja(args...); code != exitUsage || !strings.Contains(out, restoreUsage) {
			t.Errorf("%v: %d, %q", args, code, out)
		}
	}
	if p, _ := dbcopy.ReadPending(dir); p.Path != copyPath {
		t.Errorf("a refused list changed the record: %+v", p)
	}
	if code, _ := smidja("restore", "2026-11-01T00:00"); code != exitNotFound {
		t.Errorf("no such copy: %d", code)
	}
	if code, _ := smidja("restore", "--cancel"); code != exitOK {
		t.Errorf("cancel: %d", code)
	}
	if p, _ := dbcopy.ReadPending(dir); p.Waiting() || started {
		t.Errorf("after cancel %+v, the app started %v", p, started)
	}
}
