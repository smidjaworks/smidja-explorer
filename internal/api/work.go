package api

import "context"

// The files in hand now, and the files processed (board 95): one lane for
// each process that reads files, the thumbnails and each model, with what
// it has in hand this second and the last WorkKept files it finished in
// this run. Kept in memory only.

// WorkKept is how many files each lane keeps for Processed files.
const WorkKept = 200

// EvWorkNow is the work.now event: WorkNow, at most once a second, only
// while the UI watches (WorkAPI.Watch).
const EvWorkNow = "work.now"

// The lanes' keys besides a model's ID.
const LaneThumbnail = "thumbnail" // the thumbnails and embedded metadata, the worker on the processor

// Where a lane's process runs.
const (
	WhereWorker = "worker" // smidja-worker.exe
	WhereServer = "server" // the model server
)

// The results of a file processed.
const (
	WorkDoneOK = "done"
	WorkFailed = "failed"
)

// LaneFile is a file a lane has in hand, or had last.
type LaneFile struct {
	File    int64  `json:"file"`
	Name    string `json:"name"`
	Dir     int64  `json:"dir"`
	DirPath string `json:"dirPath"`
	// SentMs is when it was handed to the process; EndMs when it came
	// back, 0 while in hand.
	SentMs int64 `json:"sentMs"`
	EndMs  int64 `json:"endMs"`
}

// Lane is one process that reads files, as Now shows it: what it is for,
// where it runs, and what it has in hand.
type Lane struct {
	// Key is LaneThumbnail or the model's ID.
	Key   string `json:"key"`
	Role  string `json:"role"` // the model's role; "" for the thumbnails
	Model string `json:"model"`
	Where string `json:"where"` // a Where constant
	// Doing is the kind of work in hand (a Job kind: thumbnail, describe,
	// match, resolve), "" with nothing in hand; Batch how many files the
	// model was handed at once (0 for the thumbnails, one at a time).
	Doing string `json:"doing"`
	Batch int    `json:"batch"`
	// Asked is what asked for the work in hand, as a line's Now says it
	// (NowPicked, NowTag, NowLibrary), empty for the backlog.
	Asked JobNow `json:"asked"`
	// Files are in hand now: a model's batch whole, the thumbnails' at
	// most eight.
	Files []LaneFile `json:"files"`
	// Last is the last file the lane finished; File 0 for none yet.
	Last LaneFile `json:"last"`
	// Lost are the files in hand when the worker went away under the lane.
	Lost []LaneFile `json:"lost"`
	// PerSecond is how many files the lane finished in the last second.
	PerSecond int `json:"perSecond"`
}

// WorkNow is every lane, in the Queue's order, and how many files ended
// since the last work.now: the UI reads Processed files again then.
type WorkNow struct {
	Rev
	Lanes []Lane `json:"lanes"`
	Ended int    `json:"ended"`
}

// WorkDone is a file a lane finished, done or not.
type WorkDone struct {
	// ID names the row in this run; a later row has a higher one.
	ID      int64  `json:"id"`
	File    int64  `json:"file"`
	Name    string `json:"name"`
	Dir     int64  `json:"dir"`
	DirPath string `json:"dirPath"`
	Lane    string `json:"lane"`
	Kind    string `json:"kind"` // the work: thumbnail, describe, match, resolve
	Role    string `json:"role"`
	Model   string `json:"model"`
	SentMs  int64  `json:"sentMs"`
	EndMs   int64  `json:"endMs"`
	// TookMs is how long it took: its own time for a file the model
	// answered alone, else the batch's time shared out.
	TookMs int64 `json:"tookMs"`
	// Batch is the size of the batch whose time TookMs is a share of; 0
	// for a file with its own time.
	Batch  int    `json:"batch"`
	Result string `json:"result"` // a WorkDone constant
	// Code is why it failed, as JobFailure's Code; "" when done.
	Code string `json:"code"`
	// Count is what came of it, for the kinds that count: tags written,
	// tags that fit (of Of checked), names answered.
	Count int `json:"count"`
	Of    int `json:"of"`
}

// The orders of Processed files.
const (
	WorkByEnded = "ended"
	WorkByTook  = "took"
)

// WorkAllModels is the query's Kind for every model's work, the
// thumbnails apart; a lane's key or a Job kind narrows it.
const WorkAllModels = ""

// WorkQuery chooses the rows of Processed files.
type WorkQuery struct {
	// Kind is WorkAllModels, LaneThumbnail, or a kind of model work
	// (describe for a model's own work with Role, match, resolve).
	Kind string `json:"kind"`
	// Role narrows a describe Kind to one role's model.
	Role       string `json:"role"`
	FailedOnly bool   `json:"failedOnly"`
	Sort       string `json:"sort"` // a WorkBy constant
	Ascending  bool   `json:"ascending"`
}

// WorkPage is a page of Processed files: how many rows the query has;
// and of its kind, failed or not, how many files, how many failed, and
// since when the first.
type WorkPage struct {
	Rows    []WorkDone `json:"rows"`
	Total   int        `json:"total"`
	Files   int        `json:"files"`
	Failed  int        `json:"failed"`
	SinceMs int64      `json:"sinceMs"`
}

type WorkAPI interface {
	// Now is every lane with what it has in hand.
	Now() (WorkNow, error)
	// Done is a page of the files the lanes finished in this run, as the
	// query chooses and orders them.
	Done(ctx context.Context, q WorkQuery, offset, limit int) (WorkPage, error)
	// Watch has work.now sent while on: the Queue is shown.
	Watch(on bool) error
	// TryAgain puts a file's work of the kind back in its model's line,
	// first where the line has a first: a description is asked for again
	// as "Describe now" asks.
	TryAgain(file int64, kind, model string) error
	// Retry is TryAgain for every file picked (board 108).
	Retry(files []WorkAgain) error
}

// WorkAgain is a file of Processed files picked to try again: the file and
// the work of its row.
type WorkAgain struct {
	File  int64  `json:"file"`
	Kind  string `json:"kind"`
	Model string `json:"model"`
}
