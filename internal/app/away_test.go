package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func TestALibraryFolderAwayIsShownFromWhatIsStored(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	set, nav, lib := NewSettingsService(core), browse.NewNavService(core.Browser), NewLibraryService(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if roots, _ := nav.Roots(); len(roots.Library) != 1 || roots.Library[0].Unreachable != "" {
		t.Fatalf("a library folder that is there: %+v", roots.Library)
	}
	if err := os.Rename(root, root+"-away"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Rename(root+"-away", root) }()

	roots, err := nav.Roots()
	if err != nil || len(roots.Library) != 1 || roots.Library[0].Unreachable != api.UnreachableFolder {
		t.Fatalf("the tree must mark the folder that is away: %+v, %v", roots.Library, err)
	}
	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatalf("opening a library folder that is away: %v", err)
	}
	if loc.Dir.Unreachable != api.UnreachableFolder || loc.MayAdd || len(loc.Dirs) != 1 || loc.Dirs[0].Unreachable == "" {
		t.Errorf("location of a folder that is away: %+v", loc)
	}
	kids, err := nav.Children(ctx, loc.Dir.ID)
	if err != nil || len(kids) != 1 || kids[0].Name != "sub" || kids[0].Unreachable != api.UnreachableFolder {
		t.Errorf("its subfolders, as stored: %+v, %v", kids, err)
	}
	found, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
	if err != nil || len(found.IDs) != 3 {
		t.Errorf("its files stay: %+v, %v", found, err)
	}

	// A path never stored under it is unknown, and opening it makes no row.
	never := filepath.Join(root, "never")
	if _, err := nav.Open(ctx, never); err == nil {
		t.Errorf("opening a folder never stored under one that is away succeeded")
	}
	if _, err := core.Lib.DirByPath(ctx, never); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("opening it made a row: %v", err)
	}

	// A folder outside every library folder that is gone is still an error.
	if _, err := nav.Open(ctx, filepath.Join(t.TempDir(), "gone")); reason(err) != api.ReasonFolderMissing {
		t.Errorf("a folder that is gone: %v", err)
	}
}

func TestReachNamesTheDriveThatIsAway(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	if got := reach(tctx, platformtest.NewFake(), t.TempDir()); got != "" {
		t.Errorf("a folder that is there: %q", got)
	}
	if got := reach(tctx, platformtest.NewFake(), filepath.Join(t.TempDir(), "gone")); got != api.UnreachableFolder {
		t.Errorf("a folder that is gone: %q", got)
	}
	for letter := 'Z'; letter > 'D'; letter-- {
		drive := string(letter) + `:\`
		if _, err := os.Stat(drive); err != nil {
			if got := reach(tctx, platformtest.NewFake(), drive+`Refs`); got != api.UnreachableDrive {
				t.Errorf("a folder on %s, which is not there: %q", drive, got)
			}
			return
		}
	}
	t.Skip("every drive letter is taken")
}

func TestOnlyAFolderOutsideTheLibraryMayBeAdded(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	nav, set := browse.NewNavService(core.Browser), NewSettingsService(core)
	if loc, err := nav.Open(ctx, root); err != nil || !loc.MayAdd {
		t.Errorf("a folder outside the library: %+v, %v", loc, err)
	}
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	for _, path := range []string{root, filepath.Join(root, "sub")} {
		if loc, err := nav.Open(ctx, path); err != nil || loc.MayAdd {
			t.Errorf("%s, in the library: may add %v, %v", path, loc.MayAdd, err)
		}
	}
	if err := set.ExcludeDir(filepath.Join(root, "sub")); err != nil {
		t.Fatal(err)
	}
	if loc, _ := nav.Open(ctx, filepath.Join(root, "sub")); loc.MayAdd {
		t.Error("an excluded folder inside a library folder may not be added")
	}

	other := t.TempDir()
	core.DataDir = filepath.Join(other, "data")
	if loc, _ := nav.Open(ctx, other); loc.MayAdd {
		t.Error("a folder that holds the data folder may not be added")
	}
	core.DataDir = ""
	plat.DriveKinds[other] = "removable"
	if loc, _ := nav.Open(ctx, other); loc.MayAdd {
		t.Error("a folder on a removable drive may not be added")
	}
}

func TestARowSaysItsThumbnailFailed(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	nav, lib := browse.NewNavService(core.Browser), NewLibraryService(core)
	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	found, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
	if err != nil || len(found.IDs) < 2 {
		t.Fatalf("files: %+v, %v", found, err)
	}
	bad := c.FileID(found.IDs[0])
	if err := core.Lib.Ensure(ctx, []c.Job{{File: bad, Kind: c.JobThumbnail}}, false); err != nil {
		t.Fatal(err)
	}
	jobs, err := core.Lib.Take(ctx, []c.JobKind{c.JobThumbnail}, 1)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("taken: %+v, %v", jobs, err)
	}
	if err := core.Lib.Fail(ctx, jobs[0].ID, c.ErrDecodeFailed); err != nil {
		t.Fatal(err)
	}
	rows, err := lib.Rows(found.IDs[:2])
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows: %+v, %v", rows, err)
	}
	if rows[0].ThumbFailed != c.ErrDecodeFailed || rows[1].ThumbFailed != "" {
		t.Errorf("failed thumbnails: %q and %q, want %q and none", rows[0].ThumbFailed, rows[1].ThumbFailed, c.ErrDecodeFailed)
	}
}

func TestUseListingSendsTheCount(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var got []api.ListingStatus
	core.EmitListing(func(name string, data any) {
		if st, ok := data.(api.ListingStatus); ok && name == api.EvListingProgress {
			got = append(got, st)
		}
	})
	core.Scan.Listed(`C:\big`, 2000)
	core.Scan.Listed(`C:\big`, 4000)
	if len(got) != 2 || got[1].Files != 4000 || got[1].Path != `C:\big` || got[1].Rev.Rev <= got[0].Rev.Rev {
		t.Errorf("listing events: %+v", got)
	}
	d, err := core.Lib.EnsureDir(tctx, `C:\big`)
	if err != nil || got[1].Dir != int64(d.ID) {
		t.Errorf("the folder of the listing: %d, want %d (%v)", got[1].Dir, d.ID, err)
	}
}

// While a long first listing goes on, the folder as stored so far can be
// read: its files written until now, without reading the disk again.
func TestStoredShowsWhatAListingWroteSoFar(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	d, err := core.Lib.EnsureDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := core.Lib.UpsertScan(ctx, root, []c.ScanEntry{{Name: "a.png", Kind: c.KindImage}}); err != nil {
		t.Fatal(err)
	}
	loc, err := nav.Stored(ctx, int64(d.ID))
	if err != nil || loc.Dir.ID != int64(d.ID) || len(loc.Crumbs) == 0 {
		t.Fatalf("the stored folder: %+v, %v", loc, err)
	}
	res, err := NewLibraryService(core).Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
	if err != nil || len(res.IDs) != 1 {
		t.Errorf("its files so far: %v, %v; want the one written", res.IDs, err)
	}
	if _, err := nav.Stored(ctx, 99999); reason(err) != api.ReasonFolderUnknown {
		t.Errorf("an unknown folder: %v", err)
	}
}
