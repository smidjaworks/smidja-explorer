package api

// Start-up

// DataFolderInfo is the data folder as the settings show it.
type DataFolderInfo struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"` // the size of its databases
	// KeptCopy is the old data folder after a move: kept, never deleted by
	// the app, and named in the settings until the owner hides the note.
	// Empty when there is none, or when it no longer holds a library.
	KeptCopy  string `json:"keptCopy"`
	KeptBytes int64  `json:"keptBytes"`
	// Moved is true on the first start after a move, for the toast.
	Moved bool `json:"moved"`
	// MoveFailed is the reason a move did not happen, on the first start
	// after it; empty when none failed.
	MoveFailed string `json:"moveFailed"`
}

// MoveTarget is a folder the data folder may move to, and what moves.
type MoveTarget struct {
	Path  string `json:"path"`  // empty when the dialog was cancelled
	Bytes int64  `json:"bytes"` // the size of the databases that are copied
}

// MoveProgress is how far the copy of the data folder is.
type MoveProgress struct {
	File     string `json:"file"`     // the file being copied or checked
	Checking bool   `json:"checking"` // the copies are being checked; Done and Total do not change
	Done     int64  `json:"done"`
	Total    int64  `json:"total"`
}

// StartupAPI is what the start-up window calls when the app could not
// start with its data folder. The window is all the app shows then.
type StartupAPI interface {
	// Problem says what stopped the start.
	Problem() StartupProblem
	// TryAgain starts the app when the data folder is there now; false when
	// it is still missing.
	TryAgain() bool
	// Choose asks for another data folder. One with a library is used at
	// once; for one without, HasLibrary is false and nothing is done until
	// StartNew. An empty Path means the dialog was cancelled.
	Choose(title string) (StartupChoice, error)
	// StartNew starts a new, empty library in a folder the owner agreed to.
	StartNew(path string) error
	// BeginMove starts moving the data folder (kind "moving"), once; the
	// window calls it when it shows. The app starts again when it is done.
	BeginMove()
	// MoveProgress says how far moving the data folder is.
	MoveProgress() MoveProgress
	// BeginUpdate starts bringing the databases up to date (kind
	// "updating"), once; the app starts again when it is done.
	BeginUpdate()
	// UpdateProgress says how far the update is, and why it failed.
	UpdateProgress() UpdateProgress
	Quit()
}

// What can stop the start.
const (
	StartupUnreachable = "unreachable" // the chosen data folder, or its library, is not there
	StartupMoving      = "moving"      // not a problem: the data folder is being moved to To
	StartupNewer       = "newer"       // the database at Path was written by a newer version of the app
	StartupUpdating    = "updating"    // not a problem: the databases are brought up to date after an update
)

// UpdateProgress is how far bringing the databases up to date is.
type UpdateProgress struct {
	File      string `json:"file"`      // the file being updated
	Done      int    `json:"done"`      // files done
	Total     int    `json:"total"`     // files to update
	Failed    bool   `json:"failed"`    // the update stopped; the app does not start
	Detail    string `json:"detail"`    // what failed, as SQLite says it
	LogFolder string `json:"logFolder"` // where the log is
}

// Why a move of the data folder did not happen (DataFolderInfo.MoveFailed).
const (
	MoveCopyFailed  = "copy_failed"  // a file could not be copied
	MoveCheckFailed = "check_failed" // a copy did not pass its check
)

// StartupProblem is what stopped the start, and the data folder it concerns.
type StartupProblem struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
	To   string `json:"to"` // where the data folder moves to; kind "moving" only
	// Version is this app's version; kind "newer" only.
	Version string `json:"version"`
}

// StartupChoice is the folder chosen in the start-up window.
type StartupChoice struct {
	Path       string `json:"path"`
	HasLibrary bool   `json:"hasLibrary"`
}

// BootInfo is everything the UI needs to draw its first frame, in one call.
type BootInfo struct {
	AppVersion string      `json:"appVersion"`
	FirstRun   bool        `json:"firstRun"` // no library folder marked yet; the UI shows a hint, not a wizard
	Settings   SettingsDTO `json:"settings"`
	FileCount  int         `json:"fileCount"`
	Review     int         `json:"review"`
	DataDrive  string      `json:"dataDrive"` // the drive of the data folder ("C:"), named when it is full
	Worker     WorkerState `json:"worker"`
	Jobs       []JobStatus `json:"jobs"`
	ThumbSize  int         `json:"thumbSize"` // pixels, for building grid cells
}

type AppAPI interface {
	Boot() (BootInfo, error)
	// DataFolder says where the data folder is and how much it holds.
	DataFolder() (DataFolderInfo, error)
	// ChooseDataFolder asks for a folder to move the data folder to and
	// checks it; nothing moves yet. An empty Path means cancelled.
	ChooseDataFolder(title string) (MoveTarget, error)
	// MoveDataFolder records the move and restarts the app, which copies the
	// databases before it opens them. The old folder is kept.
	MoveDataFolder(path string) error
	// OpenKeptCopy opens the old data folder in the file manager.
	OpenKeptCopy() error
	// HideKeptCopy stops naming the old data folder. The folder is not touched.
	HideKeptCopy() error
	// OpenDataFolder opens the data folder in the file manager.
	OpenDataFolder() error
	// Diagnostics returns text for "copy diagnostics": versions, paths,
	// worker state and the tail of the log.
	Diagnostics() (string, error)
	// ShowLog shows the log in the file manager, in its folder.
	ShowLog() error
}
