// Package anyos is what every system's implementation of the platform
// shares: the reads of contracts.Files (Disk), the walk, the checked rename
// and copy of the systems without their own, the name of a part being
// written, finding a program and its short run (programs.go), and the
// small helpers the fakes of platformtest use as well. It
// knows no system: no build tag, no call of one system's own. A system's
// package (internal/platform/windows) imports it, and internal/platform
// imports both and picks; System is what a system's package hands over.
package anyos

import (
	"fmt"
	"os"

	"reflib/internal/contracts"
)

// System is one operating system's implementation, whole: what
// internal/platform's New, NewFiles and NewDesktop return for the system
// the program was built for.
type System struct {
	Platform contracts.Platform
	Files    contracts.Files
	Desktop  contracts.Desktop
	Marks    Marks
	// NamesFoldCase is the system's name rule: whether two file names that
	// differ only in case are one name (contracts.SetNamesFoldCase).
	NamesFoldCase bool
}

// AppFolder is the name of the app's folder inside the system's data folder.
const AppFolder = "reflib"

// ErrNotImplemented is returned by an operation this system's
// implementation does not have yet. It is contracts.ErrNotOnThisSystem to
// errors.Is, so a caller checks that one alone.
var ErrNotImplemented error = notImplemented{}

// notImplemented is ErrNotImplemented: its own text, and
// contracts.ErrNotOnThisSystem's kind.
type notImplemented struct{}

func (notImplemented) Error() string { return "platform: not implemented on this system yet" }

func (notImplemented) Is(target error) bool { return target == contracts.ErrNotOnThisSystem }

// RenameChecked renames from to to unless to names another file or folder.
// A change of case alone is the same file, and goes ahead. The rename of
// the systems without their own, and of platformtest's Fake, which renames
// on the real disk the same way.
func RenameChecked(from, to string) error {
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

// Descendants are the processes below pid in children, a map from each
// process to those it started, nearest first. A process is listed once,
// even where the map loops, as reused process IDs can make it. Also used by
// platformtest's Fake, which answers ChildProcesses from such a map.
func Descendants(pid int, children map[int][]int) []int {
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
