package api

import "context"

// Extensions: the tools the owner adds, which the app calls over HTTP on
// this computer (ADR 0072, docs/design/extensions.md). Settings ›
// Extensions lists them (boards 189 to 201); Go sends codes, the UI words
// them.

// EvExtensionsChanged is sent when the list or an extension's state
// changes: one added, switched, granted, removed, reached or not, switched
// off after failing. The UI reads the list again.
const EvExtensionsChanged = "extensions.changed" // ExtensionsChanged

// EvExtensionDropped is one .smidja-extension, or one extension's folder,
// let go on the window anywhere but on a folder (board 189, 3): the UI
// opens Settings › Extensions with Add's review of it (board 190).
const EvExtensionDropped = "extensions.dropped" // ExtensionDrop

// The ways Add takes an extension dragged or dropped (ExtensionDrop.Way).
const (
	ExtensionDropFile   = "file"   // a .smidja-extension: Add › From a file…
	ExtensionDropFolder = "folder" // a folder holding a manifest: Add › From a folder…
)

// ExtensionDrop is an extension dragged over the window or dropped on it:
// its path and the way Add takes it; no Way when what is dragged is not
// one extension.
type ExtensionDrop struct {
	Path string `json:"path"`
	Way  string `json:"way"`
}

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
	ExtensionNeedsRuntime   = "needs_runtime"   // a tool the app starts whose runtime is not ready: Run.Status says why
	ExtensionNotReady       = "not_ready"       // a tool the app started that did not answer within 15 s, or exited first
)

// Why an extension is off (Extension.Off); "" while it is on.
const (
	ExtensionOffByOwner  = "owner"    // the owner switched it off, or never on
	ExtensionOffFailures = "failures" // three failures within a minute switched it off
	ExtensionOffChanged  = "changed"  // its manifest file changed: Agree agrees again
)

// ExtensionNoticeSwitchedOff is the notice of an extension switched off
// after failing three times within a minute, or after its tool exited
// three times: Switch on again, Open log.
const ExtensionNoticeSwitchedOff = "switched_off"

// ExtensionNoticeCrashed is the notice at the start after the app ended
// while a call of the extension named was under way: Switch extensions off
// (SwitchAll false, or Switch the one off), or keep them on
// (DismissNotice). ExtensionList.Notice holds it until then.
const ExtensionNoticeCrashed = "crashed"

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
	ReasonExtensionChanged     = "extension_changed"    // switched on or started before Agree agrees to the changed manifest, program or command
	ReasonExtensionsOff        = "extensions_off"       // the switch for all extensions is off
	ReasonExtensionOff         = "extension_off"        // the extension is off; values: id
	ReasonExtensionAddress     = "extension_address"    // not an address of a tool on this computer (http://, a port); values: address
	ReasonExtensionScope       = "extension_scope"      // a folder of the scope that is not a library folder
	ReasonExtensionNoAddress   = "extension_no_address" // a tool the app starts, not running: Test needs it (2.2)
	// ReasonExtensionRuntime: a tool the app starts whose runtime is not
	// ready; values: id, runtime, status (Run.Status), requires, download.
	ReasonExtensionRuntime = "extension_runtime"
	// ReasonExtensionStart: the tool could not be started, or did not
	// answer within 15 s; values: id, why ("start", "exited", "not_ready",
	// "pull": docker could not pull its image).
	ReasonExtensionStart = "extension_start"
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
// every extension by ID. Notice is the notice of a crash during a call
// (ExtensionNoticeCrashed), nil when there is none. Profile is the
// profile's table of permissions, which the UI groups and ticks by.
type ExtensionList struct {
	Rev
	On         bool                  `json:"on"`
	Extensions []Extension           `json:"extensions"`
	Notice     *ExtensionNotice      `json:"notice"`
	Profile    []ExtensionPermission `json:"profile"`
	// MinLevel is the least level to install (ExtensionLevel...; any by
	// default), for sources, files and updates.
	MinLevel string `json:"minLevel"`
}

// The levels of a version, lowest first (board 211): Unsigned only for a
// file or a folder; a source lists Signed at the least. ExtensionLevelAny
// is the least level to install when the owner set none.
const (
	ExtensionLevelAny               = "any"
	ExtensionLevelUnsigned          = "unsigned"
	ExtensionLevelSigned            = "signed"
	ExtensionLevelVerifiedPublisher = "verified-publisher"
	ExtensionLevelReviewed          = "reviewed"
)

// ExtensionPermission is a row of the profile's table
// (internal/extensions/permissions.go): its name, its group (give, read,
// write, place, event) and how it is offered (always, ticked, unticked,
// warned).
type ExtensionPermission struct {
	Name    string `json:"name"`
	Group   string `json:"group"`
	Offered string `json:"offered"`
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
	// icon. IconSrc is where its own picture is served, "" for none; Icon
	// is then its fallback.
	Icon     string `json:"icon"`
	IconSrc  string `json:"iconSrc"`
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
	// not granted until Agree.
	Asked    []string `json:"asked"`
	Granted  []string `json:"granted"`
	AsksMore []string `json:"asksMore"`
	// Scope are the library folders it may see, by ID; empty is all.
	Scope         []int64  `json:"scope"`
	Hooks         []string `json:"hooks"`
	Events        []string `json:"events"`
	DeclaresHosts []string `json:"declaresHosts"`
	// DeclaresSourceHosts says it contacts the sites named in the files' sources.
	DeclaresSourceHosts bool `json:"declaresSourceHosts"`
	// Tags are the tags its replies may make when the library lacks them.
	Tags []ExtensionTag `json:"tags"`
	// Publisher is who publishes it, the zero value when it names none.
	Publisher ExtensionPublisher `json:"publisher"`
	// Commands and Places are what it adds, as its tool serves them now.
	Commands []ExtensionCommand `json:"commands"`
	Places   []ExtensionPlace   `json:"places"`
	// Key is the caller's key each call carries, for the owner to copy.
	Key string `json:"key"`
	// Signer is the fingerprint of its package's key, "" when unsigned.
	Signer string `json:"signer"`
	// Source is the market source it was installed from, "" for a file, a
	// folder or an address; Revoked the reason that source gave when it
	// revoked it (Off ExtensionOffRevoked), "" for none.
	Source  string `json:"source"`
	Revoked string `json:"revoked"`
	// SourceName is the name of the source it came from, "" for none or a
	// source removed since. RevokedBy is the name of the source that
	// revoked it, and RevokedKey says the key that signed it was revoked,
	// not its version alone.
	SourceName string `json:"sourceName"`
	RevokedBy  string `json:"revokedBy"`
	RevokedKey bool   `json:"revokedKey"`
	// Level is the version installed's level (ExtensionLevel...): its
	// source's word, or for one from a file its signature's. BelowLevel
	// says it is below the least level to install: it keeps running,
	// marked.
	Level      string `json:"level"`
	BelowLevel bool   `json:"belowLevel"`
	// Previous is the version kept for Go back, "" for none; Waiting the
	// version of an update read and not installed yet (PendingUpdate).
	Previous string `json:"previous"`
	Waiting  string `json:"waiting"`
	AddedMs  int64  `json:"addedMs"`
	// SeenMs is its last handshake that answered; 0 for never.
	SeenMs int64 `json:"seenMs"`
	// LastCall is its latest call in the call log but the handshakes, for
	// the line of its row on Installed (board 224); AtMs 0 for none.
	LastCall ExtensionCall `json:"lastCall"`
	// Warnings are the codes of its manifest's warnings (internal/extensions'
	// findings), each "<code>" or "<code>:<detail>".
	Warnings []string `json:"warnings"`
	// Run is how the app starts its tool; its Runtime is "" for a tool the
	// owner runs.
	Run ExtensionRun `json:"run"`
	// Background is its background line of source.find (step 3.4).
	Background ExtensionBackground `json:"background"`
	// Formats are the formats its manifest says it draws (".vox"), empty
	// for an extension without file.preview.
	Formats []string `json:"formats"`
}

// ExtensionRun is how the app starts an extension's tool, for the owner
// to read and agree to (docs/design/extensions.md §4.3, §4.4): the
// runtime as last checked, the command it would start with now, and the
// command agreed to. Agree agrees to Command as it agrees to the manifest;
// a tool whose Command differs from Agreed, or whose program changed, is
// not started and is off (Off "changed") until then.
type ExtensionRun struct {
	// Runtime is the manifest's (exe, node, python, command, docker);
	// Status the last check's (internal/extensions/runtime: ready,
	// missing, store_alias, too_old, too_new, no_version, no_entry,
	// unknown_runtime, bad_requires, engine_down, bad_run), "" when not
	// checked in this run.
	Runtime string `json:"runtime"`
	Status  string `json:"status"`
	// Program is the runtime's program found, Version its version, Engine
	// Docker's engine's; Requires the manifest's bounds; Download the
	// page the owner is sent to when it is missing or too old.
	Program  string `json:"program"`
	Version  string `json:"version"`
	Engine   string `json:"engine"`
	Requires string `json:"requires"`
	Download string `json:"download"`
	// Image is docker's image, Pinned whether by its digest (a tag alone is
	// accepted, and said).
	Image  string `json:"image"`
	Pinned bool   `json:"pinned"`
	// Command is the command line it starts with ({port} and {random} as
	// each start fills them), "" when the runtime is not ready; Agreed the
	// one the owner agreed to, "" before.
	Command string `json:"command"`
	Agreed  string `json:"agreed"`
	// Running says the app's start of it is running now.
	Running bool `json:"running"`
	// IdleMinutes is how long it runs without a call before it is stopped.
	IdleMinutes int `json:"idleMinutes"`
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

// ExtensionAPI is Settings › Extensions (boards 189 to 201). The slow
// calls take the call's context: a call the UI drops ends.
type ExtensionAPI interface {
	// List is the switch for all and every extension.
	List(ctx context.Context) (ExtensionList, error)
	// AddFolder adds the extension in a folder: its extension.json read and
	// checked; nothing runs. Off until the owner switches it on.
	AddFolder(ctx context.Context, path string) (Extension, error)
	// AddFile adds a .smidja-extension: checked and unpacked into the data
	// folder.
	AddFile(ctx context.Context, path string) (Extension, error)
	// AddAddress adds a tool the owner runs at an address on this
	// computer: its handshake must answer.
	AddAddress(ctx context.Context, address string) (Extension, error)
	// SetMinLevel sets the least level to install (ExtensionLevel...):
	// an install or an update below it, from a source or a file, is
	// refused (ReasonMarketBelowLevel); those installed keep running.
	SetMinLevel(ctx context.Context, level string) error
	// ChooseAddFile asks for a .smidja-extension with the system's dialog,
	// title its title and filter its filter's name, starting in the folder
	// the last one was chosen in (board 205). Empty means cancelled; the
	// path only fills Add's field.
	ChooseAddFile(title, filter string) (string, error)
	// ChooseAddFolder asks for an extension's folder with the system's
	// folder dialog (board 205). Empty means cancelled.
	ChooseAddFolder(title string) (string, error)
	// Reach makes the handshake now: Try again.
	Reach(ctx context.Context, id string) (Extension, error)
	// Test runs the conformance checks against the running tool.
	Test(ctx context.Context, id string) ([]ExtensionCheck, error)
	// Switch switches one extension on or off.
	Switch(ctx context.Context, id string, on bool) error
	// SwitchAll is the one switch for all extensions.
	SwitchAll(on bool) error
	// Grant grants the permissions ticked among those of the manifest
	// agreed to (those always given are given), from the page; it agrees to
	// nothing new.
	Grant(id string, permissions []string) error
	// ReviewNow reads the extension as it is now, for the owner to agree
	// to: a folder's manifest on disk, or what an address served last, and
	// the command its tool would start with, the runtime checked.
	ReviewNow(ctx context.Context, id string) (ExtensionNow, error)
	// Agree is the review's: it grants the permissions ticked among those
	// asked, and agrees to the manifest and the command ReviewNow showed,
	// named by its Agreeing; refused (ReasonExtensionChanged) when they
	// changed since.
	Agree(ctx context.Context, id string, permissions []string, agreeing string) error
	// Scope sets the library folders it may see; none is all of them.
	Scope(id string, folders []int64) error
	// Remove removes it; dropResults removes what it found too.
	Remove(ctx context.Context, id string, dropResults bool) error
	// Calls are its latest calls, newest first.
	Calls(id string) ([]ExtensionCall, error)
	// DismissNotice keeps the extensions on after the notice of a crash
	// during a call (ExtensionList.Notice).
	DismissNotice() error
}

// ExtensionNow is an extension as it is now, for the owner to agree to:
// its manifest, permissions and command as Agree would keep them, beside
// what its row holds (granted, on, the command agreed before). Agreeing
// names exactly that, for Agree.
type ExtensionNow struct {
	Extension Extension `json:"extension"`
	Agreeing  string    `json:"agreeing"`
}

// ExtensionTag is a tag an extension may make: its name and kind.
type ExtensionTag struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// ExtensionPublisher is who publishes an extension.
type ExtensionPublisher struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// The cases of a package reviewed (ExtensionReview.Case; smidja-extensions'
// distribution.md §4, board 192).
const (
	ExtensionCaseNew     = "new"     // no extension has its ID: AddFile and the review of board 190
	ExtensionCaseUpdate  = "update"  // a later version of the one installed
	ExtensionCaseSame    = "same"    // the version installed: Update installs it again
	ExtensionCaseOlder   = "older"   // an earlier version: allowed, said
	ExtensionCaseReplace = "replace" // versions that do not compare: Replace <installed> with <version>
)

// The refusals of a package's update and of Go back.
const (
	// ReasonExtensionSigner: the package is signed by another key than the
	// one the installed extension was, or not signed when it was; values:
	// id, before (the key remembered), signer ("" unsigned). The way on is
	// Remove, then a new install.
	ReasonExtensionSigner = "extension_signer"
	// ReasonExtensionPublisher: the package or a market's item has the ID of
	// the installed extension, and is another publisher's; values: id,
	// before (the installed one's name, its publisher's ID and its own),
	// name (the one refused). The way on is Remove, then a new install.
	ReasonExtensionPublisher = "extension_publisher"
	ReasonExtensionNoUpdate  = "extension_no_update" // no update of the extension waits; values: id
	ReasonExtensionNoBack    = "extension_no_back"   // no previous version is kept; values: id
	// ReasonExtensionNotPackage: an extension of that ID is a folder or an
	// address, which a package does not update; values: id, form.
	ReasonExtensionNotPackage = "extension_not_package"
)

// ExtensionReview is a package checked against the extension installed
// with its ID (board 192): only what changed. The package is held, as the
// update waiting, until Update installs it or Forget drops it.
type ExtensionReview struct {
	ID      string            `json:"id"`
	Name    map[string]string `json:"name"`
	About   map[string]string `json:"about"`
	Version string            `json:"version"`
	// Installed is the version installed, "" for a new one.
	Installed string `json:"installed"`
	Case      string `json:"case"`
	// File is the package's file name; OpenedMs when it was read.
	File     string `json:"file"`
	OpenedMs int64  `json:"openedMs"`
	// Signer is the package's key fingerprint, "" unsigned; Before the key
	// remembered, "" when the installed one was not signed (the package's
	// key is then remembered).
	Signer string `json:"signer"`
	Before string `json:"before"`
	// NewPermissions are those it asks that the installed one did not (for
	// a new one, all it asks: its review when it is below the least level,
	// board 211); NewHosts the services it names anew, NewSourceHosts
	// whether it now contacts the sites named in the files' sources.
	NewPermissions []string `json:"newPermissions"`
	NewHosts       []string `json:"newHosts"`
	NewSourceHosts bool     `json:"newSourceHosts"`
	// NewCommands are the commands it adds.
	NewCommands []ExtensionCommand `json:"newCommands"`
	// RunChanged says how it starts its tool changed: after the update it
	// stays off until Grant agrees to the command.
	RunChanged bool `json:"runChanged"`
	// IconFallback says its own icon failed its checks: the fallback shows.
	IconFallback bool `json:"iconFallback"`
	// Source is the market source it was downloaded from, "" for a file.
	// NewKeyOf is the publisher's name when the package is signed by a new
	// key the source lists as that publisher's (accepted, said "Signed by
	// a new key of <publisher>"); "" otherwise.
	Source   string `json:"source"`
	NewKeyOf string `json:"newKeyOf"`
	// Checks are what the source says was checked before the version was
	// listed (MarketVersion.Checks), empty for a file.
	Checks []MarketCheck `json:"checks"`
	// Level is the version's level (ExtensionLevel...): its source's word,
	// or for a file its signature's. MinLevel is the least level to
	// install when the version is below it (Install refused), "" when it
	// is not.
	Level    string `json:"level"`
	MinLevel string `json:"minLevel"`
}

// ExtensionVersionAPI is the packages' versions (board 192), on the same
// service as ExtensionAPI.
type ExtensionVersionAPI interface {
	// ReviewFile checks a .smidja-extension against the extension with its
	// ID: case new for none (then AddFile); otherwise the update is held
	// for Update, and a key other than the one remembered is refused.
	ReviewFile(ctx context.Context, path string) (ExtensionReview, error)
	// PendingUpdate is the review of the update waiting: Review again.
	PendingUpdate(id string) (ExtensionReview, error)
	// Update installs the update waiting: its tool stopped, the version
	// unpacked beside the one in use, which is kept for Go back (the one
	// before it goes). Granted stays granted; of the new permissions, those
	// ticked are granted.
	Update(ctx context.Context, id string, ticked []string) error
	// Forget drops the update waiting; the file opened is not touched.
	Forget(id string) error
	// GoBack swaps the version in use and the previous one kept.
	GoBack(ctx context.Context, id string) error
}
