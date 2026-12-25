package market

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/extensions/market/markettest/docsign"
	"reflib/internal/extensions/pack"
)

// mirror reads a file of the golden static source (testdata/mirror).
func mirror(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "mirror", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// golden is the mirror's key and the Expect its documents pass: dated at
// their generation, read as a static source.
func golden(t *testing.T) (Catalog, Expect) {
	t.Helper()
	var key struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(mirror(t, "v1/key"), &key); err != nil {
		t.Fatal(err)
	}
	pub, err := pack.ParsePublic(key.Key)
	if err != nil {
		t.Fatal(err)
	}
	var c Catalog
	if err := json.Unmarshal(mirror(t, "v1/products/explorer/catalog.json"), &c); err != nil {
		t.Fatal(err)
	}
	return c, Expect{Key: pub, Product: Product, Now: c.Generated.Add(time.Hour), MaxLevel: LevelSigned}
}

// The documents the marketplace's marketplace static signed pass, read as a
// static source: the catalogue, then the index it lists by its hash.
func TestTheMarketplacesDocumentsVerify(t *testing.T) {
	_, e := golden(t)
	cat, err := VerifyCatalog(mirror(t, "v1/products/explorer/catalog.json"), mirror(t, "v1/products/explorer/catalog.json.sig"), e)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Kinds) != 1 || cat.Kinds[0].Kind != Kind {
		t.Fatalf("kinds %+v", cat.Kinds)
	}
	idx, err := VerifyIndex(mirror(t, "v1/products/explorer/kinds/extension/index.json"),
		mirror(t, "v1/products/explorer/kinds/extension/index.json.sig"), e, Kind, cat.Kinds[0].SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Items) != 1 || idx.Items[0].Versions[0].Level != LevelSigned || len(idx.Revoked.Versions) != 1 {
		t.Fatalf("index %+v", idx)
	}
	v := idx.Items[0].Versions[0]
	if pkg := mirror(t, v.URL[1:]); int64(len(pkg)) != v.Size {
		t.Errorf("the package is %d bytes, the index says %d", len(pkg), v.Size)
	}
	u, err := Resolve("https://example.test/mirror/v1/products/explorer/kinds/extension/index.json", v.URL)
	if err != nil || u != "https://example.test"+v.URL {
		t.Errorf("a host-relative URL resolves to %q, %v", u, err)
	}
}

// Each refusal of the golden documents, by its code.
func TestTheMarketplacesDocumentsAreRefusedWhenTheyShouldBe(t *testing.T) {
	cat, e := golden(t)
	body, sig := mirror(t, "v1/products/explorer/catalog.json"), mirror(t, "v1/products/explorer/catalog.json.sig")
	other, _, _ := ed25519.GenerateKey(nil)
	changed := append([]byte(nil), body...)
	changed[len(changed)-3] ^= 1
	cases := map[string]struct {
		body []byte
		e    func(Expect) Expect
		code string
	}{
		"another key":     {body, func(e Expect) Expect { e.Key = other; return e }, RefusedSignature},
		"no key":          {body, func(e Expect) Expect { e.Key = nil; return e }, RefusedSignature},
		"changed bytes":   {changed, func(e Expect) Expect { return e }, RefusedSignature},
		"expired":         {body, func(e Expect) Expect { e.Now = cat.Expires; return e }, RefusedExpired},
		"serial rollback": {body, func(e Expect) Expect { e.LastSerial = cat.Serial + 1; return e }, RefusedSerial},
		"another product": {body, func(e Expect) Expect { e.Product = "notes"; return e }, RefusedProduct},
	}
	for name, tc := range cases {
		_, err := VerifyCatalog(tc.body, sig, tc.e(e))
		if RefusalCode(err) != tc.code {
			t.Errorf("%s: %v, want %s", name, err, tc.code)
		}
	}
	if _, err := VerifyCatalog(body, sig, func() Expect { e.LastSerial = cat.Serial; return e }()); err != nil {
		t.Errorf("the same serial again: %v", err)
	}
	idx, isig := mirror(t, "v1/products/explorer/kinds/extension/index.json"), mirror(t, "v1/products/explorer/kinds/extension/index.json.sig")
	if _, err := VerifyIndex(idx, isig, e, Kind, "00"); RefusalCode(err) != RefusedHash {
		t.Errorf("another hash: %v", err)
	}
	if _, err := VerifyIndex(idx, isig, e, "theme", ""); RefusalCode(err) != RefusedKind {
		t.Errorf("another kind: %v", err)
	}
}

// A document of a later format says so, not that it is broken, even when a
// field this app knows has another type in it.
func TestALaterFormatNeedsANewerApp(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	e := Expect{Key: pub, Product: Product, Now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	for format, want := range map[int]string{Format + 1: RefusedFormat, Format: RefusedJSON} {
		s, err := docsign.Sign(map[string]any{"format": format, "product": []string{Product}, "serial": "8", "kinds": 3, "items": "elsewhere"}, key)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := VerifyCatalog(s.Body, s.Signature, e); RefusalCode(err) != want {
			t.Errorf("a catalogue of format %d: %v, want %s", format, err, want)
		}
		if _, err := VerifyIndex(s.Body, s.Signature, e, Kind, s.SHA256); RefusalCode(err) != want {
			t.Errorf("an index of format %d: %v, want %s", format, err, want)
		}
	}
}

// signedIndex is an index of one item at level, its publisher with ids,
// signed by a new key.
func signedIndex(t *testing.T, level Level, ids ...Identity) (docsign.Signed, Expect) {
	t.Helper()
	pub, key, _ := ed25519.GenerateKey(nil)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	idx := Index{
		Header: Header{Format: Format, Product: Product, Serial: 7, Generated: now, Expires: now.Add(time.Hour)}, Kind: Kind,
		Items: []Item{{Name: "a.b", Publisher: Publisher{ID: "a", Name: "A", Identities: ids}, Versions: []Version{{Version: "1.0.0", Level: level}}}},
	}
	s, err := docsign.Sign(idx, key)
	if err != nil {
		t.Fatal(err)
	}
	return s, Expect{Key: pub, Product: Product, Now: now}
}

// A static source claims at most Signed: a higher level, an unknown one
// or a publisher's identities refuse its index whole; the marketplace may.
func TestAStaticSourceIsCappedAtSigned(t *testing.T) {
	for _, tc := range []struct {
		level Level
		ids   []Identity
		ok    bool
	}{
		{LevelSigned, nil, true},
		{LevelReviewed, nil, false},
		{LevelVerifiedPublisher, nil, false},
		{"gold", nil, false},
		{LevelSigned, []Identity{{Kind: "github", Subject: "a"}}, false},
	} {
		s, e := signedIndex(t, tc.level, tc.ids...)
		e.MaxLevel = LevelSigned
		_, err := VerifyIndex(s.Body, s.Signature, e, Kind, s.SHA256)
		if (err == nil) != tc.ok || (err != nil && RefusalCode(err) != RefusedLevel) {
			t.Errorf("%s %v: %v", tc.level, tc.ids, err)
		}
		e.MaxLevel = ""
		if _, err := VerifyIndex(s.Body, s.Signature, e, Kind, s.SHA256); err != nil {
			t.Errorf("the marketplace's %s: %v", tc.level, err)
		}
	}
}

// The built-in sources: the marketplace not open yet, the static one
// without a key until its owner makes it; a static source is capped.
func TestTheBuiltInSources(t *testing.T) {
	b := Builtin()
	if len(b) != 2 || b[0].Kind != KindMarketplace || b[1].Kind != KindStatic {
		t.Fatalf("sources %+v", b)
	}
	if b[0].Status() != SourceNotOpen || b[0].MaxLevel() != "" || b[1].MaxLevel() != LevelSigned {
		t.Errorf("marketplace %s %q, static %q", b[0].Status(), b[0].MaxLevel(), b[1].MaxLevel())
	}
	if b[1].Key == "" && b[1].Status() != SourceNoKey {
		t.Errorf("a source without a key is %s", b[1].Status())
	}
	if u, err := b[1].CatalogURL(); err != nil || u != "https://smidjaworks.github.io/smidja-explorer-extensions/v1/products/explorer/catalog.json" {
		t.Errorf("catalogue at %q, %v", u, err)
	}
}

// A base is https, or http to this computer; an owner's source is static,
// its key confirmed by the fingerprint, typed grouped or not.
func TestAnOwnersSource(t *testing.T) {
	for raw, ok := range map[string]bool{
		"https://example.test/x": true, "http://127.0.0.1:8080": true, "http://localhost/": true,
		"http://example.test/": false, "ftp://example.test/": false, "https://u:p@example.test/": false,
		"https://example.test/?q=1": false, "/relative": false,
	} {
		if _, err := CheckBase(raw); (err == nil) != ok {
			t.Errorf("CheckBase(%q): %v", raw, err)
		}
	}
	pub, _, _ := ed25519.GenerateKey(nil)
	key := pack.PublicText(pub)
	f := pack.Fingerprint(pub)
	s, err := OwnerSource("", "https://example.test/x", key, pack.Grouped(f))
	if err != nil || s.Kind != KindStatic || !s.Owner || s.Base != "https://example.test/x/" || s.Name != "example.test" || s.Fingerprint() != f {
		t.Fatalf("source %+v, %v", s, err)
	}
	if _, err := OwnerSource("", "https://example.test/x", key, "ed25519:aaaa"); !errors.Is(err, ErrFingerprint) {
		t.Errorf("another fingerprint: %v", err)
	}
	const local = "http://127.0.0.1:8080/i.json"
	if _, err := Resolve("https://example.test/x/catalog.json", local); err == nil {
		t.Error("a document on the internet leads to this computer")
	}
	if got, err := Resolve("http://localhost:8080/catalog.json", local); err != nil || got != local {
		t.Errorf("a local marketplace's document: %q, %v", got, err)
	}
	if _, err := Resolve("https://example.test/x/catalog.json", "http://elsewhere.test/i.json"); err == nil {
		t.Error("an http URL to another computer was resolved")
	}
}

// The version offered is the highest the app's version fits; an update is
// a later one; the revoked lists name a version or its key.
func TestWhatAnIndexMeans(t *testing.T) {
	it := Item{Name: "a.b", Versions: []Version{{Version: "2.0.0", Requires: ">=2"}, {Version: "1.1.0", Requires: ">=1.4"}, {Version: "1.0.0"}}}
	if v, _ := Offered(it, "1.5.0-dev"); v.Version != "1.1.0" {
		t.Errorf("offered %s", v.Version)
	}
	if v, _ := Offered(it, "dev"); v.Version != "2.0.0" {
		t.Errorf("a build of one's own: %s", v.Version)
	}
	if _, ok := UpdateOf(it, "1.1.0", "1.5.0"); ok {
		t.Error("the version installed is offered as its update")
	}
	if v, ok := UpdateOf(it, "1.0.0", "1.5.0"); !ok || v.Version != "1.1.0" {
		t.Errorf("update %s %v", v.Version, ok)
	}
	idx := Index{Revoked: Revoked{
		Versions: []RevokedVersion{{Name: "a.b", Version: "1.0.0", Reason: "bad"}},
		Keys:     []RevokedKey{{Fingerprint: "ed25519:k", Reason: "stolen"}},
	}}
	installed := []Installed{
		{ID: "b", Name: "a.b", Version: "1.0.0"},
		{ID: "d", Name: "c.d", Version: "1.0.0", Signer: "ed25519:k", Own: true},
		{ID: "f", Name: "e.f", Version: "1.0.0"},
		{ID: "h", Name: "g.h", Version: "1.0.0", Signer: "ed25519:k"}, // from a file, not listed here
	}
	got := Revocations(installed, idx, false)
	if len(got) != 2 || got[0].Reason != "bad" || got[0].ID != "b" || got[1].Key != "ed25519:k" || got[1].ID != "d" {
		t.Errorf("revocations %+v", got)
	}
	if got := Revocations(installed, idx, true); len(got) != 3 || got[2].ID != "h" {
		t.Errorf("the marketplace's revoked keys reach every extension: %+v", got)
	}
	idx.Items = []Item{{Name: "g.h"}}
	if got := Revocations(installed, idx, false); len(got) != 3 || got[2].ID != "h" {
		t.Errorf("a key revoked reaches one from a file of an item the source lists: %+v", got)
	}
	if reason, key, ok := idx.Revoked.Of("x.y", Version{Version: "2.0.0", Key: "ed25519:k"}); !ok || !key || reason != "stolen" {
		t.Errorf("a version signed by a revoked key: %q %v %v", reason, key, ok)
	}
	if reason, key, ok := idx.Revoked.Of("a.b", Version{Version: "1.0.0"}); !ok || key || reason != "bad" {
		t.Errorf("a revoked version: %q %v %v", reason, key, ok)
	}
	newer := Item{Versions: []Version{{Version: "2.0.0", Requires: ">=9.0.0"}, {Version: "1.1.0"}}}
	if v, ok := Waiting(newer, "1.0.0", "1.5.0"); !ok || v.Version != "2.0.0" {
		t.Errorf("waiting %s %v", v.Version, ok)
	}
	if _, ok := Waiting(newer, "2.0.0", "1.5.0"); ok {
		t.Error("the version installed waits")
	}
	if id := IDOf(Item{Name: "pw.source-lookup", Publisher: Publisher{ID: "pw"}}); id != "source-lookup" || FullName("pw", id) != "pw.source-lookup" {
		t.Errorf("the ID of an item %q", id)
	}
}
