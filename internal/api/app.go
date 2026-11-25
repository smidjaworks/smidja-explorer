package api

// Start-up

// DataFolderInfo is the data folder as the settings show it.
type DataFolderInfo struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"` // the size of its databases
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
	Quit()
}

// What can stop the start.
const (
	StartupUnreachable = "unreachable" // the chosen data folder, or its library, is not there
)

// StartupProblem is what stopped the start, and the data folder it concerns.
type StartupProblem struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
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
	// OpenDataFolder opens the data folder in the file manager.
	OpenDataFolder() error
	// Diagnostics returns text for "copy diagnostics": versions, paths,
	// worker state and the tail of the log.
	Diagnostics() (string, error)
	// ShowLog shows the log in the file manager, in its folder.
	ShowLog() error
}
