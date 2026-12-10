package api

// Extensions: the tools the owner adds, which the app calls over HTTP on
// this computer (ADR 0072, docs/design/extensions.md). Settings ›
// Extensions lists them (boards 189 to 201); Go sends codes, the UI words
// them.

// EvExtensionsChanged is sent when the list or an extension's state
// changes: one added, switched, granted, removed, reached or not, switched
// off after failing. The UI reads the list again.
const EvExtensionsChanged = "extensions.changed" // ExtensionsChanged

// The forms an extension comes in (Extension.Form).
const (
	ExtensionFolder  = "folder"  // left where the owner keeps it
	ExtensionArchive = "archive" // a .smidja-extension unpacked into the data folder
	ExtensionAddress = "address" // a tool the owner runs elsewhere, at an address
)

// Whether an extension answers (Extension.Reach).
const (
	ExtensionReachUnknown   = "unknown"         // not asked in this run
	ExtensionReachable      = "reachable"       // the handshake answered and matched
	ExtensionNotReachable   = "not_reachable"   // nothing answers at its address
	ExtensionNotStarted     = "not_started"     // a tool the app starts, not running
	ExtensionUnavailable    = "unavailable"     // the tool answered that it cannot work: Needs
	ExtensionOtherExtension = "other_extension" // its address answers as another extension, or another app's
	ExtensionNeedsNewerApp  = "needs_newer_app" // the tool serves only newer versions of the protocol
	ExtensionTooOld         = "too_old"         // the tool serves only older versions
	ExtensionFailing        = "failing"         // its last call failed: Failure says how
)

// Why an extension is off (Extension.Off); "" while it is on.
const (
	ExtensionOffByOwner  = "owner"    // the owner switched it off, or never on
	ExtensionOffFailures = "failures" // three failures within a minute switched it off
	ExtensionOffChanged  = "changed"  // its manifest file changed: Grant agrees again
)

// ExtensionNoticeSwitchedOff is the notice of an extension switched off
// after failing three times within a minute: Switch on again, Open log.
const ExtensionNoticeSwitchedOff = "switched_off"

// The refusals of ExtensionAPI.
const (
	ReasonExtensionUnknown = "extension_unknown" // no extension has the ID
	ReasonExtensionExists  = "extension_exists"  // one with the ID is added already; values: id
	// ReasonExtensionRefused: the manifest or the package is refused;
	// values: code (a finding's code of internal/extensions, or a package's
	// reason), path, detail.
	ReasonExtensionRefused = "extension_refused"
	// ReasonExtensionUnreachable: the handshake failed; values: kind (the
	// failure's kind), code (the tool's error code).
	ReasonExtensionUnreachable = "extension_unreachable"
	ReasonExtensionChanged     = "extension_changed"    // switched on before Grant agrees to the changed manifest
	ReasonExtensionsOff        = "extensions_off"       // the switch for all extensions is off
	ReasonExtensionOff         = "extension_off"        // the extension is off; values: id
	ReasonExtensionAddress     = "extension_address"    // not an address of a tool on this computer (http://, a port); values: address
	ReasonExtensionScope       = "extension_scope"      // a folder of the scope that is not a library folder
	ReasonExtensionNoAddress   = "extension_no_address" // a tool the app starts, not running: Test needs it (2.2)
)

// ExtensionsChanged says the extensions changed; Notice is set for an
// extension switched off after failing.
type ExtensionsChanged struct {
	Rev
	Notice *ExtensionNotice `json:"notice"`
}

// ExtensionNotice is a notice about one extension: Code
// (ExtensionNoticeSwitchedOff) and the extension's ID.
type ExtensionNotice struct {
	Code      string `json:"code"`
	Extension string `json:"extension"`
}

// ExtensionList is Settings › Extensions' list: the switch for all, and
// every extension by ID.
type ExtensionList struct {
	Rev
	On         bool        `json:"on"`
	Extensions []Extension `json:"extensions"`
}

// Extension is one extension as Settings shows it. Texts are by language
// ({"en": …, "cs": …}), as the extension wrote them: the owner's names.
type Extension struct {
	ID      string            `json:"id"`
	Name    map[string]string `json:"name"`
	About   map[string]string `json:"about"`
	Version string            `json:"version"`
	Form    string            `json:"form"`
	// Path is a folder's or an unpacked archive's folder; Address where it
	// listens, "" for a tool the app starts and has not.
	Path    string `json:"path"`
	Address string `json:"address"`
	// Icon is an icon of the design system by name; "" shows the extension
	// icon (an icon file of its own is served in a later step).
	Icon     string `json:"icon"`
	Homepage string `json:"homepage"`
	On       bool   `json:"on"`
	Off      string `json:"off"`
	Reach    string `json:"reach"`
	// Failure is the last failure's kind (internal/extensions/call), and
	// FailureCode the tool's error code with it.
	Failure     string `json:"failure"`
	FailureCode string `json:"failureCode"`
	// Needs are what the tool said it lacks (Reach unavailable).
	Needs []ExtensionNeed `json:"needs"`
	// Asked are the permissions it asks for, Granted those granted, and
	// AsksMore those its tool asks for beyond what the owner agreed to:
	// not granted until Grant.
	Asked    []string `json:"asked"`
	Granted  []string `json:"granted"`
	AsksMore []string `json:"asksMore"`
	// Scope are the library folders it may see, by ID; empty is all.
	Scope         []int64  `json:"scope"`
	Hooks         []string `json:"hooks"`
	Events        []string `json:"events"`
	DeclaresHosts []string `json:"declaresHosts"`
	// Commands and Places are what it adds, as its tool serves them now.
	Commands []ExtensionCommand `json:"commands"`
	Places   []ExtensionPlace   `json:"places"`
	// Key is the caller's key each call carries, for the owner to copy.
	Key string `json:"key"`
	// Signer is the fingerprint of its package's key, "" when unsigned.
	Signer  string `json:"signer"`
	AddedMs int64  `json:"addedMs"`
	// SeenMs is its last handshake that answered; 0 for never.
	SeenMs int64 `json:"seenMs"`
	// Warnings are the codes of its manifest's warnings (internal/extensions'
	// findings), each "<code>" or "<code>:<detail>".
	Warnings []string `json:"warnings"`
}

// ExtensionNeed is what a tool lacks and how to get it, as it said: text
// to copy, never run.
type ExtensionNeed struct {
	What string `json:"what"`
	How  string `json:"how"`
}

// ExtensionCommand is a command an extension adds.
type ExtensionCommand struct {
	ID    string            `json:"id"`
	Scope string            `json:"scope"`
	Label map[string]string `json:"label"`
	Max   int               `json:"max"`
	Hook  string            `json:"hook"`
}

// ExtensionPlace is a place an extension draws a view in.
type ExtensionPlace struct {
	ID    string            `json:"id"`
	In    string            `json:"in"`
	Title map[string]string `json:"title"`
	Kinds []string          `json:"kinds"`
}

// ExtensionCall is a line of an extension's call log: the hook point
// ("extension" for the handshake), the call's ID, how many files, the
// result ("ok", or a failure's kind or the tool's error code), the time
// taken and the bytes each way.
type ExtensionCall struct {
	AtMs   int64  `json:"atMs"`
	Hook   string `json:"hook"`
	Call   string `json:"call"`
	Files  int    `json:"files"`
	Result string `json:"result"`
	Ms     int64  `json:"ms"`
	Sent   int64  `json:"sent"`
	Got    int64  `json:"got"`
}

// ExtensionCheck is one check of Test (internal/extensions/conform): its
// name, the hook point, "pass", "fail" or "skip", the failure's kind and
// the tool's code, and a detail in English for the developer.
type ExtensionCheck struct {
	Check  string `json:"check"`
	Hook   string `json:"hook"`
	Status string `json:"status"`
	Kind   string `json:"kind"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// ExtensionAPI is Settings › Extensions (boards 189 to 201).
type ExtensionAPI interface {
	// List is the switch for all and every extension.
	List() (ExtensionList, error)
	// AddFolder adds the extension in a folder: its extension.json read and
	// checked; nothing runs. Off until the owner switches it on.
	AddFolder(path string) (Extension, error)
	// AddFile adds a .smidja-extension: checked and unpacked into the data
	// folder.
	AddFile(path string) (Extension, error)
	// AddAddress adds a tool the owner runs at an address on this
	// computer: its handshake must answer.
	AddAddress(address string) (Extension, error)
	// Reach makes the handshake now: Try again.
	Reach(id string) (Extension, error)
	// Test runs the conformance checks against the running tool.
	Test(id string) ([]ExtensionCheck, error)
	// Switch switches one extension on or off.
	Switch(id string, on bool) error
	// SwitchAll is the one switch for all extensions.
	SwitchAll(on bool) error
	// Grant grants the permissions ticked among those asked (those always
	// given are given), and agrees to the manifest as it is now.
	Grant(id string, permissions []string) error
	// Scope sets the library folders it may see; none is all of them.
	Scope(id string, folders []int64) error
	// Remove removes it; dropResults removes what it found too.
	Remove(id string, dropResults bool) error
	// Calls are its latest calls, newest first.
	Calls(id string) ([]ExtensionCall, error)
}
