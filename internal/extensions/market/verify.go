package market

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"reflib/internal/extensions/pack"
)

// Reading a source's documents (formats.md §4 step 2), ported from
// smidja-marketplace's internal/index/signed.go (VerifyCatalog,
// VerifyIndex, Expect, the level cap, the form of a version's README, notes
// and checks, CheckReadme): the same checks in the same order,
// each refusal given a code the UI words. Change them there first.

// The codes of a document refused (Refusal.Code).
const (
	RefusedSignature = "signature"  // not signed by the source's key, or bytes changed
	RefusedJSON      = "json"       // signed, but not a document
	RefusedFormat    = "format"     // a format this app does not know: the app needs updating
	RefusedProduct   = "product"    // another product's
	RefusedExpired   = "expired"    // past its expiry
	RefusedSerial    = "serial"     // older than the last one kept: a rollback
	RefusedHash      = "index_hash" // an index other than the one the catalogue lists
	RefusedKind      = "kind"       // an index of another kind
	RefusedLevel     = "level"      // a level above the source's most, or unknown
	RefusedNoKind    = "no_kind"    // a catalogue that lists no index of extensions
	RefusedForm      = "form"       // a version's README, release notes or checks malformed
)

// Refusal is a document refused: its code, and what was wrong.
type Refusal struct {
	Code string
	Err  error
}

func (r *Refusal) Error() string { return r.Code + ": " + r.Err.Error() }
func (r *Refusal) Unwrap() error { return r.Err }

func refuse(code string, format string, args ...any) error {
	return &Refusal{Code: code, Err: fmt.Errorf(format, args...)}
}

// RefusalCode is err's refusal code; "" when err is no refusal.
func RefusalCode(err error) string {
	if r, ok := errors.AsType[*Refusal](err); ok {
		return r.Code
	}
	return ""
}

// Expect is what a reader knows before it reads a document.
type Expect struct {
	Key        ed25519.PublicKey // the source's key, pinned
	Product    string
	Now        time.Time
	LastSerial int64 // the highest serial it accepted for this document; 0 at first
	// MaxLevel is the highest level the source may claim: LevelSigned for
	// a static source, whose key signs its own documents and can vouch for
	// no review or identity (the marketplace's decision 0007); empty for
	// the marketplace.
	MaxLevel Level
}

// VerifyCatalog checks a catalogue's signature and header and reads it.
func VerifyCatalog(body, signature []byte, e Expect) (Catalog, error) {
	var c Catalog
	if err := open(body, signature, e, &c); err != nil {
		return Catalog{}, err
	}
	return c, check(c.Header, e)
}

// VerifyIndex checks an index's signature and header and reads it. With
// want (the hash its catalogue lists) not empty, the bytes must match it.
func VerifyIndex(body, signature []byte, e Expect, kind, want string) (Index, error) {
	if want != "" {
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != want {
			return Index{}, refuse(RefusedHash, "the %s index is not the one the catalogue lists", kind)
		}
	}
	var idx Index
	if err := open(body, signature, e, &idx); err != nil {
		return Index{}, err
	}
	if idx.Kind != kind {
		return Index{}, refuse(RefusedKind, "an index of %q, want %q", idx.Kind, kind)
	}
	if err := check(idx.Header, e); err != nil {
		return Index{}, err
	}
	if err := wellFormed(idx); err != nil {
		return Index{}, err
	}
	return idx, capped(idx, e.MaxLevel)
}

// wellFormed refuses an index whose versions' README, release notes or
// checks break the format: a README with some of its three fields, or over
// MaxReadme; notes over MaxNotes or not UTF-8; a check by someone the
// format does not know; a review by anyone but the source, or on a version
// that is not Reviewed. A check id this app does not know is kept.
func wellFormed(idx Index) error {
	for _, it := range idx.Items {
		for _, v := range it.Versions {
			if err := versionWellFormed(v); err != nil {
				return refuse(RefusedForm, "%s %s: %w", it.Name, v.Version, err)
			}
		}
	}
	return nil
}

func versionWellFormed(v Version) error {
	some := v.ReadmeURL != "" || v.ReadmeSHA256 != "" || v.ReadmeSize != 0
	all := v.ReadmeURL != "" && len(v.ReadmeSHA256) == 64 && v.ReadmeSize > 0 && v.ReadmeSize <= MaxReadme
	switch {
	case some && !all:
		return errors.New("a README needs its url, its SHA-256 and a size within the limit")
	case len(v.Notes) > MaxNotes || !utf8.ValidString(v.Notes):
		return errors.New("release notes over the limit or not UTF-8")
	}
	for _, c := range v.Checks {
		if err := checkWellFormed(c, v.Level); err != nil {
			return err
		}
	}
	return nil
}

// checkWellFormed refuses a check by someone unknown, and a review that is
// not the source's on a Reviewed version.
func checkWellFormed(c Check, level Level) error {
	switch {
	case c.By != BySource && c.By != ByPublisher:
		return fmt.Errorf("check %q by %q, neither the source nor the publisher", c.ID, c.By)
	case c.ID == CheckReview && (c.By != BySource || level != LevelReviewed):
		return errors.New("a review that is not the source's on a Reviewed version")
	}
	return nil
}

// CheckReadme checks a README's bytes against the version that lists it:
// its size, its SHA-256, the limit and UTF-8 (the marketplace's
// index.CheckReadme). A README is shown only after it.
func CheckReadme(v Version, body []byte) error {
	sum := sha256.Sum256(body)
	switch {
	case v.ReadmeURL == "":
		return errors.New("the version lists no README")
	case int64(len(body)) != v.ReadmeSize || hex.EncodeToString(sum[:]) != v.ReadmeSHA256:
		return errors.New("the README is not the one the index lists")
	case len(body) > MaxReadme || !utf8.Valid(body):
		return errors.New("the README is over the limit or not UTF-8")
	}
	return nil
}

// ranks orders the levels; a level not here is unknown.
var ranks = map[Level]int{LevelSigned: 1, LevelVerifiedPublisher: 2, LevelReviewed: 3}

// Known says whether l is a level this app knows.
func Known(l Level) bool { return ranks[l] > 0 }

// Below says whether l is below least. A level this app does not know
// ranks lowest, as an unsigned package does; so does a least of "any",
// which nothing is below.
func Below(l, least Level) bool { return ranks[l] < ranks[least] }

// capped refuses an index that claims more than most: a version above it,
// or a publisher with identities (what Verified publisher rests on). No cap
// when most is empty.
func capped(idx Index, most Level) error {
	if most == "" {
		return nil
	}
	for _, it := range idx.Items {
		if len(it.Publisher.Identities) > 0 && ranks[most] < ranks[LevelVerifiedPublisher] {
			return refuse(RefusedLevel, "%s: identities from a source that may claim at most %s", it.Name, most)
		}
		for _, v := range it.Versions {
			if r := ranks[v.Level]; r == 0 || r > ranks[most] {
				return refuse(RefusedLevel, "%s %s: level %q from a source that may claim at most %s", it.Name, v.Version, v.Level, most)
			}
		}
	}
	return nil
}

// open verifies the signature of body and reads it into into: its format
// first, alone, so a document of a later format says the app needs updating
// even when fields this one knows changed their type.
func open(body, signature []byte, e Expect, into any) error {
	var s pack.Signature
	if err := json.Unmarshal(signature, &s); err != nil {
		return refuse(RefusedSignature, "signature: %w", err)
	}
	if err := verifyBy(s, body, e.Key); err != nil {
		return refuse(RefusedSignature, "signature: %w", err)
	}
	var h struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(body, &h); err != nil {
		return refuse(RefusedJSON, "%w", err)
	}
	if h.Format != Format {
		return refuse(RefusedFormat, "format %d, want %d", h.Format, Format)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return refuse(RefusedJSON, "%w", err)
	}
	return nil
}

// verifyBy checks that s signs message and was made by want.
func verifyBy(s pack.Signature, message []byte, want ed25519.PublicKey) error {
	pub, err := pack.Verify(s, message)
	if err != nil {
		return err
	}
	if !pub.Equal(want) {
		return fmt.Errorf("signed by %s, want %s", pack.Fingerprint(pub), fingerprintOf(want))
	}
	return nil
}

// fingerprintOf is a key's fingerprint; "none" for no key.
func fingerprintOf(pub ed25519.PublicKey) string {
	if len(pub) != ed25519.PublicKeySize {
		return "none"
	}
	return pack.Fingerprint(pub)
}

// check refuses a document of another product, expired, or older than the
// last kept; open checked its format.
func check(h Header, e Expect) error {
	switch {
	case h.Product != e.Product:
		return refuse(RefusedProduct, "for %q, want %q", h.Product, e.Product)
	case !e.Now.Before(h.Expires):
		return refuse(RefusedExpired, "expired at %s", h.Expires.Format(time.RFC3339))
	case h.Serial < e.LastSerial:
		return refuse(RefusedSerial, "serial %d is older than %d", h.Serial, e.LastSerial)
	}
	return nil
}
