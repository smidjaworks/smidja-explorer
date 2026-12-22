//go:build windows

package windows

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

func putFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCopyFileKeepsTimeAndNeverReplaces(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png")
	putFile(t, from, []byte("arriving"))
	when := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	if err := os.Chtimes(from, when, when); err != nil {
		t.Fatal(err)
	}
	var seen int64
	if err := theDisk.CopyFile(context.Background(), from, to, func(done int64) bool { seen = done; return true }); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(to)
	if err != nil || !info.ModTime().Equal(when) || seen != 8 {
		t.Fatalf("copy: %v, time %v, progress %d", err, info.ModTime(), seen)
	}
	putFile(t, from, []byte("other"))
	err = theDisk.CopyFile(context.Background(), from, to, nil)
	if !errors.Is(err, contracts.ErrNameTaken) {
		t.Fatalf("copy onto a file: %v, want ErrNameTaken", err)
	}
	if got, _ := os.ReadFile(to); string(got) != "arriving" {
		t.Fatalf("the file there became %q", got)
	}
}

func TestCopyFileStoppedLeavesNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "big.bin"), filepath.Join(dir, "copy.bin")
	putFile(t, from, bytes.Repeat([]byte{7}, 8<<20))
	err := theDisk.CopyFile(context.Background(), from, to, func(int64) bool { return false })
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
	t.Parallel()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "a.png"), filepath.Join(dir, "sub", "a.png")
	putFile(t, from, []byte("a"))
	if err := os.Mkdir(filepath.Dir(to), 0o700); err != nil {
		t.Fatal(err)
	}
	putFile(t, to, []byte("there"))
	if err := theDisk.MoveFile(context.Background(), from, to, nil); !errors.Is(err, contracts.ErrNameTaken) {
		t.Fatalf("move onto a file: %v, want ErrNameTaken", err)
	}
	moved := filepath.Join(dir, "sub", "b.png")
	if err := theDisk.MoveFile(context.Background(), from, moved, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) {
		t.Fatalf("the source stayed: %v", err)
	}
}

// TestMoveFileToAnotherDrive runs where the test's folder and the temporary
// folder are on different drives.
func TestMoveFileToAnotherDrive(t *testing.T) {
	t.Parallel()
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
	if err := theDisk.Rename(context.Background(), from, to); !errors.Is(err, contracts.ErrOtherDrive) {
		t.Fatalf("rename across drives: %v, want ErrOtherDrive", err)
	}
	var seen int64
	if err := theDisk.MoveFile(context.Background(), from, to, func(done int64) bool { seen = done; return true }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) || seen != 3<<20 {
		t.Fatalf("after the move: source %v, progress %d", err, seen)
	}
}

// A move to another drive that could not take the source away is a
// failure, and leaves both files.
func TestAMoveThatLeftTheSourceFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png")
	putFile(t, from, []byte("a"))
	putFile(t, to, []byte("a"))
	if err := sourceTaken(from, to); !errors.Is(err, contracts.ErrInUse) {
		t.Errorf("the source stayed: %v, want ErrInUse", err)
	}
	if err := os.Chmod(from, 0o444); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(from, 0o644)
	if err := sourceTaken(from, to); !errors.Is(err, contracts.ErrDenied) {
		t.Errorf("a read-only source stayed: %v, want ErrDenied", err)
	}
	if err := sourceTaken(from, strings.ToUpper(from)); err != nil {
		t.Errorf("a change of case: %v", err)
	}
	if err := sourceTaken(filepath.Join(dir, "gone.png"), to); err != nil {
		t.Errorf("the source is gone: %v", err)
	}
	for _, f := range []string{from, to} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("%s went: %v", f, err)
		}
	}
}

// TestMoveFileToAnotherDriveOfAHeldFile runs where the test's folder and
// the temporary folder are on different drives. The source is held open by
// a program that lets others read it but not delete it: the system copies
// it and cannot take it away.
func TestMoveFileToAnotherDriveOfAHeldFile(t *testing.T) {
	t.Parallel()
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
	putFile(t, from, []byte("held"))
	name, _ := windows.UTF16PtrFromString(from)
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = theDisk.MoveFile(context.Background(), from, to, nil)
	windows.CloseHandle(h)
	t.Logf("moving a held file to another drive: %v", err)
	_, serr := os.Stat(from)
	if serr == nil && err == nil {
		t.Fatalf("the move succeeded and the source stayed")
	}
	if err != nil && serr != nil {
		t.Errorf("a failed move took the source: %v", serr)
	}
}

func TestTheProgressRoutineReadsBothLayouts(t *testing.T) {
	t.Parallel()
	var got int64
	big := int64(5)<<32 | 7
	err := withReporter(func(done int64) bool { got = done; return done < 100 }, func(_, data uintptr) error {
		if unsafe.Sizeof(uintptr(0)) == 8 {
			if r := progressRoutine64(0, uintptr(big), 0, 0, 0, 0, 0, 0, data); r != progressCancel || got != big {
				t.Errorf("64-bit: returned %d, saw %d, want %d", r, got, big)
			}
		}
		if r := progressRoutine32(0, 0, 7, 5, 0, 0, 0, 0, 0, 0, 0, 0, data); r != progressCancel || got != big {
			t.Errorf("32-bit: returned %d, saw %d, want %d", r, got, big)
		}
		if r := progressRoutine32(0, 0, 9, 0, 0, 0, 0, 0, 0, 0, 0, 0, data); r != progressContinue || got != 9 {
			t.Errorf("32-bit small: returned %d, saw %d", r, got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRemoveEmptyDirKeepsAFolderWithFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	full, empty := filepath.Join(dir, "full"), filepath.Join(dir, "empty")
	for _, d := range []string{full, empty} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	putFile(t, filepath.Join(full, "keep.png"), []byte("k"))
	if err := theDisk.RemoveEmptyDir(context.Background(), full); !errors.Is(err, contracts.ErrNotEmpty) {
		t.Fatalf("remove a folder with a file: %v, want ErrNotEmpty", err)
	}
	if _, err := os.Stat(filepath.Join(full, "keep.png")); err != nil {
		t.Fatal(err)
	}
	if err := theDisk.RemoveEmptyDir(context.Background(), empty); err != nil {
		t.Fatal(err)
	}
}
