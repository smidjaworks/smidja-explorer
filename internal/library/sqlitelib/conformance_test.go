package sqlitelib

import (
	"testing"

	"reflib/internal/library/libtest"
	"reflib/internal/sqlitedb/dbtest"
)

// open opens a fresh library in the test's folder, a copy of the template
// with every migration applied.
func open(t *testing.T) *Library {
	t.Helper()
	return dbtest.Opened(t, Open, dbtest.Template(t, Open, FileName))
}

func TestConformance(t *testing.T) {
	t.Parallel()
	libtest.Run(t, func(t *testing.T) libtest.Store { return open(t) })
}
