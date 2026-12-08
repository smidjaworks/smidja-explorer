package shell

import "testing"

// TestARunInTheBackgroundDrawsNoTrayIcon: a check's copy keeps out of the
// owner's notification area; an ordinary run has its icon.
func TestARunInTheBackgroundDrawsNoTrayIcon(t *testing.T) {
	t.Setenv(backgroundVar, "1")
	if wantsTray() {
		t.Fatal("a run in the background draws the tray icon")
	}
	t.Setenv(backgroundVar, "")
	if !wantsTray() {
		t.Fatal("an ordinary run draws no tray icon")
	}
}
