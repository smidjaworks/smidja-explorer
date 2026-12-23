// Package markettest is test support for the market's readers: a source
// held in memory, its catalogue and index of extensions signed on each
// request by the source's key, served with its packages by httptest on
// loopback, and the package of the extension "versions" it lists
// (package.go). docsign, below it, signs the documents. Only tests import it.
package markettest

import (
	"bytes"
	"cmp"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest/docsign"
	"reflib/internal/extensions/pack"
)

// The routes a source serves (formats.md §3).
const (
	CatalogPath = "/v1/products/explorer/catalog.json"
	IndexPath   = "/v1/products/explorer/kinds/extension/index.json"
)

// Source is a source in memory. Change it between reads with its methods;
// every read signs what it holds then.
type Source struct {
	Key ed25519.PrivateKey

	mu       sync.Mutex
	now      time.Time
	serial   int64
	ttl      time.Duration
	items    map[string]*market.Item
	revoked  market.Revoked
	packages map[string][]byte // by path
	requests []string          // the paths asked, in order
}

// New is an empty source signed by a new key, its documents dated now,
// valid a week, serial 100.
func New(t *testing.T, now time.Time) *Source {
	t.Helper()
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &Source{
		Key: key, now: now, serial: 100, ttl: 7 * 24 * time.Hour, items: map[string]*market.Item{},
		revoked: market.Revoked{Versions: []market.RevokedVersion{}, Keys: []market.RevokedKey{}}, packages: map[string][]byte{},
	}
}

// Public is the source's public key in standard base64.
func (s *Source) Public() string {
	pub, _ := s.Key.Public().(ed25519.PublicKey)
	return base64.StdEncoding.EncodeToString(pub)
}

// Add lists the package data as version of the item name at level, its
// key's fingerprint keyFP; served at a host-relative URL. The item's
// publisher is the one its name starts with.
func (s *Source) Add(name, version string, level market.Level, keyFP string, data []byte) market.Version {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum := sha256.Sum256(data)
	hexSum := hex.EncodeToString(sum[:])
	path := "/v1/packages/" + hexSum[:2] + "/" + hexSum + ".smidja-extension"
	s.packages[path] = data
	v := market.Version{
		Version: version, URL: path, SHA256: hexSum, Size: int64(len(data)), Key: keyFP, Level: level,
		Published: s.now, Title: map[string]string{"en": name}, About: map[string]string{"en": "A test."},
	}
	it, ok := s.items[name]
	if !ok {
		id, _, _ := strings.Cut(name, ".")
		it = &market.Item{Name: name, Publisher: market.Publisher{ID: id, Name: strings.ToUpper(id[:1]) + id[1:] + " publisher"}}
		s.items[name] = it
	}
	it.Versions = append(it.Versions, v)
	slices.SortFunc(it.Versions, func(a, b market.Version) int {
		if older, _ := pack.Older(a.Version, b.Version); older {
			return 1
		}
		return -1
	})
	return v
}

// Change changes the version listed of the item name: its requires or
// attributes, say.
func (s *Source) Change(name, version string, change func(v *market.Version)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it := s.items[name]
	for i := range it.Versions {
		if it.Versions[i].Version == version {
			change(&it.Versions[i])
		}
	}
}

// SetReadme lists text as the README of the version of the item name,
// served at a host-relative URL as the marketplace serves one.
func (s *Source) SetReadme(name, version, text string) {
	sum := sha256.Sum256([]byte(text))
	hexSum := hex.EncodeToString(sum[:])
	path := "/v1/readmes/" + hexSum[:2] + "/" + hexSum + ".md"
	s.Change(name, version, func(v *market.Version) {
		v.ReadmeURL, v.ReadmeSHA256, v.ReadmeSize = path, hexSum, int64(len(text))
	})
	s.mu.Lock()
	s.packages[path] = []byte(text)
	s.mu.Unlock()
}

// SetIcon lists data as the own picture of the version of the item name,
// ending as ext says (".svg"), served as the marketplace serves one.
func (s *Source) SetIcon(name, version, ext string, data []byte) {
	sum := sha256.Sum256(data)
	hexSum := hex.EncodeToString(sum[:])
	path := "/v1/icons/" + hexSum[:2] + "/" + hexSum + ext
	s.Change(name, version, func(v *market.Version) { v.IconURL, v.IconSHA256 = path, hexSum })
	s.ReplaceAt(path, data)
}

// Replace puts data in place of the package of v: a source that serves
// other bytes than its index lists.
func (s *Source) Replace(v market.Version, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packages[v.URL] = data
}

// ReplaceAt puts data in place of the file at path (a README, say).
func (s *Source) ReplaceAt(path string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packages[path] = data
}

// RevokeVersion and RevokeKey add to the revoked lists, and leave the
// version out of the items as the marketplace does.
func (s *Source) RevokeVersion(name, version, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked.Versions = append(s.revoked.Versions, market.RevokedVersion{Name: name, Version: version, Reason: reason, At: s.now})
	if it, ok := s.items[name]; ok {
		it.Versions = slices.DeleteFunc(it.Versions, func(v market.Version) bool { return v.Version == version })
	}
}

// RevokeKey revokes a key by its fingerprint.
func (s *Source) RevokeKey(fingerprint, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked.Keys = append(s.revoked.Keys, market.RevokedKey{Fingerprint: fingerprint, Reason: reason, At: s.now})
}

// SetSerial numbers the next documents.
func (s *Source) SetSerial(n int64) { s.mu.Lock(); s.serial = n; s.mu.Unlock() }

// SetTTL sets how long the next documents are valid.
func (s *Source) SetTTL(d time.Duration) { s.mu.Lock(); s.ttl = d; s.mu.Unlock() }

// Requests are the paths asked so far.
func (s *Source) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// Serve serves the source on loopback until the test ends; its URL is the
// base.
func (s *Source) Serve(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(srv.Close)
	return srv
}

func (s *Source) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, r.URL.Path)
	s.mu.Unlock()
	body, ok := s.file(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")      // as GitHub Pages types what it does not know
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body)) // a Range request answered as GitHub Pages does
}

// file is the bytes at path; not ok for none.
func (s *Source) file(path string) ([]byte, bool) {
	idx, cat := s.Documents()
	switch path {
	case CatalogPath:
		return cat.Body, true
	case CatalogPath + ".sig":
		return cat.Signature, true
	case IndexPath:
		return idx.Body, true
	case IndexPath + ".sig":
		return idx.Signature, true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.packages[path]
	return bytes.Clone(data), ok
}

// Documents are the index and the catalogue as the source signs them now.
func (s *Source) Documents() (index, catalog docsign.Signed) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := market.Header{Format: market.Format, Product: market.Product, Serial: s.serial, Generated: s.now.UTC(), Expires: s.now.Add(s.ttl).UTC()}
	idx := market.Index{Header: h, Kind: market.Kind, Items: []market.Item{}, Revoked: s.revoked}
	for _, it := range s.items {
		idx.Items = append(idx.Items, *it)
	}
	slices.SortFunc(idx.Items, func(a, b market.Item) int { return cmp.Compare(a.Name, b.Name) })
	index, err := docsign.Sign(idx, s.Key)
	if err != nil {
		panic(err)
	}
	c := market.Catalog{Header: h, Name: "smidja explorer", Kinds: []market.KindEntry{{
		Kind: market.Kind, FileExt: ".smidja-extension", Index: IndexPath, Signature: IndexPath + ".sig",
		SHA256: index.SHA256, Serial: s.serial, Items: len(idx.Items),
	}}}
	catalog, err = docsign.Sign(c, s.Key)
	if err != nil {
		panic(err)
	}
	return index, catalog
}

// Market is the source as the app lists it, at base.
func (s *Source) Market(id string, kind market.SourceKind, base string) market.Source {
	return market.Source{ID: id, Name: strings.ToUpper(id[:1]) + id[1:], Kind: kind, Base: base + "/", Key: s.Public()}
}
