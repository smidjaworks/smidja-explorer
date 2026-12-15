package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
	marketreach "reflib/internal/extensions/market/reach"
)

// The golden package installed from a file is offered to the mirror that
// lists it signed by the same key; taken over, its source is the mirror
// and Review asks it no more of where it came from.
func TestTheGoldenMirrorTakesOverAFilesUpdates(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("..", "extensions", "market", "testdata", "mirror")
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	key, cat := goldenKey(t, dir)
	at := market.Source{ID: "mirror", Name: "Mirror", Kind: market.KindStatic, Base: srv.URL + "/", Key: key}
	r := newMarketRig(t, cat.Add(time.Hour), at)
	pkgs, err := filepath.Glob(filepath.Join(dir, "v1", "packages", "*", "*.smidja-extension"))
	must(t, err)
	if len(pkgs) != 1 {
		t.Fatalf("the mirror's packages %v", pkgs)
	}
	e, err := r.x.AddPackage(tctx, pkgs[0])
	must(t, err)
	_, err = r.m.Refresh(tctx, "mirror")
	must(t, err)
	items, err := r.m.Browse(tctx)
	must(t, err)
	if len(items) != 1 || !items[0].TakeOver || items[0].From != "" {
		t.Fatalf("items %+v", items)
	}
	if _, err := r.m.Review(tctx, "mirror", items[0].Name, ""); reason(err) != api.ReasonMarketOtherSource {
		t.Errorf("a review before the take-over: %v", err)
	}
	got, err := r.m.TakeOver(tctx, "mirror", items[0].Name)
	must(t, err)
	if got.ID != e.ID || got.Source != "mirror" || got.Level != string(market.LevelSigned) {
		t.Fatalf("taken over %+v", got)
	}
	d, err := r.m.Item(tctx, "mirror", items[0].Name)
	must(t, err)
	if d.TakeOver || d.From != "mirror" {
		t.Errorf("the page after %+v", d.MarketItem)
	}
}

// Only a source listing the item signed by the installed key may take its
// updates; the one that does then offers its update as its own.
func TestOnlyTheSameKeyTakesOverAFilesUpdates(t *testing.T) {
	t.Parallel()
	own, ownAt := servedSource(t, "own", market.KindStatic)
	other, otherAt := servedSource(t, "other", market.KindStatic)
	own.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	other.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.Package(t, "0.1.0", markettest.KeyB))
	r := newMarketRig(t, marketNow.Add(time.Minute), ownAt, otherAt)
	path := filepath.Join(t.TempDir(), "versions-0.1.0.smidja-extension")
	must(t, os.WriteFile(path, markettest.Package(t, "0.1.0", markettest.KeyA), 0o644))
	_, err := r.x.AddPackage(tctx, path)
	must(t, err)
	if _, err := r.m.TakeOver(tctx, "own", markettest.Item); reason(err) != api.ReasonMarketItemUnknown {
		t.Errorf("a take-over before the source was read: %v", err)
	}
	_, err = r.m.Refresh(tctx, "")
	must(t, err)
	if d, err := r.m.Item(tctx, "other", markettest.Item); err != nil || d.TakeOver {
		t.Errorf("another key offered: %+v %v", d.MarketItem, err)
	}
	if _, err := r.m.TakeOver(tctx, "other", markettest.Item); reason(err) != api.ReasonMarketTakeOver {
		t.Errorf("another key took over: %v", err)
	}
	if d, err := r.m.Item(tctx, "own", markettest.Item); err != nil || !d.TakeOver {
		t.Fatalf("the same key not offered: %+v %v", d.MarketItem, err)
	}
	if ups, err := r.m.Updates(tctx); err != nil || len(ups.Updates) != 0 {
		t.Errorf("updates before the take-over: %+v %v", ups, err)
	}
	_, err = r.m.TakeOver(tctx, "own", markettest.Item)
	must(t, err)
	if _, err := r.m.TakeOver(tctx, "own", markettest.Item); reason(err) != api.ReasonMarketTakeOver {
		t.Errorf("taken over twice: %v", err)
	}
	own.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	own.SetSerial(101)
	ups, err := r.m.Updates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Source != "own" || ups.Updates[0].Version != "0.2.0" {
		t.Fatalf("updates %+v", ups.Updates)
	}
	if d, err := r.m.Item(tctx, "own", markettest.Item); err != nil || !d.Update {
		t.Errorf("0.2.0 listed over 0.1.0 is no update: %+v %v", d.MarketItem, err)
	}
	_, err = r.m.Review(tctx, "own", markettest.Item, "")
	must(t, err)
	_, err = r.m.Install(tctx, "own", markettest.Item, nil)
	must(t, err)
	if v := r.view(t); v.Version != "0.2.0" || v.Source != "own" {
		t.Errorf("after the update %+v", v)
	}
}

// A source that lists only an older version than the one installed from it
// offers no update, on the card as on Updates (U7).
func TestAnOlderVersionListedIsNoUpdate(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	older, at := servedSource(t, "own", market.KindStatic)
	older.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	older.SetSerial(101)
	r.m.Use(&marketreach.Client{HTTP: http.DefaultClient}, []market.Source{at})
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	d, err := r.m.Item(tctx, "own", markettest.Item)
	must(t, err)
	if d.Installed != "0.2.0" || d.Version != "0.1.0" || d.Update {
		t.Errorf("an older one listed: %+v", d.MarketItem)
	}
}

// A source vouches for a new key of the publisher only when it is the
// smidja marketplace and did not take over the extension's updates: a
// static source, built in or the owner's, and the marketplace after a
// take-over, offer a version signed by another key as signed by someone
// else, and the key stays (review 2026-12-11).
func TestOnlyTheMarketplaceChangesAKeyAndNeverAfterATakeOver(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		kind     market.SourceKind
		owner    bool
		takeOver bool
	}{
		"a built-in static source":               {kind: market.KindStatic},
		"a source the owner added":               {kind: market.KindStatic, owner: true},
		"the owner's source after a take-over":   {kind: market.KindStatic, owner: true, takeOver: true},
		"the marketplace after a take-over":      {kind: market.KindMarketplace, takeOver: true},
		"a marketplace the owner added, its own": {kind: market.KindMarketplace, owner: true},
	} {
		t.Run(name, func(t *testing.T) {
			src, at := servedSource(t, "own", tc.kind)
			at.Owner = tc.owner
			src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
			r := newMarketRig(t, marketNow.Add(time.Minute), at)
			if tc.takeOver {
				path := filepath.Join(t.TempDir(), "versions-0.1.0.smidja-extension")
				must(t, os.WriteFile(path, markettest.Package(t, "0.1.0", markettest.KeyA), 0o644))
				_, err := r.x.AddPackage(tctx, path)
				must(t, err)
				_, err = r.m.Refresh(tctx, "own")
				must(t, err)
				_, err = r.m.TakeOver(tctx, "own", markettest.Item)
				must(t, err)
			} else {
				r.installFrom(t, "own", "")
			}
			src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.Package(t, "0.2.0", markettest.KeyB))
			src.SetSerial(101)
			_, err := r.m.Refresh(tctx, "own")
			must(t, err)
			if _, err := r.m.Review(tctx, "own", markettest.Item, "0.2.0"); reason(err) != api.ReasonExtensionSigner {
				t.Errorf("a new key reviewed: %v", err)
			}
			if v := r.view(t); v.Signer != markettest.Fingerprint(markettest.KeyA) || v.Version != "0.1.0" {
				t.Errorf("after the refusal %+v", v)
			}
		})
	}
}
