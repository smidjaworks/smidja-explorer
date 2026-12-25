package api

// Updates: the app's own updates from GitHub Releases (ADR 0058, board
// 120). Checked only when the owner asks or once a day while the setting
// says so; installed only with two agreements, Install and Restart and
// install.

// EvUpdatesChanged is sent when the update's state changes: a check, a
// download's progress, a file ready, the setting.
const EvUpdatesChanged = "updates.changed" // UpdateStatus

// JobUpdate is the Queue's line of an update's download, started
// elsewhere: sent while it runs or waits to be resumed, its Model the
// version.
const JobUpdate = "update"

// The values of UpdateStatus.Every (D2).
const (
	UpdateWhenAsked = "ask" // the default: only Check for updates asks
	UpdateDaily     = "day" // at most once a day
)

// Why a check or a download failed (UpdateStatus.Failed,
// UpdateDownload.Failed).
const (
	UpdateUnreachable = "unreachable"  // GitHub or the file's server could not be reached
	UpdateWait        = "wait"         // GitHub asked to wait until WaitMs
	UpdateBadReply    = "bad_reply"    // the answer is not a release the app can offer
	UpdateNoRoom      = "no_room"      // the drive has no room for the file: Need bytes on Drive
	UpdateFileError   = "file_error"   // the download could not be written to the drive
	UpdateCheckFailed = "check_failed" // the file or its list did not pass the check (D4)
	UpdateNotSigned   = "not_signed"   // Got of a check that failed: the list's signature is not this app's key
)

// The states of UpdateDownload.
const (
	UpdateDownloading = "downloading"
	UpdatePaused      = "paused"
	UpdateChecking    = "checking" // the release's list and its signature
	UpdateFailedState = "failed"   // Failed says why; Resume goes on
	UpdateReady       = "ready"    // checked, waits for Restart and install
)

// The states of UpdateOutcome, read at the start after an install.
const (
	UpdateInstalled  = "installed"
	UpdateNotInstall = "not_installed"
)

// The kinds of SentRequest.What: every request the app makes to the
// internet (board 131).
const (
	SentUpdateCheck     = "update_check"
	SentUpdateDownload  = "update_download"
	SentUpdateSignature = "update_signature" // the release's SHA256SUMS or its signature
	SentCatalogue       = "catalogue"        // the models' catalogue
	SentModelDownload   = "model_download"   // a file of a model, the runtime pack or llama-server
	SentWebPicture      = "web_picture"      // a picture fetched from the address a browser dragged in (board 136); Got is its type or a failure's code
)

// SentStopped is the Got of a request stopped before its end: a download
// paused, or the app closing.
const SentStopped = "stopped"

// ReasonUpdateHeld refuses Restart and install while work runs that the
// update waits for (an export, an import, a copy or move, metadata files, a copy of the library); values: kind.
const ReasonUpdateHeld = "update_held"

// ReasonUpdatesOff refuses a call while the build names no address.
const ReasonUpdatesOff = "updates_off"

// UpdateStatus is everything About, the dialogs and the status bar show of
// updates.
type UpdateStatus struct {
	Rev
	// On says the build names an address and a key; off, nothing is ever
	// asked (D12).
	On bool `json:"on"`
	// Portable says the app runs from a folder: it checks, but only opens
	// the release page (D13).
	Portable bool   `json:"portable"`
	Version  string `json:"version"`
	Every    string `json:"every"`
	Checking bool   `json:"checking"`
	// CheckedMs is when a check last worked; 0 for never.
	CheckedMs int64 `json:"checkedMs"`
	// Failed is why the last check the owner asked for failed; "" when it
	// worked or was the daily one. WaitMs is until when for UpdateWait.
	Failed string `json:"failed"`
	WaitMs int64  `json:"waitMs"`
	// Found is the newest release when it is newer than this version, nil
	// otherwise; Skipped the version the owner skipped, "" for none.
	Found    *UpdateRelease `json:"found"`
	Skipped  string         `json:"skipped"`
	Download UpdateDownload `json:"download"`
	// AtQuit says the ready file installs when the app quits (D10).
	AtQuit bool `json:"atQuit"`
	// Holds are the kinds of running work Restart and install waits for.
	Holds   []string      `json:"holds"`
	Outcome UpdateOutcome `json:"outcome"`
}

// UpdateRelease is a release found: its version, title, notes (Markdown,
// shown in a small subset), page and installer's size.
type UpdateRelease struct {
	Version     string `json:"version"`
	Name        string `json:"name"`
	Notes       string `json:"notes"`
	PageURL     string `json:"pageUrl"`
	PublishedMs int64  `json:"publishedMs"`
	Size        int64  `json:"size"`
	File        string `json:"file"`
}

// UpdateDownload is the download of the installer: State "" when none.
type UpdateDownload struct {
	State  string `json:"state"`
	Done   int64  `json:"done"`
	Total  int64  `json:"total"`
	Failed string `json:"failed"`
	// Need bytes on Drive, for UpdateNoRoom.
	Drive string `json:"drive"`
	Need  int64  `json:"need"`
	// Expected and Got of UpdateCheckFailed: SHA-256s, or Got
	// UpdateNotSigned.
	Expected string `json:"expected"`
	Got      string `json:"got"`
}

// Why an install did not go in, from the installer's exit code (ADR 0058).
const (
	UpdateCancelled  = "cancelled"         // 1
	UpdateAppOpen    = "app_open"          // 2: the app did not close
	UpdateNewerThere = "newer_installed"   // 3
	UpdateNoFiles    = "files_not_written" // 4
)

// UpdateOutcome is how the last install went, told once at the start
// after it: State "" when there was none.
type UpdateOutcome struct {
	State string `json:"state"`
	// Reason is why an install did not go in, from the installer's exit
	// code; "" when it is not known.
	Reason string `json:"reason"`
	From   string `json:"from"`
	To     string `json:"to"`
	Notes  string `json:"notes"`
}

// SentRequest is one request that left the computer for no file of the
// library: an update's check, download or signature, the models'
// catalogue, a model's file (board 120, D14; board 131).
type SentRequest struct {
	AtMs int64  `json:"atMs"`
	What string `json:"what"` // SentUpdateCheck, SentUpdateDownload, ...
	// Host is the host asked; Via the host the answer came from after
	// redirects, "" when the same.
	Host string `json:"host"`
	Via  string `json:"via"`
	// Got is the version found, the file downloaded, "" for the
	// catalogue, or a failure's code (UpdateUnreachable, UpdateBadReply,
	// UpdateWait, UpdateCheckFailed, UpdateNoRoom, SentStopped).
	Got string `json:"got"`
	// Source is the market source asked (SentMarket...), "" for another
	// request.
	Source string `json:"source,omitempty"`
}

// UpdatesAPI is the Updates part of About and the dialogs of board 120.
type UpdatesAPI interface {
	Status() (UpdateStatus, error)
	// Check asks GitHub now: Check for updates.
	Check() (UpdateStatus, error)
	SetEvery(every string) error
	// Download is Install in the dialog of a found release: the download,
	// then its check; Resume goes on with a paused or failed one.
	Download() error
	Pause() error
	Resume() error
	// Stop ends the download and throws its part away.
	Stop() error
	// Install is Restart and install: ReasonUpdateHeld while work runs
	// that it waits for.
	Install() error
	// InstallAtQuit installs the ready file when the app quits, or not.
	InstallAtQuit(on bool) error
	Skip() error
	Unskip() error
	// OpenReleasePage opens the found release's page in the browser.
	OpenReleasePage() error
	// Seen says the outcome of the last install was shown.
	Seen() error
}
