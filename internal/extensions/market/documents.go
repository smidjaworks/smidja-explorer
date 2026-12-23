package market

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

// The documents a source signs (smidja-marketplace's docs/formats.md §3),
// ported from its internal/index/index.go: their types only, as a product
// reads them. Change them there first.

// Format is the documents' format version; a document of another is
// refused (the app needs updating).
const Format = 1

// Product is this app's name in the marketplace, and Kind the one kind it
// reads.
const (
	Product = "explorer"
	Kind    = "extension"
)

// Level is how far the marketplace vouches for a version (its
// docs/verification.md).
type Level string

// The levels, lowest first.
const (
	LevelSigned            Level = "signed"
	LevelVerifiedPublisher Level = "verified-publisher"
	LevelReviewed          Level = "reviewed"
)

// Header is what every signed document starts with.
type Header struct {
	Format    int       `json:"format"`
	Product   string    `json:"product"`
	Serial    int64     `json:"serial"`
	Generated time.Time `json:"generated"`
	Expires   time.Time `json:"expires"`
}

// Catalog is a product's catalogue: its kinds and their indexes.
type Catalog struct {
	Header
	Name  string      `json:"name"`
	Kinds []KindEntry `json:"kinds"`
}

// KindEntry points to one kind's index, with the hash of the index it
// points to, so a catalogue and its indexes are read as one consistent set.
type KindEntry struct {
	Kind      string `json:"kind"`
	FileExt   string `json:"fileExt"`
	Index     string `json:"index"`
	Signature string `json:"signature"`
	SHA256    string `json:"sha256"`
	Serial    int64  `json:"serial"`
	Items     int    `json:"items"`
}

// Index is one kind's index for one product.
type Index struct {
	Header
	Kind    string  `json:"kind"`
	Items   []Item  `json:"items"`
	Revoked Revoked `json:"revoked"`
}

// Item is one listed item.
type Item struct {
	Name      string    `json:"name"`
	Publisher Publisher `json:"publisher"`
	Versions  []Version `json:"versions"` // highest first
}

// Publisher is the publisher as an index shows it.
type Publisher struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Identities []Identity `json:"identities,omitempty"`
}

// Identity is a proved identity as an index shows it.
type Identity struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
}

// Version is one installable version, for the index's product.
type Version struct {
	Version    string            `json:"version"`
	URL        string            `json:"url"`
	SHA256     string            `json:"sha256"`
	Size       int64             `json:"size"`
	Key        string            `json:"key"`
	Level      Level             `json:"level"`
	Published  time.Time         `json:"published"`
	Requires   string            `json:"requires,omitempty"`
	Title      map[string]string `json:"title"`
	About      map[string]string `json:"about"`
	Icon       string            `json:"icon,omitempty"`       // a design-system icon, or the picture's fallback
	IconURL    string            `json:"iconUrl,omitempty"`    // the item's own picture
	IconSHA256 string            `json:"iconSha256,omitempty"` // of the picture's bytes
	License    string            `json:"license,omitempty"`
	Repository string            `json:"repository,omitempty"`
	Homepage   string            `json:"homepage,omitempty"`
	Attributes json.RawMessage   `json:"attributes,omitempty"`
	// ReadmeURL, ReadmeSHA256 and ReadmeSize are the package's README.md,
	// served apart (all three or none; the marketplace's decision 0015).
	ReadmeURL    string  `json:"readmeUrl,omitempty"`
	ReadmeSHA256 string  `json:"readmeSha256,omitempty"`
	ReadmeSize   int64   `json:"readmeSize,omitempty"`
	Notes        string  `json:"notes,omitempty"`  // the version's release notes, Markdown, at most MaxNotes bytes
	Checks       []Check `json:"checks,omitempty"` // what was checked before it was listed
}

// HasIcon says the version lists its own picture, with a SHA-256 in lower
// case hex to check it by.
func (v Version) HasIcon() bool {
	sum, err := hex.DecodeString(v.IconSHA256)
	return v.IconURL != "" && err == nil && len(sum) == sha256.Size && v.IconSHA256 == strings.ToLower(v.IconSHA256)
}

// MaxReadme is the most a README may weigh; MaxNotes the most one
// version's release notes may (the marketplace's kinds.MaxReadme and
// kinds.MaxNotes).
const (
	MaxReadme = 128 << 10
	MaxNotes  = 4 << 10
)

// Check is one check a version passed before it was listed: what, and who
// ran it.
type Check struct {
	ID string  `json:"id"`
	By CheckBy `json:"by"`
}

// CheckBy is who ran a check.
type CheckBy string

// Who runs checks: the source that signs the index, or the publisher, by
// its own word.
const (
	BySource    CheckBy = "source"
	ByPublisher CheckBy = "publisher"
)

// CheckReview is the source's review of a Reviewed version; the other ids
// are the UI's to word (a source may list ids this app does not know).
const CheckReview = "review"

// Revoked lists what a product switches off when it reads the index.
type Revoked struct {
	Versions []RevokedVersion `json:"versions"`
	Keys     []RevokedKey     `json:"keys"`
}

// RevokedVersion is a revoked release.
type RevokedVersion struct {
	Name    string    `json:"name"`
	Version string    `json:"version"`
	Reason  string    `json:"reason"`
	At      time.Time `json:"at"`
}

// RevokedKey is a revoked key.
type RevokedKey struct {
	Fingerprint string    `json:"fingerprint"`
	Reason      string    `json:"reason"`
	At          time.Time `json:"at"`
}
