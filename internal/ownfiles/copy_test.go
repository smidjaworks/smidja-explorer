package ownfiles

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestCopy(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "a")
	if err := os.WriteFile(from, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(dir, "sub", "b")
	var done int64
	if err := Copy(from, to, CopyOptions{MakeDirs: true, Progress: func(n int64) { done += n }}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(to); err != nil || string(got) != "hello" || done != 5 {
		t.Errorf("copied %q, %v; progress %d", got, err, done)
	}
	if err := Copy(from, to, CopyOptions{Exclusive: true}); !errors.Is(err, fs.ErrExist) {
		t.Errorf("an exclusive copy onto a file: %v", err)
	}
	if err := Copy(from, to, CopyOptions{}); err != nil {
		t.Errorf("a copy that replaces: %v", err)
	}
}
