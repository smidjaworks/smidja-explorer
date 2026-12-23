package extensions

import (
	"context"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/runtime"

	c "reflib/internal/contracts"
)

// KeyOn is the setting of the one switch for all extensions; on when never
// written.
const KeyOn = "extensionsOn"

// The handshake's schedule while extensions are on: a while after the
// start, then every ten minutes (smidja-extensions, core/protocol.md §4).
const (
	firstLook = 5 * time.Second
	lookEvery = 10 * time.Minute
)

// stores are what the extensions read and write: their rows, their
// results with the evidence they write of them and the record of what was
// sent, the switch for all, the library folders a scope names, and for
// the commands' replies (step 3.2) the tags and the steps of undo.
type stores interface {
	c.ExtensionStore
	c.ExtensionResultStore
	c.EvidenceStore
	c.SentLog
	c.SettingsStore
	c.FileLookup
	c.TagNames
	tagWriter
	NewStep(ctx context.Context, info c.StepInfo) (c.StepID, error)
	SetKindByExtension(ctx context.Context, exts []string, kind c.MediaKind) (int, error)
	RetryFailedByExtension(ctx context.Context, exts []string) (int, error)
}

// tagWriter is the part of c.TagStore a reply's tags write through.
type tagWriter interface {
	TagsOf(ctx context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error)
	PutTag(ctx context.Context, step c.StepID, t c.Tag) (c.TagID, error)
	SetState(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) error
	TakeOff(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID) error
}

// Extensions is the registry of the extensions the owner added (ADR
// 0072): their rows in library.db, what the app knows of each in this run,
// their handshakes and the call log. Safe for concurrent use.
type Extensions struct {
	b     *base.Base // the owner's files, the data folder, the version, the events
	store stores
	// Log keeps every call, one line each; nil keeps none.
	Log CallLog
	// Reread has the sources of files read again, after the results of an
	// extension removed were dropped; nil reads nothing again.
	Reread func(ctx context.Context, files []c.FileID)
	// Timeouts replace hook points' times (call.Options.Timeouts): tests.
	Timeouts map[string]time.Duration
	// Backoff replaces the waits before a background call's retries
	// (call.Options.Backoff): tests.
	Backoff []time.Duration
	// Language is the app's language as shown (en, cs), which each call
	// says: set by the assembly; nil is en.
	Language func() string
	// Give and FolderFiles build what a command is given (step 3.1): set
	// by the assembly; nil gives no file.
	Give        Give
	FolderFiles FolderFiles
	// MayGive and HeldBack say what may be given and told now (access.go):
	// set by the assembly; nil gives nothing and holds every file.
	MayGive  MayGive
	HeldBack HeldBack
	// FindFiles are the files a background line asks about (step 3.4):
	// set by the assembly; nil asks about none.
	FindFiles FindFiles
	// Previews says what of the app file.preview goes by: set by the
	// assembly; its zero value makes no picture.
	Previews PreviewParts
	// RefsIn and FolderIn answer what a dialog's view and its values are
	// checked against (step 4.6): set by the assembly; nil shows no file
	// and takes no folder.
	RefsIn   RefsIn
	FolderIn FolderIn
	// CanvasTokens is the design system's token stylesheet, put first in
	// a canvas component's document, and BridgeRead answers the bridge's
	// reads (stage 6, canvas.go and bridge.go): set by the assembly; ""
	// puts no tokens, nil answers no read.
	CanvasTokens Tokens
	BridgeRead   BridgeRead
	// ChooserRows are the rows of a folder or file field's chooser (board
	// 205): set by the assembly; nil opens none.
	ChooserRows ChooserRows
	// Market is what the registry asks of the marketplace's sources
	// (marketplace.go): set by the assembly.
	Market Marketplace

	look job.Periodic
	revs event.Sequence
	// tools start the tool of an extension with run and give its address
	// (step 2.2); nil before UseTools, when such a tool is not reached.
	tools *Tools
	calls calls  // the hook calls under way, and the crash marker
	ev    events // the extensions that listen to events, and their batches (events.go)
	runs  commandRuns
	find  finders // the background lines of source.find (background.go)
	// previews are the formats the extensions make the pictures of, and
	// their background lines (previewformats.go, previewline.go).
	previews previewers
	// dialogs are the views of commands' last replies kept for their
	// dialogs (dialogs.go).
	dialogs dialogs

	installing sync.Mutex // one add, update, go back, agreement or removal at a time (add.go, versions.go)
	// writing is held shared while a reply is written, from the look at
	// what it may write (mayWrite) to the last write, and whole while a row
	// is removed with what it found.
	writing sync.RWMutex
	// lines guards the list of the background lines switched on
	// (KeyBackground), read, changed and written.
	lines sync.Mutex

	mu     sync.Mutex
	held   map[string]*held
	notice *api.ExtensionNotice // a crash during a call in the last run; nil for none
	// open are the hook calls under way: the call's ID to the extension's
	// (underway.go).
	open sync.Map
}

// held is what the app knows of an extension in this run, beside its row.
type held struct {
	// served is the manifest its tool served at the last handshake that
	// matched; nil before one.
	served *extensions.Manifest
	// servedRaw is that manifest's bytes as served, which Agree agrees to.
	servedRaw []byte
	reach     string // api.ExtensionReach...
	// failure and code are the last failure's kind and the tool's code.
	failure, code string
	needs         []extensions.Need
	asksMore      []string
	warnings      []string
	changed       bool        // the manifest file differs from the one agreed to
	failedOff     bool        // switched off after three failures
	failures      []time.Time // the failures of the last minute
	client        *call.Client
	clientFor     string // the address client calls
	// run is its runtime as last checked, nil before; command the command
	// line its tool would start with then (runtime.Shown).
	run     *runtime.Result
	command string
	// waiting is a package read for an update and not installed yet; nil
	// for none (versions.go).
	waiting *waiting
}

// NewExtensions is the extensions of store over the base: its Files read
// the extensions' folders, DataDir holds the archives unpacked, Version is
// sent in each call and Emit tells the UI.
func NewExtensions(b *base.Base, store stores) *Extensions {
	x := &Extensions{b: b, store: store, held: map[string]*held{}, calls: calls{dataDir: b.DataDir}}
	x.look = job.NewPeriodic(KindExtensions, firstLook, lookEvery, x.lookAll)
	x.find.lines, x.find.times = newLines("source.find", x.wantedFinders, x.runFinder), defaultFindTimes
	x.previews.lines, x.previews.times = newLines("file.preview", x.wantedPreviewers, x.runPreviewer), defaultPreviewTimes
	return x
}

// KindExtensions is the job of the handshakes, in the plan of the jobs.
const KindExtensions = job.KindExtensions

// Job is the handshakes at the start and every ten minutes, as a job of
// the runner; its stop closes the call log.
func (x *Extensions) Job() job.Job { return extensionsJob{x} }

type extensionsJob struct{ x *Extensions }

func (j extensionsJob) Kind() string { return j.x.look.Kind() }
func (j extensionsJob) Start() {
	j.x.look.Start()
	j.x.find.begin()
	j.x.previews.begin()
	j.x.startMarket()
}
func (j extensionsJob) Kick() { j.x.look.Kick() }

// Start also sets the daily check of the marketplace's updates when it is
// on. Stop ends the handshakes, waits for one under way, stops the daily
// check, ends the background
// lines, cancels the commands' runs, stops the tools the app started, writes the crash
// marker empty, and closes the log.
func (j extensionsJob) Stop() {
	j.x.look.Stop()
	j.x.stopMarket()
	j.x.find.life.Stop() // before the tools stop
	j.x.previews.life.Stop()
	j.x.runs.stopAll()
	j.x.dialogs.dropAll()
	j.x.closeEvents()
	if j.x.tools != nil {
		j.x.tools.StopAll()
	}
	j.x.calls.stop()
	if closer, ok := j.x.Log.(interface{ Close() error }); ok {
		if err := closer.Close(); err != nil {
			logger.Error("close the call log", "err", err)
		}
	}
}

// now is the time by the one clock of the extensions and their tools.
func (x *Extensions) now() time.Time { return time.Now() }

// heldOf is what is held of id, made when missing. Call it under mu.
func (x *Extensions) heldOf(id string) *held {
	h, ok := x.held[id]
	if !ok {
		h = &held{reach: api.ExtensionReachUnknown}
		x.held[id] = h
	}
	return h
}

// with runs f on what is held of id, under mu.
func (x *Extensions) with(id string, f func(h *held)) {
	x.mu.Lock()
	defer x.mu.Unlock()
	f(x.heldOf(id))
}

// AllOn says whether the switch for all extensions is on.
func (x *Extensions) AllOn(ctx context.Context) (bool, error) {
	return setting.ReadOr(ctx, x.store, KeyOn, true)
}

// changed tells the UI the extensions changed, with notice when there is
// one.
func (x *Extensions) changed(notice *api.ExtensionNotice) {
	x.ev.stale()
	x.kickLines()
	x.tell(notice)
}

// tell has the UI read the extensions again, with notice when there is one.
func (x *Extensions) tell(notice *api.ExtensionNotice) {
	x.revs.Send(x.b.Emit, api.EvExtensionsChanged, func(rev api.Rev) (any, bool) {
		return api.ExtensionsChanged{Rev: rev, Notice: notice}, true
	})
}
