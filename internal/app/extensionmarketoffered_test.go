package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
)

// An item of another publisher with the ID of one installed is not offered
// as if nothing stood there: its card and page name the one installed, and
// Review refuses it before its download, though the same key signed both.
func TestAnotherPublishersItemWithTheSameIDIsRefused(t *testing.T) {
	t.Parallel()
	for _, kind := range []market.SourceKind{market.KindStatic, market.KindMarketplace} {
		t.Run(string(kind), func(t *testing.T) {
			src, at := servedSource(t, "own", kind)
			keyA, keyB := markettest.Fingerprint(markettest.KeyA), markettest.Fingerprint(markettest.KeyB)
			src.Add(markettest.Item, "0.1.0", market.LevelSigned, keyA, markettest.Package(t, "0.1.0", markettest.KeyA))
			src.Add(markettest.OtherItem, "0.2.0", market.LevelSigned, keyA, markettest.OtherPackage(t, "0.2.0", markettest.KeyA))
			src.Add(markettest.OtherItem, "0.3.0", market.LevelSigned, keyB, markettest.OtherPackage(t, "0.3.0", markettest.KeyB))
			r := newMarketRig(t, marketNow.Add(time.Minute), at)
			r.installFrom(t, "own", "")
			items, err := r.m.Browse(tctx)
			must(t, err)
			i := slices.IndexFunc(items, func(i api.MarketItem) bool { return i.Name == markettest.OtherItem })
			if len(items) != 2 || i < 0 || items[i].TakenBy != markettest.Item || items[i].Installed != "" || items[1-i].TakenBy != "" {
				t.Fatalf("items %+v", items)
			}
			d, err := r.m.Item(tctx, "own", markettest.OtherItem)
			must(t, err)
			if d.TakenBy != markettest.Item || d.Update || d.TakeOver {
				t.Errorf("the page %+v", d.MarketItem)
			}
			asked := len(src.Requests())
			for _, version := range []string{"", "0.2.0", "0.3.0"} {
				_, err := r.m.Review(tctx, "own", markettest.OtherItem, version)
				if reason(err) != api.ReasonExtensionPublisher || apptest.Value(err, "before") != markettest.Item {
					t.Errorf("%q reviewed: %v", version, err)
				}
			}
			if got := src.Requests()[asked:]; slices.ContainsFunc(got, func(p string) bool { return strings.HasSuffix(p, ".smidja-extension") }) {
				t.Errorf("downloaded: %v", got)
			}
			if u, err := r.m.Updates(tctx); err != nil || len(u.Updates) != 0 {
				t.Errorf("updates %+v, %v", u.Updates, err)
			}
		})
	}
}

// Another publisher's package with the ID of one installed is refused from
// a file too, signed by the same key.
func TestAnotherPublishersFileWithTheSameIDIsRefused(t *testing.T) {
	t.Parallel()
	r := newMarketRig(t, marketNow.Add(time.Minute))
	_, err := r.x.AddPackage(tctx, fileOf(t, "0.1.0", markettest.KeyA))
	must(t, err)
	path := filepath.Join(t.TempDir(), "versions-0.2.0.smidja-extension")
	must(t, os.WriteFile(path, markettest.OtherPackage(t, "0.2.0", markettest.KeyA), 0o644))
	if _, err := r.x.ReviewFile(tctx, path); reason(err) != api.ReasonExtensionPublisher {
		t.Errorf("reviewed: %v", err)
	}
	if _, err := r.x.ReviewFile(tctx, fileOf(t, "0.2.0", markettest.KeyA)); err != nil {
		t.Errorf("its own update: %v", err)
	}
}

// A later version a key the source may not vouch for signed is offered
// nowhere, as Updates: the card and the page show the version it may take,
// or say no update of the only one listed.
func TestACardOffersOnlyWhatItsReviewTakes(t *testing.T) {
	t.Parallel()
	r, src := revokedRig(t)
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.Package(t, "0.2.0", markettest.KeyB))
	src.SetReadme(markettest.Item, "0.2.0", "The other key's")
	src.SetSerial(101)
	check := func(version string) {
		t.Helper()
		u, err := r.m.Updates(tctx)
		must(t, err)
		items, err := r.m.Browse(tctx)
		must(t, err)
		d, err := r.m.Item(tctx, "own", markettest.Item)
		must(t, err)
		if len(u.Updates) != 0 || len(items) != 1 || items[0].Update || d.Update {
			t.Errorf("an update offered: %+v, card %v, page %v", u.Updates, items[0].Update, d.Update)
		}
		if items[0].Version != version || d.Version != version {
			t.Errorf("the card shows %s, the page %s, want %s", items[0].Version, d.Version, version)
		}
	}
	check("0.1.0")
	if text, err := r.m.Readme(tctx, "own", markettest.Item, ""); err != nil || text != "" {
		t.Errorf("the README %q, %v: the page shows 0.1.0, which has none", text, err)
	}
	src.RevokeVersion(markettest.Item, "0.1.0", "Bad") // leaves 0.2.0 alone listed
	src.SetSerial(102)
	check("0.2.0")
	src.Add(markettest.Item, "0.3.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.3.0", markettest.KeyA))
	src.SetSerial(103)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	if d, err := r.m.Item(tctx, "own", markettest.Item); err != nil || !d.Update || d.Version != "0.3.0" {
		t.Errorf("one its own key signed: %+v, %v", d.MarketItem, err)
	}
}
