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

// The reasons heavy work (the models) is held for in phase 4
// (BackgroundState.HeavyReason; ADR 0047 §12, board 6), besides the ones
// above. A listed program is ReasonProgram followed by its name as the
// owner wrote it: "program:blender.exe".
const (
	ReasonGPUBusy   = "gpu_busy"   // other programs use the graphics card
	ReasonSchedule  = "schedule"   // outside the set hours
	ReasonManual    = "manual"     // "Only when I say", and the owner has not said
	ReasonProgram   = "program:"   // a program of the list runs
	ReasonGPUCheck  = "gpu_check"  // a short hold to read the whole card while the worker is idle
	ReasonGPUMemory = "gpu_memory" // the card has too little memory free for a model
)

// The owner's overrides of the background work (BackgroundState.Override).
const (
	OverrideRunNow = "run_now" // "Run now": heavy work runs whatever the card, the list, the hours and the mode say
	OverridePause  = "pause"   // "Pause for an hour": all background work is held
)

// RunNowAtMostMinutes is the longest "Run now" lasts (ADR 0047 §12).
const RunNowAtMostMinutes = 120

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
	Reason  string `json:"reason"`  // why light work is held: "game", "battery", "user_pause", ...
	UntilMs int64  `json:"untilMs"` // end of a run-now or pause override; 0 if none
	// HeavyReason is why heavy work (the models) is held, a Reason
	// constant; empty while it may run. Heavy says "paused" with it.
	HeavyReason string `json:"heavyReason"`
	// Override is the owner's override in force, an Override constant, or
	// empty; UntilMs is when it ends.
	Override string `json:"override"`
}

// GPUReading is the last reading of the graphics card, for Settings ›
// Background work (board 7): other programs' use of it and its memory.
// A number not known is -1.
type GPUReading struct {
	// Readable is false where the card cannot be read: "The graphics card
	// can't be read", and only the program list and the hours apply.
	Readable bool `json:"readable"`
	// Source is where the per-program numbers came from: "nvml",
	// "counters" or "whole" (the whole card while the worker idles).
	Source       string `json:"source"`
	OthersPct    int    `json:"othersPct"`
	OthersEncPct int    `json:"othersEncPct"`
	MemFreeMB    int    `json:"memFreeMb"`
	MemTotalMB   int    `json:"memTotalMb"`
}

type JobAPI interface {
	Background() (BackgroundState, error)
	// RestartWorker starts the worker again after it was stopped for
	// crashing repeatedly.
	RestartWorker() error
	// TryAgain lets the work go on after a write failed. If the next write
	// fails too, the work stops again.
	TryAgain() error
	// RunNow lets heavy work run for the minutes, at most
	// RunNowAtMostMinutes, whatever the card, the program list, the hours
	// and the mode say; not past a full-screen program or the battery. It
	// ends a pause, and ends itself when the model work runs out. 0 ends it.
	RunNow(minutes int) error
	// PauseFor holds all background work for the minutes ("Pause for an
	// hour"); it ends "Run now". 0 ends the pause (Resume).
	PauseFor(minutes int) error
	// GPU is the last reading of the graphics card.
	GPU() (GPUReading, error)
	// RunningPrograms lists the programs running now, by file name, each
	// once, sorted without regard to case: what "Add a program" offers.
	RunningPrograms() ([]string, error)
	// Describe is how far each model's backlog is: describe.progress.
	Describe() (DescribeProgress, error)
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
