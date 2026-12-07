package app

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// watched is a core whose library folder has been walked and is watched.
func watched(t *testing.T) (*Core, *platformtest.Fake, string, *events) {
	t.Helper()
	core, plat, root := newCore(t)
	core.Scans.Settle = 10 * time.Millisecond
	ev := &events{}
	core.Scans.Emit = ev.Add
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	t.Cleanup(core.Scans.Stop)
	if on, tree := plat.Watching(root); !on || !tree {
		t.Fatal("the folder and everything below it are not watched after its walk")
	}
	return core, plat, root, ev
}

// events keeps what the scans sent, by name.
type events struct {
	mu  sync.Mutex
	got map[string][]any
}

func (e *events) Add(name string, data any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.got == nil {
		e.got = map[string][]any{}
	}
	e.got[name] = append(e.got[name], data)
}

func (e *events) Count(name string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.got[name])
}

func (e *events) Last(name string) any {
	e.mu.Lock()
	defer e.mu.Unlock()
	all := e.got[name]
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

// All are the events sent under name, oldest first.
func (e *events) All(name string) []any {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]any(nil), e.got[name]...)
}

// Names are the names events were sent under, with how many of each.
func (e *events) Names() map[string]int {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]int, len(e.got))
	for name, all := range e.got {
		out[name] = len(all)
	}
	return out
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}

func filesUnder(t *testing.T, core *Core, root string) int {
	t.Helper()
	ctx := tctx
	d, err := core.Lib.EnsureDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := core.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	return len(ids)
}

func TestAChangeIsListedAndTheUIIsTold(t *testing.T) {
	core, plat, root, ev := watched(t)
	sub := filepath.Join(root, "sub")
	if err := os.WriteFile(filepath.Join(sub, "new.png"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	plat.Change(root, c.FolderChange{Dir: sub})
	eventually(t, "the new file is stored", func() bool { return filesUnder(t, core, root) == 5 })
	eventually(t, "dirs.changed names the folder", func() bool { return ev.Count(api.EvDirsChanged) == 1 })
	d, _ := core.Lib.EnsureDir(tctx, sub)
	if got, ok := ev.Last(api.EvDirsChanged).(api.IDsChanged); !ok || len(got.IDs) != 1 || got.IDs[0] != int64(d.ID) {
		t.Errorf("dirs.changed: %+v", ev.Last(api.EvDirsChanged))
	}
}

func TestLostChangesWalkTheFolderAgain(t *testing.T) {
	core, plat, root, ev := watched(t)
	before := ev.Count(api.EvFilesChanged)
	deep := filepath.Join(root, "sub", "deep")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "x.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	plat.Change(root, c.FolderChange{Dir: root, Lost: true})
	eventually(t, "the walk finds the file", func() bool { return filesUnder(t, core, root) == 5 })
	eventually(t, "files.changed says to reload", func() bool { return ev.Count(api.EvFilesChanged) > before })
	if got, ok := ev.Last(api.EvFilesChanged).(api.FilesChanged); !ok || !got.Reset {
		t.Errorf("files.changed: %+v", ev.Last(api.EvFilesChanged))
	}
}

func TestAWatchThatEndsLeadsToAWalk(t *testing.T) {
	core, plat, root, _ := watched(t)
	if err := os.Rename(root, root+"-away"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Rename(root+"-away", root) }()
	plat.Change(root, c.FolderChange{Dir: root, Lost: true, Ended: true})
	eventually(t, "the folder is found missing", func() bool { return core.Scans.Status(root).State == api.ScanMissing })
	if on, _ := plat.Watching(root); on {
		t.Errorf("a folder that is away is still watched")
	}
	if n := filesUnder(t, core, root); n != 4 {
		t.Errorf("files of a folder that is away: %d, want them kept", n)
	}
}

func TestRemovingAFolderStopsItsWatch(t *testing.T) {
	core, plat, root, _ := watched(t)
	if err := NewSettingsService(core).RemoveLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	if on, _ := plat.Watching(root); on {
		t.Errorf("still watched after it left the library")
	}
}

func TestStopEndsEveryWatch(t *testing.T) {
	core, plat, root, _ := watched(t)
	core.Scans.Stop()
	if on, _ := plat.Watching(root); on {
		t.Errorf("still watched after Stop")
	}
}

func TestWithoutWatchingAFolderStaysReady(t *testing.T) {
	core, plat, root := newCore(t)
	plat.WatchErr = c.ErrWatchNotSupported
	set := NewSettingsService(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if dirs, _ := set.LibraryDirs(); len(dirs) != 1 || dirs[0].State != api.ScanReady {
		t.Errorf("without watching: %+v", dirs)
	}
}

func TestTheScansLineCountsWhatTheWatchAdds(t *testing.T) {
	core, plat, root, ev := watched(t)
	line := core.Jobs.Line(api.JobScan, "")
	if st := line.Snapshot(); st.Done != 4 || st.Reason != api.JobWaitWatching {
		t.Fatalf("after the walk: %+v", st)
	}
	sub := filepath.Join(root, "sub")
	for _, name := range []string{"new.png", "other.png"} {
		if err := os.WriteFile(filepath.Join(sub, name), []byte("n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plat.Change(root, c.FolderChange{Dir: sub})
	eventually(t, "files found counts the two the watch added", func() bool { return line.Snapshot().Done == 6 })
	plat.Change(root, c.FolderChange{Dir: sub}) // listed again, nothing new
	eventually(t, "the folder is listed again", func() bool { return ev.Count(api.EvDirsChanged) == 2 })
	if st := line.Snapshot(); st.Done != 6 || st.State != api.JobWaiting || st.Reason != api.JobWaitWatching {
		t.Errorf("after a listing that added nothing: %+v", st)
	}
}
