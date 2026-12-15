package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/datafiles"
	exts "reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
	marketreach "reflib/internal/extensions/market/reach"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
)

// The settings the two features keep, which a test reads or fails.
const (
	settingMarketRevoked = "extensionsMarketRevoked"
	settingMarketSerials = "extensionsMarketSerials"
	settingMinLevel      = "extensionsMinLevel"
)

// marketSlow is the time a wait may take: generous, for a machine whose
// loopback traffic is inspected.
const marketSlow = 30 * time.Second

// marketNow is the tests' sources' clock.
var marketNow = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

// marketRig is the extensions and the marketplace's sources on the
// in-memory library and the fake platform, tied as the assembly ties them.
type marketRig struct {
	b      *base.Base
	x      *extensions.Extensions
	m      *extensionmarket.Market
	lib    *memlib.Library
	store  *settingStore // lib, as both features read it
	events *apptest.Events
	// client reaches the sources; its Now is the rig's clock.
	client *marketreach.Client
}

// bareMarketRig is the rig before any source is given and with the
// marketplace off.
func bareMarketRig(t *testing.T) *marketRig {
	t.Helper()
	lib, plat, events := memlib.New(), platformtest.NewFake(), &apptest.Events{}
	b := apptest.NewBase(lib, plat, plat)
	b.DataDir, b.Version, b.Emit, b.Sent = t.TempDir(), "0.1.0", events.Add, base.NewSentList(lib, nil)
	r := &marketRig{b: b, lib: lib, store: &settingStore{Library: lib}, events: events}
	r.x = extensions.NewExtensions(b, r.store)
	r.m = newExtensionMarket(b, r.store, r.x)
	t.Cleanup(r.x.Job().Stop)
	return r
}

// newMarketRig is the rig with the given sources in place of the built-in
// ones, its client on loopback at now, the sent list kept. The tests of
// the market run one at a time: this machine's loopback filter holds new
// flows, more of them the more start together.
func newMarketRig(t *testing.T, now time.Time, sources ...market.Source) *marketRig {
	t.Helper()
	r := bareMarketRig(t)
	r.client = &marketreach.Client{HTTP: &http.Client{Timeout: 6 * marketSlow}, Now: func() time.Time { return now }}
	r.m.Use(r.client, sources)
	must(t, r.m.SwitchMarket(tctx, true))
	return r
}

// view is the extension "versions" as the UI sees it.
func (r *marketRig) view(t *testing.T) api.Extension {
	t.Helper()
	e, err := r.lib.Extension(tctx, "versions")
	must(t, err)
	return r.x.View(tctx, e)
}

// revokedMark is a mark the market keeps, as it is stored.
type revokedMark struct {
	WasOn bool `json:"wasOn"`
}

// marks are the marks kept, by extension.
func (r *marketRig) marks(t *testing.T) map[string][]revokedMark {
	t.Helper()
	raw, ok, err := r.lib.Setting(tctx, settingMarketRevoked)
	must(t, err)
	ms := map[string][]revokedMark{}
	if ok {
		must(t, json.Unmarshal([]byte(raw), &ms))
	}
	return ms
}

// served is a source in memory served on loopback, listed as id of kind.
func servedSource(t *testing.T, id string, kind market.SourceKind) (*markettest.Source, market.Source) {
	t.Helper()
	src := markettest.New(t, marketNow)
	srv := src.Serve(t)
	return src, src.Market(id, kind, srv.URL)
}

// Nothing is asked while the marketplace is off, and it is off by default.
func TestTheMarketplaceIsOffUntilSwitchedOn(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "test", market.KindStatic)
	r := bareMarketRig(t)
	r.m.Use(&marketreach.Client{HTTP: http.DefaultClient}, []market.Source{at})
	st, err := r.m.State(tctx)
	must(t, err)
	if st.On || len(st.Sources) != 1 || st.Sources[0].Status != api.MarketSourceReady || !st.Sources[0].On {
		t.Fatalf("state %+v", st)
	}
	if _, err := r.m.Refresh(tctx, ""); reason(err) != api.ReasonMarketOff {
		t.Errorf("Refresh while off: %v", err)
	}
	if _, err := r.m.Review(tctx, "test", "versions", ""); reason(err) != api.ReasonMarketOff {
		t.Errorf("Review while off: %v", err)
	}
	if got := src.Requests(); len(got) != 0 {
		t.Errorf("asked %v while off", got)
	}
	r.m.Use(&marketreach.Client{HTTP: http.DefaultClient}, nil)
	st, _ = r.m.State(tctx)
	if len(st.Sources) != 2 || st.Sources[0].Status != api.MarketSourceNotOpen {
		t.Errorf("the built-in sources %+v", st.Sources)
	}
}

// The golden source, written by the marketplace's marketplace static, served as
// files: read, browsed with its source named, the package downloaded,
// checked and reviewed as a file, installed off with its source; every
// request in Sent naming the source.
func TestAnExtensionIsInstalledFromAStaticSource(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("..", "extensions", "market", "testdata", "mirror")
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	key, cat := goldenKey(t, dir)
	at := market.Source{ID: "mirror", Name: "Mirror", Kind: market.KindStatic, Base: srv.URL + "/", Key: key}
	r := newMarketRig(t, cat.Add(time.Hour), at)
	read, err := r.m.Refresh(tctx, "")
	must(t, err)
	if len(read.Sources) != 1 || read.Sources[0].Failed != "" || read.Sources[0].Items != 1 {
		t.Fatalf("read %+v", read)
	}
	items, err := r.m.Browse(tctx)
	must(t, err)
	if len(items) != 1 || items[0].Source != "mirror" || items[0].SourceName != "Mirror" || items[0].Level != string(market.LevelSigned) {
		t.Fatalf("items %+v", items)
	}
	name := items[0].Name
	rev, err := r.m.Review(tctx, "mirror", name, "")
	must(t, err)
	if rev.Case != api.ExtensionCaseNew || rev.Source != "mirror" || "smidja-test."+rev.ID != name {
		t.Fatalf("review %+v", rev)
	}
	e, err := r.m.Install(tctx, "mirror", name, nil)
	must(t, err)
	if e.Source != "mirror" || e.On || e.Form != "archive" {
		t.Fatalf("installed %+v", e)
	}
	if left, _ := filepath.Glob(filepath.Join(r.b.ScratchDir(), datafiles.MarketPattern)); len(left) != 0 {
		t.Errorf("downloads left %v", left)
	}
	sent := r.b.Sent.Since(time.Time{})
	if len(sent) != 5 || !slices.ContainsFunc(sent, func(s api.SentRequest) bool { return s.What == api.SentMarketPackage }) {
		t.Errorf("sent %+v", sent)
	}
	for _, s := range sent {
		if s.Source != "mirror" {
			t.Errorf("a request names %q", s.Source)
		}
	}
}

// goldenKey is the golden source's key and when its catalogue was made.
func goldenKey(t *testing.T, dir string) (string, time.Time) {
	t.Helper()
	var key struct {
		Key string `json:"key"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "v1", "key"))
	must(t, err)
	must(t, json.Unmarshal(b, &key))
	var cat market.Catalog
	b, err = os.ReadFile(filepath.Join(dir, "v1", "products", "explorer", "catalog.json"))
	must(t, err)
	must(t, json.Unmarshal(b, &cat))
	return key.Key, cat.Generated
}

// installFrom installs "versions" at version from the source id.
func (r *marketRig) installFrom(t *testing.T, id, version string) {
	t.Helper()
	_, err := r.m.Refresh(tctx, id)
	must(t, err)
	_, err = r.m.Review(tctx, id, markettest.Item, version)
	must(t, err)
	_, err = r.m.Install(tctx, id, markettest.Item, nil)
	must(t, err)
}

// An update is offered from the source the extension came from, reviewed
// and installed as a file's, the one before kept for Go back; another
// source's copy of the item offers nothing to it.
func TestAnUpdateIsOfferedFromItsOwnSource(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	other, otherAt := servedSource(t, "other", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	other.Add(markettest.Item, "0.9.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.9.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at, otherAt)
	r.installFrom(t, "own", "")
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA, exts.PermFacts))
	src.SetSerial(101)
	ups, err := r.m.Updates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Version != "0.2.0" || ups.Updates[0].Source != "own" || ups.Updates[0].Name != markettest.Item {
		t.Fatalf("updates %+v", ups.Updates)
	}
	if slices.ContainsFunc(other.Requests(), func(p string) bool { return strings.HasSuffix(p, "catalog.json") }) {
		t.Error("Updates asked a source no extension came from")
	}
	if _, err := r.m.Review(tctx, "other", markettest.Item, ""); reason(err) != api.ReasonMarketOtherSource {
		t.Errorf("an update from another source: %v", err)
	}
	rev, err := r.m.Review(tctx, "own", markettest.Item, "")
	must(t, err)
	if rev.Case != api.ExtensionCaseUpdate || !slices.Equal(rev.NewPermissions, []string{exts.PermFacts}) {
		t.Fatalf("review %+v", rev)
	}
	_, err = r.m.Install(tctx, "own", markettest.Item, []string{exts.PermFacts})
	must(t, err)
	if v := r.view(t); v.Version != "0.2.0" || v.Previous != "0.1.0" || v.Source != "own" {
		t.Fatalf("after the update %+v", v)
	}
}

// A package signed by a new key of the same publisher, which the smidja
// marketplace lists for that version, updates the one installed and is
// remembered (the marketplace's Q3); bytes other than the index's are
// refused.
func TestTheMarketplaceVouchesForANewKeyButNotForOtherBytes(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindMarketplace)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	v := src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.Package(t, "0.2.0", markettest.KeyB))
	src.SetSerial(101)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	rev, err := r.m.Review(tctx, "own", markettest.Item, "0.2.0")
	must(t, err)
	if rev.NewKeyOf != "Test publisher" || rev.Signer != markettest.Fingerprint(markettest.KeyB) {
		t.Fatalf("review %+v", rev)
	}
	_, err = r.m.Install(tctx, "own", markettest.Item, nil)
	must(t, err)
	if s := r.view(t).Signer; s != markettest.Fingerprint(markettest.KeyB) {
		t.Errorf("signer %s after the new key", s)
	}
	src.Replace(v, markettest.Package(t, "0.2.0", markettest.KeyA))
	if _, err := r.m.Review(tctx, "own", markettest.Item, "0.2.0"); reason(err) != api.ReasonMarketPackage {
		t.Errorf("other bytes than the index's: %v", err)
	}
}

// A version its source revokes switches the extension off with the
// source's reason, and it stays off; a revoked key of another source does
// not touch it.
func TestARevocationSwitchesTheExtensionOff(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	other, otherAt := servedSource(t, "other", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at, otherAt)
	r.installFrom(t, "own", "")
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	other.RevokeKey(markettest.Fingerprint(markettest.KeyA), "Stolen elsewhere")
	read, err := r.m.Refresh(tctx, "")
	must(t, err)
	if len(read.Revoked) != 0 || !r.view(t).On {
		t.Fatalf("another source's revocation applied: %+v", read.Revoked)
	}
	src.RevokeVersion(markettest.Item, "0.1.0", "Sends files it should not")
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	src.SetSerial(101)
	read, err = r.m.Refresh(tctx, "own")
	must(t, err)
	if len(read.Revoked) != 1 || read.Revoked[0].Reason != "Sends files it should not" {
		t.Fatalf("revoked %+v", read.Revoked)
	}
	v := r.view(t)
	if v.On || v.Off != api.ExtensionOffRevoked || v.Revoked != "Sends files it should not" {
		t.Fatalf("after the revocation %+v", v)
	}
	if err := r.x.Switch(tctx, "versions", true); reason(err) != api.ReasonMarketRevoked {
		t.Errorf("switched on again: %v", err)
	}
	// Browse's card says Revoked (board 207).
	items, err := r.m.Browse(tctx)
	must(t, err)
	if len(items) != 1 || !items[0].InstalledRevoked || items[0].Version != "0.2.0" {
		t.Errorf("Browse after the revocation %+v", items)
	}
}

// Each source's documents are checked with its own key and serials: a
// rollback, a level above Signed from a static source and another key are
// each its source's failure, and the other source reads on.
func TestASourceThatFailsItsCheckIsNotRead(t *testing.T) {
	t.Parallel()
	a, atA := servedSource(t, "a", market.KindStatic)
	b, atB := servedSource(t, "b", market.KindStatic)
	a.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	b.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	b.SetSerial(50)
	r := newMarketRig(t, marketNow.Add(time.Minute), atA, atB)
	_, err := r.m.Refresh(tctx, "")
	must(t, err)
	a.SetSerial(90)
	read, err := r.m.Refresh(tctx, "")
	must(t, err)
	failed := map[string]string{}
	for _, s := range read.Sources {
		failed[s.ID] = s.Failed
	}
	if failed["a"] != market.RefusedSerial || failed["b"] != "" {
		t.Errorf("after a's rollback: %v", failed)
	}
	b.Add(markettest.Item, "0.2.0", market.LevelReviewed, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	if read, _ = r.m.Refresh(tctx, "b"); read.Sources[0].Failed != market.RefusedLevel {
		t.Errorf("Reviewed from a static source: %+v", read.Sources)
	}
	items, err := r.m.Browse(tctx)
	must(t, err)
	if len(items) != 2 || items[0].Source != "a" || items[1].Version != "0.1.0" {
		t.Errorf("browse keeps each source's last read: %+v", items)
	}
}

// An owner's source is added with its key's fingerprint confirmed, read as
// static, and removed; a built-in one stays.
func TestAnOwnersSourceIsAddedAndRemoved(t *testing.T) {
	t.Parallel()
	src, _ := servedSource(t, "x", market.KindStatic)
	r := newMarketRig(t, marketNow, market.Builtin()...)
	check, err := extensionmarket.CheckSource("https://example.test/ext", src.Public())
	must(t, err)
	if _, err := r.m.AddSource(tctx, "Mine", "https://example.test/ext", src.Public(), "ed25519: aaaa"); reason(err) != api.ReasonMarketFingerprint {
		t.Errorf("a fingerprint not confirmed: %v", err)
	}
	s, err := r.m.AddSource(tctx, "Mine", "https://example.test/ext", src.Public(), check.Fingerprint)
	must(t, err)
	if s.Kind != api.MarketKindStatic || !s.Owner || s.Status != api.MarketSourceReady || s.Fingerprint != check.Fingerprint {
		t.Fatalf("source %+v", s)
	}
	if _, err := r.m.AddSource(tctx, "Again", "https://example.test/other", src.Public(), check.Fingerprint); reason(err) != api.ReasonMarketSourceExists {
		t.Errorf("the same key again: %v", err)
	}
	if err := r.m.RemoveSource(tctx, "smidja-marketplace"); reason(err) != api.ReasonMarketBuiltIn {
		t.Errorf("a built-in source removed: %v", err)
	}
	must(t, r.m.RemoveSource(tctx, s.ID))
	if st, _ := r.m.State(tctx); len(st.Sources) != 2 {
		t.Errorf("sources %+v", st.Sources)
	}
}

// A source the owner added that revoked an extension takes its marks
// along when removed: the mark kept whether the extension was on, one the
// owner had switched off stays off, and nothing refuses it as revoked any
// more (review 2026-12-11). One that was on is switched on again through
// Switch, whose own checks hold: here the runtime is missing, so it stays
// off with that reason.
func TestARemovedSourceTakesItsRevocationsAlong(t *testing.T) {
	t.Parallel()
	for _, wasOn := range []bool{true, false} {
		src, at := servedSource(t, "own", market.KindStatic)
		src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
		mine := markettest.New(t, marketNow)
		srv := mine.Serve(t)
		mine.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
		r := newMarketRig(t, marketNow.Add(time.Minute), at)
		r.installFrom(t, "own", "")
		must(t, r.lib.SetExtensionOn(tctx, "versions", wasOn))
		check, err := extensionmarket.CheckSource(srv.URL, mine.Public())
		must(t, err)
		added, err := r.m.AddSource(tctx, "Mine", srv.URL, mine.Public(), check.Fingerprint)
		must(t, err)
		mine.RevokeKey(markettest.Fingerprint(markettest.KeyA), "Stolen")
		read, err := r.m.Refresh(tctx, added.ID)
		must(t, err)
		if len(read.Revoked) != 1 || r.view(t).On {
			t.Fatalf("was on %v: revoked %+v, on %v", wasOn, read.Revoked, r.view(t).On)
		}
		if ms := r.marks(t); len(ms["versions"]) != 1 || ms["versions"][0].WasOn != wasOn {
			t.Errorf("was on %v: the marks %+v", wasOn, ms)
		}
		must(t, r.m.RemoveSource(tctx, added.ID))
		if v := r.view(t); v.On || v.Revoked != "" {
			t.Errorf("was on %v: after the source went %+v", wasOn, v)
		}
		if ms := r.marks(t); len(ms) != 0 {
			t.Errorf("was on %v: the mark outlived its source", wasOn)
		}
		if err := r.x.Switch(tctx, "versions", true); reason(err) == api.ReasonMarketRevoked {
			t.Errorf("was on %v: still refused as revoked", wasOn)
		}
	}
}
