package app

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/conv"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The files a view names are checked twice: those the owner sees in the
// library, a never-send one too, as the view is drawn in the window; and
// of them those in the extension's own folders.
func TestAViewsFilesAreTheOwnersAndTheExtensionsOwn(t *testing.T) {
	t.Parallel()
	r, refs, other := bridgeRig(t)
	private, elsewhere, nowhere := r.ids["c.png"], r.ids["d.png"], c.FileID(99_999)
	all := []c.FileID{r.ids["a.png"], private, elsewhere, nowhere}
	for name, tc := range map[string]struct {
		scope     []c.DirID
		refs      []c.FileID
		shown, in []c.FileID
	}{
		"every folder":      {refs: all, shown: all[:3], in: all[:3]},
		"one folder":        {scope: []c.DirID{refs}, refs: all, shown: all[:3], in: all[:2]},
		"the other":         {scope: []c.DirID{other}, refs: all, shown: all[:3], in: all[2:3]},
		"a folder now gone": {scope: []c.DirID{99_999}, refs: all, shown: all[:3]},
		"no files":          {},
	} {
		shown, in, err := r.k.extensionRefs(tctx, tc.scope, tc.refs)
		must(t, err)
		if !maps.Equal(shown, conv.Set(tc.shown)) || !maps.Equal(in, conv.Set(tc.in)) {
			t.Errorf("%s: shown %v, in scope %v", name, shown, in)
		}
	}
}

// A file the window hides as NSFW is none a view may name, until shown.
func TestAViewsFileHiddenAsNsfwIsNotShown(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	hidden := r.files64("zzhidfile.png")
	for _, on := range []bool{false, true} {
		r.core.ShowNsfw(on)
		shown, in, err := r.core.extensionRefs(tctx, nil, hidden)
		must(t, err)
		if shown[hidden[0]] != on || in[hidden[0]] != on {
			t.Errorf("NSFW shown %v: the file shown %v, in scope %v", on, shown, in)
		}
	}
}

// An extension granted the sources is given where a file came from: the
// origin the system recorded, the posts, and the sidecar beside it, all as
// the schema has them; one without the permission none of it.
func TestAFilesSourcesAreGivenWithTheirPermissionAlone(t *testing.T) {
	t.Parallel()
	const post = "https://www.pixiv.net/artworks/123"
	r := newSourceRig(t, false, map[string]string{
		"sea.jpg": "sea", "sea.jpg.json": `{"category": "pixiv", "post_url": "` + post + `", "artist": "Mira", "tags": ["sea"]}`,
	})
	sea := c.FileID(r.id(t, "sea.jpg"))
	must(t, r.core.Lib.SaveSourceRead(tctx, c.SourceRead{
		File: sea, Version: "t", HasOrigin: true, Site: "pixiv", Confidence: 1,
		Origin:  c.Origin{Zone: 3, HostURL: "https://i.pximg.net/sea.jpg", ReferrerURL: post},
		Sources: []c.Source{{Site: "pixiv", PostURL: post, Author: "Mira"}},
	}))
	give := func(grant extensions.Grant) extensions.GivenFile {
		t.Helper()
		files, err := r.core.giveExtension(tctx, nil, grant, []c.FileID{sea})
		must(t, err)
		if len(files) != 1 || files[0].Held {
			t.Fatalf("given %+v", files)
		}
		return files[0]
	}
	if got := give(extensions.Grant{}); got.Origin != nil || len(got.Sources) != 0 || len(got.Sidecars) != 0 {
		t.Errorf("given without the permission: %+v, %s, %+v", got.Origin, got.Sources, got.Sidecars)
	}
	got := give(extensions.Grant{extensions.PermSources})
	if got.Origin == nil || *got.Origin != (extensions.Origin{Host: "https://i.pximg.net/sea.jpg", Referrer: post}) {
		t.Errorf("the origin: %+v", got.Origin)
	}
	if !strings.Contains(string(got.Sources), post) {
		t.Errorf("the sources: %s", got.Sources)
	}
	if len(got.Sidecars) != 1 || got.Sidecars[0].Name != "sea.jpg.json" || got.Sidecars[0].PostURL != post || got.Sidecars[0].Artist != "Mira" {
		t.Errorf("the sidecars: %+v", got.Sidecars)
	}
	b, err := json.Marshal(got)
	must(t, err)
	if bad := extensions.Validate("givenFile", b); len(bad) != 0 {
		t.Errorf("not as the schema has it: %+v", bad)
	}
}

// What is served under /ext/ is an extension's own icon, its component and
// the pictures of its views; anything else is refused there, never handed
// on to the page's own files, and no answer runs as a page of the app.
func TestTheExtensionsRouteRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()
	const drawn = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 4h16v16H4z"/></svg>`
	r := bareMarketRig(t)
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "icon.svg"), []byte(drawn), 0o600))
	m, err := json.Marshal(extensions.Manifest{ID: "timer", Icon: &extensions.Icon{File: "icon.svg", Fallback: "search"}})
	must(t, err)
	must(t, r.lib.InsertExtension(tctx, c.Extension{ID: "timer", Form: c.ExtensionFolder, Path: dir, Version: "1.0.0", Manifest: m}))
	page := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	k := &Core{Base: r.b, Extensions: r.x}
	ask := func(h http.Handler, method, path, etag string) *httptest.ResponseRecorder {
		// The route names no actor for the read of the folder's file, which
		// the fake refuses: the request brings one.
		req, w := httptest.NewRequest(method, path, nil).WithContext(tctx), httptest.NewRecorder()
		req.Header.Set("If-None-Match", etag)
		h.ServeHTTP(w, req)
		return w
	}
	icon := ask(k.Routes(page), http.MethodGet, "/ext/timer/icon", "")
	if icon.Code != http.StatusOK || icon.Body.String() != drawn || !strings.Contains(icon.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("the icon: %d %v", icon.Code, icon.Header())
	}
	if again := ask(k.Routes(page), http.MethodGet, "/ext/timer/icon", icon.Header().Get("ETag")); again.Code != http.StatusNotModified {
		t.Errorf("the icon it has already: %d", again.Code)
	}
	refused := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/ext/gone/icon", http.StatusNotFound},
		{http.MethodGet, "/ext/", http.StatusNotFound},
		{http.MethodGet, "/ext/timer/image/none", http.StatusNotFound},
		{http.MethodGet, "/ext/timer/other", http.StatusNotFound},
		{http.MethodGet, "/ext/timer/component/chart/index.html", http.StatusNotFound},
		{http.MethodGet, "/ext/timer/canvas/none/", http.StatusNotFound},
		{http.MethodPost, "/ext/timer/component/chart/index.html", http.StatusMethodNotAllowed},
	}
	for _, q := range refused {
		w := ask(k.Routes(page), q.method, q.path, "")
		if w.Code != q.want {
			t.Errorf("%s %s: %d, want %d", q.method, q.path, w.Code, q.want)
		}
		ofCanvas := strings.Contains(q.path, "/component/") || strings.Contains(q.path, "/canvas/")
		if ofCanvas && w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: refused with no policy", q.path)
		}
	}
	if w := ask((&Core{Base: r.b}).Routes(page), http.MethodGet, "/ext/timer/icon", ""); w.Code != http.StatusNotFound {
		t.Errorf("before the extensions are made: %d", w.Code)
	}
}
