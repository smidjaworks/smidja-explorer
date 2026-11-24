//go:build windows

package platform

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/contracts"
)

func putFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCopyFileKeepsTimeAndNeverReplaces(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png")
	putFile(t, from, []byte("arriving"))
	when := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	if err := os.Chtimes(from, when, when); err != nil {
		t.Fatal(err)
	}
	var seen int64
	if err := (native{}).CopyFile(from, to, func(done int64) bool { seen = done; return true }); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(to)
	if err != nil || !info.ModTime().Equal(when) || seen != 8 {
		t.Fatalf("copy: %v, time %v, progress %d", err, info.ModTime(), seen)
	}
	putFile(t, from, []byte("other"))
	err = (native{}).CopyFile(from, to, nil)
	if !errors.Is(err, contracts.ErrNameTaken) {
		t.Fatalf("copy onto a file: %v, want ErrNameTaken", err)
	}
	if got, _ := os.ReadFile(to); string(got) != "arriving" {
		t.Fatalf("the file there became %q", got)
	}
}

func TestCopyFileStoppedLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "big.bin"), filepath.Join(dir, "copy.bin")
	putFile(t, from, bytes.Repeat([]byte{7}, 8<<20))
	err := (native{}).CopyFile(from, to, func(int64) bool { return false })
	if !errors.Is(err, contracts.ErrCancelled) {
		t.Fatalf("stopped copy: %v, want ErrCancelled", err)
	}
	if _, err := os.Stat(to); !os.IsNotExist(err) {
		t.Fatalf("a stopped copy left %s: %v", to, err)
	}
	if _, err := os.Stat(from); err != nil {
		t.Fatalf("the source went: %v", err)
	}
}

func TestMoveFileNeverReplaces(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "a.png"), filepath.Join(dir, "sub", "a.png")
	putFile(t, from, []byte("a"))
	if err := os.Mkdir(filepath.Dir(to), 0o700); err != nil {
		t.Fatal(err)
	}
	putFile(t, to, []byte("there"))
	if err := (native{}).MoveFile(from, to, nil); !errors.Is(err, contracts.ErrNameTaken) {
		t.Fatalf("move onto a file: %v, want ErrNameTaken", err)
	}
	moved := filepath.Join(dir, "sub", "b.png")
	if err := (native{}).MoveFile(from, moved, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) {
		t.Fatalf("the source stayed: %v", err)
	}
}

// TestMoveFileToAnotherDrive runs where the test's folder and the temporary
// folder are on different drives.
func TestMoveFileToAnotherDrive(t *testing.T) {
	here, err := os.MkdirTemp(".", "move-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(here)
	there := t.TempDir()
	abs, _ := filepath.Abs(here)
	if strings.EqualFold(filepath.VolumeName(abs), filepath.VolumeName(there)) {
		t.Skip("the temporary folder is on the same drive")
	}
	from, to := filepath.Join(abs, "a.bin"), filepath.Join(there, "a.bin")
	putFile(t, from, bytes.Repeat([]byte{1}, 3<<20))
	if err := (native{}).Rename(from, to); !errors.Is(err, contracts.ErrOtherDrive) {
		t.Fatalf("rename across drives: %v, want ErrOtherDrive", err)
	}
	var seen int64
	if err := (native{}).MoveFile(from, to, func(done int64) bool { seen = done; return true }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) || seen != 3<<20 {
		t.Fatalf("after the move: source %v, progress %d", err, seen)
	}
}

func TestRemoveEmptyDirKeepsAFolderWithFiles(t *testing.T) {
	dir := t.TempDir()
	full, empty := filepath.Join(dir, "full"), filepath.Join(dir, "empty")
	for _, d := range []string{full, empty} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	putFile(t, filepath.Join(full, "keep.png"), []byte("k"))
	if err := (native{}).RemoveEmptyDir(full); !errors.Is(err, contracts.ErrNotEmpty) {
		t.Fatalf("remove a folder with a file: %v, want ErrNotEmpty", err)
	}
	if _, err := os.Stat(filepath.Join(full, "keep.png")); err != nil {
		t.Fatal(err)
	}
	if err := (native{}).RemoveEmptyDir(empty); err != nil {
		t.Fatal(err)
	}
}
