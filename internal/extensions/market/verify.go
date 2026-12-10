package market

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"reflib/internal/extensions/pack"
)

// Reading a source's documents (formats.md §4 step 2), ported from
// smidja-marketplace's internal/index/signed.go (VerifyCatalog,
// VerifyIndex, Expect, the level cap): the same checks in the same order,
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
	var r *Refusal
	if errors.As(err, &r) {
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
	return idx, capped(idx, e.MaxLevel)
}

// ranks orders the levels; a level not here is unknown.
var ranks = map[Level]int{LevelSigned: 1, LevelVerifiedPublisher: 2, LevelReviewed: 3}

// Known says whether l is a level this app knows.
func Known(l Level) bool { return ranks[l] > 0 }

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

func open(body, signature []byte, e Expect, into any) error {
	var s pack.Signature
	if err := json.Unmarshal(signature, &s); err != nil {
		return refuse(RefusedSignature, "signature: %w", err)
	}
	if err := verifyBy(s, body, e.Key); err != nil {
		return refuse(RefusedSignature, "signature: %w", err)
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

func check(h Header, e Expect) error {
	switch {
	case h.Format != Format:
		return refuse(RefusedFormat, "format %d, want %d", h.Format, Format)
	case h.Product != e.Product:
		return refuse(RefusedProduct, "for %q, want %q", h.Product, e.Product)
	case !e.Now.Before(h.Expires):
		return refuse(RefusedExpired, "expired at %s", h.Expires.Format(time.RFC3339))
	case h.Serial < e.LastSerial:
		return refuse(RefusedSerial, "serial %d is older than %d", h.Serial, e.LastSerial)
	}
	return nil
}
