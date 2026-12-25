package datafolder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"
)

// waitFor waits until the update has stopped: done or failed.
func waitFor(t *testing.T, s *StartupService, stopped func(api.UpdateProgress) bool) api.UpdateProgress {
	t.Helper()
	return testkit.WaitFor(t, testkit.Patience, "the update to stop", func() (api.UpdateProgress, bool) {
		p := s.UpdateProgress()
		return p, stopped(p)
	})
}

func TestAnUpdateRunsEachFileAndStartsTheAppAgain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ran := []string{}
	restarted := make(chan struct{})
	files := []DatabaseUpdate{
		{Path: filepath.Join(dir, "library.db"), Run: func(context.Context) error { ran = append(ran, "library"); return nil }},
		{Path: filepath.Join(dir, "thumbs.db"), Run: func(context.Context) error { ran = append(ran, "thumbs"); return nil }},
	}
	s := NewUpdatingService(dir, files, func() { close(restarted) }, func() {})
	if s.Problem().Kind != api.StartupUpdating {
		t.Fatalf("kind %q", s.Problem().Kind)
	}
	s.BeginUpdate()
	s.BeginUpdate() // a second call does nothing
	<-restarted
	if p := s.UpdateProgress(); p.Done != 2 || p.Total != 2 || p.Failed || len(ran) != 2 {
		t.Errorf("progress %+v, ran %v", p, ran)
	}
}

func TestAFailedUpdatePutsTheCopyBackAndSaysWhy(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lib := filepath.Join(dir, "library.db")
	if err := os.WriteFile(lib, []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	earlier := sqlitedb.BackupName(lib, time.Now().Add(-time.Hour))
	if err := os.WriteFile(earlier, []byte("weeks old"), 0o644); err != nil {
		t.Fatal(err)
	}
	broken := func(context.Context) error {
		if err := os.WriteFile(sqlitedb.BackupName(lib, time.Now()), []byte("before"), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(lib, []byte("half"), 0o644); err != nil {
			return err
		}
		return errors.New("no such column")
	}
	restarted := false
	s := NewUpdatingService(dir, []DatabaseUpdate{{Path: lib, Run: broken, HasCopy: true}}, func() { restarted = true }, func() {})
	s.BeginUpdate()
	p := waitFor(t, s, func(p api.UpdateProgress) bool { return p.Failed })
	if p.Detail != "no such column" || p.Reason != api.UpdateCopyBack || p.LogFolder != LogDir(dir) || restarted {
		t.Errorf("progress %+v, restarted %v", p, restarted)
	}
	if b, _ := os.ReadFile(lib); string(b) != "before" {
		t.Errorf("library.db holds %q, want the copy", b)
	}
	failed, _ := filepath.Glob(lib + sqlitedb.FailedInfix + "*")
	if len(failed) != 1 {
		t.Fatalf("failed files %v", failed)
	}
	if b, _ := os.ReadFile(failed[0]); string(b) != "half" {
		t.Errorf("the failed file holds %q", b)
	}
}

// An update that fails before it has made its copy (a full disk, a lock) has
// changed nothing: the library stays, and the copy of an earlier update
// never takes its place.
func TestAFailedUpdateWithoutItsOwnCopyLeavesTheLibrary(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lib := filepath.Join(dir, "library.db")
	dbtest.Must(t, os.WriteFile(lib, []byte("current"), 0o644))
	dbtest.Must(t, os.WriteFile(sqlitedb.BackupName(lib, time.Now().Add(-time.Hour)), []byte("weeks old"), 0o644))
	full := func(context.Context) error { return errors.New("database or disk is full") }
	s := NewUpdatingService(dir, []DatabaseUpdate{{Path: lib, Run: full, HasCopy: true}}, func() { t.Error("started again") }, func() {})
	s.BeginUpdate()
	p := waitFor(t, s, func(p api.UpdateProgress) bool { return p.Failed })
	if p.Reason != api.UpdateUnchanged || p.Detail != "database or disk is full" {
		t.Errorf("progress %+v", p)
	}
	if b, _ := os.ReadFile(lib); string(b) != "current" {
		t.Errorf("library.db holds %q", b)
	}
	if got := filesIn(t, dir); len(got) != 2 {
		t.Errorf("the folder holds %v", got)
	}
}

// A library whose update fails after its copy was made opens again at the
// next start, with what it held.
func TestALibraryOpensAgainAfterAFailedUpdate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lib := libraryIn(t, dir, "0.0.9")
	change := func(ctx context.Context) error {
		db, err := sqlitedb.Connect(lib)
		if err != nil {
			return err
		}
		defer db.Close()
		_, err = sqlitelib.Schema.Rollback(ctx, db, lib) // a change of the schema, copied first
		return err
	}
	verify := func(context.Context) error { return errors.New("a row points at no row") }
	s := NewUpdatingService(dir, []DatabaseUpdate{{Path: lib, Run: change, HasCopy: true, Verify: verify}}, func() {}, func() {})
	s.BeginUpdate()
	p := waitFor(t, s, func(p api.UpdateProgress) bool { return p.Failed })
	if p.Reason != api.UpdateCopyBack {
		t.Fatalf("progress %+v", p)
	}
	l, err := sqlitelib.Open(tctx, lib)
	dbtest.Must(t, err)
	defer l.Close()
	if v, err := LastVersion(tctx, l); err != nil || v != "0.0.9" {
		t.Errorf("the copy put back holds the version %q, %v", v, err)
	}
}

// The window stays open while a database is updated, and may close before
// and after.
func TestTheWindowStaysWhileADatabaseIsUpdated(t *testing.T) {
	t.Parallel()
	running, goOn := make(chan struct{}), make(chan struct{})
	run := func(context.Context) error { close(running); <-goOn; return errors.New("disk I/O error") }
	s := NewUpdatingService(t.TempDir(), []DatabaseUpdate{{Path: "thumbs.db", Run: run}}, func() {}, func() {})
	if KeepsWindow(s) {
		t.Error("the window is held before the update")
	}
	s.BeginUpdate()
	<-running
	if !KeepsWindow(s) {
		t.Error("the window can be closed during the update")
	}
	close(goOn)
	testkit.WaitFor(t, testkit.Patience, "the window to be let go", func() (bool, bool) { return true, !KeepsWindow(s) })
}

// A failed update says, by its code, what became of the file: with no
// copy saved first, it is as the update left it.
func TestAFailedUpdateWithoutACopySaysSo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	broken := func(context.Context) error { return errors.New("disk I/O error") }
	s := NewUpdatingService(dir, []DatabaseUpdate{{Path: filepath.Join(dir, "thumbs.db"), Run: broken}}, func() {}, func() {})
	s.BeginUpdate()
	p := waitFor(t, s, func(p api.UpdateProgress) bool { return p.Failed })
	if p.Reason != api.UpdateNoCopy || p.Detail != "disk I/O error" {
		t.Errorf("progress %+v", p)
	}
}

func TestADatabaseFromANewerAppIsNamedWithThisVersion(t *testing.T) {
	t.Parallel()
	quit := false
	s := NewNewerService(DataFolder{}, `D:\Ref\library.db`, "library.db", "0.1.0", newLibraryAt, nil, func() {}, func() { quit = true })
	if p := s.Problem(); p.Kind != api.StartupNewer || p.Path != `D:\Ref\library.db` || p.Version != "0.1.0" {
		t.Errorf("problem %+v", p)
	}
	s.BeginUpdate() // nothing to update
	if p := s.UpdateProgress(); p != (api.UpdateProgress{}) {
		t.Errorf("progress %+v", p)
	}
	s.Quit()
	if !quit {
		t.Error("Quit did not quit")
	}
}

// The windows that move or update the data folder have no folder dialog:
// a call to choose a folder there is refused with a code, not a crash, and
// nothing is recorded or started.
func TestAWindowWithoutAChoiceRefusesToChoose(t *testing.T) {
	t.Parallel()
	restarted := 0
	start := func() { restarted++ }
	services := map[string]*StartupService{
		"updating": NewUpdatingService(t.TempDir(), nil, start, func() {}),
		"moving":   NewMovingService(DataFolder{Path: t.TempDir(), Default: t.TempDir(), MoveTo: t.TempDir()}, libFile, start, func() {}),
	}
	for name, s := range services {
		if _, err := s.Choose("Data folder"); code(err) != api.APIUnavailable {
			t.Errorf("%s: Choose gave %v, want unavailable", name, err)
		}
	}
	if err := services["updating"].StartNew(t.TempDir()); code(err) != api.APIUnavailable {
		t.Errorf("updating: StartNew gave %v, want unavailable", err)
	}
	if restarted != 0 {
		t.Errorf("started again %d times", restarted)
	}
}
