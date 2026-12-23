package outside

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/library/memlib"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	reason = apptest.Reason
)

type fakeMaker = apptest.FakeMaker

// Search with an image from outside the library (board 72): on a library
// folder of five real files with vectors, a folder outside it, the fake
// embedder (a vector per path) and the fake thumbnail maker, handed to the
// holder over a base as the assembly hands them.

const outsideModel = "embedder-fake"

const outsideDim = 16

type outsideRig struct {
	b       *base.Base
	o       *Outside
	plat    *platformtest.Fake
	svc     *OutsideService
	maker   *fakeMaker
	emb     *modeltest.FakeEmbedder
	noModel bool       // no embedder is in its role
	lib     string     // the library folder
	out     string     // a folder outside the library
	files   []c.FileID // a.png to e.png, by name
	mu      sync.Mutex
	drops   []api.OutsideDrop
	picked  string // what the folder dialog answers
}

func newOutsideRig(t *testing.T) *outsideRig {
	t.Helper()
	root := t.TempDir()
	r := &outsideRig{lib: filepath.Join(root, "lib"), out: filepath.Join(root, "out"), plat: platformtest.NewFake()}
	r.writeFiles(t)
	lib := memlib.New()
	r.b = apptest.NewBase(lib, r.plat, r.plat)
	r.b.DataDir = filepath.Join(root, "data")
	must(t, os.MkdirAll(r.b.DataDir, 0o755))
	r.fillLibrary(t, lib)
	r.useModel(t)
	r.maker = &fakeMaker{}
	r.b.Pick = func(string) (string, error) { return r.picked, nil }
	r.o = NewOutside(r.b, func(name string, data any) {
		if d, ok := data.(api.OutsideDrop); ok && name == api.EvOutsideImage {
			r.mu.Lock()
			r.drops = append(r.drops, d)
			r.mu.Unlock()
		}
	})
	r.o.Embedder = func() (c.Embedder, bool) { return r.emb, !r.noModel }
	r.o.Maker = func() MakeThumbnail { return r.maker.Thumbnail }
	r.svc = NewOutsideService(r.o)
	return r
}

// writeFiles writes the library's five images and, outside it, two
// images, a TIFF the fake maker cannot read and a text file.
func (r *outsideRig) writeFiles(t *testing.T) {
	t.Helper()
	for _, dir := range []string{r.lib, r.out} {
		must(t, os.MkdirAll(dir, 0o755))
	}
	for _, n := range []string{"a.png", "b.png", "c.png", "d.png", "e.png"} {
		must(t, os.WriteFile(filepath.Join(r.lib, n), []byte(n), 0o644))
	}
	for _, n := range []string{"x.png", "y.jpg", "bad.tif", "notes.txt"} {
		must(t, os.WriteFile(filepath.Join(r.out, n), []byte(n), 0o644))
	}
}

// fillLibrary makes the library folder and its rows.
func (r *outsideRig) fillLibrary(t *testing.T, lib *memlib.Library) {
	t.Helper()
	d, err := lib.EnsureDir(tctx, r.lib)
	must(t, err)
	must(t, lib.SetLibrary(tctx, d.ID, true))
	var entries []c.ScanEntry
	for _, n := range []string{"a.png", "b.png", "c.png", "d.png", "e.png"} {
		entries = append(entries, c.ScanEntry{Name: n, Kind: c.KindImage, Size: 1})
	}
	must(t, lib.UpsertScan(tctx, r.lib, entries))
	r.files, err = lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
}

// useModel stores the library's vectors, each its own path's but c.png's,
// which is x.png's, and makes the fake embedder, the one in the role.
func (r *outsideRig) useModel(t *testing.T) {
	t.Helper()
	vecs := vectors.NewMemory()
	for i, f := range r.files {
		key := filepath.Join(r.lib, string(rune('a'+i))+".png")
		if i == 2 {
			key = filepath.Join(r.out, "x.png")
		}
		must(t, vecs.PutVector(tctx, outsideModel, f, c.ViewRef{Kind: c.ViewImage}, modeltest.Vector(key, outsideDim)))
	}
	r.b.Held = vectors.NewLoader(vecs)
	r.b.Vectors = vecs
	r.emb = modeltest.NewFakeEmbedder(c.ModelInfo{ID: outsideModel, Producer: c.ProducerEmbedder, Inputs: []c.ViewKind{c.ViewImage}, Dim: outsideDim})
}

// drop drops paths on the search field and returns what the UI was told.
func (r *outsideRig) drop(t *testing.T, paths ...string) api.OutsideDrop {
	t.Helper()
	r.o.Dropped(tctx, paths)
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.drops) == 0 {
		t.Fatal("no event for the drop")
	}
	return r.drops[len(r.drops)-1]
}

// pastedLeft lists the pasted images' files in the data folder.
func (r *outsideRig) pastedLeft(t *testing.T) []string {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(r.b.DataDir, base.PastedPattern))
	must(t, err)
	return left
}

func TestAPastedImageIsReadSearchedAndNothingOfItKept(t *testing.T) {
	t.Parallel()
	r := newOutsideRig(t)
	r.plat.Clipboard = []byte("png of a screenshot")
	before, err := r.b.Vectors.CountVectors(tctx, outsideModel)
	must(t, err)
	img, err := r.svc.PasteImage()
	must(t, err)
	if img.Origin != api.OutsidePasted || img.Count != 1 || img.Outside != 1 || !img.Savable || img.Read || len(img.Files) != 0 {
		t.Fatalf("held: %+v", img)
	}
	read, err := r.svc.ReadOutside(img.ID)
	must(t, err)
	if !read.Read || read.Width != 4 || read.Height != 3 || read.Pictures != 1 {
		t.Errorf("read: %+v", read)
	}
	if left := r.pastedLeft(t); len(left) != 0 {
		t.Errorf("the pasted image's file must be removed after reading: %v", left)
	}
	found, err := r.svc.FindSimilarOutside(tctx, api.OutsideQuery{ID: img.ID})
	must(t, err)
	if len(found.Files) != 5 || found.InScope != 5 || found.Read != 5 {
		t.Errorf("found: %d files, %d in scope, %d read", len(found.Files), found.InScope, found.Read)
	}
	after, err := r.b.Vectors.CountVectors(tctx, outsideModel)
	must(t, err)
	all, err := r.b.Lib.QueryIDs(tctx, c.Query{WholeLibrary: true, ShowHidden: true})
	must(t, err)
	if after != before || len(all) != 5 {
		t.Errorf("nothing may be stored: %d vectors before, %d after; %d files", before, after, len(all))
	}
	if r.maker.Calls.Load() != 1 {
		t.Errorf("the worker made %d pictures, want 1: read once", r.maker.Calls.Load())
	}
}

func TestADroppedImageFindsTheMostAlikeFirst(t *testing.T) {
	t.Parallel()
	r := newOutsideRig(t)
	x := filepath.Join(r.out, "x.png")
	d := r.drop(t, x)
	if d.Reason != "" || d.Image.Name != "x.png" || d.Image.From != r.out || d.Image.Outside != 1 {
		t.Fatalf("drop: %+v", d)
	}
	found, err := r.svc.FindSimilarOutside(tctx, api.OutsideQuery{ID: d.Image.ID})
	must(t, err)
	if len(found.Files) == 0 || found.Files[0].Name != "c.png" || found.Similarity[0] < 0.99 {
		t.Fatalf("the file with x.png's vector must come first: %+v", found)
	}
	if !slices.Contains(r.plat.HandedOver, x) {
		t.Error("the dropped file must be handed to the worker through the file log")
	}
}

func TestADroppedLibraryFileIsSearchedByItsStoredVector(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newOutsideRig(t)
	d := r.drop(t, filepath.Join(r.lib, "C.PNG"), filepath.Join(r.out, "x.png"))
	if d.Image.Count != 2 || d.Image.Outside != 1 || len(d.Image.Files) != 1 || d.Image.Files[0] != int64(r.files[2]) || d.Image.Savable {
		t.Fatalf("drop: %+v", d.Image)
	}
	found, err := r.svc.FindSimilarOutside(tctx, api.OutsideQuery{ID: d.Image.ID})
	must(t, err)
	for _, f := range found.Files {
		if f.ID == int64(r.files[2]) {
			t.Error("a library file searched with is left out of what is found")
		}
	}
	if found.InScope != 4 {
		t.Errorf("in scope %d, want 4", found.InScope)
	}
	only := r.drop(t, filepath.Join(r.lib, "a.png"))
	if only.Image.Outside != 0 || len(only.Image.Files) != 1 {
		t.Errorf("a library file alone is a plain find similar: %+v", only.Image)
	}
}

func TestWhatADropOrAPasteRefuses(t *testing.T) {
	t.Parallel()
	r := newOutsideRig(t)
	if d := r.drop(t, filepath.Join(r.out, "notes.txt")); d.Reason != api.ReasonNotImage {
		t.Errorf("a text file: %q", d.Reason)
	}
	for _, name := range []string{"scan.BMP", "study.psd", "shot.cr3", "board.pur", "painting.kra", "photo.heic"} {
		if d := r.drop(t, filepath.Join(r.out, "a.png"), filepath.Join(r.out, name)); d.Reason != api.ReasonNotSearched {
			t.Errorf("%s: %q, want not_searched", name, d.Reason)
		}
	}
	many := make([]string, api.OutsideMost+1)
	for i := range many {
		many[i] = filepath.Join(r.out, fmt.Sprintf("%d.png", i))
	}
	if d := r.drop(t, many...); d.Reason != api.ReasonTooMany || d.Values["most"] != "20" {
		t.Errorf("21 images: %+v", d)
	}
	if _, err := r.svc.PasteImage(); reason(err) != api.ReasonNoPicture {
		t.Errorf("an empty clipboard: %v", err)
	}
	r.noModel = true
	if got := r.svc.OutsideReady(); got != api.ReasonNoEmbedder {
		t.Errorf("ready without the model: %q", got)
	}
	if d := r.drop(t, filepath.Join(r.out, "x.png")); d.Reason != api.ReasonNoEmbedder {
		t.Errorf("a drop without the model: %q", d.Reason)
	}
	r.plat.Clipboard = []byte("png")
	if _, err := r.svc.PasteImage(); reason(err) != api.ReasonNoEmbedder {
		t.Errorf("a paste without the model: %v", err)
	}
}

func TestAnImageThatCannotBeReadKeepsNothing(t *testing.T) {
	t.Parallel()
	r := newOutsideRig(t)
	d := r.drop(t, filepath.Join(r.out, "bad.tif"))
	if _, err := r.svc.ReadOutside(d.Image.ID); reason(err) != api.ReasonCannotRead {
		t.Errorf("a file the worker cannot decode: %v", err)
	}
	if _, err := r.svc.FindSimilarOutside(tctx, api.OutsideQuery{ID: d.Image.ID}); reason(err) != api.ReasonCannotRead {
		t.Errorf("searched after: %v", err)
	}
	r.plat.Clipboard = []byte("not a picture")
	img, err := r.svc.PasteImage()
	must(t, err)
	r.maker.Err = &c.WorkerError{Code: c.ErrDecodeFailed, Message: "no"}
	if _, err := r.svc.ReadOutside(img.ID); reason(err) != api.ReasonCannotRead {
		t.Errorf("a pasted image the worker cannot decode: %v", err)
	}
	if left := r.pastedLeft(t); len(left) != 0 {
		t.Errorf("the pasted image's file must be removed after a failure too: %v", left)
	}
}

func TestSaveWritesANewFileAndNeverOverOne(t *testing.T) {
	t.Parallel()
	r := newOutsideRig(t)
	r.picked = r.out
	r.plat.Clipboard = []byte("png bytes")
	img, err := r.svc.PasteImage()
	must(t, err)
	saved, err := r.svc.SaveOutside(img.ID, "Save", "x")
	if err != nil || saved.Name != "x (2).png" {
		t.Fatalf("a pasted image next to x.png: %+v, %v", saved, err)
	}
	r.savedHasItsRow(t, saved)
	body, err := os.ReadFile(filepath.Join(r.out, "x (2).png"))
	if err != nil || string(body) != "png bytes" {
		t.Errorf("written: %q, %v", body, err)
	}
	if body, _ := os.ReadFile(filepath.Join(r.out, "x.png")); string(body) != "x.png" {
		t.Error("x.png must stay as it was")
	}
	d := r.drop(t, filepath.Join(r.out, "y.jpg"))
	r.picked = r.lib
	saved, err = r.svc.SaveOutside(d.Image.ID, "Save", "")
	if err != nil || saved.Path != filepath.Join(r.lib, "y.jpg") || saved.Dir == 0 {
		t.Fatalf("a dropped file is copied: %+v, %v", saved, err)
	}
	r.savedHasItsRow(t, saved)
	r.picked = ""
	if saved, err := r.svc.SaveOutside(d.Image.ID, "Save", ""); err != nil || saved.Path != "" {
		t.Errorf("a cancelled dialog: %+v, %v", saved, err)
	}
}

// savedHasItsRow checks the saved file has its row at once, in its
// folder's, so the tab can become its Find similar (board 72).
func (r *outsideRig) savedHasItsRow(t *testing.T, saved api.OutsideSaved) {
	t.Helper()
	if saved.File == 0 || saved.Dir == 0 {
		t.Fatalf("the saved file and its folder need rows: %+v", saved)
	}
	files, err := r.b.Lib.Files(tctx, []c.FileID{c.FileID(saved.File)})
	must(t, err)
	if len(files) != 1 || files[0].Name != saved.Name || int64(files[0].Dir) != saved.Dir {
		t.Errorf("the saved file's row: %+v for %+v", files, saved)
	}
}

func TestForgottenImagesAreGoneAndTheirPicturesToo(t *testing.T) {
	t.Parallel()
	r := newOutsideRig(t)
	d := r.drop(t, filepath.Join(r.out, "x.png"))
	_, err := r.svc.ReadOutside(d.Image.ID)
	must(t, err)
	h := http.HandlerFunc(r.o.ServePicture)
	url := fmt.Sprintf("%s%d/0", api.RouteOutside, d.Image.ID)
	if rec := fetch(h, url); rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "webp of ") {
		t.Errorf("the picture: %d %q", rec.Code, rec.Body.String())
	}
	if rec := fetch(h, fmt.Sprintf("%s%d/1", api.RouteOutside, d.Image.ID)); rec.Code != http.StatusNotFound {
		t.Errorf("a picture past the last: %d", rec.Code)
	}
	r.svc.ForgetOutside(d.Image.ID)
	if rec := fetch(h, url); rec.Code != http.StatusNotFound {
		t.Errorf("the picture after the tab closed: %d", rec.Code)
	}
	if _, err := r.svc.FindSimilarOutside(tctx, api.OutsideQuery{ID: d.Image.ID}); reason(err) != api.ReasonOutsideGone {
		t.Errorf("searched after the tab closed: %v", err)
	}
}

func TestPastedFilesLeftOverAreRemovedAtTheStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	left := filepath.Join(dir, "reflib-pasted-123.png")
	must(t, os.WriteFile(left, []byte("x"), 0o644))
	keep := []string{filepath.Join(dir, "library.db"), filepath.Join(dir, "pasted-1.png")} // the second the owner's
	for _, k := range keep {
		must(t, os.WriteFile(k, []byte("x"), 0o644))
	}
	base.DropStaleScratch(dir)
	if _, err := os.Stat(left); !os.IsNotExist(err) {
		t.Error("a pasted image's file left over must be removed")
	}
	for _, k := range keep {
		if _, err := os.Stat(k); err != nil {
			t.Errorf("%s was removed", k)
		}
	}
}

// fetch is what h answers a GET of url.
func fetch(h http.Handler, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}
