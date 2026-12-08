package shell

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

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

// TestAWindowInTheBackgroundTellsItsPage: the page of a window out of sight
// learns it from its address, the app's and the start-up window's, and
// moves no focus while the window is not the foreground.
func TestAWindowInTheBackgroundTellsItsPage(t *testing.T) {
	t.Setenv(backgroundVar, "1")
	for url, want := range map[string]string{"/": "/?background", "/?startup": "/?startup&background"} {
		opts := application.WebviewWindowOptions{URL: url}
		if !backgroundWindow(&opts) || opts.URL != want {
			t.Errorf("%s in the background: %q, want %q", url, opts.URL, want)
		}
	}
	t.Setenv(backgroundVar, "")
	opts := windowOptions()
	if backgroundWindow(&opts) || opts.URL != "/" {
		t.Errorf("an ordinary window's address is %q", opts.URL)
	}
}
