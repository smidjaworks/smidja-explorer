package datafolder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb"
)

// waitFor waits until the update has stopped: done or failed.
func waitFor(t *testing.T, s *StartupService, stopped func(api.UpdateProgress) bool) api.UpdateProgress {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if p := s.UpdateProgress(); stopped(p) {
			return p
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the update did not stop")
	return api.UpdateProgress{}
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
	if err := os.WriteFile(sqlitedb.BackupName(lib, time.Now()), []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	broken := func(context.Context) error {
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
	s := NewNewerService(DataFolder{}, `D:\Ref\library.db`, "library.db", "0.1.0", nil, func() {}, func() { quit = true })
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
