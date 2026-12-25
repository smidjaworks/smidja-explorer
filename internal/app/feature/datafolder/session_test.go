package datafolder

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/job"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/sqlitedb/dbtest"
)

func TestTheMarkerIsClearedOnACleanEndAndLeftOnAnUncleanOne(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	running := func(pid int) bool { return pid == 7 }

	clean := OpenSessions(dir)
	dbtest.Must(t, clean.Begin(7))
	if r := OpenSessions(dir).Now().CheckReason(running, "0.1.0", "0.1.0", false); r != "" {
		t.Errorf("a start while the copy runs checks first: %q", r)
	}
	dbtest.Must(t, clean.End())
	if r := OpenSessions(dir).Now().CheckReason(running, "0.1.0", "0.1.0", false); r != "" {
		t.Errorf("a start after a clean end checks first: %q", r)
	}

	dbtest.Must(t, OpenSessions(dir).Begin(8)) // the process 8 ended without End
	if r := OpenSessions(dir).Now().CheckReason(running, "0.1.0", "0.1.0", false); r != api.CheckUnclean {
		t.Errorf("a start after an unclean end: %q", r)
	}
}

func TestARecordCutShortIsAnUncleanEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	dbtest.Must(t, os.WriteFile(filepath.Join(dir, SessionFile), []byte(`{"pid":`), 0o644))
	if _, err := ReadSession(dir); err == nil {
		t.Error("a record cut short parsed")
	}
	s := OpenSessions(dir)
	dbtest.Must(t, s.End())
	if got, err := ReadSession(dir); err != nil || got.PID != 0 {
		t.Errorf("the record after End: %+v, %v", got, err)
	}
}

func TestTheReasonsForTheCheckInTheWindow(t *testing.T) {
	t.Parallel()
	none := func(int) bool { return false }
	all := func(int) bool { return true }
	cases := []struct {
		name    string
		s       Session
		last    string
		update  bool
		want    string
		running func(int) bool
	}{
		{"same version", Session{}, "0.1.0", false, "", none},
		{"another version", Session{}, "0.0.9", false, api.CheckUpdated, none},
		{"no version recorded", Session{}, "", false, api.CheckUpdated, none},
		{"an update due", Session{}, "0.1.0", true, api.CheckUpdated, none},
		{"damaged", Session{Damaged: true}, "0.1.0", false, api.CheckDamaged, none},
		{"opened anyway", Session{OpenAnyway: true, Damaged: true}, "0.1.0", false, "", none},
		{"an unclean end", Session{PID: 7}, "0.1.0", false, api.CheckUnclean, none},
		{"another copy runs", Session{PID: 7}, "0.0.9", true, "", all},
		{"another copy runs on a damaged file", Session{PID: 7, Damaged: true}, "0.1.0", false, "", all},
		{"opened anyway, then updated", Session{OpenAnyway: true, Damaged: true}, "0.1.0", true, api.CheckDamaged, none},
	}
	for _, c := range cases {
		if got := c.s.CheckReason(c.running, c.last, "0.1.0", c.update); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A process ID another program has now is corrected, so the next start
// checks the library as after any unclean end; a marker the copy that ended
// cleared meanwhile stays cleared.
func TestAnOrphanedMarkerIsCorrected(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	dbtest.Must(t, OpenSessions(dir).Begin(7))
	late := OpenSessions(dir)
	dbtest.Must(t, OpenSessions(dir).Orphaned())
	s, err := ReadSession(dir)
	dbtest.Must(t, err)
	running := func(pid int) bool { return pid == 7 }
	if s.Running(running) || s.CheckReason(running, "0.1.0", "0.1.0", false) != api.CheckUnclean {
		t.Errorf("the marker after it was corrected: %+v", s)
	}

	dbtest.Must(t, OpenSessions(dir).End())
	dbtest.Must(t, late.Orphaned())
	if s, _ := ReadSession(dir); s.PID != 0 {
		t.Errorf("a cleared marker was set again: %+v", s)
	}
}

func TestTheVersionIsRecordedAndAChangeIsSeen(t *testing.T) {
	t.Parallel()
	ctx := tctx
	path := dbtest.Template(t, sqlitelib.Open, sqlitelib.FileName)
	lib, err := sqlitelib.Open(ctx, path)
	dbtest.Must(t, err)
	dbtest.Must(t, RecordVersion(ctx, lib, "0.1.0"))
	dbtest.Must(t, lib.Close())

	ro, err := sqlitelib.OpenReadOnly(path)
	dbtest.Must(t, err)
	last, err := LastVersion(ctx, ro)
	dbtest.Must(t, err)
	dbtest.Must(t, ro.Close())
	if last != "0.1.0" {
		t.Fatalf("last version %q", last)
	}
	if r := (Session{}).CheckReason(func(int) bool { return false }, last, "0.2.0", false); r != api.CheckUpdated {
		t.Errorf("a new version gave %q", r)
	}
	if err := RecordVersion(ctx, ro, "0.2.0"); err == nil {
		t.Error("a read-only library took a write")
	}
}

func TestTheBackgroundCheckFindsADamagedLibraryAndPausesTheWork(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, _ := damagedLibraryIn(t, dir)
	sessions := OpenSessions(dir)
	g := NewIntegrity(path, sessions)
	g.After = time.Millisecond
	g.Problems = job.NewProblems()
	damaged := make(chan struct{}, 1)
	g.Damaged = func() { damaged <- struct{}{} }
	g.Start()
	defer g.Stop()
	select {
	case <-damaged:
	case <-time.After(testkit.Patience):
		t.Fatal("the background check did not find the damage")
	}
	h := g.Health()
	if !h.Damaged || h.Problem == "" || h.CheckOK || h.CheckKind != api.CheckQuick {
		t.Errorf("health %+v", h)
	}
	if s := sessions.Now(); !s.Damaged || s.CheckOK {
		t.Errorf("session %+v", s)
	}
	if p := g.Problems.List(); len(p) != 1 || p[0].Kind != api.ProblemLibrary {
		t.Errorf("problems %+v", p)
	}
}

func TestTheFullCheckOnRequestPassesAWholeLibrary(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := libraryIn(t, dir, "0.1.0")
	g := NewIntegrity(path, OpenSessions(dir))
	g.Damaged = func() { t.Error("a whole library was found damaged") }
	g.CheckNow()
	g.CheckNow() // one runs: left to run
	apptest.Eventually(t, "the check to end", func() bool { return !g.Health().Running })
	g.Stop()
	h := g.Health()
	if h.Running || !h.CheckOK || h.CheckKind != api.CheckFull || h.Done != h.Total || h.Total == 0 {
		t.Errorf("health %+v", h)
	}
}

func TestAStartAfterOpenAnywayIsDamagedWithoutACheck(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sessions := OpenSessions(dir)
	dbtest.Must(t, sessions.Change(func(s *Session) { s.OpenAnyway, s.Damaged, s.Problem = true, true, "page 3" }))
	g := NewIntegrity(filepath.Join(dir, sqlitelib.FileName), sessions)
	g.quick = func(context.Context, string) error { t.Error("checked a file opened anyway"); return nil }
	paused := false
	g.Damaged = func() { paused = true }
	g.Start()
	g.Stop()
	if h := g.Health(); !paused || !h.Damaged || h.Problem != "page 3" {
		t.Errorf("paused %v, health %+v", paused, h)
	}
	if s := sessions.Now(); s.OpenAnyway || !s.Damaged {
		t.Errorf("session %+v: the next start must show the window", s)
	}
}
