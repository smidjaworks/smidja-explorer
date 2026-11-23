package sqlitelib

import (
	"context"
	"path/filepath"
	"testing"

	"reflib/internal/library/libtest"
)

func open(t *testing.T) *Library {
	t.Helper()
	lib, err := Open(context.Background(), filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	return lib
}

func TestConformance(t *testing.T) {
	libtest.Run(t, func(t *testing.T) libtest.Store { return open(t) })
}
