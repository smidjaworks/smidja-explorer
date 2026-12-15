package extensions

import (
	"crypto/ed25519"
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
	"reflib/internal/app/base"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
	"reflib/internal/extensions/market/reach"
	"reflib/internal/extensions/pack"
)

// marketNow is the tests' sources' clock.
var marketNow = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

// marketRig is the rig with the given sources in place of the built-in
// ones, its client on loopback at now, the sent list kept. The tests of
// the market run one at a time: this machine's loopback filter holds new
// flows, more of them the more start together.
func marketRig(t *testing.T, now time.Time, sources ...market.Source) *rig {
	t.Helper()
	r := newRig(t)
	r.x.b.Sent = base.NewSentList(r.lib, nil)
	client := &reach.Client{HTTP: &http.Client{Timeout: 6 * slow}, Now: func() time.Time { return now }}
	r.x.UseMarket(client, sources)
	must(t, r.x.SwitchMarket(tctx, true))
	return r
}

// fingerprint is the fingerprint of key's public key.
func fingerprint(key ed25519.PrivateKey) string {
	pub, _ := key.Public().(ed25519.PublicKey)
	return pack.Fingerprint(pub)
}

// item is the name the tests' sources list "versions" by.
const item = "test.versions"

// packageBytes is a package of the extension "versions" of the publisher
// "test" at version, signed by key, asking perms.
func packageBytes(t *testing.T, version string, key ed25519.PrivateKey, perms ...string) []byte {
	t.Helper()
	asked := `"` + strings.Join(append([]string{extensions.PermCommand}, perms...), `","`) + `"`
	m := `{"protocol":[1],"app":"explorer","profile":[1],"id":"versions","version":"` + version + `",` +
		`"publisher":{"id":"test","name":"Test publisher"},` +
		`"name":{"en":"Versions"},"about":{"en":"A test."},"hooks":["files.command"],"permissions":[` + asked + `],` +
		`"commands":[{"id":"check","scope":"folder","label":{"en":"Check"}}],"run":{"runtime":"node","entry":"server.mjs"}}`
	data, err := pack.Build(map[string][]byte{"extension.json": []byte(m), "server.mjs": []byte("// " + version + "\n")}, key)
	must(t, err)
	return data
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
	r := newRig(t)
	r.x.UseMarket(&reach.Client{HTTP: http.DefaultClient}, []market.Source{at})
	st, err := r.x.MarketState(tctx)
	must(t, err)
	if st.On || len(st.Sources) != 1 || st.Sources[0].Status != api.MarketSourceReady || !st.Sources[0].On {
		t.Fatalf("state %+v", st)
	}
	if _, err := r.x.Refresh(tctx, ""); reason(err) != api.ReasonMarketOff {
		t.Errorf("Refresh while off: %v", err)
	}
	if _, err := r.x.Review(tctx, "test", "versions", ""); reason(err) != api.ReasonMarketOff {
		t.Errorf("Review while off: %v", err)
	}
	if got := src.Requests(); len(got) != 0 {
		t.Errorf("asked %v while off", got)
	}
	r.x.UseMarket(&reach.Client{HTTP: http.DefaultClient}, nil)
	st, _ = r.x.MarketState(tctx)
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
	dir := filepath.Join("..", "..", "..", "extensions", "market", "testdata", "mirror")
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	key, cat := goldenKey(t, dir)
	at := market.Source{ID: "mirror", Name: "Mirror", Kind: market.KindStatic, Base: srv.URL + "/", Key: key}
	r := marketRig(t, cat.Add(time.Hour), at)
	read, err := r.x.Refresh(tctx, "")
	must(t, err)
	if len(read.Sources) != 1 || read.Sources[0].Failed != "" || read.Sources[0].Items != 1 {
		t.Fatalf("read %+v", read)
	}
	items, err := r.x.Browse(tctx)
	must(t, err)
	if len(items) != 1 || items[0].Source != "mirror" || items[0].SourceName != "Mirror" || items[0].Level != string(market.LevelSigned) {
		t.Fatalf("items %+v", items)
	}
	name := items[0].Name
	rev, err := r.x.Review(tctx, "mirror", name, "")
	must(t, err)
	if rev.Case != api.ExtensionCaseNew || rev.Source != "mirror" || "smidja-test."+rev.ID != name {
		t.Fatalf("review %+v", rev)
	}
	e, err := r.x.Install(tctx, "mirror", name, nil)
	must(t, err)
	if e.Source != "mirror" || e.On || e.Form != "archive" {
		t.Fatalf("installed %+v", e)
	}
	if left, _ := filepath.Glob(filepath.Join(r.x.b.ScratchDir(), datafiles.MarketPattern)); len(left) != 0 {
		t.Errorf("downloads left %v", left)
	}
	sent := r.x.b.Sent.Since(time.Time{})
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
func (r *rig) installFrom(t *testing.T, id, version string) {
	t.Helper()
	_, err := r.x.Refresh(tctx, id)
	must(t, err)
	_, err = r.x.Review(tctx, id, item, version)
	must(t, err)
	_, err = r.x.Install(tctx, id, item, nil)
	must(t, err)
}

// An update is offered from the source the extension came from, reviewed
// and installed as a file's, the one before kept for Go back; another
// source's copy of the item offers nothing to it.
func TestAnUpdateIsOfferedFromItsOwnSource(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	other, otherAt := servedSource(t, "other", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	other.Add(item, "0.9.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.9.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at, otherAt)
	r.installFrom(t, "own", "")
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA, extensions.PermFacts))
	src.SetSerial(101)
	ups, err := r.x.MarketUpdates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Version != "0.2.0" || ups.Updates[0].Source != "own" || ups.Updates[0].Name != item {
		t.Fatalf("updates %+v", ups.Updates)
	}
	if slices.ContainsFunc(other.Requests(), func(p string) bool { return strings.HasSuffix(p, "catalog.json") }) {
		t.Error("Updates asked a source no extension came from")
	}
	if _, err := r.x.Review(tctx, "other", item, ""); reason(err) != api.ReasonMarketOtherSource {
		t.Errorf("an update from another source: %v", err)
	}
	rev, err := r.x.Review(tctx, "own", item, "")
	must(t, err)
	if rev.Case != api.ExtensionCaseUpdate || !slices.Equal(rev.NewPermissions, []string{extensions.PermFacts}) {
		t.Fatalf("review %+v", rev)
	}
	_, err = r.x.Install(tctx, "own", item, []string{extensions.PermFacts})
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
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	v := src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyB), packageBytes(t, "0.2.0", keyB))
	src.SetSerial(101)
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	rev, err := r.x.Review(tctx, "own", item, "0.2.0")
	must(t, err)
	if rev.NewKeyOf != "Test publisher" || rev.Signer != fingerprint(keyB) {
		t.Fatalf("review %+v", rev)
	}
	_, err = r.x.Install(tctx, "own", item, nil)
	must(t, err)
	if s := r.view(t).Signer; s != fingerprint(keyB) {
		t.Errorf("signer %s after the new key", s)
	}
	src.Replace(v, packageBytes(t, "0.2.0", keyA))
	if _, err := r.x.Review(tctx, "own", item, "0.2.0"); reason(err) != api.ReasonMarketPackage {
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
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at, otherAt)
	r.installFrom(t, "own", "")
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	other.RevokeKey(fingerprint(keyA), "Stolen elsewhere")
	read, err := r.x.Refresh(tctx, "")
	must(t, err)
	if len(read.Revoked) != 0 || !r.view(t).On {
		t.Fatalf("another source's revocation applied: %+v", read.Revoked)
	}
	src.RevokeVersion(item, "0.1.0", "Sends files it should not")
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	src.SetSerial(101)
	read, err = r.x.Refresh(tctx, "own")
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
	items, err := r.x.Browse(tctx)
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
	a.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	b.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	b.SetSerial(50)
	r := marketRig(t, marketNow.Add(time.Minute), atA, atB)
	_, err := r.x.Refresh(tctx, "")
	must(t, err)
	a.SetSerial(90)
	read, err := r.x.Refresh(tctx, "")
	must(t, err)
	failed := map[string]string{}
	for _, s := range read.Sources {
		failed[s.ID] = s.Failed
	}
	if failed["a"] != market.RefusedSerial || failed["b"] != "" {
		t.Errorf("after a's rollback: %v", failed)
	}
	b.Add(item, "0.2.0", market.LevelReviewed, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	if read, _ = r.x.Refresh(tctx, "b"); read.Sources[0].Failed != market.RefusedLevel {
		t.Errorf("Reviewed from a static source: %+v", read.Sources)
	}
	items, err := r.x.Browse(tctx)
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
	r := marketRig(t, marketNow, market.Builtin()...)
	check, err := CheckSource("https://example.test/ext", src.Public())
	must(t, err)
	if _, err := r.x.AddSource(tctx, "Mine", "https://example.test/ext", src.Public(), "ed25519: aaaa"); reason(err) != api.ReasonMarketFingerprint {
		t.Errorf("a fingerprint not confirmed: %v", err)
	}
	s, err := r.x.AddSource(tctx, "Mine", "https://example.test/ext", src.Public(), check.Fingerprint)
	must(t, err)
	if s.Kind != api.MarketKindStatic || !s.Owner || s.Status != api.MarketSourceReady || s.Fingerprint != check.Fingerprint {
		t.Fatalf("source %+v", s)
	}
	if _, err := r.x.AddSource(tctx, "Again", "https://example.test/other", src.Public(), check.Fingerprint); reason(err) != api.ReasonMarketSourceExists {
		t.Errorf("the same key again: %v", err)
	}
	if err := r.x.RemoveSource(tctx, "smidja-marketplace"); reason(err) != api.ReasonMarketBuiltIn {
		t.Errorf("a built-in source removed: %v", err)
	}
	must(t, r.x.RemoveSource(tctx, s.ID))
	if st, _ := r.x.MarketState(tctx); len(st.Sources) != 2 {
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
		src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
		mine := markettest.New(t, marketNow)
		srv := mine.Serve(t)
		mine.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
		r := marketRig(t, marketNow.Add(time.Minute), at)
		r.installFrom(t, "own", "")
		must(t, r.lib.SetExtensionOn(tctx, "versions", wasOn))
		check, err := CheckSource(srv.URL, mine.Public())
		must(t, err)
		added, err := r.x.AddSource(tctx, "Mine", srv.URL, mine.Public(), check.Fingerprint)
		must(t, err)
		mine.RevokeKey(fingerprint(keyA), "Stolen")
		read, err := r.x.Refresh(tctx, added.ID)
		must(t, err)
		if len(read.Revoked) != 1 || r.view(t).On {
			t.Fatalf("was on %v: revoked %+v, on %v", wasOn, read.Revoked, r.view(t).On)
		}
		if ms, _ := r.x.revokedMarks(tctx); len(ms["versions"]) != 1 || ms["versions"][0].WasOn != wasOn {
			t.Errorf("was on %v: the marks %+v", wasOn, ms)
		}
		must(t, r.x.RemoveSource(tctx, added.ID))
		if v := r.view(t); v.On || v.Revoked != "" {
			t.Errorf("was on %v: after the source went %+v", wasOn, v)
		}
		if ms, _ := r.x.revokedMarks(tctx); len(ms) != 0 {
			t.Errorf("was on %v: the mark outlived its source", wasOn)
		}
		if err := r.x.Switch(tctx, "versions", true); reason(err) == api.ReasonMarketRevoked {
			t.Errorf("was on %v: still refused as revoked", wasOn)
		}
	}
}
