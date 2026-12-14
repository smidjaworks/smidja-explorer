package shell

import "github.com/wailsapp/wails/v3/pkg/application"

// offlineArgs keep the web view off the network, under the page's own
// policy (canvas.PagePolicy) and every canvas's (ADR 0072: a canvas never
// reaches the network). The window needs none of it: the page, its byte
// routes and the extensions' route come from the asset server, which the
// web view asks before any network (http://wails.localhost, in `wails3 dev`
// too); the dev server's socket and anything else on this computer are on
// loopback, which Chromium never sends to a proxy; everything that leaves
// the computer (updates, models, the market, extensions' tools) goes from
// Go. So every other request is sent to a proxy that is not there (port 9,
// discard: refused, or swallowed where the system serves it), and WebRTC
// may not send UDP past a proxy, so no STUN either. A request a component
// would send to an address of its own, past both policies, fails here.
var offlineArgs = []string{
	"--proxy-server=http://127.0.0.1:9",
	"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
}

// offlineWebView puts offlineArgs among the web view's flags. They apply
// to the whole environment of the data folder's web view, so the start-up
// window has them too: two sets of flags on one user data folder would
// keep the second environment from starting.
func offlineWebView(opts *application.Options) {
	opts.Windows.AdditionalBrowserArgs = append(opts.Windows.AdditionalBrowserArgs, offlineArgs...)
}
