package canvas

// PagePolicy is the Content-Security-Policy of the app's own page, which
// holds every canvas's frame: a frame may load, and go to, only the
// extensions' route of the app's own origin (Prefix), so a component that
// sends its frame elsewhere (location, a link, a refresh, a form) is stopped
// by the browser before a request leaves; a frame's own navigation is
// checked against its parent's frame-src, which no policy of the frame can
// say. origin is the scheme and host the page came from
// ("http://wails.localhost", the same in `wails3 dev`, whose server the
// asset server reaches for the page); with no origin known no frame loads
// at all. The page holds no plugin either (object-src). Nothing else of the
// page is limited here: its scripts, styles, pictures, workers and the dev
// server's socket stay as they are (frame-src is named, so child-src, which
// workers would fall back to, is not).
func PagePolicy(origin string) string {
	frames := "'none'"
	if origin != "" {
		frames = origin + Prefix
	}
	return "frame-src " + frames + "; object-src 'none'"
}
