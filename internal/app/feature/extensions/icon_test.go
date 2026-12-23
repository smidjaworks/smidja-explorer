package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// An extension's own icon comes from its folder, checked again: on or off,
// at the address its view gives; one that fails the check, an extension
// that names none and one that is not there are not found.
func TestAnExtensionsOwnIconIsServedFromItsFolder(t *testing.T) {
	t.Parallel()
	const drawn = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 4h16v16H4z"/></svg>`
	r := newRig(t)
	add := func(id string, icon *extensions.Icon, bytes string) c.Extension {
		t.Helper()
		dir := t.TempDir()
		must(t, os.WriteFile(filepath.Join(dir, "icon.svg"), []byte(bytes), 0o644))
		m, err := json.Marshal(extensions.Manifest{ID: id, Icon: icon})
		must(t, err)
		e := c.Extension{ID: id, Form: c.ExtensionFolder, Path: dir, Version: "1.0.0", Manifest: m}
		must(t, r.x.store.InsertExtension(tctx, e))
		return e
	}
	own := &extensions.Icon{File: "icon.svg", Fallback: "search"}
	src := r.x.View(tctx, add("timer", own, drawn)).IconSrc
	path, _, _ := strings.Cut(src, "?")
	if path != "/ext/timer/icon" || !IconPath(path) {
		t.Fatalf("served at %q", src)
	}
	got := r.x.Icon(tctx, path, "")
	if got.Status != statusOK || string(got.Body) != drawn {
		t.Fatalf("the icon: %d %q", got.Status, got.Body)
	}
	for _, h := range got.Headers {
		if h.Name == "ETag" && r.x.Icon(tctx, path, h.Value).Status != statusNotModified {
			t.Error("the same bytes are sent twice")
		}
	}
	add("unsafe", own, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><script>1</script></svg>`)
	if e := add("named", &extensions.Icon{Name: "search"}, drawn); r.x.View(tctx, e).IconSrc != "" {
		t.Error("one that names an icon of the system has a picture")
	}
	for _, id := range []string{"unsafe", "named", "missing"} {
		if got := r.x.Icon(tctx, "/ext/"+id+"/icon", ""); got.Status != statusNotFound {
			t.Errorf("%s: %d", id, got.Status)
		}
	}
	if IconPath("/ext/timer/image/a.icon") || IconPath("/ext/icon") || IconPath("/ext/a/b/icon") {
		t.Error("another path is taken for an icon's")
	}
}
