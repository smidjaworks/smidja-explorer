package app

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
)

const drawnIcon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 4h16v16H4z"/></svg>`

// A listed item's own picture is served at the address its card is given:
// asked of the source once, a request in Sent, by its SHA-256 alone; one
// that fails its check is asked for once too and not served, and nothing is
// asked while the marketplace is off.
func TestAListedItemsOwnPictureIsServed(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	src.SetIcon(markettest.Item, "0.1.0", ".svg", []byte(drawnIcon))
	src.Add("a.bad", "1.0.0", market.LevelSigned, "ed25519:k", []byte("package"))
	src.SetIcon("a.bad", "1.0.0", ".svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>1</script></svg>`))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	h := (&Core{Base: r.b, Market: r.m, Extensions: r.x}).Routes(http.NotFoundHandler())
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	items, err := r.m.Browse(tctx)
	must(t, err)
	srcOf := map[string]string{}
	for _, i := range items {
		srcOf[i.Name] = i.IconSrc
	}
	good, bad := srcOf[markettest.Item], srcOf["a.bad"]
	if !strings.HasPrefix(good, api.RouteMarketIcon) || !strings.HasPrefix(bad, api.RouteMarketIcon) {
		t.Fatalf("the cards' pictures: %v", srcOf)
	}
	must(t, r.m.SwitchMarket(tctx, false))
	if got := fetch(h, good); got.Code != http.StatusNotFound {
		t.Errorf("with the marketplace off: %d", got.Code)
	}
	must(t, r.m.SwitchMarket(tctx, true))
	for range 2 {
		got := fetch(h, good)
		if got.Code != http.StatusOK || got.Body.String() != drawnIcon || got.Header().Get("Content-Type") != "image/svg+xml" ||
			!strings.HasPrefix(got.Header().Get("Content-Security-Policy"), "sandbox;") {
			t.Fatalf("the picture: %d %v", got.Code, got.Header())
		}
		if got := fetch(h, bad); got.Code != http.StatusNotFound {
			t.Errorf("a picture that fails its check: %d", got.Code)
		}
	}
	if got := fetch(h, api.RouteMarketIcon+strings.Repeat("0", 64)); got.Code != http.StatusNotFound {
		t.Errorf("a picture no source lists: %d", got.Code)
	}
	asked := 0
	for _, s := range r.b.Sent.Since(time.Time{}) {
		if s.What == api.SentMarketIcon {
			asked++
		}
	}
	if asked != 2 {
		t.Errorf("%d pictures were asked for, want each once", asked)
	}
}
