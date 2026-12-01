//go:build windows

package platform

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

func TestRenameNeverReplaces(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png")
	write(t, a, "a")
	write(t, b, "b")
	if err := (disk{}).Rename(context.Background(), a, b); !errors.Is(err, contracts.ErrNameTaken) {
		t.Fatalf("onto a taken name: %v, want ErrNameTaken", err)
	}
	if read(t, a) != "a" || read(t, b) != "b" {
		t.Fatal("a refused rename changed a file")
	}
	c := filepath.Join(dir, "c.png")
	if err := (disk{}).Rename(context.Background(), a, c); err != nil || read(t, c) != "a" {
		t.Fatalf("to a free name: %v", err)
	}
}

func TestRenameChangesCaseAlone(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "pose.png"), "x")
	if err := (disk{}).Rename(context.Background(), filepath.Join(dir, "pose.png"), filepath.Join(dir, "Pose.png")); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "Pose.png" {
		t.Fatalf("after a change of case: %v %v", entries, err)
	}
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
	err = (disk{}).Rename(context.Background(), path, filepath.Join(dir, "moved.png"))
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
	if err := (disk{}).Rename(context.Background(), from, to); err != nil || read(t, to) != "x" {
		t.Fatalf("on a path of %d characters: %v", len(to), err)
	}
}
