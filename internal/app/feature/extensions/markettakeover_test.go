package extensions

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/market"
)

// The golden package installed from a file is offered to the mirror that
// lists it signed by the same key; taken over, its source is the mirror
// and Review asks it no more of where it came from.
func TestTheGoldenMirrorTakesOverAFilesUpdates(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "extensions", "market", "testdata", "mirror")
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	key, cat := goldenKey(t, dir)
	at := market.Source{ID: "mirror", Name: "Mirror", Kind: market.KindStatic, Base: srv.URL + "/", Key: key}
	r := marketRig(t, cat.Add(time.Hour), at)
	pkgs, err := filepath.Glob(filepath.Join(dir, "v1", "packages", "*", "*.smidja-extension"))
	must(t, err)
	if len(pkgs) != 1 {
		t.Fatalf("the mirror's packages %v", pkgs)
	}
	e, err := r.x.AddPackage(tctx, pkgs[0])
	must(t, err)
	_, err = r.x.Refresh(tctx, "mirror")
	must(t, err)
	items, err := r.x.Browse(tctx)
	must(t, err)
	if len(items) != 1 || !items[0].TakeOver || items[0].From != "" {
		t.Fatalf("items %+v", items)
	}
	if _, err := r.x.Review(tctx, "mirror", items[0].Name, ""); reason(err) != api.ReasonMarketOtherSource {
		t.Errorf("a review before the take-over: %v", err)
	}
	got, err := r.x.TakeOver(tctx, "mirror", items[0].Name)
	must(t, err)
	if got.ID != e.ID || got.Source != "mirror" || got.Level != string(market.LevelSigned) {
		t.Fatalf("taken over %+v", got)
	}
	d, err := r.x.Item(tctx, "mirror", items[0].Name)
	must(t, err)
	if d.TakeOver || d.From != "mirror" {
		t.Errorf("the page after %+v", d.MarketItem)
	}
}

// Only a source listing the item signed by the installed key may take its
// updates; the one that does then offers its update as its own.
func TestOnlyTheSameKeyTakesOverAFilesUpdates(t *testing.T) {
	own, ownAt := servedSource(t, "own", market.KindStatic)
	other, otherAt := servedSource(t, "other", market.KindStatic)
	own.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	other.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyB), packageBytes(t, "0.1.0", keyB))
	r := marketRig(t, marketNow.Add(time.Minute), ownAt, otherAt)
	path := filepath.Join(t.TempDir(), "versions-0.1.0.smidja-extension")
	must(t, os.WriteFile(path, packageBytes(t, "0.1.0", keyA), 0o644))
	_, err := r.x.AddPackage(tctx, path)
	must(t, err)
	if _, err := r.x.TakeOver(tctx, "own", item); reason(err) != api.ReasonMarketItemUnknown {
		t.Errorf("a take-over before the source was read: %v", err)
	}
	_, err = r.x.Refresh(tctx, "")
	must(t, err)
	if d, err := r.x.Item(tctx, "other", item); err != nil || d.TakeOver {
		t.Errorf("another key offered: %+v %v", d.MarketItem, err)
	}
	if _, err := r.x.TakeOver(tctx, "other", item); reason(err) != api.ReasonMarketTakeOver {
		t.Errorf("another key took over: %v", err)
	}
	if d, err := r.x.Item(tctx, "own", item); err != nil || !d.TakeOver {
		t.Fatalf("the same key not offered: %+v %v", d.MarketItem, err)
	}
	if ups, err := r.x.MarketUpdates(tctx); err != nil || len(ups.Updates) != 0 {
		t.Errorf("updates before the take-over: %+v %v", ups, err)
	}
	_, err = r.x.TakeOver(tctx, "own", item)
	must(t, err)
	if _, err := r.x.TakeOver(tctx, "own", item); reason(err) != api.ReasonMarketTakeOver {
		t.Errorf("taken over twice: %v", err)
	}
	own.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	own.SetSerial(101)
	ups, err := r.x.MarketUpdates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Source != "own" || ups.Updates[0].Version != "0.2.0" {
		t.Fatalf("updates %+v", ups.Updates)
	}
	_, err = r.x.Review(tctx, "own", item, "")
	must(t, err)
	_, err = r.x.Install(tctx, "own", item, nil)
	must(t, err)
	if v := r.view(t); v.Version != "0.2.0" || v.Source != "own" {
		t.Errorf("after the update %+v", v)
	}
}
