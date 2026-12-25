package api

import "context"

// An extension's commands (ADR 0072, step 3.1, board 195): the menus, the
// key help and the palette read them from ExtensionCommandAPI.Commands;
// a run goes on the Queue as one line of the kind JobExtension and ends
// with EvExtensionRan.

// JobExtension is the Queue's line of a command of an extension that
// runs: its Model is "<extension>/<command>", Done and Total the calls
// (a folder's batches) and Now the tool's own progress (NowExtension).
const JobExtension = "extension"

// NowExtension is a command's progress as its tool streamed it: Path the
// tool's text, Done of Count its own count (0 when it gave none).
const NowExtension = "extension"

// JobPull is the Queue's line of a docker image pulled before an
// extension's tool first starts: its Model the extension's ID.
const JobPull = "pull"

// EvExtensionRan is sent when a command's run ends: done, failed or
// cancelled (ExtensionRan).
const EvExtensionRan = "extensions.ran"

// How a command's run ended (ExtensionRan.State).
const (
	ExtensionRunDone      = "done"
	ExtensionRunFailed    = "failed"
	ExtensionRunCancelled = "cancelled"
)

// The refusals of a command's run.
const (
	ReasonExtensionCommandUnknown = "extension_command_unknown" // the extension has no such command now; values: id, command
	ReasonExtensionCommandRunning = "extension_command_running" // the command runs already: Already running; values: id, command
	// ReasonExtensionTooMany: more files than the command takes at once;
	// values: id, command, max.
	ReasonExtensionTooMany = "extension_too_many"
	// ReasonExtensionNeedsNewer: the command asks first (a form), which
	// this version does not draw yet: Needs a newer smidja explorer.
	ReasonExtensionNeedsNewer = "extension_needs_newer"
	// ReasonExtensionDenied: a permission the call needs is not granted;
	// values: id, permission.
	ReasonExtensionDenied  = "extension_denied"
	ReasonExtensionNoFiles = "extension_no_files" // a files command with no file it may be given
)

// ExtensionCommandEntry is a command of an extension the owner may run
// now: on, granted ui.command, served by the hook point files.command.
// Label and ExtensionName are by language, as the extension wrote them.
type ExtensionCommandEntry struct {
	Extension     string            `json:"extension"`
	ExtensionName map[string]string `json:"extensionName"`
	Icon          string            `json:"icon"`
	ID            string            `json:"id"`
	Scope         string            `json:"scope"` // files, folder, app
	Label         map[string]string `json:"label"`
	// Max is the most files a selection may have, and a folder's batch.
	Max int `json:"max"`
	// Asks says the command asks first with a form: disabled until the
	// forms come (Needs a newer smidja explorer).
	Asks bool `json:"asks"`
	// Running says a run of it is under way: Already running.
	Running bool `json:"running"`
	// Hook is "source.find" for Find source online, which the viewer offers
	// too (step 2.3); "" for a command of files.command.
	Hook string `json:"hook"`
}

// ExtensionCommandRun asks for a command to run: on the files picked
// (scope files), on a folder by ID (scope folder), or on nothing (app);
// Search is the current tab's search line, when it has one.
type ExtensionCommandRun struct {
	Extension string  `json:"extension"`
	Command   string  `json:"command"`
	Files     []int64 `json:"files"`
	Folder    int64   `json:"folder"`
	Search    string  `json:"search"`
}

// ExtensionRan is how a command's run ended (EvExtensionRan): State
// (ExtensionRunDone, ...), the calls made of Calls, and for a failure
// Failure (a call's failure kind, or a refusal's reason) and Code (the
// tool's error code). The tool's own Toast and Open come from its last
// call (3.2); Written is what its replies wrote (3.2).
type ExtensionRan struct {
	Run       string `json:"run"`
	Extension string `json:"extension"`
	Command   string `json:"command"`
	State     string `json:"state"`
	Done      int    `json:"done"`
	Calls     int    `json:"calls"`
	Files     int    `json:"files"`
	// Failed is how many files of Find source online were passed over, the
	// call about each failed.
	Failed  int    `json:"failed"`
	Failure string `json:"failure"`
	Code    string `json:"code"`
	Message string `json:"message"`
	// Toast is the tool's words from its last call, "" for none.
	Toast string `json:"toast"`
	// OpenSearch or OpenFile is what the last call asked to open; "" and 0
	// for nothing.
	OpenSearch string `json:"openSearch"`
	OpenFile   int64  `json:"openFile"`
	// HasView says the last call answered with a view; Dialog is the
	// dialog's ID when the view was kept for it (ExtensionPlaceAPI.Dialog),
	// "" when the app did not draw it (refused by its check).
	HasView bool               `json:"hasView"`
	Dialog  string             `json:"dialog"`
	Written ExtensionWritten   `json:"written"`
	Refused []ExtensionRefusal `json:"refused"`
}

// ExtensionWritten is what a run's replies wrote: tags put on (Added, as
// pairs of a file and a tag) and taken off (Removed) over Files files, the
// tags made on first use (Made), the files with claims kept (Claims), and
// the run's one step of undo (0 when nothing was written).
type ExtensionWritten struct {
	Added   int      `json:"added"`
	Removed int      `json:"removed"`
	Files   int      `json:"files"`
	Made    []string `json:"made"`
	Claims  int      `json:"claims"`
	Step    int64    `json:"step"`
}

// ExtensionRefusal is a write of a reply the app refused: Why (a
// permission not granted, "denied", with Permission; a name the library
// lacks, "unknown_tag", with Names; a file the call did not give,
// "not_given", with Count), or one the library could not make ("failed",
// with Count, the files it was for): not written.
type ExtensionRefusal struct {
	Why        string   `json:"why"`
	Permission string   `json:"permission"`
	Names      []string `json:"names"`
	Count      int      `json:"count"`
}

// Why a write was refused (ExtensionRefusal.Why).
const (
	RefusedDenied     = "denied"
	RefusedUnknownTag = "unknown_tag"
	RefusedAmbiguous  = "ambiguous_tag"
	RefusedNotGiven   = "not_given"
	RefusedFailed     = "failed"
)

// ExtensionCommandAPI runs the extensions' commands (step 3.1): part of
// ExtensionService.
type ExtensionCommandAPI interface {
	// Commands are the commands the owner may run now, in the order of the
	// extensions' names, then their manifests.
	Commands() ([]ExtensionCommandEntry, error)
	// RunCommand starts a command's run and gives its ID; the run goes on
	// in the background, on the Queue, and ends with EvExtensionRan.
	RunCommand(ctx context.Context, req ExtensionCommandRun) (string, error)
	// CancelCommand stops the run of an extension's command (one runs at
	// a time): no further call is made, the one under way is dropped; what
	// earlier calls wrote stays.
	CancelCommand(extension, command string) error
}
