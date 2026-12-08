package shell

import (
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// A run in the background, REFLIB_BACKGROUND=1, is one for a check on test
// folders (docs/build.md): the app works as always, but its windows are
// out of sight, never take the focus and are not on the taskbar, so the
// owner can go on working while a check drives the app through UI
// Automation. The web view keeps drawing off screen, for screenshots.
const backgroundVar = "REFLIB_BACKGROUND"

// Extended window styles of a window in the background: it takes no
// focus, even when shown or clicked, and is not on the taskbar.
const (
	exControlParent = 0x00010000 // WS_EX_CONTROLPARENT, the Wails default
	exToolWindow    = 0x00000080 // WS_EX_TOOLWINDOW: not on the taskbar
	exNoActivate    = 0x08000000 // WS_EX_NOACTIVATE: never the foreground window
)

// offScreen is where a window in the background stands: far from any screen.
const offScreen = -20000

// inBackground tells whether this run is in the background.
func inBackground() bool {
	return os.Getenv(backgroundVar) == "1"
}

// backgroundApp sets what a run in the background needs of the web view:
// its own user data in the data folder, so it never meets the owner's
// running copy, and drawing that goes on while no screen shows it.
func backgroundApp(opts *application.Options, dataDir string) {
	if !inBackground() {
		return
	}
	opts.Windows.WebviewUserDataPath = filepath.Join(dataDir, "webview")
	opts.Windows.DisabledFeatures = append(opts.Windows.DisabledFeatures, "CalculateNativeWinOcclusion")
	opts.Windows.AdditionalBrowserArgs = append(opts.Windows.AdditionalBrowserArgs,
		"--disable-background-timer-throttling", "--disable-renderer-backgrounding")
}

// backgroundWindow puts a window of a run in the background out of sight.
// It reports whether it did.
func backgroundWindow(opts *application.WebviewWindowOptions) bool {
	if !inBackground() {
		return false
	}
	opts.InitialPosition, opts.X, opts.Y = application.WindowXY, offScreen, offScreen
	opts.Windows.ExStyle = exControlParent | exToolWindow | exNoActivate
	return true
}
