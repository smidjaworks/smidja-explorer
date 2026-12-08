package windows

import "testing"

// TestTheForegroundGoesBackToTheOwnersWindow: while the app runs out of
// sight, the foreground one of its windows takes goes back to the last
// window of the owner's that had it; before any, to none.
func TestTheForegroundGoesBackToTheOwnersWindow(t *testing.T) {
	var b behind
	if back := b.moved(0x10, true); back != 0 {
		t.Fatalf("with no window of the owner's seen yet: back to %#x", back)
	}
	if back := b.moved(0x20, false); back != 0 {
		t.Fatalf("the owner's own window is handed back: %#x", back)
	}
	if back := b.moved(0x10, true); back != 0x20 {
		t.Fatalf("the app took it: back to %#x, want 0x20", back)
	}
	b.moved(0x30, false)
	b.moved(0, false) // no foreground for a moment: the last one stays
	if back := b.moved(0x11, true); back != 0x30 {
		t.Fatalf("back to %#x, want the latest of the owner's, 0x30", back)
	}
	b.gone(0x30)
	if back := b.moved(0x11, true); back != 0 {
		t.Fatalf("back to a window that is gone: %#x", back)
	}
}

// TestTheAppsWindowsAreItsAndItsChildrens: the web view's windows are in
// processes the app started; they count as the app's.
func TestTheAppsWindowsAreItsAndItsChildrens(t *testing.T) {
	for _, c := range []struct {
		pid  int
		want bool
	}{{100, true}, {201, true}, {202, true}, {300, false}} {
		if got := inTree(c.pid, 100, []int{201, 202}); got != c.want {
			t.Errorf("process %d is the app's: %v, want %v", c.pid, got, c.want)
		}
	}
}
