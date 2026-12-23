package modelmanager

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/testkit"
)

// Files got by hand (board 87): found by size when the screen is read,
// taken without the network on Accept.

// dtoOf is an entry as the screen reads it now.
func dtoOf(t *testing.T, m *Manager, id string) api.Model {
	t.Helper()
	st, err := m.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range st.Models {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("%s is not on the screen", id)
	return api.Model{}
}

func TestTheScreenSaysWhatEachEntryIsAndWhereItsFilesGo(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	m, _, _ := newTestManager(t)
	st, err := m.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	root := m.rootPath(context.Background())
	for _, d := range st.Models {
		if d.About == "" || d.Homepage == "" || d.Manual == "" || len(d.Files) == 0 || d.InPlace != api.InPlaceNone {
			t.Errorf("%s: %+v", d.ID, d)
		}
		for _, l := range d.Licences {
			if l.LicenceURL == "" {
				t.Errorf("%s: %s has no licence page", d.ID, l.Part)
			}
		}
		for _, f := range d.Files {
			if f.URL == "" || f.Size <= 0 || len(f.SHA256) != 64 || f.Found != api.FileMissing {
				t.Errorf("%s: %+v", d.ID, f)
			}
		}
	}
	pack := dtoOf(t, m, "gpu-pack-1.32.0")
	if want := filepath.Join(root, "runtime", "1.32.0", "download"); pack.Folder != want {
		t.Errorf("the pack's archives go in %s, want %s", pack.Folder, want)
	}
	if d := dtoOf(t, m, "joytag-v1"); d.Folder != filepath.Join(root, "models", "joytag-v1") {
		t.Errorf("JoyTag's files go in %s", d.Folder)
	}
}

func TestFilesPutInPlaceAreFoundBySize(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	e := d.e
	e.ID = "test-two"
	e.Files = append(slices.Clone(e.Files), models.File{Name: "tags.csv", URL: d.url + "/tags.csv", Size: 5, SHA256: sha([]byte("a,b,c"))})
	offer(d.m, e)
	dir := models.HandDir(d.m.rootPath(context.Background()), e)

	if got := dtoOf(t, d.m, e.ID); got.InPlace != api.InPlaceNone || got.InTheWay != "" {
		t.Fatalf("before: %+v", got)
	}
	writeFile(t, dir, "tags.csv", "x,y,z") // the size is all that is looked at
	if got := dtoOf(t, d.m, e.ID); got.InPlace != api.InPlaceSome || got.Files[1].Found != api.FileInPlace || got.Files[0].Found != api.FileMissing {
		t.Fatalf("one of two: %+v", got)
	}
	writeFile(t, dir, "model.onnx", string(testBody))
	if got := dtoOf(t, d.m, e.ID); got.InPlace != api.InPlaceAll {
		t.Fatalf("both: %+v", got)
	}
	writeFile(t, dir, "model.onnx", "the owner's own")
	if got := dtoOf(t, d.m, e.ID); got.InPlace != api.InPlaceSome || got.InTheWay != "model.onnx" || got.Files[0].Found != api.FileInTheWay {
		t.Fatalf("in the way: %+v", got)
	}
	if len(d.srv.asked()) != 0 {
		t.Fatal("looking at the files asked the network")
	}
}

func TestAcceptWithEveryFileInPlaceFetchesNothing(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	writeFile(t, filepath.Dir(d.file()), "model.onnx", string(testBody))
	var mu sync.Mutex
	var details []string
	d.m.Emit = func(name string, data any) {
		ev, ok := data.(api.ModelsChanged)
		if name != api.EvModelsChanged || !ok || ev.ID != d.e.ID {
			return
		}
		if row, err := d.lib.Model(context.Background(), ev.ID); err == nil {
			mu.Lock()
			details = append(details, string(row.State)+"/"+row.StateDetail)
			mu.Unlock()
		}
	}
	d.download(t)
	settle(t, d.m)
	if asked := d.srv.asked(); len(asked) != 0 {
		t.Fatalf("fetched %v", asked)
	}
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelChecking || row.LicenceAccepted.IsZero() {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Contains(details, string(c.ModelDownloading)+"/"+models.DetailInPlace) {
		t.Fatalf("the download did not say it took the files in place: %v", details)
	}
	if got := dtoOf(t, d.m, d.e.ID); got.InPlace != "" || got.Files[0].Found != "" {
		t.Fatalf("an installed entry's files are looked at: %+v", got)
	}
}

func TestShowFilesMakesTheFolderAndOpensIt(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	if err := d.m.ShowFiles(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(d.file())
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("the folder was not made: %v", err)
	}
	if !slices.Contains(d.plat.Opened, dir) {
		t.Fatalf("opened %v, want %s", d.plat.Opened, dir)
	}
	if err := d.m.ShowFiles(context.Background(), "no-such-model"); apptest.Reason(err) != api.ReasonModelUnknown {
		t.Fatalf("an unknown entry: %v", err)
	}
}
