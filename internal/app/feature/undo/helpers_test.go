package undo

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/index"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
)

// The shared test helpers, as the tests of internal/app name them.
var (
	tctx = apptest.Ctx
	must = apptest.Must
	aRun = apptest.ARun
	code = apptest.Code
)

// newUndoing is the undo over a base on the in-memory library and the fake
// platform, as the assembly makes it, and a folder with a.png, b.tif and
// sub/c.jpg in it.
func newUndoing(t *testing.T) (*Undoing, *platformtest.Fake, string) {
	t.Helper()
	root := t.TempDir()
	for name, body := range map[string]string{"a.png": "png-bytes", "b.tif": "t", "sub/c.jpg": "c"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(body), 0o644))
	}
	lib, plat := memlib.New(), platformtest.NewFake()
	b := &base.Base{Lib: lib, Plat: plat, Files: plat, Run: aRun(), Scan: &index.Scanner{Store: lib, Files: plat}}
	return NewUndoing(b), plat, root
}
