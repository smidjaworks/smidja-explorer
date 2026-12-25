package datafolder

import (
	"fmt"

	c "reflib/internal/contracts"
)

// The window is drawn by the system's web view (on Windows the WebView2
// runtime). The app has no installer that would bring it (ADR 0011), so it
// looks for it before it opens a window. Without one there is no page to
// draw a dialog in, so what is said then is written in Go rather than taken
// from the message catalogue (ADR 0030): a message box of the system. The
// app has two such messages, this one and CannotStart's.

// WebViewPage is where the runtime is downloaded from.
const WebViewPage = "https://developer.microsoft.com/microsoft-edge/webview2/"

const (
	noStartTitle  = "smidja explorer cannot start"
	noWebViewText = "This app draws its window with Microsoft Edge WebView2, which is not installed on this computer.\n\n" +
		"Choose OK to open the download page. Install the Evergreen Runtime, then start the app again."
)

// WebView returns the version of the web view, and whether the window can
// be drawn. When it cannot, it says so in a message box that offers the
// download page. It runs before the log is open; the caller logs the version.
func WebView(plat interface {
	c.SystemInfo
	c.SystemUI
},
) (string, bool) {
	version, err := plat.WebViewVersion()
	if err == nil {
		return version, true
	}
	logger.Error("no web view", "err", err)
	plat.Tell(noStartTitle, noWebViewText, WebViewPage)
	return "", false
}

// CannotStart says in a message box why the app ends before it has a
// window, and where the log is; logDir is empty while there is none.
func CannotStart(plat c.SystemUI, logDir string, cause error) {
	text := fmt.Sprintf("What went wrong:\n%v", cause)
	if logDir != "" {
		text += "\n\nThe log is in this folder:\n" + logDir
	}
	plat.Tell(noStartTitle, text, "")
}
