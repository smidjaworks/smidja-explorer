// Package platform holds the OS-specific operations behind
// contracts.Platform. The rest of the app sees only that interface:
//
//	windows.go   the Windows implementation; watch_windows.go and
//	             trash_windows.go hold its two larger parts
//	other.go     every other system, until one is written
//	fake.go      the stand-in for tests
//
// New returns the implementation for the system the program was built for.
// Two helpers that the scanner needs per file, where a call through the
// interface with a path would cost a system call each, are plain functions
// with the same split: Created and Hidden.
package platform

import (
	"errors"
	"fmt"
	"os"
	"sync/atomic"

	"reflib/internal/contracts"
)

// ErrNotImplemented is returned by an operation this system's
// implementation does not have yet.
// appFolder is the name of the app's folder inside the system's data folder.
const appFolder = "reflib"

var ErrNotImplemented = errors.New("platform: not implemented on this system yet")

// New returns the platform for the running system.
func New() contracts.Platform { return newNative() }

// ownerWindow is the system's handle of the app's window, 0 while it has
// none. A question of the system's own (the shell's, while it moves files to
// the recycle bin) is put in front of it, not behind the app.
var ownerWindow atomic.Uintptr

// SetOwnerWindow tells the platform the handle of the app's window, once it
// exists; 0 when it is closed. A system that does not use it ignores it.
func SetOwnerWindow(handle uintptr) { ownerWindow.Store(handle) }

// FileDrag is told of files dragged from the file manager over the app's
// window, where the system does not hand them to the web view itself
// (TakeFileDrops). Each part may be nil.
type FileDrag struct {
	// Enter: files came over the window, with their paths.
	Enter func(paths []string, at DragPoint)
	// Over: the pointer moved, or the keys changed.
	Over func(at DragPoint)
	// Leave: they left the window, not dropped.
	Leave func()
	// Drop: they were let go there.
	Drop func(paths []string, at DragPoint)
	// Taken says whether the place under the pointer takes them, as the page
	// last said; the pointer shows "no drop" where it does not.
	Taken func() bool
	// EnterWeb: a picture dragged from a web browser came over the window
	// (board 136). It has no path: name is the file name the browser gives
	// it and address the address, either of them "". Over and Leave follow
	// as for files.
	EnterWeb func(name, address string, at DragPoint)
	// DropWeb: the picture was let go there, with what the browser carries.
	DropWeb func(p WebPicture, at DragPoint)
}

// WebPicture is what a web browser's drag of a picture carries: the
// picture's bytes when it hands them over as a file without a path, its
// address, and the HTML of what was dragged. Any of them may be empty.
type WebPicture struct {
	Name string
	Data []byte
	URL  string
	// HTML is the system's "HTML Format" as it is: a header (with the
	// address of the page it came from) before the HTML dragged.
	HTML string
}

// DragPoint is where the pointer is in the window, in the window's pixels,
// and whether Shift or Ctrl is held.
type DragPoint struct {
	X, Y        int
	Shift, Ctrl bool
}

// renameChecked renames from to to unless to names another file or folder.
// A change of case alone is the same file, and goes ahead.
func renameChecked(from, to string) error {
	if there, err := os.Lstat(to); err == nil {
		here, err := os.Lstat(from)
		if err != nil {
			return err
		}
		if !os.SameFile(here, there) {
			return fmt.Errorf("rename %s to %s: %w", from, to, contracts.ErrNameTaken)
		}
	}
	return os.Rename(from, to)
}

// descendants are the processes below pid in children, a map from each
// process to those it started, nearest first. A process is listed once,
// even where the map loops, as reused process IDs can make it.
func descendants(pid int, children map[int][]int) []int {
	var out []int
	seen := map[int]bool{pid: true}
	for next := []int{pid}; len(next) > 0; {
		var below []int
		for _, p := range next {
			for _, c := range children[p] {
				if !seen[c] {
					seen[c] = true
					below = append(below, c)
				}
			}
		}
		out = append(out, below...)
		next = below
	}
	return out
}
