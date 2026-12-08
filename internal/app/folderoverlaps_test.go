package app

import (
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// An overlap made before it was refused is listed for Settings › Folders,
// whichever folder holds the other, in both stores; nothing is refused or
// changed for it (board 160).
func TestOverlapsMadeBeforeAreListed(t *testing.T) {
	t.Parallel()
	for name, open := range map[string]func(t *testing.T) c.Library{
		"memory": func(*testing.T) c.Library { return memlib.New() },
		"sqlite": func(t *testing.T) c.Library {
			lib, err := sqlitelib.Open(tctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = lib.Close() })
			return lib
		},
	} {
		t.Run(name, func(t *testing.T) { overlapsListed(t, open(t)) })
	}
}

func overlapsListed(t *testing.T, lib c.Library) {
	plat := platformtest.NewFake()
	core := NewCore(lib, plat, plat, aRun())
	set := NewSettingsService(core)
	root := t.TempDir()
	art, models, apart := filepath.Join(root, "art"), filepath.Join(root, "models"), filepath.Join(root, "apart")
	refs := filepath.Join(models, "refs")
	core.DataDir = filepath.Join(art, ".reflib")
	core.ModelsDir = func() string { return models } // the models folder holds the library folder
	for _, path := range []string{art, refs, apart} {
		d, err := lib.EnsureDir(tctx, path)
		if err == nil {
			err = lib.SetLibrary(tctx, d.ID, true)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := set.FolderOverlaps()
	if err != nil {
		t.Fatal(err)
	}
	want := []api.FolderOverlap{
		{Library: art, Folder: core.DataDir, Which: api.OverlapData, Inside: true},
		{Library: refs, Folder: models, Which: api.OverlapModels, Inside: false},
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("overlaps %+v, want %+v", got, want)
	}
	for _, o := range got {
		if o.Library == apart {
			t.Errorf("a library folder apart is listed: %+v", o)
		}
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 3 {
		t.Errorf("the library folders changed: %+v", dirs)
	}
}
