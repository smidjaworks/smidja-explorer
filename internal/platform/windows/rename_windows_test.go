//go:build windows

package windows

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRenameOfAFileInUse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "open.png")
	write(t, path, "x")
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	// Opened without FILE_SHARE_DELETE, as many programs do: no rename.
	h, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	err = theDisk.Rename(context.Background(), path, filepath.Join(dir, "moved.png"))
	if !errors.Is(err, contracts.ErrInUse) {
		t.Fatalf("a file held open: %v, want ErrInUse", err)
	}
}

func TestRenameOnALongPath(t *testing.T) {
	dir := t.TempDir()
	deep := dir
	for len(deep) < 280 {
		deep = filepath.Join(deep, strings.Repeat("d", 40))
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	from, to := filepath.Join(deep, "a.png"), filepath.Join(deep, "b.png")
	write(t, from, "x")
	if err := theDisk.Rename(context.Background(), from, to); err != nil || read(t, to) != "x" {
		t.Fatalf("on a path of %d characters: %v", len(to), err)
	}
}
