package canvas

import (
	"strings"
	"testing"
)

// A component's file and an inline document are read from their paths.
func TestParseReadsTheTwoKinds(t *testing.T) {
	cases := map[string]Target{
		"/ext/source-lookup/component/compare/":             {Extension: "source-lookup", Component: "compare"},
		"/ext/source-lookup/component/compare/app.js":       {Extension: "source-lookup", Component: "compare", File: "app.js"},
		"/ext/gesture/component/timer/img/hand_01.png":      {Extension: "gesture", Component: "timer", File: "img/hand_01.png"},
		"/ext/a.b/canvas/0123456789abcdef0123456789abcdef/": {Extension: "a.b", Token: "0123456789abcdef0123456789abcdef"},
	}
	for p, want := range cases {
		got, ok := Parse(p)
		if !ok || got != want {
			t.Errorf("%s: %+v %v, want %+v", p, got, ok, want)
		}
		if !Served(p) {
			t.Errorf("%s is not the route's", p)
		}
	}
}

// A path that would leave the component's folder, name a device or a
// stream, or is no path of the route, is refused.
func TestParseKeepsInsideTheFolder(t *testing.T) {
	bad := []string{
		"/ext/x/component/c",                                  // no folder
		"/ext/x/component/c/../other/index.html",              // up
		"/ext/x/component/c/..",                               // up
		"/ext/x/component/c/./a.js",                           // a dot
		"/ext/x/component/c//a.js",                            // an empty part
		"/ext/x/component/c/a/",                               // a folder, not a file
		`/ext/x/component/c/a\b.js`,                           // a backslash
		"/ext/x/component/c/a.js:stream",                      // a stream of a file
		"/ext/x/component/c/C:/Windows/win.ini",               // a drive
		"/ext/x/component/c/.git/config",                      // a hidden part
		"/ext/x/component/c/a.js.",                            // a trailing dot
		"/ext/x/component/c/nul",                              // a device
		"/ext/x/component/c/COM1.txt",                         // a device with an ending
		"/ext/x/component/c/a b.js",                           // a space
		"/ext/x/component/c/a%2e%2e/b.js",                     // an escape left undecoded
		"/ext/x/component/../y/c/",                            // the component is no ID
		"/ext/../component/c/",                                // the extension is no ID
		"/ext/X/component/c/",                                 // upper case
		"/ext/x/canvas/short/",                                // a token that is none
		"/ext/x/canvas/0123456789abcdef0123456789abcdef/a.js", // an inline document has no files
		"/ext/x/canvas/0123456789ABCDEF0123456789abcdef/",     // upper case
		"/ext/x/image/0123456789abcdef0123456789abcdef",       // another route
		"/ext/x/",
		"/other/x/component/c/",
		"/ext/x/component/c/" + strings.Repeat("a", 300) + ".js",
	}
	for _, p := range bad {
		if got, ok := Parse(p); ok {
			t.Errorf("%q is served as %+v", p, got)
		}
	}
	for _, p := range []string{"/ext/x/image/tok", "/ext/x/", "/ext/", "/thumb/1", "/ext/x/components/c/"} {
		if Served(p) {
			t.Errorf("%q is taken by the canvas's route", p)
		}
	}
}

// A file is found beside its component's entry, never above it.
func TestInFolder(t *testing.T) {
	cases := []struct{ entry, file, want string }{
		{"ui/compare/index.html", "", "ui/compare/index.html"},
		{"ui/compare/index.html", "app.js", "ui/compare/app.js"},
		{"ui/compare/index.html", "img/a.png", "ui/compare/img/a.png"},
		{"timer.html", "timer.css", "timer.css"},
	}
	for _, c := range cases {
		if got, ok := InFolder(c.entry, c.file); !ok || got != c.want {
			t.Errorf("%s + %s: %q %v, want %q", c.entry, c.file, got, ok, c.want)
		}
	}
	for _, file := range []string{"../secret.js", "../../extension.json", "img/../../secret.js", "/abs.js", `..\secret.js`} {
		if got, ok := InFolder("ui/compare/index.html", file); ok {
			t.Errorf("the file %q leads out of the folder: %q", file, got)
		}
		if got, ok := InFolder("timer.html", file); ok {
			t.Errorf("beside timer.html, the file %q leads out of the folder: %q", file, got)
		}
	}
	for _, entry := range []string{"../index.html", "/index.html", "", ".."} {
		if got, ok := InFolder(entry, "a.js"); ok {
			t.Errorf("the entry %q is taken: %q", entry, got)
		}
	}
}

// Every answer says the policy of core/canvas.md §2, with "self" written
// out as the component's folder, and closes the document.
func TestHeaders(t *testing.T) {
	hs := map[string]string{}
	for _, h := range Headers("http://wails.localhost", "/ext/x/component/c/") {
		hs[h.Name] = h.Value
	}
	csp := hs["Content-Security-Policy"]
	for _, want := range []string{
		"default-src 'none'",
		"script-src http://wails.localhost/ext/x/component/c/ 'unsafe-inline'",
		"style-src http://wails.localhost/ext/x/component/c/ 'unsafe-inline'",
		"img-src http://wails.localhost/ext/x/component/c/ data: blob:",
		"font-src http://wails.localhost/ext/x/component/c/ data:",
		"connect-src 'none'",
		"sandbox allow-scripts",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("the policy lacks %q: %s", want, csp)
		}
	}
	for _, never := range []string{"'self'", "allow-same-origin", "allow-top-navigation", "allow-popups", "allow-forms", "'unsafe-eval'", "http:;", "https:", "*"} {
		if strings.Contains(csp, never) {
			t.Errorf("the policy has %q: %s", never, csp)
		}
	}
	if hs["X-Content-Type-Options"] != "nosniff" || hs["Cache-Control"] != "no-store" || hs["Referrer-Policy"] != "no-referrer" || hs["X-DNS-Prefetch-Control"] != "off" {
		t.Errorf("the other headers: %v", hs)
	}
}

// With no origin known, or a folder that is none of the route's, a
// component loads only what is inline.
func TestHeadersWithoutAnOrigin(t *testing.T) {
	for _, c := range [][2]string{{"", "/ext/x/component/c/"}, {"http://wails.localhost", "/thumb/"}, {"http://wails.localhost", "/ext/x/component/c"}} {
		csp := Headers(c[0], c[1])[0].Value
		if !strings.Contains(csp, "script-src 'unsafe-inline';") || !strings.Contains(csp, "img-src data: blob:;") || strings.Contains(csp, "http") {
			t.Errorf("%v: %s", c, csp)
		}
	}
}

// Only what a component is made of is served, each as its own type.
func TestTypeOf(t *testing.T) {
	for file, want := range map[string]string{"index.html": TypeHTML, "a/B.JS": "text/javascript; charset=utf-8", "x.woff2": "font/woff2", "p.PNG": "image/png"} {
		if got, ok := TypeOf(file); !ok || got != want {
			t.Errorf("%s: %q %v", file, got, ok)
		}
	}
	for _, file := range []string{"tool.exe", "run.bat", "a.wasm", "a.js.map", "extension", "data.zip", "x.php"} {
		if got, ok := TypeOf(file); ok {
			t.Errorf("%s is served as %s", file, got)
		}
	}
}
