package smallfile_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/smallfile"
)

func TestAFileIsWrittenWholeOnlyInsideTheDataFolder(t *testing.T) {
	data := t.TempDir()
	path := filepath.Join(data, "x.json")
	if err := smallfile.Write(data, path, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != `{"a":1}` {
		t.Fatalf("read %q, %v", got, err)
	}
	if _, err := os.Stat(path + ".new"); err == nil {
		t.Fatal("the temporary file stayed")
	}
	other := t.TempDir()
	for _, p := range []string{filepath.Join(other, "x.json"), data, filepath.Join(data, "..", "y.json")} {
		if err := smallfile.Write(data, p, nil); !errors.Is(err, smallfile.ErrOutside) {
			t.Fatalf("%s: %v", p, err)
		}
	}
}

func TestAFileIsReadOnlyInsideTheDataFolder(t *testing.T) {
	data := t.TempDir()
	path := filepath.Join(data, "x.json")
	if err := smallfile.Write(data, path, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := smallfile.Read(data, path); err != nil || string(got) != `{"a":1}` {
		t.Fatalf("read %q, %v", got, err)
	}
	if _, err := smallfile.Read(data, filepath.Join(t.TempDir(), "x.json")); !errors.Is(err, smallfile.ErrOutside) {
		t.Fatalf("outside: %v", err)
	}
	if _, err := smallfile.Read(data, filepath.Join(data, "none.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("not there: %v", err)
	}
}
