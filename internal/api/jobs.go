package api

// Jobs

type JobStatus struct {
	Kind    string `json:"kind"`
	Pending int    `json:"pending"`
	Running int    `json:"running"`
	Failed  int    `json:"failed"`
	Done    int    `json:"done"` // since the queue of this kind was last empty: "380 of 412"
	Paused  bool   `json:"paused"`
	PerMin  int    `json:"perMin"` // recent rate, for a time estimate
	// Refill says the queue holds thumbnails made again after the thumbnail
	// settings changed; it is false again once the queue is empty (ADR 0026).
	Refill bool `json:"refill"`
}

// JobsProgress is the jobs.progress event: the status of each kind that runs.
type JobsProgress struct {
	Rev
	Jobs []JobStatus `json:"jobs"`
}

// The reasons of a pause (BackgroundState.Reason) in phase 1a: the owner's,
// the governor's (ADR 0021), and a write that failed (board 28), which only
// JobAPI.TryAgain ends.
const (
	ReasonUserPause   = "user_pause"
	ReasonGame        = "game"         // a full-screen program is in front
	ReasonBattery     = "battery"      // the machine runs on battery
	ReasonDiskFull    = "disk_full"    // the drive of the data folder is full
	ReasonWriteFailed = "write_failed" // library.db or thumbs.db cannot be written
)

// JobFailure is a file a job could not be done for, as the queue screen
// lists it (board 29).
type JobFailure struct {
	File     int64  `json:"file"`
	Name     string `json:"name"`
	Dir      string `json:"dir"` // the folder's path
	DirID    int64  `json:"dirId"`
	Kind     string `json:"kind"`
	Code     string `json:"code"` // a worker error code, or "timeout", "worker_crashed", "failed"
	Attempts int    `json:"attempts"`
}

// BackgroundState says whether background work is running and, if not, why
// (ADR 0021). Shown in the status pill.
type BackgroundState struct {
	Rev
	Light   string `json:"light"` // "run", "reduced" or "paused"
	Heavy   string `json:"heavy"`
	Reason  string `json:"reason"`  // "game", "program:<name>", "gpu_busy", "battery", "schedule", "manual", "user_pause"
	UntilMs int64  `json:"untilMs"` // end of a run-now or pause override; 0 if none
}

type JobAPI interface {
	Background() (BackgroundState, error)
	// RestartWorker starts the worker again after it was stopped for
	// crashing repeatedly.
	RestartWorker() error
	// TryAgain lets the work go on after a write failed. If the next write
	// fails too, the work stops again.
	TryAgain() error
	RunNow(minutes int) error
	PauseFor(minutes int) error
	Status() ([]JobStatus, error)
	// Pause and Resume with kind "" act on all background work: the one
	// button phase 1a has. What is on screen is never paused (ADR 0026).
	Pause(kind string) error
	Resume(kind string) error
	// Failures lists up to limit files a job of the kind failed for, the
	// latest first; kind "" is the thumbnails.
	Failures(kind string, limit int) ([]JobFailure, error)
	// RetryFailed puts every failed job of the kind back in the queue.
	RetryFailed(kind string) error
}
