package market

import (
	_ "embed" // sources.json
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"reflib/internal/extensions/pack"
	"reflib/internal/loopback"
)

// The sources an app reads (ADR 0076, the marketplace's decision 0007):
// each a base URL, the key its documents are verified by, and whether it is
// the marketplace or a static source. Two are built in (sources.json); the
// owner may add more, read as static sources.

// SourceKind is what a source is.
type SourceKind string

const (
	// KindMarketplace is the smidja marketplace: it vouches for levels
	// above Signed.
	KindMarketplace SourceKind = "marketplace"
	// KindStatic is the read routes as plain files, signed by the source's
	// own key: never above Signed.
	KindStatic SourceKind = "static"
)

// The states of a source (Source.Status).
const (
	SourceReady   = "ready"    // it has a key and may be reached
	SourceNoKey   = "no_key"   // its key is not made yet
	SourceNotOpen = "not_open" // it is not open yet (the marketplace before it is hosted)
)

// Source is one source of extensions.
type Source struct {
	ID   string     `json:"id"`
	Name string     `json:"name"` // a proper name, shown as it is
	Kind SourceKind `json:"kind"`
	Base string     `json:"base"` // the URL the read routes are under, ending in /
	Key  string     `json:"key"`  // its public key in standard base64; "" before it is made
	// Closed is why a source cannot be reached yet (SourceNotOpen); "" for
	// none.
	Closed string `json:"closed,omitempty"`
	// Owner says the owner added it.
	Owner bool `json:"owner,omitempty"`
}

//go:embed sources.json
var builtinJSON []byte

// Builtin is the built-in sources, the marketplace first.
func Builtin() []Source {
	var f struct {
		Sources []Source `json:"sources"`
	}
	if err := json.Unmarshal(builtinJSON, &f); err != nil {
		panic("market: sources.json: " + err.Error()) // embedded; a test reads it
	}
	return f.Sources
}

// Status is whether the source may be reached: SourceReady, or why not.
func (s Source) Status() string {
	switch {
	case s.Closed != "":
		return s.Closed
	case s.Key == "":
		return SourceNoKey
	}
	return SourceReady
}

// MaxLevel is the highest level the source may claim: none for the
// marketplace, Signed for any other.
func (s Source) MaxLevel() Level {
	if s.Kind == KindMarketplace && !s.Owner {
		return ""
	}
	return LevelSigned
}

// Fingerprint is the fingerprint of the source's key; "" when it has none
// or it is not a key.
func (s Source) Fingerprint() string {
	f, _ := KeyFingerprint(s.Key)
	return f
}

// Expect is what reading the source's documents expects, the last serial
// kept given.
func (s Source) Expect(now time.Time, last int64) (Expect, error) {
	pub, err := pack.ParsePublic(s.Key)
	if err != nil {
		return Expect{}, err
	}
	return Expect{Key: pub, Product: Product, Now: now, LastSerial: last, MaxLevel: s.MaxLevel()}, nil
}

// CatalogURL is the address of this app's catalogue at the source. A
// product never asks the list of products: it knows its catalogue's path.
func (s Source) CatalogURL() (string, error) {
	base, err := CheckBase(s.Base)
	if err != nil {
		return "", err
	}
	return Resolve(base, "v1/products/"+Product+"/catalog.json")
}

// KeyFingerprint is the fingerprint of a public key in standard base64.
func KeyFingerprint(key string) (string, error) {
	pub, err := pack.ParsePublic(strings.TrimSpace(key))
	if err != nil {
		return "", err
	}
	return pack.Fingerprint(pub), nil
}

// ErrAddress is a source's address or a document's URL the app does not
// reach: not https, or http to another computer or from one, or with a
// user, a query or a fragment in a base.
var ErrAddress = errors.New("market: not an address a source is read from")

// CheckBase is a source's base URL as kept: https (http only to this
// computer, for a local marketplace), no user, query or fragment, ending
// in /.
func CheckBase(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !reachable(u) {
		return "", fmt.Errorf("%w: %q", ErrAddress, raw)
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	u.RawPath = ""
	return u.String(), nil
}

// Resolve is ref resolved against the URL of the document it is in (RFC
// 3986): a marketplace's are absolute, a static source's may be
// host-relative. The result must be https; http to this computer only from
// a document that is on this computer itself, of a local marketplace. A
// redirect is held to the same, from the address that redirects.
func Resolve(doc, ref string) (string, error) {
	d, err := url.Parse(doc)
	if err != nil {
		return "", fmt.Errorf("%w: %q", ErrAddress, doc)
	}
	r, err := url.Parse(ref)
	if err != nil || ref == "" {
		return "", fmt.Errorf("%w: %q", ErrAddress, ref)
	}
	u := d.ResolveReference(r)
	if u.User != nil || !reachable(u) || (u.Scheme != "https" && !loopback.Host(d.Hostname())) {
		return "", fmt.Errorf("%w: %q", ErrAddress, u.String())
	}
	return u.String(), nil
}

// reachable says whether u is https, or http to this computer.
func reachable(u *url.URL) bool {
	switch {
	case u.Host == "":
		return false
	case u.Scheme == "https":
		return true
	}
	return u.Scheme == "http" && loopback.Host(u.Hostname())
}

// OwnerSource is a source the owner adds: read as a static source, its key
// confirmed by its fingerprint, which the owner compared with the one its
// publisher gives. Its ID is made from the fingerprint.
func OwnerSource(name, base, key, fingerprint string) (Source, error) {
	b, err := CheckBase(base)
	if err != nil {
		return Source{}, err
	}
	f, err := KeyFingerprint(key)
	if err != nil {
		return Source{}, err
	}
	if compact(fingerprint) != compact(f) {
		return Source{}, ErrFingerprint
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = hostOf(b)
	}
	id := ownerID + strings.TrimPrefix(f, "ed25519:")[:12]
	return Source{ID: id, Name: name, Kind: KindStatic, Base: b, Key: strings.TrimSpace(key), Owner: true}, nil
}

// ownerID starts the ID of every source the owner added, and of no other.
const ownerID = "owner-"

// IsOwnerID says whether id is that of a source the owner added.
func IsOwnerID(id string) bool { return strings.HasPrefix(id, ownerID) }

// ErrFingerprint is a key whose fingerprint is not the one the owner
// confirmed.
var ErrFingerprint = errors.New("market: the key's fingerprint is not the one confirmed")

// compact is a fingerprint without its spaces, in lower case, as the owner
// may type it grouped.
func compact(f string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(f), " ", ""))
}

// hostOf is the host of a base URL.
func hostOf(base string) string {
	if u, err := url.Parse(base); err == nil {
		return u.Host
	}
	return base
}
