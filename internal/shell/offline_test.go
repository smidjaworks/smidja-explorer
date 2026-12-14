package shell

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The web view sends what would leave the computer to a proxy on loopback
// that is not there, WebRTC's UDP too, and keeps the flags set before it.
func TestTheWebViewStaysOffTheNetwork(t *testing.T) {
	opts := application.Options{}
	opts.Windows.AdditionalBrowserArgs = []string{"--before"}
	offlineWebView(&opts)
	args := opts.Windows.AdditionalBrowserArgs
	if args[0] != "--before" {
		t.Errorf("the flags set before are lost: %v", args)
	}
	proxy := slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "--proxy-server=") })
	if proxy < 0 || !strings.Contains(args[proxy], "://127.0.0.1:") {
		t.Errorf("no proxy on loopback: %v", args)
	}
	if !slices.Contains(args, "--force-webrtc-ip-handling-policy=disable_non_proxied_udp") {
		t.Errorf("WebRTC may send UDP: %v", args)
	}
	for _, a := range args {
		if strings.HasPrefix(a, "--proxy-bypass-list") {
			t.Errorf("a bypass would let an address past the proxy: %s", a)
		}
	}
}
