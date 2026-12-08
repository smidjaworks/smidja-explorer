package datafolder

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// restoreWindow is the start-up window of a restore of copyPath.
func restoreWindow(t *testing.T, dir, path, copyPath string) checkWindow {
	t.Helper()
	dbtest.Must(t, dbcopy.WritePending(dir, dbcopy.Pending{Path: copyPath}))
	if got := PendingRestore(dir, path, nil); got != copyPath {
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
	t.Parallel()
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
	if PendingRestore(dir, path, nil) != "" {
		t.Error("the next start restores again")
	}
}

// A copy that fails its check changes nothing: the owner can choose
// another copy or keep the library as it was.
func TestACopyThatFailsItsCheckChangesNothing(t *testing.T) {
	t.Parallel()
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
	if p.Problem == "" || p.ProblemCode != api.RestoreCheckFailed || !slices.Equal(filesIn(t, dir), before) {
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

// A sound copy that cannot be put in the library's place is told by its
// code, with the system's words, and the library stays as it was.
func TestACopyNotPutInPlaceSaysSoByItsCode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := libraryIn(t, dir, "0.0.9")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	whole, err := os.ReadFile(path)
	dbtest.Must(t, err)
	dbtest.Must(t, os.WriteFile(copyPath, whole, 0o644))
	// A folder that is not empty where the copy is written first.
	dbtest.Must(t, os.MkdirAll(filepath.Join(path+".restoring", "in the way"), 0o755))
	w := restoreWindow(t, dir, path, copyPath)
	w.svc.BeginCheck()
	p := waitCheck(t, w.svc, api.CheckCopyFailed)
	if p.ProblemCode != api.RestoreNotPlaced || p.Problem == "" {
		t.Errorf("progress %+v", p)
	}
	if now, _ := os.ReadFile(path); string(now) != string(whole) {
		t.Error("the library changed")
	}
}

// Keeping the library as it was clears the restore and starts the app.
func TestKeepingTheLibraryDropsTheRestore(t *testing.T) {
	t.Parallel()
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

// A restore whose copy went before the start is dropped, and the start
// says so: the owner does not believe the library was rolled back (review
// 2026-12-04, A2).
func TestARestoreDroppedAtTheStartIsTold(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := libraryIn(t, dir, "0.0.9")
	made := time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC)
	gone := dbcopy.Name(path, dbcopy.Scheduled, made)
	dbtest.Must(t, dbcopy.WritePending(dir, dbcopy.Pending{Path: gone, AskedMs: 5}))
	sessions := OpenSessions(dir)
	if got := PendingRestore(dir, path, sessions); got != "" {
		t.Fatalf("pending %q", got)
	}
	if s := sessions.Now(); s.RestoreDroppedMs != made.UnixMilli() {
		t.Errorf("session %+v", s)
	}
	g := NewIntegrity(path, sessions)
	if h := g.Health(); h.RestoreDroppedMs != made.UnixMilli() {
		t.Errorf("health %+v", h)
	}
}

// After an older copy takes the library's place, the next file it adds
// gets an ID no row of vectors.db is keyed by (A5).
func TestARestoreKeepsFileIDsAheadOfTheVectors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := libraryIn(t, dir, "0.0.9")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	whole, err := os.ReadFile(path)
	dbtest.Must(t, err)
	dbtest.Must(t, os.WriteFile(copyPath, whole, 0o644))
	vec, err := sqlitedb.Connect(filepath.Join(dir, vectorsFile))
	dbtest.Must(t, err)
	_, err = vec.ExecContext(context.Background(), "CREATE TABLE vectors (file_id INTEGER); INSERT INTO vectors VALUES (500)")
	dbtest.Must(t, err)
	dbtest.Must(t, vec.Close())
	w := restoreWindow(t, dir, path, copyPath)
	w.svc.BeginCheck()
	<-w.restarted
	lib, err := sqlitedb.ConnectReadOnly(path)
	dbtest.Must(t, err)
	defer lib.Close()
	var seq int64
	dbtest.Must(t, lib.QueryRowContext(context.Background(), "SELECT seq FROM sqlite_sequence WHERE name = 'files'").Scan(&seq))
	if seq < 500 {
		t.Errorf("the next file ID follows %d, want 500 or more", seq)
	}
}
