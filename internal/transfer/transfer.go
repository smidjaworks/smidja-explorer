// Package transfer copies and moves files and folders for the owner (board
// 23): one transfer at a time, with progress, a question for each name that
// is taken, and a list of what failed. It never replaces a file by itself:
// Replace is the owner's answer; the arriving file is written whole beside
// the one there, which the library side then sends to the recycle bin
// before the new one takes its name (ADR 0033). Folders of one name that go
// to one place become one there, taken file by file.
package transfer

import (
	"context"
	"time"

	"reflib/internal/applog"
	c "reflib/internal/contracts"
)

var logger = applog.For("transfer")

type Op string

const (
	Copy Op = "copy"
	Move Op = "move"
)

// Choice is the owner's answer to a clash.
type Choice string

const (
	Skip     Choice = "skip"
	KeepBoth Choice = "keep_both"
	Replace  Choice = "replace"
)

type Phase string

const (
	Waiting   Phase = "waiting"
	Running   Phase = "running"
	Asking    Phase = "asking" // a name is taken; Answer goes on
	Finished  Phase = "done"
	Cancelled Phase = "cancelled"
)

// Why a file was not copied or moved.
const (
	CodeInUse       = "in_use"
	CodeDenied      = "denied"
	CodeDiskFull    = "disk_full"
	CodeTooLong     = "too_long"
	CodeTaken       = "name_taken"
	CodeIntoItself  = "into_itself"
	CodeGone        = "not_found"
	CodeNotRecycled = "not_recycled"    // Replace could not send the file there to the recycle bin
	CodeSameFile    = "same_file"       // Replace was asked of the file onto itself, by another path
	CodeUnlogged    = "audit_unwritten" // the file log could not be written, so nothing was changed (ADR 0050 §3)
	CodeFailed      = "failed"
)

// Request is what the owner asked for: files and folders, by path, into a
// folder.
type Request struct {
	Op      Op
	Sources []string
	Dest    string
	// To, when set, is where each source goes, by its index in Sources; ""
	// or a missing entry is Dest with the source's name. A retry sets it,
	// so a file from deep in a folder goes back where it was to go.
	To []string
	// Undoing says the transfer undoes one, or does it again (ADR 0046
	// §3): it is not a step of undo of its own.
	Undoing bool
	// Step is the step of undo an Undoing transfer turns, whose state was
	// set as it started; Back says it undoes it, else it does it again. 0
	// when the step's state does not follow the transfer.
	Step c.StepID
	Back bool
	// Again says it tries again what failed in an ended one (Retry).
	Again bool
	// Taken are the folders an ended move took file by file that hold what
	// this one tries again, parents first: the library is told of them
	// before the first file (Library.DirMade), as it was then.
	Taken []Taken
	// Actor is who asked, for the file log (ADR 0050): its run's changes are
	// recorded under it. Empty parts are filled with a new action of the
	// transfer job.
	Actor c.Actor
	// Kind is what the transfer is for: "" for a copy or a move the owner
	// asked for, KindCopyUp or KindImport. Its step of undo and its words
	// on screen follow it; a retry keeps it.
	Kind string
	// Dirs are folders made before the first file, parents first: those a
	// file's To needs that are not there. One there already is used.
	Dirs []string
	// Ahead answers every clash before it is asked: Skip or KeepBoth.
	// Replace is never answered ahead (boards 23, 55); "" asks.
	Ahead Choice
	// Args are more names and values for the label of its step of undo.
	Args map[string]string
	// Of is what the transfer is the copy of, for the one who started it:
	// the Library gets it back with the request; a retry keeps it. The
	// engine never reads it.
	Of any
}

// The kinds of a transfer started for something else than a copy or a
// move the owner asked for.
const (
	KindCopyUp = "copyup" // copy files from subfolders (board 55)
	KindImport = "import" // import from a folder (board 54)
	KindWeb    = "web"    // a picture dragged from a web browser, from the app's scratch file (board 136)
)

// Taken is a folder a move took file by file, and the one its files go into.
type Taken struct{ From, To string }

// Done is one file or folder a transfer copied or moved, and where to; a
// folder it made has no From. There says such a folder was there already, or
// came before the transfer could make it: files went into it, and it is not
// the transfer's to take away again. Replaced says a file took the place of
// another, which went to the recycle bin.
type Done struct {
	From, To string
	Dir      bool
	There    bool
	Replaced bool
}

// Stat is what the clash question says of a file.
type Stat struct {
	Size int64
	Mod  time.Time
}

// Clash is a file arriving where a file of the same name is.
type Clash struct {
	Seq      int // which clash of the transfer this is; Answer names it
	Name     string
	Dir      string // the name of the folder the file lands in: Dest's, or its own To's
	Path     string // the file that is there
	Here     Stat
	Arriving Stat
	KeepName string // the name Keep both gives the arriving file
}

// Failure is a file or folder that was not copied or moved: where it is,
// where it was to go ("" for Dest with its name), and why.
type Failure struct {
	Path string
	To   string
	Code string
	// Make says it is a folder of Request.Dirs that could not be made: no
	// source, so Path is where it was to be, as To is.
	Make bool
}

// State is a transfer as the UI shows it.
type State struct {
	ID int64
	Request
	Phase       Phase
	Files       int // every file it takes, once counted
	FilesDone   int // handled: copied, moved, skipped or failed
	Bytes       int64
	BytesDone   int64
	Done        int // copied or moved
	Skipped     int
	Clash       *Clash // while Asking
	ClashesLeft int    // the clashes counted after this one: "the other 5"
	Failed      []Failure
	Started     time.Time
	// Renamed counts the files that arrived under a free name, by Keep
	// both or into their own folder.
	Renamed int
	// Held is why the work waits between two files (Library.Held); empty
	// while it runs.
	Held string
}

// Library keeps the library in step with what a transfer did on disk. What
// it is told after the disk changed comes under a context the engine's end
// does not cancel: the library must follow.
type Library interface {
	// FileMoved moves the row of the file that was at from, so it keeps its
	// tags and notes. A file without a row is left to the listing.
	FileMoved(ctx context.Context, from, to string) error
	// DirMoved moves the rows of a folder and everything below it.
	DirMoved(ctx context.Context, from, to string) error
	// DirMade is told of each folder of a move done file by file, parents
	// first and before its files go: it is taken from from into the folder
	// at to, which was made for it, or was there and is merged with. The
	// folder at from goes later, if it is emptied (Tidied). A transfer that
	// tries again what failed tells of the folders above it once more, as
	// there (Request.Taken).
	DirMade(ctx context.Context, from, to string, made bool)
	// CopyStayed is told of a move to another drive that could not take the
	// file at from: it is still there, and to is a whole copy of it, which
	// has no row until Landed.
	CopyStayed(ctx context.Context, from, to string)
	// Parts are the paths of the parts of the groups some of the files lead
	// (ADR 0083), by the key of the lead's path: they go where it goes.
	Parts(ctx context.Context, files []string) map[string][]string
	// Hold stops the watches at or below path before it moves; resume
	// starts them again at the path it then has.
	Hold(path string) (resume func(now string))
	// MayReplace says whether the owner allows a file to be replaced: it
	// goes to the recycle bin, which the delete switch guards.
	MayReplace(ctx context.Context) bool
	// Replace sends the file at path to the recycle bin and hides its row,
	// so the arriving file can take the name.
	Replace(ctx context.Context, path string) error
	// Landed is told a transfer into dest has ended, so the folder is
	// listed again, with the folders below it the transfer made or put
	// files in (below, parents first): a copied folder tree gets its rows
	// at once.
	Landed(ctx context.Context, dest string, below []string)
	// Tidied is told which folders a move done file by file emptied and
	// removed, deepest first, so their rows are marked as a listing of the
	// folder above them would mark them.
	Tidied(ctx context.Context, removed []string)
	// Finished is told what a transfer did, once it ended and Landed was
	// told, in the order done: the step of undo it is. id is its State's.
	Finished(ctx context.Context, id int64, r Request, done []Done)
	// Ended is told last of every transfer, before its State says it ended:
	// one cancelled while it waited too, which Finished is not told of. done
	// is how many files and whole folders went; failed says something
	// failed, so Retry may still need its sources.
	Ended(r Request, done int, failed bool)
	// Arrived is told of each file as it lands, in the order done, a
	// traveller (c.Travellers) that is no part of a group left out.
	Arrived(ctx context.Context, r Request, d Done)
	// Held says why a transfer waits before its next file: the pause and
	// the governor hold an import (board 54); "" lets it go on.
	Held(r Request) string
}
