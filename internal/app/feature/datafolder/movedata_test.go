package datafolder

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// dataFolderWith makes a data folder holding a real database with some
// rows, and returns it.
func dataFolderWith(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	db, err := sqlitedb.Connect(filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT)", "INSERT INTO tags (name) VALUES ('sky'), ('sea')"} {
		if _, err := db.ExecContext(tctx, q); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	return dir
}

// sums hashes every file in a folder, by name.
func sums(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		out[e.Name()] = hex.EncodeToString(sum[:])
	}
	return out
}

func TestTheDataFolderIsCopiedAndCheckedAndTheOldOneKept(t *testing.T) {
	t.Parallel()
	from, to := dataFolderWith(t), t.TempDir()
	before := sums(t, from)
	var last api.MoveProgress
	if err := CopyDataFolder(tctx, from, to, func(p api.MoveProgress) { last = p }); err != nil {
		t.Fatal(err)
	}
	if err := sqlitedb.QuickCheck(tctx, filepath.Join(to, "library.db")); err != nil {
		t.Errorf("the copy: %v", err)
	}
	if last.File != "library.db" || !last.Checking || last.Done != last.Total {
		t.Errorf("last progress: %+v", last)
	}
	after := sums(t, from)
	if len(after) != len(before) {
		t.Errorf("the old folder changed: %v, then %v", before, after)
	}
	for name, sum := range before {
		if after[name] != sum {
			t.Errorf("%s changed in the old folder", name)
		}
	}
}

func TestAFailedCheckLeavesNoLibraryBehindAndDeletesNothing(t *testing.T) {
	t.Parallel()
	from, to := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(from, "thumbs.db"), []byte("not a database, only some text of some length"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := CopyDataFolder(tctx, from, to, func(api.MoveProgress) {})
	if MoveReason(err) != api.MoveCheckFailed {
		t.Fatalf("reason: %q (%v)", MoveReason(err), err)
	}
	if len(DatabaseFiles(to)) != 0 {
		t.Errorf("the new folder still holds databases: %v", DatabaseFiles(to))
	}
	if _, err := os.Stat(filepath.Join(to, "thumbs.db"+failedSuffix)); err != nil {
		t.Errorf("the failed copy was not set aside: %v", err)
	}
	if _, err := os.Stat(filepath.Join(from, "thumbs.db")); err != nil {
		t.Errorf("the old file: %v", err)
	}
}

// movingData is the data folder over one with a library; restarted counts
// the restarts.
func movingData(t *testing.T) (d *Data, plat *platformtest.Fake, restarted *int) {
	t.Helper()
	plat = platformtest.NewFake()
	d = NewData(&base.Base{Lib: memlib.New(), Plat: plat, Files: plat, Run: aRun()})
	d.DataDir = dataFolderWith(t)
	d.Folder = DataFolder{Path: d.DataDir, Default: d.DataDir}
	n := 0
	d.Restart = func() { n++ }
	return d, plat, &n
}

func TestAMoveIsRefusedWhereItCannotGo(t *testing.T) {
	t.Parallel()
	d, plat, _ := movingData(t)
	inside := filepath.Join(d.DataDir, "sub")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	holding := dataFolderWith(t)
	owners, folders := t.TempDir(), t.TempDir() // the owner's: an updates folder, a file like a scratch
	write(t, filepath.Join(owners, "pasted-1.png"))
	write(t, filepath.Join(folders, "updates", "notes.txt"))
	cases := map[string]string{
		d.DataDir: api.ReasonMoveSameFolder,
		inside:    api.ReasonMoveInside,
		holding:   api.ReasonMoveHasLibrary,
		owners:    api.ReasonMoveNotEmpty,
		folders:   api.ReasonMoveNotEmpty,
	}
	for path, want := range cases {
		if got := reason(d.checkMoveTarget(path, 100)); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
	if err := d.checkMoveTarget(filepath.Join(t.TempDir(), "none"), 100); err == nil {
		t.Error("a folder that is not there was taken")
	}
	plat.FreeBytes = 105
	if got := reason(d.checkMoveTarget(t.TempDir(), 100)); got != api.ReasonMoveNoSpace {
		t.Errorf("no room: %q", got)
	}
	plat.FreeBytes = 110
	if err := d.checkMoveTarget(t.TempDir(), 100); err != nil {
		t.Errorf("room enough: %v", err)
	}
	failed := t.TempDir() // only the copies an earlier move set aside: the app's
	write(t, filepath.Join(failed, "library.db"+failedSuffix))
	if err := d.checkMoveTarget(failed, 100); err != nil {
		t.Errorf("a folder of the app's set-aside copies: %v", err)
	}
}

// The data folder never moves into a library folder nor above one, the
// library folder named in the refusal (board 160).
func TestAMoveIntoOrAboveALibraryFolderIsRefused(t *testing.T) {
	t.Parallel()
	d, _, _ := movingData(t)
	library := t.TempDir()
	dir, err := d.Lib.EnsureDir(tctx, library)
	if err == nil {
		err = d.Lib.SetLibrary(tctx, dir.ID, true)
	}
	if err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(library, "reflib-data")
	if err := os.MkdirAll(in, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		in:                    api.ReasonMoveInLibrary,
		library:               api.ReasonMoveInLibrary,
		filepath.Dir(library): api.ReasonMoveHoldsLibrary,
	} {
		err := d.checkMoveTarget(path, 100)
		if got := reason(err); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
		if err := d.MoveTo(path); reason(err) != want {
			t.Errorf("%s: MoveTo %v, want %q", path, err, want)
		}
	}
}

func TestAMoveIsRecordedThenMadeAndTheOldFolderNamedUntilHidden(t *testing.T) {
	t.Parallel()
	d, _, restarted := movingData(t)
	old, to := d.DataDir, t.TempDir()
	if err := d.MoveTo(to); err != nil || *restarted != 1 {
		t.Fatalf("move: %v, %d restarts", err, *restarted)
	}
	folder, err := FindDataFolder(old)
	if err != nil || folder.Path != old || folder.MoveTo != to {
		t.Fatalf("recorded: %+v, %v", folder, err)
	}

	// The next start: the start-up window copies and starts the app again.
	done := make(chan struct{})
	moving := NewMovingService(folder, libFile, func() { close(done) }, func() { t.Error("quit") })
	if p := moving.Problem(); p.Kind != api.StartupMoving || p.Path != old || p.To != to {
		t.Errorf("problem: %+v", p)
	}
	moving.BeginMove()
	moving.BeginMove()
	<-done
	folder, err = FindDataFolder(old)
	if err != nil || folder.Path != to || folder.KeptCopy != old || !folder.Moved || folder.MoveTo != "" {
		t.Fatalf("after the move: %+v, %v", folder, err)
	}
	if !HasLibrary(to, libFile) || !HasLibrary(old, libFile) {
		t.Error("the library is not in both folders")
	}

	// The first start after it tells, once; the old folder is named until hidden.
	if err := folder.Settle(); err != nil {
		t.Fatal(err)
	}
	d.DataDir, d.Folder = folder.Path, folder
	info, _ := d.Info()
	if !info.Moved || info.KeptCopy != old || info.KeptBytes == 0 {
		t.Errorf("first start: %+v", info)
	}
	if again, _ := FindDataFolder(old); again.Moved || again.KeptCopy != old {
		t.Errorf("settled: %+v", again)
	}
	if err := d.HideKeptCopy(); err != nil {
		t.Fatal(err)
	}
	if info, _ := d.Info(); info.KeptCopy != "" {
		t.Errorf("hidden: %+v", info)
	}
	if again, _ := FindDataFolder(old); again.KeptCopy != "" || again.Path != to || again.Moved {
		t.Errorf("hidden, recorded: %+v", again)
	}
	if !HasLibrary(old, libFile) {
		t.Error("hiding the note touched the old folder")
	}
}

func TestAFailedMoveStartsOnTheOldFolderAndSaysWhy(t *testing.T) {
	t.Parallel()
	def, from, to := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(from, libFile), []byte("not a database, only some text of some length"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	moving := NewMovingService(DataFolder{Path: from, Default: def, MoveTo: to}, libFile, func() { close(done) }, func() {})
	moving.BeginMove()
	<-done
	folder, err := FindDataFolder(def)
	if err != nil || folder.Path != from || folder.MoveTo != "" || folder.MoveFailed != api.MoveCheckFailed {
		t.Errorf("after a failed move: %+v, %v", folder, err)
	}
}

// Hiding the note and reading the data folder from many calls at once
// leaves it hidden, in memory and on disk, with each call seeing it whole.
func TestHidingTheOldCopyWhileItIsReadLeavesItHidden(t *testing.T) {
	t.Parallel()
	d, _, _ := movingData(t)
	kept := t.TempDir()
	d.Folder.KeptCopy = kept
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := d.HideKeptCopy(); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() { _, _ = d.Info() })
		wg.Go(func() { _ = d.OpenKeptCopy() })
	}
	wg.Wait()
	if d.folder().KeptCopy != "" {
		t.Errorf("still named: %+v", d.folder())
	}
	if again, err := FindDataFolder(d.DataDir); err != nil || again.KeptCopy != "" {
		t.Errorf("recorded: %+v, %v", again, err)
	}
}

func TestAMoveCarriesTheLibrarysCopiesAndTheRestoreWaitingForOne(t *testing.T) {
	t.Parallel()
	from, to := dataFolderWith(t), t.TempDir()
	lib := filepath.Join(from, "library.db")
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	scheduled := dbcopy.Name(lib, dbcopy.Scheduled, at)
	before := dbcopy.Name(lib, dbcopy.BeforeRestore, at)
	for _, p := range []string{scheduled, before} {
		data, err := os.ReadFile(lib)
		dbtest.Must(t, err)
		dbtest.Must(t, os.WriteFile(p, data, 0o644))
	}
	dbtest.Must(t, os.WriteFile(scheduled+".tmp", []byte("cut short"), 0o644))
	dbtest.Must(t, dbcopy.WritePending(from, dbcopy.Pending{Path: scheduled, AskedMs: 7}))
	if err := CopyDataFolder(tctx, from, to, func(api.MoveProgress) {}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{scheduled, before} {
		if _, err := os.Stat(filepath.Join(to, filepath.Base(p))); err != nil {
			t.Errorf("the copy %s did not move: %v", filepath.Base(p), err)
		}
	}
	if _, err := os.Stat(filepath.Join(to, filepath.Base(scheduled)+".tmp")); err == nil {
		t.Error("a copy cut short moved")
	}
	p, err := dbcopy.ReadPending(to)
	if err != nil || p.Path != filepath.Join(to, filepath.Base(scheduled)) || p.AskedMs != 7 {
		t.Fatalf("the restore in the new folder: %+v, %v", p, err)
	}
	if _, ok := dbcopy.Of(filepath.Join(to, "library.db"), p.Path, dbcopy.Kinds...); !ok {
		t.Fatalf("the restore names no copy of the new folder's library: %s", p.Path)
	}
}
