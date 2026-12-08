package sqlitelib

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"reflib/internal/library/libtest"
	"reflib/internal/ownfiles"
)

// template is a library.db with every migration applied, made once for the
// run: a test copies it rather than migrating a file of its own, which is
// most of the time of a test on the disk.
var template struct {
	once sync.Once
	dir  string
	err  error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if template.dir != "" {
		_ = os.RemoveAll(template.dir)
	}
	os.Exit(code)
}

// migrated is the path of the template, made on the first call.
func migrated(t *testing.T) string {
	t.Helper()
	template.once.Do(func() {
		if template.dir, template.err = os.MkdirTemp("", "sqlitelib-template"); template.err != nil {
			return
		}
		lib, err := Open(context.Background(), filepath.Join(template.dir, FileName))
		if err != nil {
			template.err = err
			return
		}
		template.err = lib.Close()
	})
	if template.err != nil {
		t.Fatal(template.err)
	}
	return filepath.Join(template.dir, FileName)
}

// open opens a fresh library in the test's folder, a copy of the template.
func open(t *testing.T) *Library {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := ownfiles.Copy(migrated(t), path, ownfiles.CopyOptions{Exclusive: true}); err != nil {
		t.Fatal(err)
	}
	lib, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	return lib
}

func TestConformance(t *testing.T) {
	libtest.Run(t, func(t *testing.T) libtest.Store { return open(t) })
}
