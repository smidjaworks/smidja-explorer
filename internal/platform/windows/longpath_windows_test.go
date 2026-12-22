//go:build windows

package windows

import (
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

// deepDir makes a folder whose path is longer than MAX_PATH under the test's
// own temporary folder.
func deepDir(t *testing.T) string {
	t.Helper()
	deep := t.TempDir()
	for len(deep) < 300 {
		deep = filepath.Join(deep, strings.Repeat("d", 40))
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	return deep
}

func TestLongPathForms(t *testing.T) {
	t.Parallel()
	long := `C:\` + strings.Repeat(`folder\`, 40) + "a.png"
	share := `\\host\share\` + strings.Repeat(`folder\`, 40) + "a.png"
	for _, tc := range []struct{ in, win, plain string }{
		{`C:\a.png`, `C:\a.png`, `C:\a.png`},
		{long, `\\?\` + long, long},
		{share, `\\?\UNC\` + share[2:], share},
		{`\\?\` + long, `\\?\` + long, long},
		{`\\?\UNC\` + share[2:], `\\?\UNC\` + share[2:], share},
		{strings.Repeat(`folder\`, 40), strings.Repeat(`folder\`, 40), strings.Repeat(`folder\`, 40)}, // relative: left alone
	} {
		if got := longPath(tc.in); got != tc.win {
			t.Errorf("longPath(%.40s…) = %.48s…", tc.in, got)
		}
		if got := plainPath(tc.in); got != tc.plain {
			t.Errorf("plainPath(%.40s…) = %.48s…", tc.in, got)
		}
	}
	for path, want := range map[string]bool{
		`C:\` + strings.Repeat("a", 256):     false, // 259 characters and the closing zero
		`C:\` + strings.Repeat("a", 257):     true,
		`\\?\C:\` + strings.Repeat("a", 256): false, // the prefix does not count
		`C:\` + strings.Repeat("é", 256):     false, // characters, not bytes
		`C:\` + strings.Repeat("😀", 128):     false, // two UTF-16 units each: 259
		`C:\` + strings.Repeat("😀", 129):     true,
	} {
		if got := pastMaxPath(path); got != want {
			t.Errorf("pastMaxPath of %d bytes = %v, want %v", len(path), got, want)
		}
	}
}

func TestCopyMoveAndRemoveOnALongPath(t *testing.T) {
	t.Parallel()
	deep := deepDir(t)
	from := filepath.Join(deep, "a.png")
	putFile(t, from, []byte("long"))
	p := theDisk
	copied, moved := filepath.Join(deep, "b.png"), filepath.Join(deep, "sub", "c.png")
	if err := p.CopyFile(context.Background(), from, copied, nil); err != nil || read(t, copied) != "long" {
		t.Fatalf("copy on a path of %d characters: %v", len(copied), err)
	}
	if err := os.Mkdir(filepath.Dir(moved), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := p.MoveFile(context.Background(), copied, moved, nil); err != nil || read(t, moved) != "long" {
		t.Fatalf("move: %v", err)
	}
	if err := p.RemoveEmptyDir(context.Background(), filepath.Dir(moved)); !errors.Is(err, contracts.ErrNotEmpty) {
		t.Fatalf("remove a folder that holds a file: %v", err)
	}
	empty := filepath.Join(deep, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := p.RemoveEmptyDir(context.Background(), empty); err != nil {
		t.Fatalf("remove an empty folder: %v", err)
	}
}

func TestListAndReadOnALongPath(t *testing.T) {
	t.Parallel()
	deep := deepDir(t)
	file := filepath.Join(deep, "a.png")
	putFile(t, file, []byte("x"))
	if err := (marks{}).MarkHidden(file); err != nil {
		t.Fatalf("mark hidden: %v", err)
	}
	entries, err := os.ReadDir(deep)
	if err != nil || len(entries) != 1 {
		t.Fatalf("list: %v %v", entries, err)
	}
	info, err := entries[0].Info()
	if err != nil || !(marks{}).Hidden(info) || (marks{}).Created(info).IsZero() {
		t.Fatalf("the entry: %v, hidden %v", err, err == nil && (marks{}).Hidden(info))
	}
	p := native{}
	if e, err := theDisk.Stat(context.Background(), file); err != nil || e.Created.IsZero() || !e.Hidden {
		t.Errorf("stat: %+v %v", e, err)
	}
	if _, ok, err := theDisk.ReadOrigin(context.Background(), file); ok || err != nil {
		t.Errorf("origin of a file without one: %v %v", ok, err)
	}
	if free, err := p.FreeSpace(deep); err != nil || free <= 0 {
		t.Errorf("free space: %d %v", free, err)
	}
	if kind, err := p.DriveKind(longPath(deep)); err != nil || kind == "" {
		t.Errorf("drive kind: %q %v", kind, err)
	}
}

func TestWatchOnALongPath(t *testing.T) {
	t.Parallel()
	deep := deepDir(t)
	var h heard
	stop, err := NewFiles().Watch(context.Background(), deep, false, h.add)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	writeFile(t, filepath.Join(deep, "new.png"))
	h.waitFor(t, "a new file", func(ch contracts.FolderChange) bool { return same(ch.Dir, deep) })
	// The watch checks its root after a quiet while; a long root must not
	// read as moved away.
	time.Sleep(time.Duration(watchCheck)*time.Millisecond + 500*time.Millisecond)
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.got {
		if ch.Ended {
			t.Fatalf("the watch ended: %+v", ch)
		}
	}
}

func TestTrashRefusesALongPathAndMovesNothing(t *testing.T) {
	t.Parallel()
	deep := deepDir(t)
	short := filepath.Join(t.TempDir(), "keep.txt")
	long := filepath.Join(deep, "keep.txt")
	putFile(t, short, []byte("x"))
	putFile(t, long, []byte("x"))
	if err := NewFiles().Trash(context.Background(), []string{short, long}); !errors.Is(err, contracts.ErrTooLongForBin) {
		t.Fatalf("a long path: %v, want ErrTooLongForBin", err)
	}
	for _, kept := range []string{short, long} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%s is gone after a refused call", kept)
		}
	}
}

func TestOpenRefusesALongPath(t *testing.T) {
	t.Parallel()
	file := filepath.Join(deepDir(t), "a.png")
	putFile(t, file, []byte("x"))
	// Refused before the shell is asked, so nothing opens.
	if err := theDisk.OpenWithSystem(context.Background(), file); !errors.Is(err, contracts.ErrTooLong) {
		t.Fatalf("open a long path: %v, want ErrTooLong", err)
	}
}

// The shell finds a long path as an item list, which is how Reveal shows it.
// The list is turned back into a path; nothing is opened.
func TestTheShellFindsALongPath(t *testing.T) {
	t.Parallel()
	file := filepath.Join(deepDir(t), "a.png")
	putFile(t, file, []byte("x"))
	toPath := shell32.NewProc("SHGetPathFromIDListEx")
	var back string
	err := onShellThread(func() error {
		return withItemID(longPath(file), func(id unsafe.Pointer) error {
			buf := make([]uint16, 32768)
			if r, _, err := toPath.Call(uintptr(id), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0); r == 0 {
				return err
			}
			back = windows.UTF16ToString(buf)
			return nil
		})
	})
	if err != nil || !same(back, file) {
		t.Fatalf("item list of a path of %d characters: %v, back %q", len(file), err, back)
	}
}
