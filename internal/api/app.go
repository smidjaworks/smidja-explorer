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
	// BeginCheck starts the check of library.db (kind "checking"), once;
	// then the update when one is due. The app starts again when both pass.
	BeginCheck()
	// CheckProgress says how far the check is, and what can be done when
	// it failed.
	CheckProgress() LibraryCheck
	// UseCopy puts the copy from before the last update in the damaged
	// file's place and starts the app. The damaged file is set aside.
	UseCopy() error
	// StartFresh sets the damaged file aside and starts the app with a new
	// library, filled from the last export when there is one.
	StartFresh() error
	// OpenAnyway starts the app with the damaged file, its background work
	// paused. Not when an update is due.
	OpenAnyway() error
	// RestoreCopies is every copy of library.db a restore can go back to,
	// newest first, for "Choose another copy" when the chosen one failed
	// its check (board 122).
	RestoreCopies() ([]LibraryCopy, error)
	// RestoreFrom checks the copy at path and puts it in the library's place
	// in place of the one that failed, as the restore chosen in Settings.
	RestoreFrom(path string) error
	// KeepLibrary drops the restore and starts the app with the library as
	// it was: nothing was changed.
	KeepLibrary() error
	// ShowLog opens the folder of the log.
	ShowLog() error
	Quit()
}

// What can stop the start.
const (
	StartupUnreachable = "unreachable" // the chosen data folder, or its library, is not there
	StartupMoving      = "moving"      // not a problem: the data folder is being moved to To
	StartupNewer       = "newer"       // the database at Path was written by a newer version of the app
	StartupUpdating    = "updating"    // not a problem: the databases are brought up to date after an update
	StartupChecking    = "checking"    // library.db is checked before it is opened, then updated if due (LibraryCheck)
)

// UpdateProgress is how far bringing the databases up to date is.
type UpdateProgress struct {
	File      string `json:"file"`      // the file being updated
	Done      int    `json:"done"`      // files done
	Total     int    `json:"total"`     // files to update
	Failed    bool   `json:"failed"`    // the update stopped; the app does not start
	Reason    string `json:"reason"`    // when it failed, what became of the file: an Update constant
	Detail    string `json:"detail"`    // what failed, as SQLite or the system says it
	LogFolder string `json:"logFolder"` // where the log is
}

// What became of a file whose update failed (UpdateProgress.Reason).
const (
	UpdateCopyBack    = "copy_back"     // the copy saved before the update is back in its place
	UpdateCopyNotBack = "copy_not_back" // the copy could not be put back; the file is as the update left it
	UpdateUnchanged   = "unchanged"     // the update failed before it had made its copy: the file was not changed
	UpdateNoCopy      = "no_copy"       // no copy was saved before: the file is as the update left it
)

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
	Settings   Settings    `json:"settings"`
	FileCount  int         `json:"fileCount"`
	Review     int         `json:"review"`
	DataDrive  string      `json:"dataDrive"` // the drive of the data folder ("C:"), named when it is full
	Worker     WorkerState `json:"worker"`
	Jobs       []JobStatus `json:"jobs"`
	ThumbSize  int         `json:"thumbSize"` // pixels, for building grid cells
	// PathSep is the separator the system writes in a path (a back slash on
	// Windows), and NamesFoldCase whether two names that differ only in case
	// are one name (contracts.NamesFoldCase): the UI takes paths apart and
	// compares them by these (frontend/src/folderpath.ts).
	PathSep       string `json:"pathSep"`
	NamesFoldCase bool   `json:"namesFoldCase"`
	// System is the system the app runs on, as a code: "windows", "linux"
	// or "other" (platform.System). The UI shows Linux's own texts where
	// Windows's name a thing of Windows's (ADR 0030); any other code reads
	// the Windows texts.
	System string `json:"system"`
	// Requests is what the shell asked of the UI before it listened, as
	// AppRequest kinds: the window was built again to ask or show it.
	Requests []string `json:"requests"`
}

type AppAPI interface {
	TrayAPI
	FileDragAPI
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
	// Diagnostics is what the page "About and diagnostics" shows (board
	// UiAbout): versions, the worker, the data folder, the library's counts
	// and the recent problems. The UI writes it out for "Copy details".
	Diagnostics() (Diagnostics, error)
	// Metrics is what the app measured on this computer since it started
	// (board 218, ADR 0075): the card "Measured on this computer" of About
	// and diagnostics reads it when the page opens and on Refresh.
	Metrics() (Metrics, error)
	// ShowLog shows the log in the file manager, in its folder; the
	// diagnostics page calls it "Open the log folder".
	ShowLog() error
	// LibraryHealth is the last check of library.db, a full check running,
	// and what the start did to a damaged file (board 44).
	LibraryHealth() (LibraryHealth, error)
	// CheckLibrary starts the full check of library.db, "Check the library"
	// in Settings; LibraryHealth follows it. A check running is left to run.
	CheckLibrary() error
	// Licences lists what the app is built from that others made, each
	// part with its version and licence, and the licences' texts.
	Licences() (Licences, error)
}

// About and diagnostics (board UiAbout)

// Licences is the list on the page "About and diagnostics": every part of
// the build that others made. Parts that share a licence text name the same
// entry of Texts.
type Licences struct {
	Parts []LicensedPart    `json:"parts"`
	Texts map[string]string `json:"texts"`
}

// LicensedPart is one part of the build.
type LicensedPart struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Licence string `json:"licence"` // an SPDX expression where there is one
	// Part is where it is in the app: "app", "go" (compiled into the app),
	// "npm" (the UI), "font" or "worker" (the worker and libvips).
	Part string `json:"part"`
	URL  string `json:"url"`
	Text string `json:"text"` // the key of its text in Licences.Texts
}

// Diagnostics is everything a bug report needs. Nothing in it is sent anywhere.
type Diagnostics struct {
	App      AboutApp     `json:"app"`
	Worker   AboutWorker  `json:"worker"`
	Data     AboutData    `json:"data"`
	Library  AboutLibrary `json:"library"`
	Problems []Problem    `json:"problems"` // newest first
	Metrics  Metrics      `json:"metrics"`
}

// AboutApp is the app and what it runs on.
type AboutApp struct {
	Version string `json:"version"`
	BuiltMs int64  `json:"builtMs"` // when the program file was written; 0 when unknown
	// DatabaseFormat is the number of library.db's migrations this build knows.
	DatabaseFormat int    `json:"databaseFormat"`
	Windows        string `json:"windows"`      // "10" or "11"; empty when unknown
	WindowsBuild   int    `json:"windowsBuild"` // 0 when unknown
	WebView        string `json:"webView"`      // the WebView2 runtime's version
	StartedMs      int64  `json:"startedMs"`
}

// AboutWorker is the worker as its last hello and the supervisor report it.
type AboutWorker struct {
	State    string   `json:"state"`    // as WorkerState.State
	Version  string   `json:"version"`  // empty until a worker has said hello
	Protocol int      `json:"protocol"` // the protocol version the app speaks
	Restarts int      `json:"restarts"` // since the app started
	Formats  []string `json:"formats"`  // the image formats it decodes
	Stop     string   `json:"stop"`     // why the last worker went away, as WorkerState.Stop; empty when none has
}

// AboutData is the data folder and its database files.
type AboutData struct {
	Path      string      `json:"path"`
	Files     []AboutFile `json:"files"`     // library.db, thumbs.db and vectors.db, those present
	FreeBytes int64       `json:"freeBytes"` // on the drive of the data folder; -1 when unknown
	// CopyMs is when library.db was last copied, before a change of its
	// schema or on the schedule; 0 when it never was.
	CopyMs int64 `json:"copyMs"`
}

// AboutFile is one database file, its journal counted in.
type AboutFile struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// AboutLibrary is what the library holds.
type AboutLibrary struct {
	Folders     int `json:"folders"`     // library folders
	Connected   int `json:"connected"`   // of them, those that can be read
	Files       int `json:"files"`       // in the library folders, missing ones left out
	Missing     int `json:"missing"`     // files marked missing
	JobsWaiting int `json:"jobsWaiting"` // background jobs waiting or running
	JobsFailed  int `json:"jobsFailed"`
}

// Problem is one recent problem: when, of what kind, its code and what it
// concerns. The UI turns the code into words.
type Problem struct {
	AtMs int64  `json:"atMs"`
	Kind string `json:"kind"` // a Problem constant
	// Code is, for a thumbnail, the job's reason (a JobErr code); for a
	// scan, the scan's state (ScanMissing, ScanFailed); for the worker,
	// WorkerState.Stop.
	Code    string `json:"code"`
	Subject string `json:"subject"` // the file or folder's path; empty for the worker
}

// The kinds of Problem.
const (
	ProblemThumbnail = "thumbnail"
	ProblemScan      = "scan"
	ProblemWorker    = "worker"
	ProblemLibrary   = "library" // library.db failed a check; Code is ProblemLibraryDamaged
)

// Metrics is what the app measured on this computer (board 218, ADR 0075):
// the figures since the app started, and for each the steps of the
// snapshots of the last 24 hours, oldest first. Nothing in it is sent
// anywhere. Names are codes; the UI names them.
type Metrics struct {
	SinceMs int64 `json:"sinceMs"` // when the app started counting
	ReadMs  int64 `json:"readMs"`  // when this was read
	EveryMs int64 `json:"everyMs"` // how often a snapshot is taken
	Steps   int   `json:"steps"`   // how many snapshots the series hold
	SlowMs  int64 `json:"slowMs"`  // a query past it is slow
	// Worker is a row per method of the worker's protocol (thumbnail,
	// header, tag, embed, detect, ...): its Series the median of each step.
	Worker []MetricRow `json:"worker"`
	// Stores is a row per database (library, thumbs, vectors,
	// textvectors): its Series the queries of each step, Slow those past SlowMs.
	Stores []MetricRow `json:"stores"`
	// Jobs is a row per kind of background job: its passes, Files the files
	// they went through, LastMs the last pass.
	Jobs []MetricRow `json:"jobs"`
	// Thumbs is the thumbnail route's answers; Count 0 before the first.
	Thumbs  MetricRow       `json:"thumbs"`
	Runtime []RuntimeFigure `json:"runtime"`
}

// MetricRow is one thing measured since the app started. A row is listed
// once it counted something, most counted first.
type MetricRow struct {
	Name   string    `json:"name"` // a code
	Count  int64     `json:"count"`
	P50Ms  float64   `json:"p50Ms"` // most take at most this
	P95Ms  float64   `json:"p95Ms"` // 95 of a hundred take at most this
	MaxMs  float64   `json:"maxMs"`
	LastMs float64   `json:"lastMs"`
	Slow   int64     `json:"slow"`
	Files  int64     `json:"files"`
	Series []float64 `json:"series"`
}

// RuntimeFigure is one of the runtime's figures: now, the most of the
// last 24 hours, and each step's. Name is a code: heap_bytes,
// total_bytes, gc_per_minute, gc_pause_ms, goroutines.
type RuntimeFigure struct {
	Name   string    `json:"name"`
	Now    float64   `json:"now"`
	Most   float64   `json:"most"`
	Series []float64 `json:"series"`
}

// The codes of RuntimeFigure.Name.
const (
	FigureHeap       = "heap_bytes"
	FigureTotal      = "total_bytes"
	FigureGCRate     = "gc_per_minute"
	FigureGCPause    = "gc_pause_ms"
	FigureGoroutines = "goroutines"
)
