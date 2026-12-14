// Package golden compares what a test made with its golden file in
// testdata, byte for byte, or writes the file when the tests run with
// -update. One -update flag serves every package that uses it, so a test
// binary never declares its own. A golden file holds LF line endings
// (.gitattributes): one checked out with CR LF fails the comparison by
// name, and so does a write of bytes with CR LF.
package golden

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "write the golden files from what the tests make")

// Update says the run writes the golden files instead of comparing them.
func Update() bool { return *update }

// Write writes got to path, with the folders above it.
func Write(t testing.TB, path string, got []byte) {
	t.Helper()
	if bytes.Contains(got, []byte("\r\n")) {
		t.Fatalf("%s: a golden file holds LF line endings, the bytes hold CR LF", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, got, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Compare fails unless got is the golden file at path byte for byte; with
// -update it writes got there instead.
func Compare(t testing.TB, path string, got []byte) {
	t.Helper()
	if Update() {
		Write(t, path, got)
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("%v (go test -update writes it)", err)
		return
	}
	if bytes.Contains(want, []byte("\r\n")) {
		t.Errorf("%s holds CR LF line endings; a golden file holds LF (.gitattributes)", path)
		return
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs (go test -update writes it); got:\n%s", path, got)
	}
}
