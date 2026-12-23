package api

import "context"

// The extension marketplace's sources (ADR 0076; docs/design/
// extensions-implementation.md stage 10): the smidja marketplace and the
// static source of smidja-explorer-extensions, and any the owner adds,
// each verified by its own pinned key. Off until the owner switches it
// on; reached only when Browse opens (Refresh) or updates are checked
// (Updates), every request in Privacy › Sent naming its source.

// The states of a source (MarketSource.Status).
const (
	MarketSourceReady   = "ready"    // it has a key and may be reached
	MarketSourceNoKey   = "no_key"   // its key is not made yet: no key yet
	MarketSourceNotOpen = "not_open" // the marketplace before it is hosted
)

// The kinds of a source (MarketSource.Kind).
const (
	MarketKindMarketplace = "marketplace" // vouches for Verified publisher and Reviewed
	MarketKindStatic      = "static"      // its publisher's own files: Signed at most
)

// The refusals of the marketplace's calls.
const (
	// ReasonMarketOff: the switch for reaching the marketplace is off.
	ReasonMarketOff = "market_off"
	// ReasonMarketSourceUnknown: no source has the ID; values: source.
	ReasonMarketSourceUnknown = "market_source_unknown"
	// ReasonMarketSourceClosed: the source cannot be reached: values:
	// source, status (MarketSourceNoKey, MarketSourceNotOpen).
	ReasonMarketSourceClosed = "market_source_closed"
	// ReasonMarketSourceOff: the source is switched off; values: source.
	ReasonMarketSourceOff = "market_source_off"
	// ReasonMarketUnreachable: a request failed; values: source, code
	// (unreachable, bad_reply, too_large, check_failed: a README not the
	// one the index lists).
	ReasonMarketUnreachable = "market_unreachable"
	// ReasonMarketRefused: a document did not pass its check, so the
	// source is not read; values: source, code (signature, json, format,
	// product, expired, serial, index_hash, kind, level, no_kind, form).
	// format is a format this app does not know: the app needs updating;
	// form a version's README, release notes or checks malformed.
	ReasonMarketRefused = "market_refused"
	// ReasonMarketItemUnknown: the source lists no such item or version;
	// values: source, name, version.
	ReasonMarketItemUnknown = "market_item_unknown"
	// ReasonMarketPackage: the package downloaded is not the one the
	// index lists (its size or SHA-256), or not signed by the key it
	// names; values: source, name, code (check_failed, too_large, signer).
	ReasonMarketPackage = "market_package"
	// ReasonMarketOtherSource: the extension installed came from another
	// source, or from a file, and is updated only from there; values: id,
	// source (its own, "" for a file).
	ReasonMarketOtherSource = "market_other_source"
	// ReasonMarketTakeOver: TakeOver refused: the extension is not
	// installed, came from that source already, or its key is not one the
	// source lists for the item; values: source, name.
	ReasonMarketTakeOver = "market_take_over"
	// ReasonMarketNotReviewed: Install without a Review of that item
	// first, or one since forgotten; values: source, name.
	ReasonMarketNotReviewed = "market_not_reviewed"
	// ReasonMarketSourceAddress: a source's address the app does not
	// read (https only, http only on this computer); values: base.
	ReasonMarketSourceAddress = "market_source_address"
	// ReasonMarketSourceKey: not a public key; values: none.
	ReasonMarketSourceKey = "market_source_key"
	// ReasonMarketFingerprint: the key's fingerprint is not the one
	// confirmed; values: fingerprint (the key's).
	ReasonMarketFingerprint = "market_fingerprint"
	// ReasonMarketSourceExists: a source with that key or address is
	// listed; values: source.
	ReasonMarketSourceExists = "market_source_exists"
	// ReasonMarketBuiltIn: a built-in source cannot be removed; values:
	// source.
	ReasonMarketBuiltIn = "market_built_in"
	// ReasonMarketRevoked: Switch on refused, its source revoked the
	// version or its key; values: id, reason (the source's words).
	ReasonMarketRevoked = "market_revoked"
	// ReasonMarketBelowLevel: a version below the least level to install;
	// values: name, version, level, min.
	ReasonMarketBelowLevel = "market_below_level"
	// ReasonMarketCanceled: the download was cancelled; values: source,
	// name.
	ReasonMarketCanceled = "market_canceled"
	// ReasonMarketSourceName: a source's name left empty; values: source.
	ReasonMarketSourceName = "market_source_name"
)

// ExtensionOffRevoked is Extension.Off when its source revoked it:
// Extension.Revoked says why; Remove or Go back.
const ExtensionOffRevoked = "revoked"

// The kinds of SentRequest.What of the marketplace; SentRequest.Source
// names the source.
const (
	SentMarketCatalogue = "market_catalogue" // a source's catalogue
	SentMarketIndex     = "market_index"     // its index of extensions
	SentMarketSignature = "market_signature" // a document's signature
	SentMarketPackage   = "market_package"   // a package to install
	SentMarketReadme    = "market_readme"    // a version's README, for its page
	SentMarketIcon      = "market_icon"      // an item's own picture, for its card
)

// EvMarketDownload is sent while Review downloads a package: the bytes
// so far (MarketDownload).
const EvMarketDownload = "extensions.market.download"

// EvMarketChecked is sent after the daily check of updates read the
// sources (MarketChecked).
const EvMarketChecked = "extensions.market.checked"

// MarketDownload is a package on its way: the item, the bytes come and
// the size the index lists.
type MarketDownload struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	Got    int64  `json:"got"`
	Size   int64  `json:"size"`
}

// MarketChecked is what the daily check found, as Updates would; New
// counts the updates it found that the last check had not.
type MarketChecked struct {
	MarketUpdates
	New int `json:"new"`
}

// The reasons an update the source lists waits (MarketUpdate.Waits).
const (
	MarketWaitsApp   = "app"   // it needs a newer smidja explorer: Requires
	MarketWaitsLevel = "level" // it is below the least level to install
)

// MarketState is the marketplace as Settings shows it: the switch and the
// sources.
type MarketState struct {
	Rev
	// On is the switch for reaching the marketplace at all; off by
	// default, and nothing is asked while it is. Daily is the daily check
	// of updates, off by default; it asks only while On.
	On      bool           `json:"on"`
	Daily   bool           `json:"daily"`
	Sources []MarketSource `json:"sources"`
}

// MarketSource is one source.
type MarketSource struct {
	ID   string `json:"id"`
	Name string `json:"name"` // a proper name, shown as it is
	Kind string `json:"kind"` // MarketKind...
	Base string `json:"base"`
	// Fingerprint is its key's, grouped for reading; "" before it has one.
	Fingerprint string `json:"fingerprint"`
	Status      string `json:"status"` // MarketSource...
	On          bool   `json:"on"`
	Owner       bool   `json:"owner"` // the owner added it: Remove offered
	// CheckedMs is its last read that passed in this run, 0 for none;
	// Failed the code of the last read that failed after it ("" for none:
	// a ReasonMarketRefused or ReasonMarketUnreachable code); Items how
	// many items its index lists.
	CheckedMs int64  `json:"checkedMs"`
	Failed    string `json:"failed"`
	Items     int    `json:"items"`
}

// MarketSourceCheck is a source's address and key read before it is
// added: the fingerprint for the owner to compare with its publisher's.
type MarketSourceCheck struct {
	Base        string `json:"base"`
	Fingerprint string `json:"fingerprint"`
}

// MarketItem is an item a source lists, at the version offered.
type MarketItem struct {
	Name       string             `json:"name"` // the extension's ID
	Source     string             `json:"source"`
	SourceName string             `json:"sourceName"`
	SourceKind string             `json:"sourceKind"`
	Publisher  ExtensionPublisher `json:"publisher"`
	// Identities are the publisher's proved identities ("github:<name>"),
	// only from the marketplace.
	Identities []string `json:"identities"`
	MarketVersion
	Title      map[string]string `json:"title"`
	About      map[string]string `json:"about"`
	Icon       string            `json:"icon"`    // a design-system icon by name
	IconSrc    string            `json:"iconSrc"` // where its own picture is served, "" for none; Icon is then its fallback
	License    string            `json:"license"`
	Repository string            `json:"repository"`
	Homepage   string            `json:"homepage"`
	// What it asks, from the index (the review reads the package's own).
	Permissions []string `json:"permissions"`
	Hosts       []string `json:"hosts"`
	Hooks       []string `json:"hooks"`
	Runtime     string   `json:"runtime"`
	// Installed is the version installed of that ID, "" for none; From
	// the source it came from, "" for a file, a folder or an address.
	Installed string `json:"installed"`
	From      string `json:"from"`
	// TakenBy is the name of the extension installed under the same ID
	// that is not this item, another publisher's or one that says none; ""
	// for none. Only one can stand, so this one is not installed (Review
	// refuses with ReasonExtensionPublisher) until that one is removed.
	TakenBy string `json:"takenBy"`
	// Update says it would update the one installed: installed from this
	// source, at an earlier version than the one offered here, which is
	// signed by a key that may update it.
	Update bool `json:"update"`
	// InstalledRevoked says a source revoked the version installed, or its
	// key: it is switched off, and Browse's card says Revoked (board 207).
	InstalledRevoked bool `json:"installedRevoked"`
	// TakeOver says the one installed came from a file or another source
	// and is signed by a key this source lists for the item: TakeOver
	// may move its updates here, after the owner confirms (board 208).
	TakeOver bool `json:"takeOver"`
}

// MarketVersion is one version of an item.
type MarketVersion struct {
	Version     string `json:"version"`
	Level       string `json:"level"` // signed, verified-publisher, reviewed
	PublishedMs int64  `json:"publishedMs"`
	Size        int64  `json:"size"`
	Key         string `json:"key"` // the fingerprint of the key that signed it
	Requires    string `json:"requires"`
	// Fits says this app's version meets Requires; BelowLevel that it is
	// below the least level to install.
	Fits       bool `json:"fits"`
	BelowLevel bool `json:"belowLevel"`
	// Revoked is the reason the source gave when it revoked this version
	// or its key, "" for none; RevokedKey says it was the key, RevokedMs
	// when. A version revoked is no longer listed: its page shows it from
	// the revoked list, with its version, reason and time alone.
	Revoked    string `json:"revoked"`
	RevokedKey bool   `json:"revokedKey"`
	RevokedMs  int64  `json:"revokedMs"`
	// Readme says the index lists a README for it (Readme reads it);
	// Notes are its release notes, Markdown as its publisher wrote them,
	// "" for none; Checks what was checked before it was listed (the
	// marketplace's decision 0015).
	Readme bool          `json:"readme"`
	Notes  string        `json:"notes"`
	Checks []MarketCheck `json:"checks"`
}

// The checks a source lists (MarketCheck.ID): those it runs on every
// package, the review, and those a publisher may say its build ran. A
// source may list others, which the UI passes over.
const (
	MarketCheckPackage     = "package"       // the container whole: paths, limits, hashes
	MarketCheckSignature   = "signature"     // signed by a key of the publisher it names
	MarketCheckManifest    = "manifest"      // its manifest and icon
	MarketCheckReview      = "review"        // a person and the checks passed it
	MarketCheckProduct     = "product-check" // smidja explorer's own check of the folder
	MarketCheckConformance = "conformance"   // the running tool against the protocol
	MarketCheckTests       = "tests"         // its own tests
)

// Who ran a check (MarketCheck.By).
const (
	MarketBySource    = "source"    // the source that lists it
	MarketByPublisher = "publisher" // its publisher, by its own word
)

// MarketCheck is one check a version passed before it was listed.
type MarketCheck struct {
	ID string `json:"id"` // MarketCheck...
	By string `json:"by"` // MarketBy...
}

// MarketNotes are one version's release notes.
type MarketNotes struct {
	Version string `json:"version"`
	Notes   string `json:"notes"`
}

// MarketItemDetails is an item's page: the item at the version offered,
// and every version listed.
type MarketItemDetails struct {
	MarketItem
	Versions []MarketVersion `json:"versions"`
}

// MarketUpdate is an update offered for an extension installed, from the
// source it came from.
type MarketUpdate struct {
	ID string `json:"id"`
	// Name is the item's name in its source (Review and Install take it).
	Name      string            `json:"name"`
	Source    string            `json:"source"`
	Installed string            `json:"installed"`
	Version   string            `json:"version"`
	Level     string            `json:"level"`
	Title     map[string]string `json:"title"`
	// Waits is why it is not offered (MarketWaits...), "" when it is;
	// Requires the app it needs when it waits for one.
	Waits    string `json:"waits"`
	Requires string `json:"requires"`
	// What changes, from the index: the permissions it asks that the
	// installed one does not, and whether a new key signed it.
	AsksMore []string `json:"asksMore"`
	NewKey   bool     `json:"newKey"`
	// Notes are the release notes of each version after the installed one
	// up to Version, highest first; only those that have some.
	Notes []MarketNotes `json:"notes"`
}

// MarketRevoked is an extension its source revoked, switched off.
type MarketRevoked struct {
	ID      string `json:"id"`
	Source  string `json:"source"`
	Version string `json:"version"` // the version revoked; "" when its key is
	Key     string `json:"key"`
	Reason  string `json:"reason"` // the source's words, shown as they are
	AtMs    int64  `json:"atMs"`
}

// MarketRead is what a Refresh or Updates read: each source asked, and the
// extensions switched off by a source's revoked lists.
type MarketRead struct {
	Sources []MarketSource  `json:"sources"`
	Revoked []MarketRevoked `json:"revoked"`
}

// ExtensionMarketAPI is the marketplace's sources as the UI calls them
// (ExtensionMarketService).
type ExtensionMarketAPI interface {
	// State is the switch and the sources; it asks nothing.
	State(ctx context.Context) (MarketState, error)
	// SwitchMarket switches reaching the marketplace on or off.
	SwitchMarket(ctx context.Context, on bool) error
	// SwitchSource switches one source on or off.
	SwitchSource(ctx context.Context, id string, on bool) error
	// CheckSource reads an address and a key for AddSource: the address
	// as it will be kept and the key's fingerprint.
	CheckSource(base, key string) (MarketSourceCheck, error)
	// AddSource adds the owner's source, read as a static one (Signed at
	// most), its key confirmed by the fingerprint the owner compared.
	AddSource(ctx context.Context, name, base, key, fingerprint string) (MarketSource, error)
	// RemoveSource removes a source the owner added; the extensions from
	// it stay, and get no updates.
	RemoveSource(ctx context.Context, id string) error
	// RenameSource names a source the owner added.
	RenameSource(ctx context.Context, id, name string) error
	// SetDailyCheck switches the daily check of updates on or off.
	SetDailyCheck(ctx context.Context, on bool) error
	// Refresh reads a source again ("" every source on and ready): its
	// catalogue and index, verified; its revoked lists applied.
	Refresh(ctx context.Context, source string) (MarketRead, error)
	// Browse is every item of the sources read in this run, by name, the
	// marketplace's first when two list the same; it asks nothing.
	Browse(ctx context.Context) ([]MarketItem, error)
	// Item is an item's page.
	Item(ctx context.Context, source, name string) (MarketItemDetails, error)
	// Readme reads the README the source lists for a version of an item
	// ("" the one offered), checked against its index; "" when it lists
	// none. A request in Privacy › Sent (SentMarketReadme).
	Readme(ctx context.Context, source, name, version string) (string, error)
	// Review downloads a version ("" the one offered), checks its size and
	// SHA-256 against the index and its key against the one listed, then
	// reviews it as a file (ReviewFile): case new, or the update held.
	Review(ctx context.Context, source, name, version string) (ExtensionReview, error)
	// Install installs the package Review read: a new one added off, as
	// AddFile does; an update as Update does, with the permissions ticked.
	Install(ctx context.Context, source, name string, ticked []string) (Extension, error)
	// Cancel drops what Review read of the item, and the update it held;
	// a download under way is stopped.
	Cancel(ctx context.Context, source, name string) error
	// TakeOver gets the updates of the extension installed from a file or
	// another source from this one, when the source lists the item signed
	// by the same key (MarketItem.TakeOver); asks nothing. Its normal
	// updates follow from here.
	TakeOver(ctx context.Context, source, name string) (Extension, error)
	// Updates reads every source an installed extension came from again
	// and gives the updates each offers for its own extensions.
	Updates(ctx context.Context) (MarketUpdates, error)
}

// MarketUpdates is what Updates found: the updates offered, and what the
// sources read said.
type MarketUpdates struct {
	Updates []MarketUpdate `json:"updates"`
	Read    MarketRead     `json:"read"`
}
