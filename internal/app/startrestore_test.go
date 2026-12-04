package app

import (
	"os"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// restoreWindow is the start-up window of a restore of copyPath.
func restoreWindow(t *testing.T, dir, path, copyPath string) checkWindow {
	t.Helper()
	dbtest.Must(t, dbcopy.WritePending(dir, dbcopy.Pending{Path: copyPath}))
	if got := PendingRestore(dir, path); got != copyPath {
		t.Fatalf("pending %q, want %q", got, copyPath)
	}
	restarted := make(chan struct{})
	sessions := OpenSessions(dir)
	plan := LibraryCheckPlan{Path: path, Reason: api.CheckRestore, Restore: copyPath, Version: "0.1.0"}
	svc := NewCheckingService(dir, plan, nil, sessions, func() { close(restarted) }, func() {})
	return checkWindow{svc: svc, restarted: restarted, sessions: sessions}
}

// A sound copy takes the library's place before it opens; the library as
// it was is kept beside it, the record is cleared, and the next start
// says which copy it started from.
func TestARestoreAtTheNextStartPutsTheCopyInPlace(t *testing.T) {
	dir := t.TempDir()
	path := libraryIn(t, dir, "0.0.9")
	made := time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC)
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, made)
	whole, err := os.ReadFile(path)
	dbtest.Must(t, err)
	dbtest.Must(t, os.WriteFile(copyPath, whole, 0o644))
	w := restoreWindow(t, dir, path, copyPath)
	if p := w.svc.CheckProgress(); p.Reason != api.CheckRestore || p.RestoreKind != api.CopyScheduled || p.RestoreMs != made.UnixMilli() {
		t.Fatalf("progress %+v", p)
	}
	w.svc.BeginCheck()
	<-w.restarted
	kept, _ := dbcopy.List(path, dbcopy.BeforeRestore)
	if len(kept) != 1 {
		t.Errorf("the library as it was: %+v", kept)
	}
	if p, _ := dbcopy.ReadPending(dir); p.Waiting() {
		t.Errorf("the restore still waits: %+v", p)
	}
	if s, _ := ReadSession(dir); s.RestoredMs != made.UnixMilli() {
		t.Errorf("session %+v", s)
	}
	if PendingRestore(dir, path) != "" {
		t.Error("the next start restores again")
	}
}

// A copy that fails its check changes nothing: the owner can choose
// another copy or keep the library as it was.
func TestACopyThatFailsItsCheckChangesNothing(t *testing.T) {
	dir := t.TempDir()
	_, whole := damagedLibraryIn(t, t.TempDir())
	path := libraryIn(t, dir, "0.0.9")
	bad := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	dbtest.DamagedCopy(t, whole, bad)
	good := dbcopy.Name(path, dbcopy.Update, time.Date(2026, 12, 2, 9, 12, 0, 0, time.UTC))
	data, err := os.ReadFile(whole)
	dbtest.Must(t, err)
	dbtest.Must(t, os.WriteFile(good, data, 0o644))
	w := restoreWindow(t, dir, path, bad)
	before := filesIn(t, dir)
	w.svc.BeginCheck()
	p := waitCheck(t, w.svc, api.CheckCopyFailed)
	if p.Problem == "" || !slices.Equal(filesIn(t, dir), before) {
		t.Errorf("problem %q; files %v, were %v", p.Problem, filesIn(t, dir), before)
	}
	all, err := w.svc.RestoreCopies()
	if err != nil || len(all) != 2 || all[0].Path != bad {
		t.Fatalf("copies %+v, %v", all, err)
	}
	dbtest.Must(t, w.svc.RestoreFrom(good))
	<-w.restarted
	if kept, _ := dbcopy.List(path, dbcopy.BeforeRestore); len(kept) != 1 {
		t.Errorf("the library as it was: %+v", kept)
	}
}

// Keeping the library as it was clears the restore and starts the app.
func TestKeepingTheLibraryDropsTheRestore(t *testing.T) {
	dir := t.TempDir()
	_, whole := damagedLibraryIn(t, t.TempDir())
	path := libraryIn(t, dir, "0.0.9")
	bad := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	dbtest.DamagedCopy(t, whole, bad)
	w := restoreWindow(t, dir, path, bad)
	if err := w.svc.KeepLibrary(); err == nil {
		t.Error("kept before the copy failed")
	}
	w.svc.BeginCheck()
	waitCheck(t, w.svc, api.CheckCopyFailed)
	dbtest.Must(t, w.svc.KeepLibrary())
	<-w.restarted
	if p, _ := dbcopy.ReadPending(dir); p.Waiting() {
		t.Errorf("the restore still waits: %+v", p)
	}
}
