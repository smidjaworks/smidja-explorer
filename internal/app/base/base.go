// Package base holds what every feature of internal/app is given (ADR
// 0069 §2): the stores and the machine, the events and the jobs. The
// core of internal/app embeds it, and a feature's package will too. It
// names no feature's type: what it needs of one is handed to it as a func.
//
// What more than three features use is here too: the steps of undo
// (steps.go: StepOf, AsStep, InStep, FileStep, and a step named for the
// assistant or the extension a write is made for: AsExtension); the actors
// of the file log (actors.go); the system's file dialog (filedialog.go);
// the app's scratch files (scratch.go); the data folder's small files
// written whole (datafolder.go: WriteReplace); Privacy › Sent's list of the requests to
// the internet (sentlist.go); the rows of files as the UI gets them and the
// reads of a file and a folder (rows.go); what is marked NSFW and the
// switch that hides it (nsfw.go); the trip to the recycle bin
// (delete.go; LibraryService.Delete stays in internal/app, libdelete.go);
// the files that always go with a file, its companions and source files
// (travellers.go: TravellersOf on disk, TravellerFiles and GoingWith by row);
// Put, Embedder, Vocabulary and MergeDue (reads.go); the reads by likeness
// over Held, the embeddings in memory (likeness.go); the parts of the file
// groups, which go where their lead goes (parts.go, ADR 0083); what
// internal/exchange/facts takes of a file (facts.go); why a folder cannot be reached
// (away.go); the names of the sites' and folders' places (places.go); the
// order of names (names.go); and LogError, for what went wrong after a
// change that went through (logerror.go).
package base

import (
	"context"
	"sync/atomic"

	"reflib/internal/app/counts"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/scans"
	"reflib/internal/index"
	"reflib/internal/models"
	"reflib/internal/transfer"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Base is what every feature is given. The zero value is not usable; the
// assembly (internal/app's NewCore) makes it.
type Base struct {
	// The stores and the machine.

	Lib c.Library
	// Vectors is vectors.db, the embeddings (ADR 0027). nil means there are
	// none: nothing is embedded or found by likeness.
	Vectors c.VectorStore
	// Held is the active model's vectors in memory, read on first use and
	// let go when the window has been hidden a while (ADR 0047 §5). nil
	// when Vectors is.
	Held *vectors.Loader
	// Files is the owner's files (ADR 0050): in the app the audited one,
	// in tests a fake.
	Files c.Files
	Plat  c.Platform
	Scan  *index.Scanner
	// Run is this run of the app: it gives the actions of the file log
	// their IDs (ADR 0050 §1).
	Run *c.Run
	// DataDir is where the app keeps its databases. A library folder may not
	// touch it. Empty means unknown: the check is then skipped.
	DataDir string
	// Version is the app's version, written in each export.
	Version string
	// Pick asks the owner for a folder with the dialog of the system; an
	// empty answer means cancelled. nil means there is no dialog.
	Pick func(title string) (string, error)
	// PickFile asks the owner for a file with the dialog of the system,
	// starting in the dialog's folder. An empty answer means cancelled; nil
	// means there is no dialog.
	PickFile func(d FileDialog) (string, error)
	// ExportFolder is the folder of the last export made, where an export's
	// file dialog starts before one ended anywhere; "" for none. The
	// assembly sets it; nil starts it in Documents.
	ExportFolder func() string
	// ThumbVersion is the version of a file's thumbnail a row names, ""
	// for none: the thumbnails' (ADR 0069 §2, handed by the assembly); nil
	// names none.
	ThumbVersion func(f c.File) string
	// Drawn is the extension that makes the pictures of a file's format,
	// and why the file has none of it (api.UndrawnWaiting, ...); both ""
	// for a file the app reads itself. nil without thumbnails.
	Drawn func(f c.File) (by, undrawn string)
	// StepLine writes the file log's line that closes an action with its
	// undo step (ADR 0050 §3). The shell sets it; nil writes none.
	StepLine func(ctx context.Context, step int64) error
	// SeenOutside writes the file log's entries of the changes seen made
	// outside the app (ADR 0050 §12), leaving out those the app made
	// itself. The assembly sets it; nil writes none.
	SeenOutside func(ctx context.Context, seen []c.Seen)
	// Sent is Privacy › Sent's list of the requests to the internet (board
	// 131): the updates', the models' and the pictures fetched from an
	// address a browser dragged in.
	Sent *SentList
	// Transfers copies and moves for the owner. Set it with UseTransfers.
	Transfers *transfer.Engine

	// The events.

	// Emit sends the events of the core and of the jobs it is handed
	// (UseEvents); nil sends none. Read it at the time of each call
	// (Send), never copy it: it may be set after a job is wired.
	Emit event.Emit
	// Gate holds the events back until the UI calls Boot, which opens it.
	// The shell sets it; nil means the events are not held back.
	Gate *event.Gate
	// TagsChanged sends tags.changed, SourcesChanged sources.changed and
	// SequencesChanged sequences.changed (ADR 0061). Set them with
	// UseEvents; nil sends nothing.
	TagsChanged      *event.IDHub
	SourcesChanged   *event.IDHub
	SequencesChanged *event.IDHub
	// Undo sends undo.changed, Views views.changed and Colls
	// collections.changed; UseEvents gives them the emitter.
	Undo  event.Change
	Views event.Change
	Colls event.Change
	// NsfwChanged says the marks NSFW or their switch changed (nsfw.changed).
	NsfwChanged event.Change
	// Embedded is told the files an embedder wrote vectors for by the
	// scheduler (Describe), and RolesChanged the registry when the models
	// in their roles change. The base carries them, so a job follows them
	// whether it is made before the scheduler and the roles or after.
	Embedded     event.Hooks[[]c.FileID]
	RolesChanged event.Hooks[*models.Registry]
	// mergeDue is told that files are due for the merge (MergeDue).
	mergeDue event.Hooks[struct{}]

	// The jobs.

	// Jobs is every line of the Queue (board 6): each job reports to its
	// line, and the board sends them with jobs.progress.
	Jobs *job.JobBoard
	// Runner is the one handler of the background jobs: each registers
	// with it, and it starts, kicks and stops them (job/jobrunner.go).
	Runner *job.JobRunner
	// Problems keeps the recent problems of the scans, the backlog and the
	// worker for the diagnostics page.
	Problems *job.Problems
	// Life is the core's own background work: refills being queued after
	// the thumbnail settings changed, and the owner's runs on the core.
	Life job.Group
	// Scans walks the library folders in the background.
	Scans *scans.Scans
	// Counts holds the counts and recounts them in the background (ADR
	// 0051); it sends counts.changed once UseEvents gives it the emitter.
	Counts *counts.Counts

	// AppFiles says the lists show the app's own metadata files (settings'
	// ShowAppFiles); the settings set it.
	AppFiles atomic.Bool

	// hideNsfw says the window does not show files marked NSFW (ADR 0079);
	// read it by Nsfw and HidesNsfw. False until the settings are read.
	hideNsfw atomic.Bool
}

// Send sends an event through the emitter as it is now: one set after a
// job was wired still reaches it. Nothing is sent before there is one.
func (b *Base) Send(name string, data any) {
	if emit := b.Emit; emit != nil {
		emit(name, data)
	}
}

// FileDialog is one question to the system's file dialog: an export to
// open, its filter named Name, or, with Save, where to write a file named
// Name. Dir is the folder the dialog starts in. Pattern is the filter's
// patterns, such as "*.png;*.jpg"; empty is an export's, "*.jsonl".
type FileDialog struct {
	Title   string
	Save    bool
	Name    string
	Dir     string
	Pattern string
}
