package contracts

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// The gateway for the owner's files (ADR 0050)

// Files is the one way the app reaches the owner's files (ADR 0050). Every
// method takes the context of the action it serves; the audit reads the
// actor from it (WithActor). internal/platform has the implementation for
// each system and the fakes; internal/audit wraps one to record each change.
//
// None of the changes replaces what is at the destination: ErrNameTaken.
type Files interface {
	// List reads a folder's entries, without following links, in no set
	// order.
	List(ctx context.Context, dir string) ([]Entry, error)
	// Stat reads one entry. It never follows a link.
	Stat(ctx context.Context, path string) (Entry, error)
	// Walk visits every entry below root, folders before what they hold,
	// root itself not included. A link is visited but not followed. visit
	// returning fs.SkipDir skips a folder's contents; any other error stops
	// the walk and is returned.
	Walk(ctx context.Context, root string, visit func(Entry) error) error
	// Open opens a file to read.
	Open(ctx context.Context, path string) (ReadFile, error)
	// ReadOrigin reads what the system recorded about a download (on
	// Windows the Zone.Identifier stream); ok false when nothing was.
	ReadOrigin(ctx context.Context, path string) (o Origin, ok bool, err error)
	// Watch follows root (ADR 0037): with tree, root and every folder below
	// it; without, root's own entries only. It returns once the watch is
	// armed, and calls changed from a goroutine of its own, one call at a
	// time. stop ends the watch and returns once changed will not be called
	// again; it must be called even after a change that says Ended.
	// ErrWatchNotSupported on a system without watching.
	Watch(ctx context.Context, root string, tree bool, changed func(FolderChange)) (stop func(), err error)
	// HandOver notes a path given to the worker, which reads it itself.
	HandOver(ctx context.Context, path string)

	// MakeDir makes one new folder; its parent must exist. ErrNameTaken when
	// anything has the name.
	MakeDir(ctx context.Context, path string) error
	// Rename gives a file or folder another name or place on the same
	// drive, and never replaces what is there: ErrNameTaken when to exists.
	// A change of case alone is allowed. ErrInUse when another program holds
	// it, ErrDenied when the system refuses, ErrOtherDrive across drives.
	Rename(ctx context.Context, from, to string) error
	// CopyFile copies a file to a path that must be free (ErrNameTaken),
	// with its changed time. progress, when not nil, is told the bytes
	// copied so far; when it returns false the copy stops, nothing is left
	// at to, and the error is ErrCancelled.
	CopyFile(ctx context.Context, from, to string, progress func(done int64) bool) error
	// MoveFile moves a file to a path that must be free, also to another
	// drive: there the system copies it and then takes it from where it
	// was, so the file is never in neither place. When the source could not
	// be taken (held open, read-only) the move fails, ErrSourceStayed with
	// ErrInUse or ErrDenied, and the file is whole in both places. Cancelled
	// as CopyFile.
	MoveFile(ctx context.Context, from, to string, progress func(done int64) bool) error
	// RemoveEmptyDir removes a folder that holds nothing. A folder holding
	// anything stays: ErrNotEmpty.
	RemoveEmptyDir(ctx context.Context, path string) error
	// Trash moves files to the recycle bin, and only there: it never deletes
	// for good (ADR 0033). Every path is checked first, and if the bin could
	// not take one of them (ErrNoRecycleBin, ErrTooLargeForBin,
	// ErrTooLongForBin, ErrNotAFile) nothing is moved at all. ErrNotRecycled
	// means the system refused or left a file where it was.
	Trash(ctx context.Context, paths []string) error
	// Restore puts a file the app sent to the recycle bin back where it was:
	// the newest item of the bin whose original path is path and that was
	// deleted at after or later, the system's own way: on Windows through
	// the shell's Restore (ADR 0046 §3), never by moving the bin's files by
	// hand; on Linux by the freedesktop.org trash's entry for it. A name
	// taken at path is ErrNameTaken and nothing moves; no such item is
	// ErrNotInBin.
	Restore(ctx context.Context, path string, after time.Time) error
	// RestoreAll is Restore for many files, reading the bin once: an error
	// for each item in its order, nil for one that is back. The file log has
	// it as one change, as a Trash of them.
	RestoreAll(ctx context.Context, items []Binned) []error
	// CreateNew writes a new file at path: under a part name of its own,
	// made only if free, and given path on Commit only if path is free.
	CreateNew(ctx context.Context, path string) (NewFile, error)
	// ReplaceOwn writes a file over one the app wrote itself and recorded
	// (a metadata file, ADR 0061 §5.4; the one exception to ADR 0033): the
	// part is written as CreateNew writes it, and Commit gives it path only
	// while the file there still has the MD5 given, the one the app
	// recorded when it wrote it. The file replaced is gone, not in the bin.
	// Commit says ErrChangedSince when the file there differs, and an error
	// for fs.ErrNotExist when nothing is there; the part is then dropped.
	ReplaceOwn(ctx context.Context, path, md5 string) (NewFile, error)

	// OpenWithSystem opens a file with the program the system has for its
	// type, as a double click in the file manager does. A file that is not
	// there is an error and starts nothing. ErrTooLong means the system
	// cannot hand this path to a program.
	OpenWithSystem(ctx context.Context, path string) error
	// Reveal shows the file or folder selected in the system's file manager.
	Reveal(ctx context.Context, path string) error
	// Icon returns the system's icon for a file as PNG, in the smallest of
	// the system's icon sizes that is at least size pixels, or the largest.
	// A name that is only an extension (".psd") gives the icon of that type
	// and touches no file; a full path gives the file's own icon, for the
	// types whose files carry one (programs, shortcuts, icons). ErrNoIcons
	// on a system that has none to give.
	Icon(ctx context.Context, name string, size int) ([]byte, error)
}

// Binned is a file to take back out of the recycle bin: where it was, and
// the time it was deleted at or after.
type Binned struct {
	Path  string
	After time.Time
}

// Entry is one file, folder or link as a listing reads it: what the scanner
// needs, so a listing costs no extra call per entry.
type Entry struct {
	Name    string
	Path    string
	Size    int64
	Changed time.Time // the modified time
	Created time.Time // when it landed on this disk; the modified time where the system does not record it
	Dir     bool
	Link    bool // a symbolic link or junction, never followed
	// Target is where a link points, as the link names it; empty for
	// anything else, or when it cannot be read.
	Target string
	Hidden bool // hidden or a system entry (ADR 0020)
	// ReadOnly says the system marks it read-only: the app writes no
	// metadata file into such a folder nor over such a file (ADR 0061 §5).
	ReadOnly bool
}

// ReadFile is a file open to read.
type ReadFile interface {
	io.ReadSeekCloser
	Stat() (fs.FileInfo, error)
}

// NewFile is a file being written by Files.CreateNew.
type NewFile interface {
	io.Writer
	// Commit gives the file its path. ErrNameTaken when the path was taken
	// meanwhile; the part is then dropped.
	Commit() error
	// Abandon drops the part, and only the part this call made. It does
	// nothing after Commit.
	Abandon()
}

// ErrAuditUnwritten refuses a change whose record could not be written to
// the file log first (ADR 0050 §3): the owner's files are never changed
// unrecorded.
var ErrAuditUnwritten = errors.New("the file log cannot be written")

// Actor says who asked for a file operation (ADR 0050 §1). It rides on the
// context: WithActor puts it there, ActorOf reads it.
type Actor struct {
	By     string // the caller: "ui.rename", "ui.delete", "ui.undo", "job.transfer", "job.scan", ...
	Action string // one ID for everything one owner's action or one job's pass does
	Job    string // the job's kind from the Queue (ADR 0048); empty outside a job
}

// The callers an actor names (ADR 0050 §1): an owner's action in the UI,
// a job of the Queue, or the start-up window.
const (
	ByRename    = "ui.rename"
	ByNewFolder = "ui.new-folder"
	ByDelete    = "ui.delete"
	ByUndo      = "ui.undo"
	ByOpen      = "ui.open"   // open with the system's program, show in Explorer
	ByDrop      = "ui.drop"   // files dragged in from Explorer
	ByBrowse    = "ui.browse" // what a screen reads: a folder's listing, a pin, an icon, a preview
	ByExport    = "ui.export"
	ByMetadata  = "ui.metadata-files" // metadata files written beside the pictures (ADR 0061 §5)
	BySaveList  = "ui.save-list"
	BySaveImage = "ui.save-image" // an image searched with from outside the library, saved to a folder (ADR 0055)
	ByImport    = "job.import"
	ByTransfer  = "job.transfer"
	ByScan      = "job.scan"
	ByWatch     = "job.watch"
	ByThumbnail = "job.thumbnail"
	BySources   = "job.sources"
	ByHash      = "job.hash"
	ByDescribe  = "job.describe"
	ByCompare   = "job.compare"
	ByModels    = "job.models" // the models folder, the app's own (ADR 0050 §6)
	ByStart     = "app.start"  // the start-up window's checks
)

// Run is one run of the app, as the file log tells it (ADR 0050 §1): it
// gives the action IDs and knows its own. The shell makes one; a test or a
// tool makes its own. It is used through its pointer.
type Run struct {
	started string // the start in Unix ms
	actions atomic.Int64
}

// NewRun is the run that started at started. Two runs are told apart by
// that time, to the millisecond.
func NewRun(started time.Time) *Run {
	return &Run{started: strconv.FormatInt(started.UnixMilli(), 10)}
}

// NewAction is a new action ID, never given before in this run of the app:
// "a<the run's start in Unix ms>-<a count>".
func (r *Run) NewAction() string {
	return r.prefix() + strconv.FormatInt(r.actions.Add(1), 10)
}

// ThisRun says whether action was given in this run of the app.
func (r *Run) ThisRun(action string) bool {
	return strings.HasPrefix(action, r.prefix())
}

func (r *Run) prefix() string { return "a" + r.started + "-" }

// Acting is ctx carrying a new action by by, of the job kind job (empty
// outside a job): what a call of the UI or a job's pass starts with.
func (r *Run) Acting(ctx context.Context, by, job string) context.Context {
	return WithActor(ctx, Actor{By: by, Action: r.NewAction(), Job: job})
}

// ActorUnknown is By for a context that names no actor.
const ActorUnknown = "unknown"

type actorKey struct{}

// WithActor is ctx carrying a.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

// ActorOf is the actor ctx carries; ok false, and By ActorUnknown, when it
// carries none.
func ActorOf(ctx context.Context) (a Actor, ok bool) {
	if a, ok = ctx.Value(actorKey{}).(Actor); ok {
		return a, true
	}
	return Actor{By: ActorUnknown}, false
}

type mcpClientKey struct{}

// WithMCPClient is ctx naming the MCP client a call came from, as its
// initialize named it.
func WithMCPClient(ctx context.Context, client string) context.Context {
	return context.WithValue(ctx, mcpClientKey{}, client)
}

// MCPClientOf is the MCP client ctx names; "" when the call came from none.
func MCPClientOf(ctx context.Context) string {
	name, _ := ctx.Value(mcpClientKey{}).(string)
	return name
}
