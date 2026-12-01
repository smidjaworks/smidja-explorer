package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"

	c "reflib/internal/contracts"
)

// walkEnd waits until the walk of dir says it is done, and returns that.
func walkEnd(t *testing.T, ev *events, dir int64, within time.Duration) api.WalkStatus {
	t.Helper()
	for end := time.Now().Add(within); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if st, ok := doneOf(ev, dir); ok {
			return st
		}
	}
	t.Fatalf("the walk of %d did not end within %s", dir, within)
	return api.WalkStatus{}
}

// doneOf is the walk.progress that ended the walk of dir, if one came.
func doneOf(ev *events, dir int64) (api.WalkStatus, bool) {
	ev.mu.Lock()
	defer ev.mu.Unlock()
	for _, e := range ev.got[api.EvWalkProgress] {
		if st, ok := e.(api.WalkStatus); ok && st.Dir == dir && st.Done {
			return st, true
		}
	}
	return api.WalkStatus{}, false
}

// expandedCount is how many files the expanded view of dir lists.
func expandedCount(t *testing.T, core *Core, dir int64) int {
	t.Helper()
	got, err := NewLibraryService(core).Query(context.Background(), api.Filter{Dirs: []int64{dir}, Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	return len(got.IDs)
}

func TestTheExpandedViewOutsideTheLibraryWalksWhatIsBelow(t *testing.T) {
	core, _, root := newCore(t)
	for _, name := range []string{"skip-me/x.png", "data/library.db", "sub/deeper/d.png"} {
		write(t, filepath.Join(root, filepath.FromSlash(name)))
	}
	core.DataDir = filepath.Join(root, "data")
	core.Scan.SetRules(index.Rules{Patterns: []string{"skip-*"}})
	ev := &events{}
	core.UseWalks(ev.add)
	t.Cleanup(core.Walks.Close)
	nav := NewNavService(core)
	loc, err := nav.Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := nav.Walk(loc.Dir.ID); err != nil {
		t.Fatal(err)
	}
	end := walkEnd(t, ev, loc.Dir.ID, 5*time.Second)
	// a.png, b.tif, notes.txt, sub/c.jpg and sub/deeper/d.png; not the
	// excluded folder nor the data folder.
	if end.Files != 5 || end.Folders != 3 {
		t.Errorf("the walk ended with %+v, want 5 files in 3 folders", end)
	}
	if n := expandedCount(t, core, loc.Dir.ID); n != 5 {
		t.Errorf("the expanded view lists %d files, want 5", n)
	}
}

func TestAWalkIsNotStartedForALibraryFolder(t *testing.T) {
	core, _, root := newCore(t)
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	t.Cleanup(core.Scans.Stop)
	loc, err := NewNavService(core).Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewNavService(core).Walk(loc.Dir.ID); err != nil || core.Walks.Running(0) || len(core.Walks.Paths()) != 0 {
		t.Errorf("a library folder was walked again: %v", err)
	}
}

func TestAWalkAskedForWhileItStopsRunsOnceMore(t *testing.T) {
	core, _, _ := newCore(t)
	w := core.Walks
	w.running[7] = walking{path: "x", cancel: func() {}}
	w.Start(c.Dir{ID: 7, Path: "x"}) // under way: nothing more
	if _, again := w.restart(7); again || w.Running(7) {
		t.Fatalf("a walk that was not stopped ends at its end")
	}
	w.running[7] = walking{path: "x", cancel: func() {}}
	w.Stop(7)
	w.Start(c.Dir{ID: 7, Path: "x"})
	if _, again := w.restart(7); !again || !w.Running(7) {
		t.Fatalf("a walk asked for while it stopped must run once more")
	}
	if _, again := w.restart(7); again || w.Running(7) {
		t.Errorf("the second turn ends the walk")
	}
}

// TestAWalkOf50000Files is the "done when" of phase 1b: a folder of 50,000
// files that is not in the library expands with progress and can be
// stopped, over the SQLite library. It runs without -short (wails3 task
// test:full); TestAWalkOf5000Files is the same at a tenth of the size.
func TestAWalkOf50000Files(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	walkAndStop(t, 100, 500, scanEvery)
}

// TestAWalkOf5000Files is TestAWalkOf50000Files in every run of the tests,
// with a report after each folder.
func TestAWalkOf5000Files(t *testing.T) {
	walkAndStop(t, 10, 500, 0)
}

// walkAndStop makes folders × files files, walks them and stops the walk
// after its third report, then walks them whole. every is the shortest time
// between two reports.
func walkAndStop(t *testing.T, folders, files int, every time.Duration) {
	t.Helper()
	total := folders * files
	root := filepath.Join(t.TempDir(), "big")
	timed(t, fmt.Sprintf("making %d files", total), func() { makeTree(t, root, folders, files) })
	ctx := context.Background()
	lib, err := sqlitelib.Open(ctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	core := NewCore(lib, platform.NewFake(), platform.NewFake())
	core.Walks.Every = every
	t.Cleanup(core.Walks.Close)
	nav := NewNavService(core)

	var stopped api.WalkStatus
	timed(t, "the walk until stopped", func() { stopped = walkOnce(t, core, nav, root, true) })
	if stopped.Files == 0 || stopped.Files >= total {
		t.Fatalf("the stopped walk ended with %+v", stopped)
	}
	if n := expandedCount(t, core, stopped.Dir); n < stopped.Files {
		t.Errorf("after the stop the view lists %d files, the walk had found %d", n, stopped.Files)
	}
	var full api.WalkStatus
	timed(t, "the whole walk", func() { full = walkOnce(t, core, nav, root, false) })
	if full.Files != total || expandedCount(t, core, full.Dir) != total {
		t.Errorf("the whole walk ended with %+v, want %d files", full, total)
	}
}

// walkOnce opens root, walks it, stopping it at its third report when
// stop, and returns how it ended. The stop is asked for from the report
// itself, before the walk goes on, as a click on Stop while the count runs.
func walkOnce(t *testing.T, core *Core, nav *NavService, root string, stop bool) api.WalkStatus {
	t.Helper()
	ev := &events{}
	loc, err := nav.Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	core.UseWalks(func(name string, data any) {
		ev.add(name, data)
		if st, ok := data.(api.WalkStatus); ok && stop && !st.Done && ev.count(api.EvWalkProgress) == 3 {
			if err := nav.StopWalk(loc.Dir.ID); err != nil {
				t.Error(err)
			}
		}
	})
	if err := nav.Walk(loc.Dir.ID); err != nil {
		t.Fatal(err)
	}
	end := walkEnd(t, ev, loc.Dir.ID, 2*time.Minute)
	t.Logf("walk ended with %d files in %d folders after %d reports", end.Files, end.Folders, ev.count(api.EvWalkProgress))
	return end
}

// write makes a small file and the folders above it.
func write(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
