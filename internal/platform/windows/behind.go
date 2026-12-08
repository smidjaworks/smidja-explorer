package windows

import (
	"slices"
	"sync"
)

// behind decides, for KeepBehind, where the foreground goes back to: it
// keeps the last foreground window that was not the app's, and when one of
// the app's windows takes the foreground, names that one to hand it back to.
type behind struct {
	mu   sync.Mutex
	last uintptr // the last foreground window not the app's; 0 before one
}

// moved is told each window that became the foreground and whether it is
// the app's. It returns the window to give the foreground back to, 0 for
// none: the foreground is not the app's, or no other window had it yet.
func (b *behind) moved(window uintptr, ours bool) uintptr {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !ours {
		if window != 0 {
			b.last = window
		}
		return 0
	}
	return b.last
}

// gone forgets a window that no longer exists, so nothing is handed to it.
func (b *behind) gone(window uintptr) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last == window {
		b.last = 0
	}
}

// inTree says whether pid is self or one of the processes it started.
func inTree(pid, self int, children []int) bool {
	return pid == self || slices.Contains(children, pid)
}
