package app

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
)

// heard collects the library.scan events of a core.
func heard(core *Core) func() []api.ScanStatus {
	var mu sync.Mutex
	var got []api.ScanStatus
	core.Scans.Emit = func(_ string, data any) {
		mu.Lock()
		defer mu.Unlock()
		if st, ok := data.(api.ScanStatus); ok {
			got = append(got, st)
		}
	}
	return func() []api.ScanStatus {
		mu.Lock()
		defer mu.Unlock()
		return append([]api.ScanStatus(nil), got...)
	}
}

func TestAddLibraryDirWalksTheFolder(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	events := heard(core)
	set, nav := NewSettingsService(core), browse.NewNavService(core.Browser)

	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()

	dirs, err := set.LibraryDirs()
	if err != nil || len(dirs) != 1 {
		t.Fatalf("library folders: %+v, %v", dirs, err)
	}
	if d := dirs[0]; d.Path != root || d.Files != 4 || d.State != api.ScanWatching {
		t.Errorf("after the walk: %+v, want 4 files and watching", d)
	}
	got := events()
	if n := len(got); n < 3 || got[0].State != api.ScanWaiting || got[1].State != api.ScanScanning ||
		got[n-2].State != api.ScanReady || got[n-1].State != api.ScanWatching || got[n-1].Files != 4 || got[n-1].Rev.Rev <= got[0].Rev.Rev {
		t.Errorf("events: %+v", got)
	}

	roots, err := nav.Roots()
	if err != nil || len(roots.Library) != 1 || roots.Library[0].Path != root || !roots.Library[0].Library {
		t.Errorf("the tree must pin the library folder: %+v, %v", roots.Library, err)
	}
	if boot, _ := NewAppService("t", NewWorkerHost(nil, nil), core).Boot(); boot.FirstRun || len(boot.Settings.LibraryDirs) != 1 {
		t.Errorf("boot: first run %v, folders %v", boot.FirstRun, boot.Settings.LibraryDirs)
	}

	// Adding it again changes nothing.
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 1 {
		t.Errorf("added twice: %+v", dirs)
	}
}

func TestAddLibraryDirRefusals(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	set := NewSettingsService(core)
	sub := filepath.Join(root, "sub")
	nas, usb := t.TempDir(), t.TempDir()
	plat.DriveKinds[nas], plat.DriveKinds[usb] = "network", "removable"
	core.DataDir = filepath.Join(root, "sub", "data")

	for path, want := range map[string]string{
		"relative":                    api.ReasonPathNotFull,
		filepath.Join(root, "gone"):   api.ReasonFolderMissing,
		filepath.Join(root, "a.png"):  api.ReasonFolderMissing,
		nas:                           api.ReasonNetworkDrive,
		usb:                           api.ReasonRemovableDrive,
		core.DataDir:                  api.ReasonFolderMissing, // not there yet
		sub:                           api.ReasonLibraryInData, // above the data folder
		filepath.Join(nas, "missing"): api.ReasonFolderMissing,
	} {
		if got := reason(set.AddLibraryDir(path)); got != want {
			t.Errorf("%s: refused with %q, want %q", path, got, want)
		}
	}
	if err := os.MkdirAll(filepath.Join(core.DataDir, "below"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{core.DataDir, filepath.Join(core.DataDir, "below")} {
		if got := reason(set.AddLibraryDir(path)); got != api.ReasonLibraryInData {
			t.Errorf("%s: refused with %q, want the data folder", path, got)
		}
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 0 {
		t.Errorf("a refused folder was marked: %+v", dirs)
	}
}

// A library folder never meets the models folder: the models folder
// itself, one inside it and one above it are refused (board 160).
func TestALibraryFolderMeetingTheModelsFolderIsRefused(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	set := NewSettingsService(core)
	models := filepath.Join(root, "sub", "models")
	for _, dir := range []string{filepath.Join(models, "below"), filepath.Join(root, "free")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	core.ModelsDir = func() string { return models }
	nav := browse.NewNavService(core.Browser)
	if loc, err := nav.Open(tctx, filepath.Join(root, "free")); err != nil || !loc.MayAdd {
		t.Errorf("a folder apart from the app's is not offered: %v", err)
	}
	for _, path := range []string{models, filepath.Join(models, "below"), filepath.Join(root, "sub")} {
		if got := reason(set.AddLibraryDir(path)); got != api.ReasonLibraryInModels {
			t.Errorf("%s: refused with %q, want the models folder", path, got)
		}
		if loc, err := nav.Open(tctx, path); err != nil || loc.MayAdd {
			t.Errorf("%s: the banner offers to add it (%v)", path, err)
		}
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 0 {
		t.Errorf("a refused folder was marked: %+v", dirs)
	}
}

func TestLibraryFoldersInsideOneAnother(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	set := NewSettingsService(core)
	sub := filepath.Join(root, "sub")

	if err := set.AddLibraryDir(sub); err != nil {
		t.Fatal(err)
	}
	// The folder above takes the one below in.
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	dirs, _ := set.LibraryDirs()
	if len(dirs) != 1 || dirs[0].Path != root {
		t.Fatalf("the parent must replace its subfolder: %+v", dirs)
	}
	if got := reason(set.AddLibraryDir(sub)); got != api.ReasonAlreadyLibrary {
		t.Errorf("a folder inside a library folder: %q", got)
	}
}

func TestRemoveLibraryDirKeepsTheRows(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	set, nav, lib := NewSettingsService(core), browse.NewNavService(core.Browser), NewLibraryService(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if err := set.RemoveLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 0 {
		t.Errorf("still listed: %+v", dirs)
	}
	loc, err := nav.Open(ctx, root)
	if err != nil || loc.Dir.Library {
		t.Fatalf("the folder must open as a plain one: %+v, %v", loc.Dir, err)
	}
	if res, _ := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Recursive: true}); len(res.IDs) != 4 {
		t.Errorf("files after removing the folder from the library: %v", res.IDs)
	}
	if err := set.RemoveLibraryDir(root); err != nil {
		t.Errorf("removing it twice: %v", err)
	}
}

func TestALibraryFolderThatIsAwayKeepsItsFiles(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	set, lib := NewSettingsService(core), NewLibraryService(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if err := os.Rename(root, root+"-away"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Rename(root+"-away", root) }()

	if err := lib.Rescan(); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	dirs, _ := set.LibraryDirs()
	if len(dirs) != 1 || dirs[0].State != api.ScanMissing || dirs[0].Files != 4 {
		t.Errorf("a folder that is away: %+v, want missing with its 4 files", dirs)
	}
}

func TestPickFolder(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	set := NewSettingsService(core)
	if _, err := set.PickFolder("t"); reason(err) != api.ReasonNotBuilt {
		t.Errorf("without a dialog: %v", err)
	}
	core.Pick = func(title string) (string, error) { return `C:\` + title, nil }
	if got, err := set.PickFolder("x"); err != nil || got != `C:\x` {
		t.Errorf("picked %q, %v", got, err)
	}
	core.Pick = func(string) (string, error) { return "", errors.New("cancelled") }
	if got, err := set.PickFolder("x"); err != nil || got != "" {
		t.Errorf("a cancelled dialog: %q, %v", got, err)
	}
}
