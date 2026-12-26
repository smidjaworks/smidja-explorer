package contracts

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"time"
)

// The extensions the owner registered and what they found
// (docs/design/extensions.md §14): a row per extension, and its answers
// for a file at a hook point. What the JSON holds (the manifest, the
// grant, the scope, an answer) is internal/extensions' to read; the
// stores keep it as given.

// ExtensionForm is how an extension came: a folder, an archive or an
// address.
type ExtensionForm string

const (
	// ExtensionFolder is left where the owner keeps it, at Path.
	ExtensionFolder ExtensionForm = "folder"
	// ExtensionArchive is unpacked into the data folder's extensions\<id>\,
	// at Path.
	ExtensionArchive ExtensionForm = "archive"
	// ExtensionAddress is a tool run elsewhere, at Address; nothing on disk.
	ExtensionAddress ExtensionForm = "address"
)

// Valid says whether the form is one of the three.
func (f ExtensionForm) Valid() bool {
	return f == ExtensionFolder || f == ExtensionArchive || f == ExtensionAddress
}

// Extension is one registered extension.
type Extension struct {
	ID      string // the manifest's id
	Name    string // the manifest's name, as shown
	Version string // the manifest's version
	Form    ExtensionForm
	Path    string // the folder of a folder or an archive unpacked; "" for an address
	Address string // where it listens; "" for a tool the app starts, until it does
	// Manifest is the manifest as JSON; ManifestSHA256 its SHA-256 and
	// ProgramSHA256 the program's, in hex, "" when there is none.
	Manifest       json.RawMessage
	ManifestSHA256 string
	ProgramSHA256  string
	// Command is the command the owner agreed to start, "" before.
	Command string
	// Granted is the permissions granted, a JSON list; Scope what the
	// extension may see, a JSON object. Empty is none: [] and {}.
	Granted json.RawMessage
	Scope   json.RawMessage
	On      bool
	// CallKey is the key each call carries (X-Smidja-Key); Signer the
	// fingerprint of the key that signed its package, "" when none did.
	CallKey string
	Signer  string
	// Source is the market source it was installed from or that took over
	// its updates (ADR 0076): its updates come from there alone, while any
	// source that lists it may revoke it; "" for one added from a file, a
	// folder or an address.
	Source string
	// TakenOver says Source took over its updates from where it was
	// installed (ADR 0076): that source never changes its key.
	TakenOver bool
	// Level is how far its source vouched for the version installed (the
	// index's signed, verified-publisher or reviewed); "" for one added
	// from a file, a folder or an address, whose level is its signature's.
	Level string
	// Previous is the version this one took the place of, kept for Go back.
	Previous ExtensionPrevious
	Added    time.Time // when it was first registered
	Seen     time.Time // its last handshake; zero for never
}

// ExtensionPrevious is what is remembered of a version no longer in use: its
// folder, the hashes the owner had agreed to, by which Go back tells files
// changed since, and the key that signed it ("" unsigned). Zero for none, and
// for a version replaced before this was remembered.
type ExtensionPrevious struct {
	Path           string
	ManifestSHA256 string
	ProgramSHA256  string
	Signer         string
}

// ExtensionRead is what a manifest read sets on an extension's row.
type ExtensionRead struct {
	Name, Version, Address string
	Manifest               json.RawMessage
	ManifestSHA256         string
	ProgramSHA256          string
}

// ExtensionAgreed is what the owner agreed to: the manifest read, the
// permissions granted and the command.
type ExtensionAgreed struct {
	ExtensionRead
	Granted json.RawMessage
	Command string
}

// ExtensionVersion is a version swapped in: the manifest read from Path;
// Granted nil keeps the row's. Signer is the key the row holds from now on,
// "" for none, and Level the version's own, "" for none.
type ExtensionVersion struct {
	ExtensionRead
	Path    string
	Level   string
	Granted json.RawMessage
	Signer  string
}

// Valid says whether the JSON is JSON: the manifest, and the grant where
// there is one.
func (r ExtensionRead) Valid(granted json.RawMessage) bool {
	return json.Valid(r.Manifest) && validOrEmpty(granted)
}

// ErrBadExtension is an extension or a result the stores cannot keep.
var ErrBadExtension = errors.New("an extension needs an id, a form of folder, archive or address and valid JSON; a result needs a file, an extension, a hook and valid JSON")

// Valid says whether the extension can be stored: an id, a form, and JSON
// that is JSON where there is some.
func (e Extension) Valid() bool {
	return e.ID != "" && e.Form.Valid() &&
		json.Valid(e.Manifest) && validOrEmpty(e.Granted) && validOrEmpty(e.Scope)
}

// Stored is the extension as the stores keep it: an empty grant is [] and
// an empty scope {}.
func (e Extension) Stored() Extension {
	e.Granted = orJSON(e.Granted, "[]")
	e.Scope = orJSON(e.Scope, "{}")
	return e
}

// The confidence an extension's source claims count with (ADR 0012): at
// most ExtensionCapDefault, below a sidecar's, unless the owner raises the
// extension's Cap, never past ExtensionCapMost.
const (
	ExtensionCapDefault = 0.75
	ExtensionCapMost    = 0.9
)

// ExtensionResult is an extension's answer for a file at one hook point
// (source.find's claims): one per file, extension and hook.
type ExtensionResult struct {
	File      FileID
	Extension string // the extension's id
	Hook      string // the hook point that answered
	Version   string // the extension's version that answered
	Payload   json.RawMessage
	At        time.Time
}

// Valid says whether the result can be stored.
func (r ExtensionResult) Valid() bool {
	return r.File != 0 && r.Extension != "" && r.Hook != "" && json.Valid(r.Payload)
}

// CompareExtensionResults orders results by file, extension, then hook.
func CompareExtensionResults(a, b ExtensionResult) int {
	return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Extension, b.Extension), cmp.Compare(a.Hook, b.Hook))
}

// ExtensionStore keeps the registered extensions. Every write marks no
// area: no count reads them (ADR 0051 §1).
type ExtensionStore interface {
	// InsertExtension adds an extension; ErrExists when one of its ID is
	// there (nothing is written), ErrBadExtension when it is not valid.
	InsertExtension(ctx context.Context, e Extension) error
	// SetExtensionAgreed writes what the owner agreed to, and only that:
	// the manifest read, the grant and the command. ErrNoRow when there is
	// no such extension, ErrBadExtension for JSON that is not.
	SetExtensionAgreed(ctx context.Context, id string, a ExtensionAgreed) error
	// SetExtensionVersion writes a version swapped in, and only that: the
	// manifest read, the folder, the level and the signer, and the grant
	// when not nil. The version it takes the place of becomes the row's
	// Previous, its folder, hashes and signer as they were. ErrNoRow and
	// ErrBadExtension as SetExtensionAgreed.
	SetExtensionVersion(ctx context.Context, id string, v ExtensionVersion) error
	// Extension is the extension of the ID; ErrNoRow when there is none.
	Extension(ctx context.Context, id string) (Extension, error)
	// Extensions lists every extension by ID.
	Extensions(ctx context.Context) ([]Extension, error)
	// SetExtensionOn switches an extension on or off; ErrNoRow when there
	// is none.
	SetExtensionOn(ctx context.Context, id string, on bool) error
	// SetExtensionGrant writes the permissions granted; ErrNoRow when
	// there is no such extension, ErrBadExtension for JSON that is not.
	SetExtensionGrant(ctx context.Context, id string, granted json.RawMessage) error
	// SetExtensionScope writes what an extension may see, as
	// SetExtensionGrant does the grant.
	SetExtensionScope(ctx context.Context, id string, scope json.RawMessage) error
	// SetExtensionSeen writes the time of its last handshake; ErrNoRow when
	// there is no such extension.
	SetExtensionSeen(ctx context.Context, id string, at time.Time) error
	// SetExtensionServed writes what a handshake changed, and only that:
	// the version, and with a manifest not nil the manifest and the name.
	// ErrNoRow when there is no such extension, ErrBadExtension for a
	// manifest that is not JSON.
	SetExtensionServed(ctx context.Context, id, version string, manifest json.RawMessage, name string) error
	// SetExtensionSource writes the market source it gets its updates
	// from, "" for none, and whether that source took them over from
	// where it was installed (TakenOver); ErrNoRow when there is no such
	// extension.
	SetExtensionSource(ctx context.Context, id, source string, takenOver bool) error
	// SetExtensionLevel writes the level its source gave the version
	// installed, "" for none; ErrNoRow when there is no such extension.
	SetExtensionLevel(ctx context.Context, id, level string) error
	// RemoveExtension removes an extension's row, and with dropResults its
	// results, returning the files whose results went (so their sources
	// are read again). An unknown ID removes nothing.
	RemoveExtension(ctx context.Context, id string, dropResults bool) ([]FileID, error)
}

// ExtensionResultStore keeps what the extensions found, by file. A file's
// results go with its row and follow it when it is attached or folded
// into another; a result outlives its extension's row. Every write marks
// no area: a result changes a site only through the sources pass, whose
// SaveSourceRead marks AreaSites (ADR 0051 §1).
type ExtensionResultStore interface {
	// PutExtensionResult stores a result, replacing the one of its file,
	// extension and hook. ErrNoRow for a file the library does not have,
	// ErrBadExtension for one not valid.
	PutExtensionResult(ctx context.Context, r ExtensionResult) error
	// ExtensionResultsFor lists the results of the files given, by file,
	// each file's in the order of CompareExtensionResults; a file without
	// one is left out.
	ExtensionResultsFor(ctx context.Context, files []FileID) (map[FileID][]ExtensionResult, error)
	// DropExtensionResults deletes the results of one extension for one
	// file, at every hook (Forget what was found), and says whether any
	// went. An unknown file or extension drops nothing.
	DropExtensionResults(ctx context.Context, extension string, file FileID) (bool, error)
}

// validOrEmpty says whether raw is empty or valid JSON.
func validOrEmpty(raw json.RawMessage) bool { return len(raw) == 0 || json.Valid(raw) }

// orJSON is raw, or empty when it is empty.
func orJSON(raw json.RawMessage, empty string) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(empty)
	}
	return raw
}
