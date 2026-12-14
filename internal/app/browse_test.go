package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/extensions/canvas"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

func newCore(t *testing.T) (*Core, *platformtest.Fake, string) {
	t.Helper()
	root := t.TempDir()
	for name, body := range map[string]string{"a.png": "png-bytes", "b.tif": "t", "notes.txt": "n", "sub/c.jpg": "c"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plat := platformtest.NewFake()
	return NewCore(memlib.New(), plat, plat, aRun()), plat, root
}

// newBareCore is newCore with no folder on disk, for the tests that use
// neither the folder nor the fake platform.
func newBareCore(t *testing.T) *Core {
	t.Helper()
	plat := platformtest.NewFake()
	return NewCore(memlib.New(), plat, plat, aRun())
}

// memThumbs gives k thumbnails kept in memory and made by maker, as the
// shell makes them over the library and the owner's files, and returns
// their store.
func memThumbs(k *Core, maker thumbwork.ThumbMaker) *thumbs.Memory {
	store := thumbs.NewMemory()
	k.Thumbs = thumbwork.NewThumbs(store, maker, k.Lib, k.Files)
	return store
}

func TestOpenQueryRows(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	nav, lib := browse.NewNavService(core.Browser), NewLibraryService(core)

	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if loc.Dir.Path != root || len(loc.Dirs) != 1 || loc.Dirs[0].Name != "sub" {
		t.Fatalf("location: %+v", loc)
	}
	if n := len(loc.Crumbs); n < 2 || loc.Crumbs[n-1].ID != loc.Dir.ID || loc.Crumbs[0].Parent != 0 {
		t.Errorf("crumbs must run from the drive root to the folder: %+v", loc.Crumbs)
	}
	if !loc.Dir.HasChildren || !loc.Dir.CanBeLibrary {
		t.Errorf("folder flags: %+v", loc.Dir)
	}

	res, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := lib.Rows(res.IDs)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows: %+v, %v", rows, err)
	}
	if rows[0].Name != "a.png" || rows[0].Kind != "image" || rows[0].Previewed || rows[0].Size != 9 || rows[0].CreatedMs == 0 {
		t.Errorf("a.png: %+v", rows[0])
	}
	if !rows[1].Previewed {
		t.Errorf("a TIFF needs a preview: %+v", rows[1])
	}
	if len(res.Times) != 0 {
		t.Errorf("by name the files come without dates: %v", res.Times)
	}
	byDate, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "modified"}}})
	if err != nil || len(byDate.Times) != len(byDate.IDs) {
		t.Fatalf("by date: %+v, %v", byDate, err)
	}
	if dated, _ := lib.Rows(byDate.IDs[:1]); byDate.Times[0] != dated[0].ModifiedMs || dated[0].ModifiedMs == 0 {
		t.Errorf("the first file's date is %d, its row says %d", byDate.Times[0], dated[0].ModifiedMs)
	}
	if next, _ := lib.Query(ctx, api.Filter{}); next.Token <= res.Token {
		t.Errorf("tokens must go up: %d then %d", res.Token, next.Token)
	}

	// The subfolder opens by ID and lists its own file.
	sub, err := nav.OpenDir(ctx, loc.Dirs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := lib.Query(ctx, api.Filter{Dirs: []int64{sub.Dir.ID}}); len(res.IDs) != 1 {
		t.Errorf("subfolder files: %v", res.IDs)
	}
	if sub.Dir.HasChildren {
		t.Errorf("a listed folder with no subfolders still shows an expander")
	}

	// Detail and reveal.
	d, err := lib.Detail(rows[0].ID)
	if err != nil || d.Path != filepath.Join(root, "a.png") {
		t.Errorf("detail: %+v, %v", d, err)
	}
	if err := lib.Reveal(rows[0].ID); err != nil || len(plat.Revealed) != 1 || plat.Revealed[0] != d.Path {
		t.Errorf("reveal: %v, %v", err, plat.Revealed)
	}

	// Errors carry a code the UI can branch on.
	if _, err := nav.Open(ctx, filepath.Join(root, "nope")); code(err) != api.APINotFound {
		t.Errorf("a missing folder: %v", err)
	}
	if _, err := nav.Open(ctx, "relative"); code(err) != api.APIInvalid {
		t.Errorf("a relative path: %v", err)
	}
	if _, err := lib.Query(ctx, api.Filter{SimilarTo: 1}); code(err) != api.APIUnavailable {
		t.Errorf("similarity before it exists: %v", err)
	}
}

func TestRootsAndAddLibraryDir(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	plat.PlaceList = []c.Place{{Kind: "known", Name: "Pictures", Path: root}, {Kind: "drive", Name: "Z:", Path: filepath.Join(root, "sub")}}
	plat.DriveKinds[filepath.Join(root, "sub")] = "network"

	roots, err := nav.Roots()
	if err != nil || len(roots.Known) != 1 || len(roots.Drives) != 1 || roots.Known[0].Name != "Pictures" {
		t.Fatalf("roots: %+v, %v", roots, err)
	}
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Errorf("a fixed drive was refused: %v", err)
	}
	if roots.Drives[0].CanBeLibrary {
		t.Errorf("a network drive is offered as a library folder")
	}
	if err := NewSettingsService(core).AddLibraryDir(filepath.Join(root, "sub")); code(err) != api.APIInvalid {
		t.Errorf("a network drive was accepted: %v", err)
	}
	kids, err := nav.Children(tctx, roots.Known[0].ID)
	if err != nil || len(kids) != 1 || !kids[0].Library {
		t.Errorf("children inherit the library flag: %+v, %v", kids, err)
	}
}

func TestGoneSubfolderIsNotShown(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	if _, err := nav.Open(ctx, root); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "sub")); err != nil {
		t.Fatal(err)
	}
	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(loc.Dirs) != 0 || loc.Dir.HasChildren {
		t.Errorf("a deleted subfolder is still shown: %+v", loc)
	}
}

func TestFileRoute(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	loc, _ := browse.NewNavService(core.Browser).Open(ctx, root)
	res, _ := NewLibraryService(core).Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})

	h := core.Routes(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	ok := get("/file/" + strconv.FormatInt(res.IDs[0], 10))
	if ok.Code != 200 || ok.Body.String() != "png-bytes" || ok.Header().Get("Content-Type") != "image/png" {
		t.Errorf("file: %d %q %q", ok.Code, ok.Body.String(), ok.Header().Get("Content-Type"))
	}
	if ok.Header().Get("Content-Security-Policy") == "" || ok.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("a served file must be sandboxed: %v", ok.Header())
	}
	// notes.txt sorts last by name: anything but an image or a video is refused.
	if got := get("/file/" + strconv.FormatInt(res.IDs[len(res.IDs)-1], 10)).Code; got != http.StatusUnsupportedMediaType {
		t.Errorf("a text file: got %d, want 415", got)
	}
	for path, want := range map[string]int{
		"/file/999999":          404,
		"/file/abc":             400,
		"/file/..%2f..%2fx.png": 400,
		"/index.html":           http.StatusTeapot, // everything else goes to the UI's assets
	} {
		if got := get(path).Code; got != want {
			t.Errorf("%s: got %d, want %d", path, got, want)
		}
	}
	page := get("/index.html").Header().Get("Content-Security-Policy")
	if page != canvas.PagePolicy("http://example.com") {
		t.Errorf("the page's policy: %q", page)
	}
}

func TestAnErrorCarriesItsReasonAndValues(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	missing := filepath.Join(root, "nope")

	_, err := nav.Open(tctx, missing)
	e := apptest.APIError(err)
	if e == nil {
		t.Fatalf("got %v, want an APIError", err)
	}
	if e.Code != api.APINotFound || e.Reason != api.ReasonFolderMissing || e.Values["path"] != missing {
		t.Errorf("got %+v", e)
	}
	if _, err := nav.Open(tctx, "relative"); reason(err) != api.ReasonPathNotFull {
		t.Errorf("a relative path: %v", err)
	}
	if _, err := nav.OpenDir(tctx, 9999); reason(err) != api.ReasonFolderUnknown {
		t.Errorf("an unknown folder: %v", err)
	}
	if err := NewLibraryService(core).SetNote(9999, "x"); reason(err) != api.ReasonFileUnknown {
		t.Errorf("a note on an unknown file: %v", err)
	}
}

// A folder tile counts the files directly in its folder once the folder has
// been listed, and has no count before; the expanded view lists the files of
// everything below.
func TestFolderTilesCountTheirFiles(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	nav, lib := browse.NewNavService(core.Browser), NewLibraryService(core)

	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if sub := loc.Dirs[0]; sub.Counted || sub.Files != 0 {
		t.Errorf("a folder never listed has a count: %+v", sub)
	}
	if _, err := nav.OpenDir(ctx, loc.Dirs[0].ID); err != nil {
		t.Fatal(err)
	}
	if loc, err = nav.Open(ctx, root); err != nil {
		t.Fatal(err)
	}
	if sub := loc.Dirs[0]; !sub.Counted || sub.Files != 1 {
		t.Errorf("the listed subfolder: %+v, want 1 file counted", sub)
	}
	if loc.Dir.Counted {
		t.Errorf("only the tiles are counted: %+v", loc.Dir)
	}
	res, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Recursive: true})
	if err != nil || len(res.IDs) != 4 {
		t.Errorf("the expanded view: %v, %v, want 4 files", res.IDs, err)
	}
}

func TestALibraryFolderOpensFromItsRowsAndIsCheckedAfter(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	nav, lib := browse.NewNavService(core.Browser), NewLibraryService(core)
	mem, ok := core.Lib.(*memlib.Library)
	if !ok {
		t.Fatal("the test core has no memlib")
	}
	earlier := time.Now().Add(-time.Hour)             // longer ago than the browse checks a folder after (a minute)
	mem.SetClock(func() time.Time { return earlier }) // listed a while ago
	var mu sync.Mutex
	var changed []int64
	core.Scans.Emit = func(name string, data any) {
		if ids, ok := data.(api.IDsChanged); ok && name == api.EvDirsChanged {
			mu.Lock()
			changed = append(changed, ids.IDs...)
			mu.Unlock()
		}
	}
	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	mem.SetClock(time.Now)
	mu.Lock()
	changed = nil // what adding the folder said
	mu.Unlock()
	if err := os.WriteFile(filepath.Join(root, "new.png"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	direct := func() int {
		res, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
		if err != nil {
			t.Fatal(err)
		}
		return len(res.IDs)
	}
	if _, err := nav.OpenDir(ctx, loc.Dir.ID); err != nil {
		t.Fatal(err)
	}
	core.Life.Wait()
	if got := direct(); got != 4 {
		t.Errorf("after the check in the background: %d files, want 4 with the new one", got)
	}
	// The screen reads it again, which opens it again: no second check.
	if _, err := nav.OpenDir(ctx, loc.Dir.ID); err != nil {
		t.Fatal(err)
	}
	core.Life.Wait()
	mu.Lock()
	defer mu.Unlock()
	if len(changed) != 1 || changed[0] != loc.Dir.ID {
		t.Errorf("folders said changed: %v, want the opened one once", changed)
	}
}

func TestAFolderOutsideTheLibraryIsReadOnOpening(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	nav, lib := browse.NewNavService(core.Browser), NewLibraryService(core)
	loc, err := nav.Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new.png"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := nav.OpenDir(ctx, loc.Dir.ID); err != nil {
		t.Fatal(err)
	}
	res, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
	if err != nil || len(res.IDs) != 4 {
		t.Errorf("the folder as opened: %v, %v, want 4 files read from the disk", res.IDs, err)
	}
}
