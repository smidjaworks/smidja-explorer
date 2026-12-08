package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
)

func TestIconRoute(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	tool := filepath.Join(root, "tool.exe")
	if err := os.WriteFile(tool, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	loc, _ := browse.NewNavService(core.Browser).Open(ctx, root)
	res, _ := NewLibraryService(core).Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	ids := map[string]string{} // by name
	rows, _ := NewLibraryService(core).Rows(res.IDs)
	for _, r := range rows {
		ids[r.Name] = strconv.FormatInt(r.ID, 10)
	}
	h := core.Routes(http.NotFoundHandler())
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	first := get("/icon/psd?s=48")
	if first.Code != 200 || first.Header().Get("Content-Type") != "image/png" || first.Header().Get("Cache-Control") != "private, max-age=86400" {
		t.Fatalf("a type: %d %v", first.Code, first.Header())
	}
	get("/icon/PSD?s=48")
	get("/icon/psd?s=48&id=" + ids["a.png"]) // the id of a file of a type without its own icon is not read
	if len(plat.Icons) != 1 || plat.Icons[0] != ".psd 48" {
		t.Errorf("the type was asked for again, or wrongly: %v", plat.Icons)
	}
	get("/icon/psd?s=900")
	if last := plat.Icons[len(plat.Icons)-1]; last != ".psd 256" {
		t.Errorf("a size past the largest: %s", last)
	}

	own := get("/icon/exe?s=32&id=" + ids["tool.exe"])
	if own.Code != 200 || own.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("a program's own icon: %d %v", own.Code, own.Header())
	}
	if last := plat.Icons[len(plat.Icons)-1]; last != tool+" 32" {
		t.Errorf("a program's icon is asked for by its path: %s", last)
	}
	get("/icon/exe?s=32")
	if last := plat.Icons[len(plat.Icons)-1]; last != ".exe 32" {
		t.Errorf("the type of programs: %s", last)
	}

	for path, want := range map[string]int{
		"/icon/..%2fx?s=16":                     400,
		"/icon/?s=16":                           400,
		"/icon/psd?s=0":                         400,
		"/icon/psd?s=big":                       400,
		"/icon/exe?s=16&id=x":                   400,
		"/icon/exe?s=16&id=999999":              404,
		"/icon/exe?s=16&id=" + ids["a.png"]:     400, // not a program
		"/icon/averyveryverylongtype?s=16":      400,
		"/icon/txt?s=16&id=" + ids["notes.txt"]: 200,
	} {
		if got := get(path).Code; got != want {
			t.Errorf("%s: got %d, want %d", path, got, want)
		}
	}

	plat.NoIcons = true
	if got := get("/icon/zip?s=16").Code; got != http.StatusNotImplemented {
		t.Errorf("a system without icons: got %d, want 501", got)
	}
}

func TestAFileWithItsOwnIconIsAskedAgainOnceChanged(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	tool := filepath.Join(root, "tool.exe")
	if err := os.WriteFile(tool, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	loc, _ := browse.NewNavService(core.Browser).Open(ctx, root)
	res, _ := NewLibraryService(core).Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	rows, _ := NewLibraryService(core).Rows(res.IDs)
	id := ""
	for _, r := range rows {
		if r.Name == "tool.exe" {
			id = strconv.FormatInt(r.ID, 10)
		}
	}
	h := core.Routes(http.NotFoundHandler())
	get := func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/icon/exe?s=32&id="+id, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("the icon: %d", rec.Code)
		}
	}
	get()
	get()
	if len(plat.Icons) != 1 {
		t.Fatalf("an unchanged program was asked for %d times, want once", len(plat.Icons))
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(tool, later, later); err != nil {
		t.Fatal(err)
	}
	get()
	if len(plat.Icons) != 2 {
		t.Errorf("a changed program was asked for %d times, want twice", len(plat.Icons))
	}
}
