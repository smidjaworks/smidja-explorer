package api

// Jobs

// JobStatus is one line of the Queue (board 6): one kind of background
// work, and for the models one model. Every kind has a line, idle or not,
// except the ones started elsewhere (export, import, download, transfer),
// which are sent only while they run.
type JobStatus struct {
	Kind string `json:"kind"` // a Job kind constant
	// Model is the model of a describe line; Role the role it holds there.
	Model string `json:"model"`
	Role  string `json:"role"`
	// State is a job state constant; Reason says why it waits or is held:
	// the pill's reason (ReasonGPUBusy, ...) for held and paused,
	// JobWaitsFor followed by the kind it needs ("waits:describe"), or a
	// JobWait code of its own ("more_tags").
	State  string `json:"state"`
	Reason string `json:"reason"`
	// Done of Total; Total 0 when not countable without a scan, Done then
	// the count so far ("12,410 files found"). For thumbnails, describe and
	// the other queues, Done counts since the queue was last empty.
	Done  int `json:"done"`
	Total int `json:"total"`
	// Pending is what is due: the merge's files, the classifier's tags.
	Pending int `json:"pending"`
	Running int `json:"running"`
	Failed  int `json:"failed"` // failed for good, listed by Failures
	Later   int `json:"later"`  // to read again later (in use, away): counted, never listed
	// Now is what the work is doing, when Go has it at hand.
	Now JobNow `json:"now"`
	// LastMs is when a pass of this kind last finished (kept in
	// library.db's settings); NextMs when the next is due, 0 if not known.
	LastMs int64 `json:"lastMs"`
	NextMs int64 `json:"nextMs"`
	// SinceMs is when the line entered its current held, paused or
	// waiting state ("since 09:40"): it stays while the state and its
	// reason last, a paused line with nothing to do included, and starts
	// again when either changes. 0 while working or idle, or not known.
	// Kept in memory: after a restart it counts from the first read.
	SinceMs int64 `json:"sinceMs"`
	// FromMs is when the run of passes a working line's Done adds up
	// began ("212 files written since 21:50", board 94): the passes of a
	// line less than five seconds apart are one run. 0 when not known.
	FromMs int64 `json:"fromMs"`
	Paused bool  `json:"paused"`
	// Pausable says the kind has a pause of its own (ADR 0021); JobAPI.Pause
	// refuses the others with ReasonKindNotPausable.
	Pausable bool `json:"pausable"`
	// Refill says the queue holds thumbnails made again after the thumbnail
	// settings changed; it is false again once the queue is empty (ADR 0026).
	Refill bool `json:"refill"`
}

// JobNow is what a line is doing now: a Now code, the folder or file it
// is at, a count for the codes that have one, and the model of
// NowFromModel.
type JobNow struct {
	Code  string `json:"code"`
	Path  string `json:"path"`
	Count int    `json:"count"`
	// Done is how many of Count are done, for NowPicked.
	Done  int    `json:"done,omitempty"`
	Model string `json:"model"`
}

// The kinds of background work, one line each (board 6).
const (
	JobScan      = "scan"      // folder scans
	JobThumbnail = "thumbnail" // thumbnails and embedded metadata
	JobSources   = "sources"   // download sources and sidecar files
	JobHash      = "hash"      // fingerprints of videos and other files
	JobPalette   = "palette"   // the colour palettes of the images (ADR 0057)
	JobLayout    = "layout"    // the layouts of the images (ADR 0077)
	JobDescribe  = "describe"  // a model's line, with Model and Role
	// JobMatch and JobResolve are the description model's other two
	// lines, with its Model and Role (board 93): "Tag checks", the
	// matcher's checks of described tags (ADR 0036), and "New names", the
	// leftover resolver (ADR 0012 step 3). Listed while a description
	// model is in use, after the describe lines.
	JobMatch    = "match"
	JobResolve  = "resolve"
	JobClassify = "classify" // tags from your examples
	// JobCaptionMatch is the tags matched against the pictures'
	// descriptions (board 111): "Tags from descriptions".
	JobCaptionMatch = "caption_match"
	JobMerge        = "merge"     // suggestions for review
	JobCensus       = "census"    // counting new tag names
	JobLookalike    = "lookalike" // look-alike groups
	// JobDescriptionGroups is the groups of descriptions alike, by the
	// text model (ADR 0080).
	JobDescriptionGroups = "description_groups"
	JobSequences         = "sequences" // the steps of one drawing, found per folder (ADR 0061)
	JobSearch            = "search"    // the search index
	JobCleanup           = "cleanup"   // clean-up of thumbnails and image similarity
	JobCopy              = "copy"      // the scheduled copies of the library (board 122)
	JobCheck             = "check"     // the library check
	JobPrune             = "prune"     // clearing out deleted files' records
	JobExport            = "export"    // started elsewhere: sent only while it runs
	JobImport            = "import"
	JobMetadata          = "metadata" // metadata files written beside the pictures (ADR 0061 §5)
	JobDownload          = "download"
	JobTransfer          = "transfer"
	JobCompare           = "compare" // the comparison of the taggers (board 47)
)

// The states of a line.
const (
	JobWorking = "working"
	JobWaiting = "waiting"
	JobHeld    = "held"
	JobPaused  = "paused"
	JobIdle    = "idle"
)

// JobWaitsFor starts a Reason that names the kind a line waits for:
// "waits:describe" (image similarity).
const JobWaitsFor = "waits:"

// The reasons a line waits of its own, besides JobWaitsFor.
const (
	JobWaitMoreTags = "more_tags" // the census waits for more files tagged
	JobWaitQuiet    = "quiet"     // look-alike groups wait for image similarity to stop writing
	JobWaitSchedule = "schedule"  // upkeep waits for its time (NextMs)
	JobWaitWatching = "watching"  // folder scans watch the library folders for changes
	JobCheckPassed  = "passed"    // the library check passed (state idle)
	// JobNotAsked says an idle "Tag checks" line has checked only what
	// was asked: the whole-library switch is off (board 93, Q7).
	JobNotAsked = "not_asked"
	// JobNotInUse says an idle model's line stands for a role no model
	// holds: its Model is empty, its Role the role (board 94, rule 4).
	JobNotInUse = "not_in_use"
	// JobAsking says a working line waits on the owner's answer: a copy or
	// a move asking what to do with a name taken (board 137, Only what
	// needs you).
	JobAsking = "asking"
	// JobOff says an idle upkeep line is off in Settings: the copies of
	// the library (board 122, the off state of board 110).
	JobOff = "off"
	// JobWaitFaceTag says an idle face model's line waits for a tag with
	// Recognise by face on; JobWaitFaces that the recogniser's line waits
	// for the faces to be found (ADR 0065, board 146).
	JobWaitFaceTag = "face_tag"
	JobWaitFaces   = "faces"
)

// The codes of JobNow.
const (
	NowListing   = "listing"   // a scan lists Path; Count library folders in all
	NowFolder    = "folder"    // the work is in the folder Path
	NowReadLater = "readLater" // Count files in use or away, read again later
	NowFromModel = "fromModel" // the merge updates the suggestions in the folder Path from new tags of the model Model
	NowFitting   = "fitting"   // the classifier fits Count tags again
	NowBatch     = "batch"     // a model reads a batch of Count files
	NowPicked    = "picked"    // the description model describes the Count files picked by "Describe now", Done of them so far, then the backlog; or checks the tags of the Count files "Suggest tags" was asked for
	NowAsked     = "asked"     // the description model describes what was asked (board 97): Count asks open, the first named by Path (a folder's path, a tag's name, or "" for picked pictures), Done of their pictures so far
	NowTag       = "tag"       // the description model checks the tag Path on its best Count matches ("Find images for this tag")
	NowLibrary   = "library"   // the description model checks the whole library against its Count described tags (the switch on)
	NowCompare   = "compare"   // the comparison reads with tagger Count (0 the active one), the candidate Path
	NowFile      = "file"      // an export or import writes or reads the file Path
	NowCopying   = "copying"   // a transfer copies Count files to the folder Path
	NowMoving    = "moving"    // a transfer moves Count files to the folder Path
	NowRemade    = "remade"    // the search index is made again for a new search version
)

// JobsProgress is the jobs.progress event: every line, at most once a
// second.
type JobsProgress struct {
	Rev
	Jobs []JobStatus `json:"jobs"`
}

// Activity is a pass of background work that ended, for Recent activity
// (board 6): kept in memory for this run, the last ActivityKept, newest
// first; the event jobs.activity sends each as it ends.
type Activity struct {
	Kind    string `json:"kind"`
	Model   string `json:"model"`
	StartMs int64  `json:"startMs"`
	EndMs   int64  `json:"endMs"`
	Result  string `json:"result"` // an Activity result constant
	Reason  string `json:"reason"` // why a pass stopped: the pill's reason
	Files   int    `json:"files"`
	Failed  int    `json:"failed"`
	Later   int    `json:"later"`
	Made    int    `json:"made"` // what it made: suggestions, groups, tags fitted, names that reached 20
	Path    string `json:"path"` // the folder of a scan
	// Passes is how many passes of the line the row joins: those that
	// ended less than a minute apart, all done, are one row from the
	// first's StartMs to the last's EndMs with their counts added (board
	// 94). jobs.activity sends the row again as each joins it, with the
	// same StartMs.
	Passes int `json:"passes"`
}

// The results of a pass.
const (
	ActivityDone    = "done"
	ActivityStopped = "stopped"
	ActivityFailed  = "failed"
)

// ActivityKept is how many passes Recent activity keeps.
const ActivityKept = 20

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
	ReasonGPUBusy  = "gpu_busy"  // other programs use the graphics card
	ReasonSchedule = "schedule"  // outside the set hours
	ReasonManual   = "manual"    // "Only when I say", and the owner has not said
	ReasonProgram  = "program:"  // a program of the list runs
	ReasonGPUCheck = "gpu_check" // a short hold to read the whole card while the worker is idle
	// ReasonGPUMemory: the card has too little memory free for a model. It
	// holds a model's install check and a model server of the app, whose
	// lines say it; HeavyReason never does.
	ReasonGPUMemory = "gpu_memory"
)

// The owner's overrides of the background work (BackgroundState.Override).
const (
	OverrideRunNow = "run_now" // "Run now": heavy work runs whatever the card, the list, the hours and the mode say
	OverridePause  = "pause"   // "Pause for an hour": all background work is held
)

// RunNowAtMostMinutes is the longest "Run now" lasts until the owner
// changes BackgroundLimits.RunNowMinutes (ADR 0047 §12).
const RunNowAtMostMinutes = 120

// JobFailure is a file a job could not be done for, as the queue screen
// lists it (board 29).
type JobFailure struct {
	File     int64  `json:"file"`
	Name     string `json:"name"`
	Dir      int64  `json:"dir"`
	DirPath  string `json:"dirPath"` // the folder's path
	Kind     string `json:"kind"`
	Code     string `json:"code"` // a worker error code, "no_preview" (a stand-in adapter's), or "timeout", "worker_crashed", "failed"
	Attempts int    `json:"attempts"`
}

// What light and heavy work may do (BackgroundState.Light and Heavy).
const (
	BackgroundRun     = "run"
	BackgroundReduced = "reduced"
	BackgroundPaused  = "paused"
)

// BackgroundState says whether background work is running and, if not, why
// (ADR 0021). Shown in the status pill.
type BackgroundState struct {
	Rev
	Light   string `json:"light"` // a Background constant: BackgroundRun, BackgroundReduced or BackgroundPaused
	Heavy   string `json:"heavy"`
	Reason  string `json:"reason"`  // why light work is held: "game", "battery", "user_pause", ...
	UntilMs int64  `json:"untilMs"` // end of the override in force (Override, else the run past the holds); 0 if none
	// HeavyReason is why heavy work (the models) is held, a Reason
	// constant; empty while it may run. Heavy says "paused" with it.
	HeavyReason string `json:"heavyReason"`
	// Override is the owner's override in force, an Override constant, or
	// empty; UntilMs is when it ends.
	Override string `json:"override"`
	// OverrideHolds says all work runs past a full-screen program and the
	// battery, as the owner chose by ResumeNow or RunNowPastHolds; with
	// Override empty, UntilMs is when that ends.
	OverrideHolds bool `json:"overrideHolds"`
	// OverriddenReason is the hold the owner's override runs the work past
	// now, a Reason constant: ReasonGame or ReasonBattery with
	// OverrideHolds, else with "Run now" one of heavy work's own
	// (ReasonGPUBusy, ReasonSchedule, ReasonManual, ReasonProgram and the
	// name). Empty when no hold is in the way, or with no such override.
	OverriddenReason string `json:"overriddenReason"`
	// PausedKinds are the kinds the owner paused one by one, sorted; never
	// nil. The pause of all work is Reason ReasonUserPause.
	PausedKinds []string `json:"pausedKinds"`
	// Mode is when the models work, a Background constant: the pause of the
	// models is the mode BackgroundManual, so Settings.BackgroundMode
	// follows it. Left out while nothing governs the work.
	Mode string `json:"mode,omitempty"`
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
	// The minutes are held to the run-now limit (BackgroundLimits).
	RunNow(minutes int) error
	// RunNowPastHolds is RunNow for the run-now limit with all work also
	// running past a full-screen program and the battery until then; the
	// UI asks the owner first. The model work running out ends the run of
	// the models, not the run past the holds.
	RunNowPastHolds() error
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
	// Status is every line of the Queue, as jobs.progress sends it.
	Status() ([]JobStatus, error)
	// Activity is the last passes that ended in this run, newest first, at
	// most limit (ActivityKept at most).
	Activity(limit int) ([]Activity, error)
	// Pause and Resume with kind "" act on all background work; with a
	// kind, on that kind alone (a Job kind constant with a pause of its
	// own, else ReasonKindNotPausable). Resume of a kind while all work is
	// paused leaves the other kinds paused. What is on screen is never
	// paused (ADR 0026).
	Pause(kind string) error
	Resume(kind string) error
	// ResumeNow ends the kind's pause ("" all) and a timed pause, nothing
	// more: heavy work keeps its own holds ("Run now" lifts them). With
	// overrideHolds all work also runs past a full-screen program and the
	// battery until the run-now limit; the UI asks the owner first.
	ResumeNow(kind string, overrideHolds bool) error
	// Failures lists up to limit files a job of the kind failed for, the
	// latest first; kind "" is the thumbnails, "all" every kind, and
	// "describe:<model>" one model's.
	Failures(kind string, limit int) ([]JobFailure, error)
	// RetryFailed puts every failed job of the kind back in the queue.
	RetryFailed(kind string) error
	// RetryFiles puts the failed jobs of the files picked first in their
	// lines, their tries counted again from none, in one write (board 108).
	// A file whose job of the kind failed no longer is left alone.
	RetryFiles(files []RetryFile) error
	// SetAside is "Don't try these again" (UX I2): the failed jobs of the
	// kind, as Failures names it, whose reason is one of PermanentFailures
	// are no longer counted as failed nor listed, and it says how many.
	SetAside(kind string) (int, error)
	// SetAsideCount is how many failed jobs of every kind are set aside.
	SetAsideCount() (int, error)
	// RetrySetAside brings every job set aside back and puts it in the
	// queue, from nothing, and says how many.
	RetrySetAside() (int, error)
}

// PermanentFailures are the reasons a job fails the same way however often
// it is tried: the file cannot be read, its format is not one the worker
// reads, or it carries no preview. The Queue offers to set them aside.
var PermanentFailures = []string{"decode_failed", "unsupported", "no_preview"}

// RetryFile is a failed file picked to try again: the file and its kind as
// Failures names it ("thumbnail", "describe:<model>", ...).
type RetryFile struct {
	File int64  `json:"file"`
	Kind string `json:"kind"`
}
