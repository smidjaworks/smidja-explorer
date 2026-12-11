package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// scanTwin lists one file of size 10 and MD5 m1 in dir.
func scanTwin(t *testing.T, k *Core, dir, name string) c.FileID {
	t.Helper()
	ctx := tctx
	at := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	must(t, k.Lib.UpsertScan(ctx, dir, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 10, CreatedAt: at, ModifiedAt: at}}))
	d, err := k.Lib.DirByPath(ctx, dir)
	must(t, err)
	found, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}})
	must(t, err)
	rows, err := k.Lib.Files(ctx, found)
	must(t, err)
	for _, f := range rows {
		if f.Name == name {
			must(t, k.Lib.SetProbe(ctx, f.ID, c.ProbeInfo{Width: 1, Height: 1, MD5: "m1"}))
			return f.ID
		}
	}
	t.Fatalf("%s has no row", name)
	return 0
}

// libraryRoot is a new folder made a library folder: the list of missing
// files covers the library folders only.
func libraryRoot(t *testing.T, k *Core) string {
	t.Helper()
	root := t.TempDir()
	d, err := k.Lib.EnsureDir(tctx, root)
	must(t, err)
	must(t, k.Lib.SetLibrary(tctx, d.ID, true))
	return root
}

// A file that came back matching two missing files is listed with both,
// and the owner's choice gives it the row chosen; the other stays missing.
func TestIdentityChoicesAreListedAndChosen(t *testing.T) {
	t.Parallel()
	ctx := tctx
	k := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	root := libraryRoot(t, k)
	ev := &events{}
	k.Scans.Emit = ev.Add
	lib := NewLibraryService(k)
	a := scanTwin(t, k, filepath.Join(root, "Armor"), "armor-front.png")
	b := scanTwin(t, k, filepath.Join(root, "Old", "Armor"), "armor-front.png")
	must(t, k.Lib.MarkMissing(ctx, []c.FileID{a, b})) // one marking: they went missing at the same time
	found := scanTwin(t, k, filepath.Join(root, "2026", "Armor"), "armor-front.png")
	k.Origins.Probed(ctx, found)
	if ev.Count(api.EvDirsChanged) == 0 {
		t.Error("a tie did not name its folder")
	}

	got, err := lib.IdentityChoices()
	must(t, err)
	if len(got) != 1 || got[0].File.ID != int64(found) || got[0].File.DirPath != filepath.Join(root, "2026", "Armor") ||
		len(got[0].Candidates) != 2 || got[0].Candidates[0].DirPath == "" {
		t.Fatalf("choices %+v", got)
	}
	if since := got[0].Candidates[0].MissingMs; since == 0 || got[0].Candidates[1].MissingMs != since {
		t.Errorf("missing since %+v", got[0].Candidates)
	}
	must(t, lib.ResolveIdentityChoice(int64(found), int64(a)))
	path, err := k.Lib.Path(ctx, a)
	must(t, err)
	if path != filepath.Join(root, "2026", "Armor", "armor-front.png") {
		t.Errorf("the row chosen is at %s", path)
	}
	if n, _ := lib.MissingCount(); n != 1 {
		t.Errorf("missing after the choice: %d, want the other one", n)
	}
	if left, _ := lib.IdentityChoices(); len(left) != 0 {
		t.Errorf("choices left: %+v", left)
	}
	var apiErr *api.APIError
	if err := lib.ResolveIdentityChoice(int64(found), 0); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonChoiceUnknown {
		t.Errorf("a choice made twice: %v", err)
	}
}

// "None of these" keeps the file as a new file and every candidate missing.
func TestIdentityChoiceOfNoneKeepsANewFile(t *testing.T) {
	t.Parallel()
	ctx := tctx
	k := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	root := libraryRoot(t, k)
	lib := NewLibraryService(k)
	a := scanTwin(t, k, filepath.Join(root, "one"), "x.png")
	b := scanTwin(t, k, filepath.Join(root, "two"), "x.png")
	must(t, k.Lib.MarkMissing(ctx, []c.FileID{a, b})) // one marking: they went missing at the same time
	found := scanTwin(t, k, filepath.Join(root, "three"), "x.png")
	k.Origins.Probed(ctx, found)
	must(t, lib.ResolveIdentityChoice(int64(found), 0))
	if n, _ := lib.MissingCount(); n != 2 {
		t.Errorf("missing: %d, want 2", n)
	}
	if left, _ := lib.IdentityChoices(); len(left) != 0 {
		t.Errorf("choices left: %+v", left)
	}
}

// Of two candidates alike in name and folder name, the one that went
// missing later takes the file, and the owner is not asked.
func TestIdentityTakesTheFileMissingLast(t *testing.T) {
	t.Parallel()
	ctx := tctx
	root := t.TempDir()
	mem := memlib.New()
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	mem.SetClock(func() time.Time { return now })
	k := NewCore(mem, platformtest.NewFake(), platformtest.NewFake(), aRun())
	lib := NewLibraryService(k)
	a := scanTwin(t, k, filepath.Join(root, "one", "pics"), "x.png")
	b := scanTwin(t, k, filepath.Join(root, "two", "pics"), "x.png")
	must(t, k.Lib.MarkMissing(ctx, []c.FileID{b}))
	now = now.Add(time.Microsecond)
	must(t, k.Lib.MarkMissing(ctx, []c.FileID{a}))
	found := scanTwin(t, k, filepath.Join(root, "three", "pics"), "x.png")
	var seen []c.Seen
	k.SeenOutside = func(_ context.Context, s []c.Seen) { seen = append(seen, s...) }
	k.Origins.Probed(ctx, found)
	path, err := k.Lib.Path(ctx, a)
	must(t, err)
	if path != filepath.Join(root, "three", "pics", "x.png") {
		t.Errorf("the row missing last is at %s", path)
	}
	if len(seen) != 1 || seen[0].Op != c.SeenMoved || seen[0].From != filepath.Join(root, "one", "pics", "x.png") || seen[0].Path != path {
		t.Errorf("the file log is told %+v, want a move from one to three", seen)
	}
	if left, _ := lib.IdentityChoices(); len(left) != 0 {
		t.Errorf("choices: %+v", left)
	}
}
