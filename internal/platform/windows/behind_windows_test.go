//go:build windows

package windows

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// TestKeepBehindWatchesAndStops: the watch of the foreground sets its hook
// and ends when stopped, as often as asked.
func TestKeepBehindWatchesAndStops(t *testing.T) {
	for range 2 {
		stop, err := desktop{}.KeepBehind()
		if err != nil {
			t.Fatal(err)
		}
		stop()
	}
}

// TestTheTestsOwnProcessIsTheApps: a window of this process counts as the
// app's; the desktop's own window does not.
func TestTheTestsOwnProcessIsTheApps(t *testing.T) {
	if ours(windows.GetDesktopWindow()) {
		t.Fatal("the desktop's window counts as the app's")
	}
	if !inTree(os.Getpid(), os.Getpid(), nil) {
		t.Fatal("the app's own process is not its own")
	}
}
