package datafolder

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"
)

// libraryIn writes a whole, closed library.db in dir, which last opened
// with version, and returns its path.
func libraryIn(t *testing.T, dir, version string) string {
	t.Helper()
	path := filepath.Join(dir, sqlitelib.FileName)
	lib, err := sqlitelib.Open(tctx, path)
	dbtest.Must(t, err)
	dbtest.Must(t, RecordVersion(tctx, lib, version))
	dbtest.Must(t, lib.Close())
	return path
}

// damagedLibraryIn writes a library.db in dir and damages it, and returns
// its path and a whole copy of it, beside it under another name.
func damagedLibraryIn(t *testing.T, dir string) (path, whole string) {
	t.Helper()
	whole = libraryIn(t, t.TempDir(), "0.0.9")
	path = filepath.Join(dir, sqlitelib.FileName)
	dbtest.DamagedCopy(t, whole, path)
	return path, whole
}

// filesIn lists the files in dir.
func filesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	dbtest.Must(t, err)
	out := []string{}
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// checkWindow is a checking service over the data folder dir and what it did.
type checkWindow struct {
	svc       *StartupService
	restarted chan struct{}
	updated   *[]string
	settled   *bool
	sessions  *Sessions
}

func newCheckWindow(t *testing.T, dir, path string, update bool) checkWindow {
	t.Helper()
	ran, settled := []string{}, false
	var updates []DatabaseUpdate
	if update {
		updates = []DatabaseUpdate{{Path: path, HasCopy: true, Run: func(context.Context) error {
			ran = append(ran, "library")
			return nil
		}}}
	}
	plan := LibraryCheckPlan{
		Path: path, Reason: api.CheckUpdated, Version: "0.1.0",
		Settle:    func(context.Context) error { settled = true; return nil },
		ReadBytes: func() (int64, error) { return 0, nil },
		Create:    newLibraryAt,
	}
	restarted := make(chan struct{})
	sessions := OpenSessions(dir)
	svc := NewCheckingService(dir, plan, updates, sessions, func() { close(restarted) }, func() {})
	return checkWindow{svc: svc, restarted: restarted, updated: &ran, settled: &settled, sessions: sessions}
}

// waitCheck waits until the check is in a state it stays in.
func waitCheck(t *testing.T, s *StartupService, state string) api.LibraryCheck {
	t.Helper()
	return testkit.WaitFor(t, testkit.Patience, "the check to be "+state, func() (api.LibraryCheck, bool) {
		p := s.CheckProgress()
		return p, p.State == state
	})
}

func TestAWholeLibraryIsCheckedUpdatedAndTheAppStartsAgain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := libraryIn(t, dir, "0.0.9")
	w := newCheckWindow(t, dir, path, true)
	dbtest.Must(t, w.sessions.Begin(4242)) // an unclean end before
	if w.svc.Problem().Kind != api.StartupChecking {
		t.Fatalf("kind %q", w.svc.Problem().Kind)
	}
	w.svc.BeginCheck()
	w.svc.BeginCheck() // a second call does nothing
	<-w.restarted
	if p := w.svc.CheckProgress(); p.State != api.CheckPassed || p.Total == 0 {
		t.Errorf("progress %+v", p)
	}
	if !slices.Equal(*w.updated, []string{"library"}) || !*w.settled {
		t.Errorf("updated %v, settled %v", *w.updated, *w.settled)
	}
	s, err := ReadSession(dir)
	dbtest.Must(t, err)
	if s.PID != 0 || s.Damaged || !s.CheckOK || s.CheckKind != api.CheckQuick {
		t.Errorf("session after a passed check %+v", s)
	}
}

func TestADamagedLibraryIsNotUpdatedAndTheChoicesAreNamed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, whole := damagedLibraryIn(t, dir)
	copyAt := time.Date(2026, 11, 26, 21, 14, 0, 0, time.UTC)
	data, err := os.ReadFile(whole)
	dbtest.Must(t, err)
	dbtest.Must(t, os.WriteFile(sqlitedb.BackupName(path, copyAt), data, 0o644))

	w := newCheckWindow(t, dir, path, true)
	w.svc.BeginCheck()
	p := waitCheck(t, w.svc, api.CheckFailed)
	if len(*w.updated) != 0 || *w.settled {
		t.Errorf("a damaged file was updated (%v) or settled (%v)", *w.updated, *w.settled)
	}
	if p.Problem == "" || p.CopyPath != sqlitedb.BackupName(path, copyAt) || p.CopyMs != copyAt.UnixMilli() ||
		p.CopyKind != api.CopyBeforeUpdate {
		t.Errorf("progress %+v", p)
	}
	if p.CanOpen {
		t.Error("open anyway is offered with an update due")
	}
	if err := w.svc.OpenAnyway(); err == nil {
		t.Error("opened anyway with an update due")
	}
	if s, _ := ReadSession(dir); !s.Damaged || s.Problem != p.Problem {
		t.Errorf("session %+v does not say damaged", s)
	}
}

func TestUseTheCopyKeepsTheDamagedFileAndEveryCopy(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, whole := damagedLibraryIn(t, dir)
	copyAt := time.Date(2026, 11, 26, 21, 14, 0, 0, time.UTC)
	data, err := os.ReadFile(whole)
	dbtest.Must(t, err)
	backup := sqlitedb.BackupName(path, copyAt)
	dbtest.Must(t, os.WriteFile(backup, data, 0o644))
	dbtest.Must(t, os.WriteFile(path+"-wal", []byte("journal"), 0o644))

	w := newCheckWindow(t, dir, path, false)
	w.svc.BeginCheck()
	waitCheck(t, w.svc, api.CheckFailed)
	before := len(filesIn(t, dir))
	dbtest.Must(t, w.svc.UseCopy())
	<-w.restarted

	dbtest.Must(t, sqlitedb.QuickCheck(tctx, path))
	after := filesIn(t, dir)
	damagedName := func(suffix string) func(string) bool {
		return func(n string) bool {
			return strings.HasPrefix(n, "library.db.damaged-") && strings.HasSuffix(n, suffix)
		}
	}
	if !slices.ContainsFunc(after, damagedName("Z")) || !slices.ContainsFunc(after, damagedName("-wal")) ||
		!slices.Contains(after, filepath.Base(backup)) {
		t.Errorf("after the copy: %v", after)
	}
	if len(after) < before+1 { // the copy is new; nothing went
		t.Errorf("%d files before, %d after: %v", before, len(after), after)
	}
	if s, _ := ReadSession(dir); s.Damaged || s.RestoredMs != copyAt.UnixMilli() {
		t.Errorf("session %+v", s)
	}
}

func TestStartFreshSetsTheDamagedFileAsideAndOpenAnywayMarksIt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, _ := damagedLibraryIn(t, dir)
	w := newCheckWindow(t, dir, path, false)
	w.svc.BeginCheck()
	p := waitCheck(t, w.svc, api.CheckFailed)
	if p.CopyPath != "" || !p.CanOpen || p.ExportPath != "" {
		t.Errorf("progress %+v", p)
	}
	if err := w.svc.UseCopy(); err == nil {
		t.Error("used a copy that is not there")
	}
	dbtest.Must(t, w.svc.OpenAnyway())
	<-w.restarted
	if s, _ := ReadSession(dir); !s.OpenAnyway || !s.Damaged {
		t.Errorf("open anyway left %+v", s)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("open anyway moved the file: %v", err)
	}

	w = newCheckWindow(t, dir, path, false)
	w.svc.BeginCheck()
	waitCheck(t, w.svc, api.CheckFailed)
	dbtest.Must(t, w.svc.StartFresh())
	<-w.restarted
	dbtest.Must(t, sqlitedb.QuickCheck(tctx, path))
	if err := (DataFolder{Path: dir, Default: t.TempDir(), Chosen: true}).Prepare(sqlitelib.FileName); err != nil {
		t.Errorf("the next start does not open the new library of a chosen folder: %v", err)
	}
	if got := filesIn(t, dir); !slices.ContainsFunc(got, func(n string) bool { return len(n) == len("library.db.damaged-20261130T091204Z") }) {
		t.Errorf("the damaged file is not kept: %v", got)
	}
}

// One choice is carried out at a time, and none after one went through: a
// second press never sets the good copy aside or ends the app in the middle
// of the first.
func TestOneChoiceForTheDamagedFileIsTaken(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, _ := damagedLibraryIn(t, dir)
	making, goOn := make(chan struct{}), make(chan struct{})
	restarts := 0
	plan := LibraryCheckPlan{Path: path, Reason: api.CheckDamaged, Version: "0.1.0", Create: func(ctx context.Context, at string) error {
		close(making)
		<-goOn
		return newLibraryAt(ctx, at)
	}}
	svc := NewCheckingService(dir, plan, nil, OpenSessions(dir), func() { restarts++ }, func() {})
	svc.BeginCheck()
	waitCheck(t, svc, api.CheckFailed)
	first := make(chan error, 1)
	go func() { first <- svc.StartFresh() }()
	<-making
	if !KeepsWindow(svc) {
		t.Error("the window can be closed while the new library is made")
	}
	if err := svc.OpenAnyway(); err == nil {
		t.Error("opened anyway while the new library is made")
	}
	close(goOn)
	dbtest.Must(t, <-first)
	if err := svc.StartFresh(); err == nil {
		t.Error("a second new library was started")
	}
	if restarts != 1 || KeepsWindow(svc) {
		t.Errorf("started again %d times, the window held: %v", restarts, KeepsWindow(svc))
	}
	aside, _ := filepath.Glob(path + ".damaged-*Z") // not its journals
	if len(aside) != 1 {
		t.Errorf("set aside %v, want the damaged file alone", aside)
	}
}

// A file whose schema cannot be read is not opened anyway, and is damaged
// even when the check finds nothing: the app could not open it.
func TestALibraryWithoutAReadableSchemaIsNotOpenedAnyway(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	plan := LibraryCheckPlan{
		Path: libraryIn(t, dir, "0.1.0"), Reason: api.CheckDamaged, Version: "0.1.0",
		Damaged: &sqlitedb.DamagedError{Path: "library.db", First: "malformed database schema"},
	}
	svc := NewCheckingService(dir, plan, nil, OpenSessions(dir), func() { t.Error("started again") }, func() {})
	svc.BeginCheck()
	p := waitCheck(t, svc, api.CheckFailed)
	if p.CanOpen || p.Problem != "malformed database schema" {
		t.Errorf("progress %+v", p)
	}
	if err := svc.OpenAnyway(); err == nil {
		t.Error("opened a library whose schema cannot be read")
	}
}

func TestTheChoicesNeedADamagedFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	w := newCheckWindow(t, dir, libraryIn(t, dir, "0.1.0"), false)
	for name, choice := range map[string]func() error{"copy": w.svc.UseCopy, "fresh": w.svc.StartFresh, "open": w.svc.OpenAnyway} {
		if err := choice(); err == nil {
			t.Errorf("%s ran before the check failed", name)
		}
	}
}
