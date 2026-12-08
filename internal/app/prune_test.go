package app

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

func TestPruningDropsOnlyFoldersOutsideTheLibraryLeftAlone(t *testing.T) {
	t.Parallel()
	ctx := tctx
	t0 := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	now := t0
	lib := memlib.New()
	lib.SetClock(func() time.Time { return now })
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	store := thumbs.NewMemory()
	core.Thumbs = thumbwork.NewThumbs(store, &fakeMaker{}, lib, core.Files)

	root := t.TempDir()
	at := func(name string) string { return filepath.Join(root, name) }
	file := map[string]c.FileID{}
	for _, name := range []string{"old", "library", "tab", "noted", "recent"} {
		if err := lib.UpsertScan(ctx, at(name), []c.ScanEntry{{Name: name + ".png", Kind: c.KindImage}}); err != nil {
			t.Fatal(err)
		}
		d, _ := lib.EnsureDir(ctx, at(name))
		ids, _ := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}})
		file[name] = ids[0]
		if err := store.Put(ctx, ids[0], c.ThumbNormal, "v", []byte("webp")); err != nil {
			t.Fatal(err)
		}
	}
	marked, _ := lib.EnsureDir(ctx, at("library"))
	if err := lib.SetLibrary(ctx, marked.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := lib.SetNote(ctx, 0, file["noted"], "mine"); err != nil {
		t.Fatal(err)
	}
	tabs, _ := json.Marshal(map[string]any{"active": 0, "tabs": []map[string]string{{"kind": "folder", "path": at("tab")}}})
	if err := NewSettingsService(core).SaveTabs(string(tabs)); err != nil {
		t.Fatal(err)
	}

	now = t0.Add(20 * 24 * time.Hour)
	recent, _ := lib.EnsureDir(ctx, at("recent"))
	if err := lib.VisitDir(ctx, recent.ID, false); err != nil { // opened again
		t.Fatal(err)
	}
	now = t0.Add(31 * 24 * time.Hour)
	if n, err := core.Prune(ctx, now); err != nil || n != 1 {
		t.Fatalf("pruned %d files, %v; want the one of the old folder", n, err)
	}
	for name, id := range file {
		_, stored, _ := store.Get(ctx, id, c.ThumbNormal, "v")
		rows, _ := lib.Files(ctx, []c.FileID{id})
		if gone := name == "old"; gone == stored || gone == (len(rows) == 1) {
			t.Errorf("%s: row kept %v, thumbnail kept %v", name, len(rows) == 1, stored)
		}
	}
}

func TestThePrunerRunsAfterTheStartAndStops(t *testing.T) {
	t.Parallel()
	core := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	p := browse.NewPruner(core.Browser)
	p.First, p.Every = time.Millisecond, time.Hour
	p.Start()
	time.Sleep(20 * time.Millisecond)
	p.Stop()

	never := browse.NewPruner(core.Browser)
	never.Stop() // without a start it does not wait
	never.Start()
}

func TestListingAFolderAgainIsNoVisitOfItsSubfolders(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	lib, ok := core.Lib.(*memlib.Library)
	if !ok {
		t.Fatal("the test core is not on memlib")
	}
	t0 := time.Now()
	now := t0
	lib.SetClock(func() time.Time { return now })
	nav := browse.NewNavService(core.Browser)
	if _, err := nav.Open(ctx, root); err != nil {
		t.Fatal(err)
	}
	now = t0.Add(40 * 24 * time.Hour)
	if _, err := nav.Open(ctx, root); err != nil { // lists sub again, without opening it
		t.Fatal(err)
	}
	if _, err := core.Prune(ctx, now); err != nil {
		t.Fatal(err)
	}
	opened, err := lib.EnsureDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	kids, err := lib.ChildDirs(ctx, opened.ID)
	if err != nil || len(kids) != 0 {
		t.Errorf("subfolders after the prune: %+v, %v; want sub pruned, as it was only listed", kids, err)
	}
	if !opened.VisitedAt.Equal(now) {
		t.Errorf("the opened folder was visited at %s, want %s", opened.VisitedAt, now)
	}
}

func TestAFolderTakenOutOfTheLibraryGetsTheWholeWait(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	lib, ok := core.Lib.(*memlib.Library)
	if !ok {
		t.Fatal("the test core is not on memlib")
	}
	t0 := time.Now()
	now := t0
	lib.SetClock(func() time.Time { return now })
	settings := NewSettingsService(core)
	if err := settings.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	t.Cleanup(core.Scans.Stop)
	now = t0.Add(40 * 24 * time.Hour)
	if err := settings.RemoveLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	if n, err := core.Prune(ctx, now.Add(time.Hour)); err != nil || n != 0 {
		t.Errorf("pruned %d files, %v, of a folder just taken out of the library", n, err)
	}
}
