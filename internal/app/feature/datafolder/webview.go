package datafolder

import (
	c "reflib/internal/contracts"
)

// The window is drawn by the system's web view (on Windows the WebView2
// runtime). The app has no installer that would bring it (ADR 0011), so it
// looks for it before it opens a window. Without one there is no page to
// draw a dialog in, so this is the one message the app writes in Go rather
// than from the message catalogue (ADR 0030): a message box of the system.

// WebViewPage is where the runtime is downloaded from.
const WebViewPage = "https://developer.microsoft.com/microsoft-edge/webview2/"

const (
	noWebViewTitle = "smidja explorer cannot start"
	noWebViewText  = "This app draws its window with Microsoft Edge WebView2, which is not installed on this computer.\n\n" +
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
	plat.Tell(noWebViewTitle, noWebViewText, WebViewPage)
	return "", false
}
