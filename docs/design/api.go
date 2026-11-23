// The call surface between the Preact UI and the Go app (ADR 0019).
//
// A design sketch, like contracts.go: it compiles and passes go vet, but it is
// a first cut. The interfaces here become the service structs registered with
// Wails v3; its generator writes the TypeScript for every method and DTO.
//
// Rules for everything in this file:
//   - DTOs use only int64, int, float64, bool, string, slices and nested DTOs.
//     Times are Unix milliseconds. IDs are int64. No store type crosses.
//   - A method is a few lines over the core. No logic lives in a service.
//   - Errors returned to the UI are *APIError. The app's MarshalError hook
//     sends it as JSON, which the UI finds in the rejected error's cause.
//   - A method that can be slow takes a context first. Wails cancels it when
//     the UI cancels the call.
//   - Slices are never nil: a nil slice would reach the UI as null.
//   - The UI names files and folders by ID. Three methods take paths:
//     NavAPI.Open, LibraryAPI.AddLibraryDir and FileOpsAPI.Import.
//   - Nothing here carries image bytes. Those go through the asset routes.

package contracts

import (
	"context"
	"encoding/json"
)

// ---------------------------------------------------------------------------
// Errors
// ---------------------------------------------------------------------------

const (
	APINotFound    = "not_found"   // the file, tag or job no longer exists
	APIInvalid     = "invalid"     // bad input from the UI
	APIBusy        = "busy"        // try again; something else holds it
	APIUnavailable = "unavailable" // the worker, a model or the endpoint is not ready
	APIDenied      = "denied"      // the privacy policy refused it
	APIFileSystem  = "file_system" // a delete, move or rename failed on disk
	APIInternal    = "internal"    // anything else; details are in the log
)

// APIError is what a rejected call carries. MarshalAPIError is installed as
// the Wails MarshalError hook, so the UI receives Code and Message as an
// object and screens can branch on Code.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// MarshalAPIError has the shape of Wails' MarshalError option. Any error that
// is not an *APIError is reported as internal, without its text.
func MarshalAPIError(err error) []byte {
	e, ok := err.(*APIError)
	if !ok {
		e = &APIError{Code: APIInternal, Message: "internal error; see the log"}
	}
	b, _ := json.Marshal(e)
	return b
}

// ---------------------------------------------------------------------------
// HTTP routes (bytes, served by route services, never by a call)
// ---------------------------------------------------------------------------

const (
	RouteThumb   = "/thumb/"   // /thumb/<file id>?v=<thumb version>&s=<n or l>
	RouteFile    = "/file/"    // /file/<file id>            the original
	RoutePreview = "/preview/" // /preview/<file id>?size=<px>  worker-made, for formats the webview cannot show
)

// ---------------------------------------------------------------------------
// Events (Go to UI). Payloads say what changed; the UI refetches.
// ---------------------------------------------------------------------------

const (
	EvFilesChanged    = "files.changed"    // FilesChanged
	EvThumbsReady     = "thumbs.ready"     // IDsChanged
	EvTagsChanged     = "tags.changed"     // IDsChanged: files whose tags changed
	EvReviewCount     = "review.count"     // CountChanged
	EvJobsProgress    = "jobs.progress"    // []JobStatus
	EvModelsProgress  = "models.progress"  // []DownloadStatus
	EvWorkerState     = "worker.state"     // WorkerState
	EvCaptureProgress = "capture.progress" // CaptureStatus
	EvBackgroundState = "background.state" // BackgroundState
)

// Every event payload embeds Rev. It goes up by one per emitted event of that
// name; a gap tells the UI it missed one and should refetch its current view.
type Rev struct {
	Rev int64 `json:"rev"`
}

type IDsChanged struct {
	Rev
	IDs []int64 `json:"ids"`
}

// FilesChanged says the result of the current query may be different. Reset
// is set when too much changed to list (a first scan, a folder added).
type FilesChanged struct {
	Rev
	Added   []int64 `json:"added"`
	Removed []int64 `json:"removed"`
	Changed []int64 `json:"changed"`
	Reset   bool    `json:"reset"`
}

type CountChanged struct {
	Rev
	Count int `json:"count"`
}

type WorkerState struct {
	Rev
	State    string `json:"state"` // "starting", "ready", "restarting", "failed"
	Restarts int    `json:"restarts"`
	Message  string `json:"message"`
}

// ---------------------------------------------------------------------------
// Start-up
// ---------------------------------------------------------------------------

// BootInfo is everything the UI needs to draw its first frame, in one call.
type BootInfo struct {
	AppVersion string      `json:"appVersion"`
	FirstRun   bool        `json:"firstRun"` // no library folder marked yet; the UI shows a hint, not a wizard
	Settings   SettingsDTO `json:"settings"`
	FileCount  int         `json:"fileCount"`
	Review     int         `json:"review"`
	Worker     WorkerState `json:"worker"`
	Jobs       []JobStatus `json:"jobs"`
	ThumbSize  int         `json:"thumbSize"` // pixels, for building grid cells
}

type AppAPI interface {
	Boot() (BootInfo, error)
	// Diagnostics returns text for "copy diagnostics": versions, paths,
	// worker state and the tail of the log.
	Diagnostics() (string, error)
}

// ---------------------------------------------------------------------------
// Library: browsing and file operations
// ---------------------------------------------------------------------------

// Filter is Query with plain types.
type Filter struct {
	// Missing lists only files no longer found on disk (ADR 0024).
	Missing     bool     `json:"missing"`
	Text        string   `json:"text"`
	Semantic    bool     `json:"semantic"`
	Dirs        []int64  `json:"dirs"`
	Recursive   bool     `json:"recursive"` // the expanded view
	AllTags     []int64  `json:"allTags"`
	AnyTags     []int64  `json:"anyTags"`
	NoTags      []int64  `json:"noTags"`
	TagStates   []string `json:"tagStates"`
	NeedsReview bool     `json:"needsReview"`
	Kinds       []string `json:"kinds"`
	Site        string   `json:"site"`
	Batch       int64    `json:"batch"`
	SimilarTo   int64    `json:"similarTo"`
	Sort        string   `json:"sort"`
	Ascending   bool     `json:"ascending"`
}

// QueryResult is the whole ordered result as IDs. The UI cancels a query that
// a newer one replaces; Token lets it also discard a late answer.
type QueryResult struct {
	Token int64   `json:"token"`
	IDs   []int64 `json:"ids"`
}

// FileRow is what one grid cell and one list row need. Kept small: a screen
// of rows is fetched on every scroll stop.
type FileRow struct {
	// LastSeen is when a missing file was last found on disk; unix seconds, 0 otherwise.
	LastSeen   int64  `json:"lastSeen"`
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Size       int64  `json:"size"`
	CreatedMs  int64  `json:"createdMs"`
	ModifiedMs int64  `json:"modifiedMs"`
	ThumbV     string `json:"thumbV"` // goes into the thumbnail URL; empty until known
	Missing    bool   `json:"missing"`
	HasSource  bool   `json:"hasSource"`
	Review     int    `json:"review"`    // open suggestions on this file
	Previewed  bool   `json:"previewed"` // the viewer must use RoutePreview, not RouteFile
}

type SourceDTO struct {
	Site     string `json:"site"`
	Artist   string `json:"artist"`
	PostURL  string `json:"postUrl"`
	Caption  string `json:"caption"`
	PostedMs int64  `json:"postedMs"`
}

// TagOnFile is one tag on one file, with why it is there.
type TagOnFile struct {
	TagID     int64    `json:"tagId"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	State     string   `json:"state"` // "suggested", "confirmed", "rejected"
	Score     float64  `json:"score"`
	Producers []string `json:"producers"` // who supports it
}

// FileDetail is the viewer's info panel.
type FileDetail struct {
	Row       FileRow     `json:"row"`
	Path      string      `json:"path"`
	Note      string      `json:"note"`
	MD5       string      `json:"md5"`
	OriginURL string      `json:"originUrl"`
	Sources   []SourceDTO `json:"sources"`
	Tags      []TagOnFile `json:"tags"`
	Caption   string      `json:"caption"`
	Batch     int64       `json:"batch"`
}

type SidebarEntry struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Sidebar is the left panel's contents. Sections fill in as phases land.
type Sidebar struct {
	Dirs    []SidebarEntry `json:"dirs"`
	Kinds   []SidebarEntry `json:"kinds"`
	Sites   []SidebarEntry `json:"sites"`
	Batches []SidebarEntry `json:"batches"`
	Medium  []SidebarEntry `json:"medium"`
	Subject []SidebarEntry `json:"subject"`
}

type LibraryAPI interface {
	Query(ctx context.Context, f Filter) (QueryResult, error)
	// Rows returns rows in the order of ids. An unknown ID is skipped.
	Rows(ids []int64) ([]FileRow, error)
	Detail(id int64) (FileDetail, error)
	Sidebar() (Sidebar, error)
	// SetVisible tells the scheduler what is on screen. The UI debounces it.
	SetVisible(ids []int64) error
	SetNote(id int64, note string) error

	// Delete moves files to the recycle bin and removes them from the library.
	Delete(ids []int64) error
	// RemoveMissing deletes the rows of files that are no longer on disk,
	// with everything stored for them (ADR 0024). It refuses a file that exists.
	RemoveMissing(ids []int64) error
	// Rescan looks again for missing files in the library folders.
	Rescan() error
	Reveal(id int64) error       // show in the file manager
	OpenExternal(id int64) error // open with the default program
	CopyPaths(ids []int64) error // to the clipboard, one per line
}

// ---------------------------------------------------------------------------
// Navigation and file operations (ADR 0020)
// ---------------------------------------------------------------------------

// DirNode is one folder, in the tree or as a tile in the grid.
type DirNode struct {
	// CanBeLibrary is false on network and removable drives (ADR 0025).
	CanBeLibrary bool `json:"canBeLibrary"`
	// Excluded is true when a setting, a pattern or a .ignore file excludes it.
	Excluded    bool   `json:"excluded"`
	ID          int64  `json:"id"`
	Parent      int64  `json:"parent"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	HasChildren bool   `json:"hasChildren"` // show an expander; may be a guess until listed
	Library     bool   `json:"library"`
	Denied      bool   `json:"denied"`
	ModifiedMs  int64  `json:"modifiedMs"`
}

// Location is what the UI needs after opening a folder.
type Location struct {
	Dir    DirNode   `json:"dir"`
	Crumbs []DirNode `json:"crumbs"` // from the drive root down to Dir
	Dirs   []DirNode `json:"dirs"`   // subfolders, for the tiles in folder view
}

// Roots are the top of the tree.
type Roots struct {
	Library []DirNode `json:"library"` // pinned at the top
	Known   []DirNode `json:"known"`   // pictures, downloads, desktop, documents
	Drives  []DirNode `json:"drives"`
}

// WalkStatus is the payload of walk.progress: an expanded view of a folder
// that was not stored yet is being walked.
type WalkStatus struct {
	Rev
	Dir     int64 `json:"dir"`
	Folders int   `json:"folders"`
	Files   int   `json:"files"`
	Done    bool  `json:"done"`
}

const (
	EvDirsChanged  = "dirs.changed"  // IDsChanged: folders whose children changed
	EvWalkProgress = "walk.progress" // WalkStatus
)

// RouteIcon serves the system icon for a file type: /icon/<extension>?size=<px>
const RouteIcon = "/icon/"

// NavAPI is the folder tree and the address bar. Open is the one call in the
// whole surface that accepts a path typed by the user.
type NavAPI interface {
	Roots() (Roots, error)
	// Children lists a folder's subfolders, reading the disk if needed.
	Children(ctx context.Context, dir int64) ([]DirNode, error)
	// Open resolves a path, lists the folder and returns it. The files come
	// from LibraryAPI.Query with Filter.Dirs set to the returned folder.
	Open(ctx context.Context, path string) (Location, error)
	OpenDir(ctx context.Context, dir int64) (Location, error)
	// SetLibrary turns the background pipeline on or off for a folder and
	// everything below it.
	// SetLibrary refuses a folder that is not on a fixed local drive.
	SetLibrary(dir int64, on bool) error
	// StopWalk ends the walk behind an expanded view.
	StopWalk(dir int64) error
}

// FileOpsAPI changes the disk and the database together, so a file moved or
// renamed here keeps its tags and its source.
type FileOpsAPI interface {
	NewFolder(parent int64, name string) (DirNode, error)
	Rename(file int64, name string) error
	RenameDir(dir int64, name string) error
	// Move and Copy take files and folders. Progress for a long operation
	// arrives as jobs.progress.
	Move(files, dirs []int64, dest int64) error
	Copy(files, dirs []int64, dest int64) error
	// Delete moves files and folders to the recycle bin.
	Delete(files, dirs []int64) error
	// Import copies files and folders dropped from the file manager into a
	// folder. These are the only paths besides NavAPI.Open that the UI passes
	// in. Phase 1b (ADR 0025).
	Import(paths []string, dest int64) error
}

// ---------------------------------------------------------------------------
// Tags and review
// ---------------------------------------------------------------------------

type TagDTO struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Parent  int64    `json:"parent"` // a character's series; 0 = none
	Count   int      `json:"count"`
	Aliases []string `json:"aliases"`
}

type TagAPI interface {
	Tags(tagType string) ([]TagDTO, error)
	// Complete is the type-ahead: matches names and aliases by prefix.
	Complete(prefix string, limit int) ([]TagDTO, error)
	Create(name, tagType string, parent int64) (TagDTO, error)
	// SetState confirms, rejects or adds a tag on many files at once.
	SetState(files []int64, tag int64, state string) error
	Remove(files []int64, tag int64) error
	Rename(tag int64, name string) error
	Merge(from, into int64) error
	AddAlias(tag int64, alias string) error
}

type ReviewItemDTO struct {
	ID      int64   `json:"id"`
	Kind    string  `json:"kind"` // "conflict", "unsure", "unresolved", "new_tag"
	File    int64   `json:"file"`
	Tag     int64   `json:"tag"`
	RawText string  `json:"rawText"`
	Score   float64 `json:"score"`
	Detail  string  `json:"detail"`
}

// ReviewGroup is one line of the review screen: a tag and the files it is
// suggested for.
type ReviewGroup struct {
	Tag   TagDTO  `json:"tag"`
	Files []int64 `json:"files"`
}

type ReviewAPI interface {
	Groups(limit int) ([]ReviewGroup, error)
	Items(kind string, limit int) ([]ReviewItemDTO, error)
	Resolve(id int64, accept bool) error
}

// ---------------------------------------------------------------------------
// Jobs
// ---------------------------------------------------------------------------

type JobStatus struct {
	Kind    string `json:"kind"`
	Pending int    `json:"pending"`
	Running int    `json:"running"`
	Failed  int    `json:"failed"`
	Paused  bool   `json:"paused"`
	PerMin  int    `json:"perMin"` // recent rate, for a time estimate
}

type JobFailure struct {
	File     int64  `json:"file"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Code     string `json:"code"`
	Message  string `json:"message"`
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
	RunNow(minutes int) error
	PauseFor(minutes int) error
	Status() ([]JobStatus, error)
	// Pause and Resume with kind "" act on all background work: the one
	// button phase 1a has. What is on screen is never paused (ADR 0026).
	Pause(kind string) error
	Resume(kind string) error
	Failures(kind string, limit int) ([]JobFailure, error)
	RetryFailed(kind string) error
}

// ---------------------------------------------------------------------------
// Models
// ---------------------------------------------------------------------------

type ModelDTO struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Name      string `json:"name"`
	License   string `json:"license"`
	SizeBytes int64  `json:"sizeBytes"`
	VRAMMB    int    `json:"vramMb"`
	Installed bool   `json:"installed"`
	Active    bool   `json:"active"`
	Pending   bool   `json:"pending"` // selected; taking over when its backlog is done
}

type DownloadStatus struct {
	ID    string `json:"id"` // a model ID, or "gpu-pack", "gallery-dl"
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	State string `json:"state"` // "downloading", "verifying", "done", "failed"
	Error string `json:"error"`
}

type EndpointDTO struct {
	Role    string `json:"role"` // "captioner" or "resolver"
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
	Local   bool   `json:"local"` // derived from the URL; shown, not set
	// State is "not_set_up", "not_running", "wrong_model" or "connected".
	State string `json:"state"`
}

type ModelAPI interface {
	Catalogue() ([]ModelDTO, error)
	Download(id string) error
	CancelDownload(id string) error
	Remove(id string) error
	Select(role, id string) error
	Endpoints() ([]EndpointDTO, error)
	SetEndpoint(e EndpointDTO) error
	// TestEndpoint sends one small request and reports what came back.
	TestEndpoint(role string) (string, error)
}

// ---------------------------------------------------------------------------
// Capture and batches
// ---------------------------------------------------------------------------

type CaptureStatus struct {
	Rev
	ID    int64   `json:"id"`
	URL   string  `json:"url"`
	State string  `json:"state"` // "running", "done", "failed"
	Files []int64 `json:"files"`
	Error string  `json:"error"`
}

type CaptureAPI interface {
	// Start begins a download of a post or gallery and returns its ID.
	// Progress arrives as capture.progress events.
	Start(url string) (int64, error)
	Cancel(id int64) error
	LabelBatch(batch int64, label string) error
}

// ---------------------------------------------------------------------------
// Settings
// ---------------------------------------------------------------------------

type SettingsDTO struct {
	ShowHidden   bool     `json:"showHidden"` // list hidden and system files
	LibraryDirs  []string `json:"libraryDirs"`
	DataDir      string   `json:"dataDir"`
	ThumbSize    int      `json:"thumbSize"` // the normal size; the large size is twice this (ADR 0026)
	ThumbQuality int      `json:"thumbQuality"`
	Theme        string   `json:"theme"` // "system" (default), "light", "dark"
	// Exclusions (ADR 0025).
	ExcludedDirs    []string `json:"excludedDirs"`    // subfolders of library folders left out
	ExcludePatterns []string `json:"excludePatterns"` // name wildcards, * and ?
	// Tabs is the UI's own record of the open tabs (ADR 0022). The Go side
	// stores and returns it without reading it.
	Tabs     string `json:"tabs"`
	RemoteOn bool   `json:"remoteOn"`
}

type SettingsAPI interface {
	Get() (SettingsDTO, error)
	Set(s SettingsDTO) error
	// PickFolder opens the native folder dialog. Empty means cancelled.
	PickFolder(title string) (string, error)
	// AddLibraryDir refuses a folder on a network or removable drive, and
	// the data folder or a parent of it (ADR 0025).
	AddLibraryDir(path string) error
	RemoveLibraryDir(path string) error
}
