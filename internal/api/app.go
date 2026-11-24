package api

// Start-up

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
	// Diagnostics returns text for "copy diagnostics": versions, paths,
	// worker state and the tail of the log.
	Diagnostics() (string, error)
	// ShowLog shows the log in the file manager, in its folder.
	ShowLog() error
}
