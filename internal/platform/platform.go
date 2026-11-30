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
