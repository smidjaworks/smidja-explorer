package browse

import (
	"context"
	"sync"
	"sync/atomic"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/scans"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// Browser is the browse of the library (ADR 0069 step 25): the folder tree
// and the open folder, the listing and the search, the library folders and
// what they leave out, the pins, the saved views and the collections, the
// renames, the copies and the moves, and the clearing out of old rows. The
// zero value is not usable; NewBrowser makes it.
type Browser struct {
	*base.Base

	// FoldSeq says the browse shows a confirmed sequence as its first step
	// (settings' FoldSequences), and FoldGroups a group of files as the one
	// shown (settings' FoldGroups); the settings set them.
	FoldSeq    atomic.Bool
	FoldGroups atomic.Bool
	// Open watches the open folder when it is not in the library.
	Open *scans.OpenWatch
	// Walks walks folders outside the library for their expanded view.
	Walks *Walks
	// Index keeps the search index in step, in the background. nil means
	// it is not kept: set it with UseSearchIndex.
	Index *SearchIndexer
	// places is what each transfer of this run did to the mark NSFW of its
	// files, by the transfer's ID: an api.NsfwPlace.
	places sync.Map
	// clip is what the app last put on the system's clipboard.
	clip ownClip

	// RulesFollow tells the lists of folders kept by their path of one the
	// app renamed or moved: the never-send rules and the folders left out
	// (the assembly's). nil tells none.
	RulesFollow func(ctx context.Context, w Went)
	// ForgetStored drops what is stored for files whose rows went: their
	// thumbnails and vectors (the thumbnails').
	ForgetStored func(ctx context.Context, files []c.FileID)
	// ImportHeld is why the background work is held, or "" while it runs
	// (the exchanges'): an import waits while it is held.
	ImportHeld func() string
	// ImportsDrop opens the import with tags for a folder from outside the
	// library dropped alone on a library folder, and says it did (the
	// import from a folder's).
	ImportsDrop func(ctx context.Context, sources []string, dest string) bool
	// ImportArrived and ImportFinished tell the import from a folder of
	// each file it copied and of its end; ImportKeep keeps its result with
	// the step of undo (the import from a folder's). of is the import the
	// transfer copies for (transfer.Request.Of).
	ImportArrived  func(ctx context.Context, of any, d transfer.Done)
	ImportFinished func(ctx context.Context, of any, done []transfer.Done) *api.FolderImportResult
	ImportKeep     func(ctx context.Context, of any, step c.StepID, r *api.FolderImportResult)
	// LookCopyUp looks through a folder's subfolders, StopLookCopyUp stops
	// the look, and CopyUp starts the copy of a plan (the import from a
	// folder's, board 55).
	LookCopyUp     func(ctx context.Context, folder int64) (api.CopyUpPlan, error)
	StopLookCopyUp func()
	CopyUp         func(plan int64, taken string) (int64, error)
	// ModelsFolder is the models folder as set, which no library folder
	// may meet (the model manager's, board 160); nil when there is none.
	ModelsFolder func() string
	// MeaningReady says a model can read a sentence, and ApplySentence
	// puts a search's sentence into its state (the search by a sentence's).
	MeaningReady  func() bool
	ApplySentence func(ctx context.Context, sentence string, st *api.SentenceState)

	// FacesReady says the face models are in their roles, and FacesLeft
	// how many photos they have still to look at or read: a person is
	// searched by face too (board 159; the match by face's).
	FacesReady func() bool
	FacesLeft  func(ctx context.Context) (int, error)

	pins pinEvents // pins.changed; EmitPins gives it the emitter
}

// NewBrowser makes the browse over b, whose scanner and scans it watches
// and walks with.
func NewBrowser(b *base.Base) *Browser {
	k := &Browser{Base: b}
	k.Open = scans.NewOpenWatch(b.Files, b.Scan, b.Scans)
	k.Walks = newWalks(b.Scan, k.walkSkips, b.Run)
	return k
}

// EmitPins sends pins.changed with emit.
func (k *Browser) EmitPins(emit event.Emit) { k.pins.emit = emit }
