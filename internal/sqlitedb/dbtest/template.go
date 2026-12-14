package dbtest

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

// templates are the bytes of a new file of each store, every migration
// applied, made once for the run: a test writes a copy rather than
// migrating a file of its own, which is most of the time of a test on the
// disk. They are kept by the store's open function and the file's name, as
// one store has more than one file (vectors.db, textvectors.db).
var templates struct {
	mu    sync.Mutex
	bytes map[templateKey][]byte
}

type templateKey struct {
	open uintptr
	name string
}

// Template is the path of a new file named name in the test's own folder,
// a copy of a file open made and closed again, with every migration
// applied. The first call for an (open, name) makes it in a folder of its
// own, keeps its bytes and removes the folder, so nothing is left on the
// disk to clean up after the run.
//
// A test that checks what Open does to a new or an older file opens a
// path of its own instead.
func Template[S io.Closer](t testing.TB, open func(context.Context, string) (S, error), name string) string {
	t.Helper()
	data, err := templateOf(open, name)
	Must(t, err)
	path := filepath.Join(t.TempDir(), name)
	Must(t, os.WriteFile(path, data, 0o644))
	return path
}

// templateOf is the bytes of the template, made on the first call.
func templateOf[S io.Closer](open func(context.Context, string) (S, error), name string) ([]byte, error) {
	key := templateKey{open: reflect.ValueOf(open).Pointer(), name: name}
	templates.mu.Lock()
	defer templates.mu.Unlock()
	if data, ok := templates.bytes[key]; ok {
		return data, nil
	}
	data, err := makeTemplate(open, name)
	if err != nil {
		return nil, err
	}
	if templates.bytes == nil {
		templates.bytes = map[templateKey][]byte{}
	}
	templates.bytes[key] = data
	return data, nil
}

// makeTemplate opens a new file in a folder of its own, closes it, which
// folds the write-ahead log into it, and reads it.
func makeTemplate[S io.Closer](open func(context.Context, string) (S, error), name string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "dbtest-template")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, name)
	s, err := open(context.Background(), path)
	if err != nil {
		return nil, err
	}
	if err := s.Close(); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}
