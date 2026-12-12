package datafolder

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/sqlitedb/dbtest"
)

// failure is what the settings keep of the last copy not made.
func (f fakeCopies) failure(t *testing.T) CopyRun {
	t.Helper()
	run, err := setting.Read[CopyRun](tctx, f.store, keyCopyFailed)
	dbOK(t, err)
	return run
}

// With its drive away a copy that is due is not made and not checked for;
// it is said once, however often the app looks, and made at the next look
// once the folder is back.
func TestACopyWaitsForItsFolder(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	folder := filepath.Join(t.TempDir(), "Backup")
	dbOK(t, dbcopy.Choose(filepath.Dir(f.path), folder))
	f.look(tctx)
	said := f.failure(t)
	if said.Failed != api.CopyFailedAway || len(f.checked) != 0 || len(f.made) != 0 {
		t.Fatalf("away: %+v, %d checks, %d copies", said, len(f.checked), len(f.made))
	}
	time.Sleep(5 * time.Millisecond)
	f.look(tctx)
	if again := f.failure(t); !again.At.Equal(said.At) {
		t.Errorf("said again at %v, first at %v", again.At, said.At)
	}
	if st, err := f.Status(tctx); err != nil || !st.Away || st.Folder != folder || st.Failed != api.CopyFailedAway {
		t.Errorf("status %+v, %v", st, err)
	}
	dbOK(t, os.Mkdir(folder, 0o755))
	f.look(tctx)
	if len(f.made) != 1 {
		t.Fatal("no copy once the folder was back")
	}
	if st, err := f.Status(tctx); err != nil || st.Away || st.Failed != "" {
		t.Errorf("status once back %+v, %v", st, err)
	}
}

func TestACopyThatDoesNotFitIsNotStarted(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	f.Free = func(string) (int64, error) { return 1, nil }
	f.look(tctx)
	if got := f.failure(t); got.Failed != api.CopyFailedFull || len(f.made) != 0 {
		t.Errorf("%+v, %d copies", got, len(f.made))
	}
	f.Free = func(string) (int64, error) { return 0, errors.New("not known") }
	f.look(tctx)
	if len(f.made) != 1 {
		t.Error("no copy where the room is not known")
	}
}

// The folder is refused where the copies cannot go; the data folder itself
// is beside the library again, and the copies of a folder used before are
// counted apart and still listed.
func TestTheFolderOfTheCopiesIsChecked(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	plat := platformtest.NewFake()
	d := &Data{Base: &base.Base{Lib: f.lib, Plat: plat, Files: plat}, Copies: f.Copies}
	library, good := t.TempDir(), t.TempDir()
	dir, err := f.lib.EnsureDir(tctx, library)
	dbOK(t, err)
	dbOK(t, f.lib.SetLibrary(tctx, dir.ID, true))
	inLibrary, inData := filepath.Join(library, "sub"), filepath.Join(filepath.Dir(f.path), "sub")
	dbOK(t, os.Mkdir(inLibrary, 0o755))
	dbOK(t, os.Mkdir(inData, 0o755))
	for path, want := range map[string]string{
		library: api.ReasonCopiesInLibrary, inLibrary: api.ReasonCopiesInLibrary, inData: api.ReasonCopiesInData,
		filepath.Join(good, "gone"): api.ReasonFolderMissing, "Backup": api.ReasonPathNotFull,
	} {
		if err := d.SetCopiesFolder(path); reason(err) != want {
			t.Errorf("%s: %v, want %s", path, err, want)
		}
	}
	dbOK(t, d.SetCopiesFolder(good))
	name := filepath.Join(good, filepath.Base(dbcopy.Name(f.path, dbcopy.Scheduled, time.Now())))
	dbOK(t, os.WriteFile(name, []byte("copy"), 0o644))
	if st, err := d.LibraryCopies(); err != nil || st.Folder != good || st.Count != 1 || st.Elsewhere != 0 || st.Last.Path != name {
		t.Errorf("chosen: %+v, %v", st, err)
	}
	dbOK(t, d.SetCopiesFolder(filepath.Dir(f.path)))
	if st, err := d.LibraryCopies(); err != nil || st.Folder != "" || st.Count != 0 || st.Elsewhere != 1 || st.Last.Path != name {
		t.Errorf("beside the library again: %+v, %v", st, err)
	}
	if all, err := d.CopyList(); err != nil || len(all) != 1 {
		t.Errorf("listed %+v, %v", all, err)
	}
}

// The record moves with the data folder, and a restore of a copy in the
// owner's folder keeps its path; the data folder never moves there.
func TestAMoveKeepsTheFolderOfTheCopies(t *testing.T) {
	t.Parallel()
	d, _, _ := movingData(t)
	from, to, folder := d.DataDir, t.TempDir(), t.TempDir()
	copyPath := filepath.Join(folder, filepath.Base(dbcopy.Name(filepath.Join(from, "library.db"), dbcopy.Scheduled, time.Now())))
	dbtest.Must(t, os.WriteFile(copyPath, []byte("copy"), 0o644))
	dbtest.Must(t, dbcopy.WritePlaces(from, dbcopy.Places{Folder: folder, Wrote: []string{copyPath}}))
	dbtest.Must(t, dbcopy.WritePending(from, dbcopy.Pending{Path: copyPath, AskedMs: 7}))
	if err := d.checkMoveTarget(folder, 1); reason(err) != api.ReasonMoveCopies {
		t.Errorf("moved onto the copies: %v", err)
	}
	dbtest.Must(t, CopyDataFolder(tctx, from, to, func(api.MoveProgress) {}))
	places, err := dbcopy.ReadPlaces(to)
	if err != nil || places.Folder != folder || !slices.Equal(places.Wrote, []string{copyPath}) {
		t.Errorf("the record in the new folder: %+v, %v", places, err)
	}
	if p, _ := dbcopy.ReadPending(to); p.Path != copyPath {
		t.Errorf("the restore in the new folder: %+v", p)
	}
}

// With library.db gone the copies in the owner's folder are still found, and
// one takes its place at the next start.
func TestALostLibraryIsRestoredFromTheOwnersFolder(t *testing.T) {
	t.Parallel()
	dir, folder := t.TempDir(), t.TempDir()
	path := libraryIn(t, dir, "0.0.9")
	whole, err := os.ReadFile(path)
	dbtest.Must(t, err)
	copyPath := filepath.Join(folder, filepath.Base(dbcopy.Name(path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))))
	dbtest.Must(t, os.WriteFile(copyPath, whole, 0o644))
	dbtest.Must(t, dbcopy.Choose(dir, folder))
	dbtest.Must(t, os.Rename(path, filepath.Join(t.TempDir(), "lost.db")))
	if k, err := dbcopy.Find(path, filepath.Base(copyPath)); err != nil || k.Path != copyPath {
		t.Fatalf("found %+v, %v", k, err)
	}
	w := restoreWindow(t, dir, path, copyPath)
	w.svc.BeginCheck()
	<-w.restarted
	if got, err := os.ReadFile(path); err != nil || len(got) == 0 {
		t.Errorf("library.db after the restore: %d bytes, %v", len(got), err)
	}
	if _, err := os.Stat(copyPath); err != nil {
		t.Errorf("the copy did not stay: %v", err)
	}
}
