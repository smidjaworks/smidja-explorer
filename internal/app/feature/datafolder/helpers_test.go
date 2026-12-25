package datafolder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/library/sqlitelib"
)

// The shared test helpers, as the tests of internal/app name them.
var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	code   = apptest.Code
	reason = apptest.Reason
)

// newLibraryAt makes a new library, as the shell gives the start-up window.
func newLibraryAt(ctx context.Context, path string) error {
	lib, err := sqlitelib.Open(ctx, path)
	if err != nil {
		return err
	}
	return errors.Join(RecordVersion(ctx, lib, "0.1.0"), lib.Close())
}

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
