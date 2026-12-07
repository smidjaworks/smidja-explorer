package datafolder

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/apptest"
)

// The shared test helpers, as the tests of internal/app name them.
var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	aRun   = apptest.ARun
	code   = apptest.Code
	reason = apptest.Reason
	exists = apptest.Exists
)

// write makes a file of one byte at path, with the folders above it.
func write(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
