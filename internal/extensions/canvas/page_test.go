package canvas

import (
	"strings"
	"testing"
)

// The page lets its frames load and go only to the extensions' route of
// its own origin: no other path of it, no other host, no scheme at large.
func TestPagePolicyKeepsFramesOnTheRoute(t *testing.T) {
	csp := PagePolicy("http://wails.localhost")
	if !strings.Contains(csp, "frame-src http://wails.localhost/ext/;") {
		t.Errorf("the frames' sources: %s", csp)
	}
	if !strings.Contains(csp, "object-src 'none'") {
		t.Errorf("plugins are not refused: %s", csp)
	}
	for _, never := range []string{"'self'", "*", "http:;", "https:", "data:", "blob:", "child-src", "script-src", "connect-src", "default-src"} {
		if strings.Contains(csp, never) {
			t.Errorf("the policy has %q: %s", never, csp)
		}
	}
}

// The policy follows the host the page came to, so a page served from
// another port or scheme still frames its own route only.
func TestPagePolicyFollowsTheOrigin(t *testing.T) {
	csp := PagePolicy("https://wails.localhost:34115")
	if !strings.HasPrefix(csp, "frame-src https://wails.localhost:34115/ext/;") {
		t.Errorf("%s", csp)
	}
}

// With no origin known no frame loads at all.
func TestPagePolicyWithoutAnOrigin(t *testing.T) {
	if csp := PagePolicy(""); !strings.HasPrefix(csp, "frame-src 'none';") {
		t.Errorf("%s", csp)
	}
}

// A component's address and an inline document's are inside the route the
// page frames; the app's own routes are not.
func TestPagePolicyCoversTheServedAddresses(t *testing.T) {
	for _, p := range []string{URL("x", "c"), InlineURL("x", strings.Repeat("a", 32))} {
		if !strings.HasPrefix(p, Prefix) || !Served(p) {
			t.Errorf("%s is not on the framed route", p)
		}
	}
	for _, p := range []string{"/", "/thumb/1", "/file/1", "/wails/runtime"} {
		if strings.HasPrefix(p, Prefix) {
			t.Errorf("%s is on the framed route", p)
		}
	}
}
