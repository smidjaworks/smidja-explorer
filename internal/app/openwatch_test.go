package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

func TestTheOpenFolderIsWatchedWhileItIsOpen(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	core.Scans.Settle = 10 * time.Millisecond
	ev := &events{}
	core.Scans.Emit = ev.Add
	t.Cleanup(core.Open.Stop)
	nav := browse.NewNavService(core.Browser)

	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if on, tree := plat.Watching(root); !on || tree {
		t.Fatalf("the open folder must be watched, its own entries only: on %v, tree %v", on, tree)
	}

	if err := os.WriteFile(filepath.Join(root, "new.png"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	plat.Change(root, c.FolderChange{Dir: root})
	eventually(t, "dirs.changed names the open folder", func() bool { return ev.Count(api.EvDirsChanged) == 1 })
	if got, ok := ev.Last(api.EvDirsChanged).(api.IDsChanged); !ok || len(got.IDs) != 1 || got.IDs[0] != loc.Dir.ID {
		t.Errorf("dirs.changed: %+v", ev.Last(api.EvDirsChanged))
	}
	res, _ := NewLibraryService(core).Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
	if len(res.IDs) != 4 {
		t.Errorf("files after the change: %d, want 4", len(res.IDs))
	}

	sub := filepath.Join(root, "sub")
	if _, err := nav.Open(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if on, _ := plat.Watching(root); on {
		t.Errorf("the folder left is still watched")
	}
	if on, _ := plat.Watching(sub); !on {
		t.Errorf("the folder opened is not watched")
	}
}

func TestALibraryFolderIsNotWatchedTwice(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	t.Cleanup(core.Scans.Stop)
	t.Cleanup(core.Open.Stop)
	nav := browse.NewNavService(core.Browser)
	sub := filepath.Join(root, "sub")
	if _, err := nav.Open(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if _, err := nav.Open(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if on, _ := plat.Watching(sub); on {
		t.Errorf("a folder in the library has a watch of its own")
	}
	if on, tree := plat.Watching(root); !on || !tree {
		t.Errorf("the library folder must be watched whole: on %v, tree %v", on, tree)
	}
}

func TestOpenWatchStops(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	if _, err := browse.NewNavService(core.Browser).Open(tctx, root); err != nil {
		t.Fatal(err)
	}
	core.Open.Stop()
	if on, _ := plat.Watching(root); on {
		t.Errorf("still watched after Stop")
	}
	if _, err := browse.NewNavService(core.Browser).Open(tctx, root); err != nil {
		t.Fatal(err)
	}
	if on, _ := plat.Watching(root); on {
		t.Errorf("watched again after Stop")
	}
}

func TestAnOpenFolderThatGoesAwayIsLetGo(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	core.Scans.Settle = 10 * time.Millisecond
	t.Cleanup(core.Open.Stop)
	if _, err := browse.NewNavService(core.Browser).Open(tctx, root); err != nil {
		t.Fatal(err)
	}
	plat.Change(root, c.FolderChange{Dir: root, Lost: true, Ended: true})
	eventually(t, "the watch is let go", func() bool { on, _ := plat.Watching(root); return !on })
}

// The open folder renamed outside the app: its watch ends, and the folder
// above it is listed again, so the tree shows the new name.
func TestARenamedOpenFolderShowsItsNewName(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	core.Scans.Settle = 10 * time.Millisecond
	ev := &events{}
	core.Scans.Emit = ev.Add
	t.Cleanup(core.Open.Stop)
	nav := browse.NewNavService(core.Browser)
	top, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if _, err := nav.Open(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(sub, filepath.Join(root, "renamed")); err != nil {
		t.Fatal(err)
	}
	plat.Change(sub, c.FolderChange{Dir: sub, Lost: true, Ended: true})
	eventually(t, "dirs.changed names the folder above", func() bool { return ev.Count(api.EvDirsChanged) == 1 })
	if got, ok := ev.Last(api.EvDirsChanged).(api.IDsChanged); !ok || len(got.IDs) != 1 || got.IDs[0] != top.Dir.ID {
		t.Errorf("dirs.changed: %+v", ev.Last(api.EvDirsChanged))
	}
	kids, err := nav.Children(ctx, top.Dir.ID)
	if err != nil || len(kids) != 1 || kids[0].Name != "renamed" {
		t.Errorf("the folders above: %+v, %v", kids, err)
	}
}
