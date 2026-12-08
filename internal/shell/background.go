package shell

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/contracts"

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
	opts.URL = outOfSightURL(opts.URL)
	return true
}

// outOfSightURL is the page's address with `background` added, which the
// page reads before it draws (frontend/src/ui/focus.ts): it then moves no
// focus while the window is not the foreground. A focus moved by the page
// soon after a press, and UI Automation's Invoke is one, has the web view's
// own window, in its own process, take the foreground: the styles above
// keep only this window from it.
func outOfSightURL(url string) string {
	if strings.Contains(url, "?") {
		return url + "&background"
	}
	return url + "?background"
}

// keepBehind has the desktop hand back the foreground the app's windows or
// the web view's take, for as long as a run in the background lasts; the
// returned func ends it. An ordinary run is left as it is.
func keepBehind(desk contracts.Desktop) (stop func()) {
	if !inBackground() {
		return func() {}
	}
	stop, err := desk.KeepBehind()
	if err != nil {
		log.Printf("background: the foreground is not watched: %v", err)
		return func() {}
	}
	return stop
}

// backgroundDisabled disables a window in the background once it exists: a
// disabled window takes no click, and Wails then moves no focus into its
// web view when the window is activated. UI Automation reaches the page
// through the web view's own window, which stays enabled.
func backgroundDisabled(win *application.WebviewWindow) {
	if inBackground() {
		win.SetEnabled(false)
	}
}
