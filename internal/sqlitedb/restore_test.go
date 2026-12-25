package sqlitedb_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// A restore puts the copy in the file's place and keeps the file as it was,
// with its journal, as the newest before-restore copy; the copy and the
// earlier before-restore copy stay.
func TestARestoreKeepsTheFileAsItWas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	write(t, path, "now")
	write(t, path+"-wal", "journal")
	write(t, copyPath, "then")
	older := dbcopy.Name(path, dbcopy.BeforeRestore, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	write(t, older, "older")

	kept, err := sqlitedb.Restore(path, copyPath, time.Date(2026, 12, 4, 10, 15, 0, 0, time.UTC))
	dbtest.Must(t, err)
	if got := read(t, path); got != "then" {
		t.Errorf("the file holds %q", got)
	}
	if read(t, kept) != "now" || read(t, kept+"-wal") != "journal" || read(t, copyPath) != "then" {
		t.Error("the file as it was or the copy was not kept")
	}
	if read(t, older) != "older" {
		t.Error("the older before-restore copy went")
	}
	if _, err := os.Stat(path + "-wal"); !os.IsNotExist(err) {
		t.Errorf("the old journal stayed beside the restored file: %v", err)
	}
	if n, err := sqlitedb.RemoveBeforeRestore(path); err != nil || n != 2 {
		t.Errorf("removed %d, %v", n, err)
	}
	if _, err := os.Stat(kept + "-wal"); !os.IsNotExist(err) {
		t.Errorf("its journal stayed: %v", err)
	}
}

// A restore cut short after the file was moved is finished at the next
// start; with the file in place nothing is done.
func TestARestoreCutShortIsFinished(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	write(t, path+".restoring", "then")
	done, err := sqlitedb.FinishRestore(path)
	dbtest.Must(t, err)
	if !done || read(t, path) != "then" {
		t.Errorf("finished %v", done)
	}
	if done, err := sqlitedb.FinishRestore(path); err != nil || done {
		t.Errorf("again: %v, %v", done, err)
	}
}

// A copy a killed restore left beside the file in its place goes at the
// next start, so it is not taken for the file when that is lost long after;
// while a restore waits it stays, as that restore may be under way.
func TestACopyLeftOnItsWayDoesNotOutliveTheNextStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	write(t, path, "now")
	write(t, path+".restoring", "then")
	dbtest.Must(t, dbcopy.WritePending(dir, dbcopy.Pending{Path: path + ".copy"}))
	if done, err := sqlitedb.FinishRestore(path); err != nil || done || read(t, path+".restoring") != "then" {
		t.Fatalf("a restore waits: %v, %v", done, err)
	}
	dbtest.Must(t, dbcopy.WritePending(dir, dbcopy.Pending{}))
	if done, err := sqlitedb.FinishRestore(path); err != nil || done || read(t, path) != "now" {
		t.Fatalf("none waits: %v, %v", done, err)
	}
	dbtest.Must(t, os.Remove(path)) // months later
	if done, err := sqlitedb.FinishRestore(path); err != nil || done {
		t.Errorf("the old copy took the lost file's place: %v, %v", done, err)
	}
}

// Restores in a row never lose the file as it was before the first
// (review 2026-12-04, A3): the oldest before-restore copy stays, with the
// newest KeepBeforeRestore.
func TestRestoresInARowKeepTheFirstFileAsItWas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	write(t, path, "original")
	write(t, copyPath, "then")
	at := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	first, err := sqlitedb.Restore(path, copyPath, at)
	dbtest.Must(t, err)
	for i := range sqlitedb.KeepBeforeRestore + 2 {
		_, err := sqlitedb.Restore(path, copyPath, at.Add(time.Duration(i+1)*time.Hour))
		dbtest.Must(t, err)
	}
	all, err := dbcopy.List(path, dbcopy.BeforeRestore)
	dbtest.Must(t, err)
	if len(all) != sqlitedb.KeepBeforeRestore+1 || all[0].Path != first || read(t, first) != "original" {
		t.Errorf("kept %+v; the first, %s, must stay", all, first)
	}
}

// The file's log goes aside before the file, and one left at the file's
// place without its file goes aside too: the copy never meets an old log
// (review 2026-12-04, A4).
func TestARestoreLeavesNoOldLogBesideTheCopy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	write(t, copyPath, "then")
	write(t, path+".restoring", "then")
	write(t, path+"-wal", "the old library's log") // a run killed after the file went aside
	done, err := sqlitedb.FinishRestore(path)
	dbtest.Must(t, err)
	if !done || read(t, path) != "then" {
		t.Fatalf("finished %v", done)
	}
	if _, err := os.Stat(path + "-wal"); !os.IsNotExist(err) {
		t.Errorf("the old log stayed beside the copy: %v", err)
	}
	all, _ := dbcopy.List(path, dbcopy.BeforeRestore)
	if len(all) != 0 {
		t.Errorf("a log without its file is no copy: %+v", all)
	}
}

// The log of the file as it was is folded into it before it goes aside, so
// undoing the restore loses nothing that was only in the log (A4).
func TestARestoreFoldsTheLogIntoTheFileAsItWas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	withUnfoldedLog(t, path)
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	write(t, copyPath, "then")
	kept, err := sqlitedb.Restore(path, copyPath, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC))
	dbtest.Must(t, err)
	if _, err := os.Stat(kept + "-wal"); !os.IsNotExist(err) {
		t.Errorf("the log stayed beside the file as it was: %v", err)
	}
	if n := rowsIn(t, kept); n != 1 {
		t.Errorf("the file as it was holds %d rows, want the one only its log had", n)
	}
}

// When the copy cannot take the file's place, the file as it was goes back,
// so "keep the library as it was" keeps it; CancelRestore takes the copy on
// its way away (A4).
func TestARestoreThatCannotFinishPutsTheFileBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	copyPath := dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	write(t, path, "now")
	write(t, copyPath, "then")
	defer sqlitedb.FailLastRename()()
	if _, err := sqlitedb.Restore(path, copyPath, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("the restore did not fail")
	}
	if read(t, path) != "now" {
		t.Error("the file as it was is not back")
	}
	dbtest.Must(t, sqlitedb.CancelRestore(path))
	if _, err := os.Stat(path + ".restoring"); !os.IsNotExist(err) {
		t.Errorf("the copy on its way stayed: %v", err)
	}
	if done, _ := sqlitedb.FinishRestore(path); done || read(t, path) != "now" {
		t.Error("the next start put the copy in place")
	}
}

// With the file gone, CancelRestore puts the file as it was back.
func TestCancelRestorePutsTheFileAsItWasBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	kept := dbcopy.Name(path, dbcopy.BeforeRestore, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC))
	write(t, kept, "now")
	write(t, path+".restoring", "then")
	dbtest.Must(t, sqlitedb.CancelRestore(path))
	if read(t, path) != "now" {
		t.Error("the file as it was is not back")
	}
	if _, err := os.Stat(path + ".restoring"); !os.IsNotExist(err) {
		t.Errorf("the copy on its way stayed: %v", err)
	}
}

// The copy a restore waits for is never removed, by a scheduled copy's
// pruning or by Remove in Settings › Storage (A2).
func TestTheCopyARestoreWaitsForIsKept(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	chosen := dbcopy.Name(path, dbcopy.BeforeRestore, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	other := dbcopy.Name(path, dbcopy.BeforeRestore, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC))
	write(t, chosen, "chosen")
	write(t, other, "other")
	dbtest.Must(t, dbcopy.WritePending(dir, dbcopy.Pending{Path: chosen}))
	if n, err := sqlitedb.RemoveBeforeRestore(path); err != nil || n != 1 {
		t.Errorf("removed %d, %v", n, err)
	}
	if read(t, chosen) != "chosen" {
		t.Error("the chosen copy went")
	}
}

// A copy that is not a database fails its check; a missing one too.
func TestACopyIsCheckedBeforeItIsUsed(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "library.db.scheduled-20261203T091200.000Z.bak")
	write(t, bad, "not a database at all, but long enough to be read as a header of one")
	if err := sqlitedb.CheckCopy(ctx, bad); err == nil {
		t.Error("a damaged copy passed")
	}
	if err := sqlitedb.CheckCopy(ctx, filepath.Join(dir, "none.bak")); err == nil {
		t.Error("a missing copy passed")
	}
}

// withUnfoldedLog leaves at path a database whose one row is only in its
// log, as a run killed while it was open leaves it.
func withUnfoldedLog(t *testing.T, path string) {
	t.Helper()
	open := filepath.Join(t.TempDir(), "open.db")
	db, err := sqlitedb.Connect(open)
	dbtest.Must(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{"PRAGMA wal_autocheckpoint(0)", "CREATE TABLE t (x)", "PRAGMA wal_checkpoint(TRUNCATE)", "INSERT INTO t VALUES (1)"} {
		_, err := db.ExecContext(ctx, q)
		dbtest.Must(t, err)
	}
	for _, side := range []string{"", "-wal"} {
		data, err := os.ReadFile(open + side)
		dbtest.Must(t, err)
		dbtest.Must(t, os.WriteFile(path+side, data, 0o644))
	}
}

// rowsIn counts the rows of t in the file at path alone, its log not read.
func rowsIn(t *testing.T, path string) int {
	t.Helper()
	db, err := sqlitedb.ConnectReadOnly(path)
	dbtest.Must(t, err)
	defer db.Close()
	var n int
	dbtest.Must(t, db.QueryRowContext(ctx, "SELECT count(*) FROM t").Scan(&n))
	return n
}
