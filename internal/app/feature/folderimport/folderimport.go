package folderimport

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"

	c "reflib/internal/contracts"
)

// Import from a folder (board 54, ADR 0052): one at a time, held in
// folderImports. Plan starts the look on the core's background work; the
// owner answers the preview; Start hands the copy to the transfer engine,
// which tells the import of each file that lands (Arrived) and of its end
// (Finished).

// importEvery is how often the import's progress is sent at most, as the
// export's is.
const importEvery = 250 * time.Millisecond

// Importing is the import from a folder and the look through a folder
// before a copy from its subfolders (boards 54 and 55). The zero value is
// not usable; NewImporting makes it.
type Importing struct {
	*base.Base
	// Lookup reads the vocabulary a typed name is looked up in (the
	// tags'); the assembly sets it.
	Lookup func(ctx context.Context) (Vocab, error)
	// NewTag checks a new tag of the kind and the name typed (the tags'):
	// the tag to put, or why it cannot be made.
	NewTag func(kind, name string) (c.Tag, error)
	// VocabularyChanged tells the vocabulary's readers of a tag made, and
	// turns a store's error into the UI's (the tags').
	VocabularyChanged func(err error, tag c.TagID, keys ...string) error
	// WorkHeld says the background work is held, the backlog's hold but
	// while it rescues (the exchanges'); nil is never held.
	WorkHeld func() bool
	// WaitLibrary waits until the library folder dir at path is walked
	// and its files' MD5s read, waiting at each turn and showing how far
	// (the exchanges').
	WaitLibrary func(ctx context.Context, dir c.DirID, path string, turn func(context.Context) bool, show func(c.HashCount)) error
	// ListUnwritten is the error of a list the owner saved that could not
	// be written (the exchanges').
	ListUnwritten func(path string, err error) error
	// HashFile reads a file's MD5 through files (the thumbnails' hasher).
	HashFile func(ctx context.Context, files c.Files, path string, size int64, held func() bool, turn func(context.Context) bool) (string, error)
	// Cancel stops a copy of the transfer engine, its error as the UI
	// gets it (the browse's).
	Cancel func(id int64) error
	// LabelLater labels the batches the files make, once they are made
	// (the origins'); nil labels none.
	LabelLater func(ids []c.FileID, label string)

	imports folderImports
	look    looks
}

// NewImporting makes the import from a folder over b.
func NewImporting(b *base.Base) *Importing {
	k := &Importing{Base: b}
	k.imports.state.Shown = k.shownImport
	return k
}

// UseEmit sends the import's progress and the look's through emit.
func (k *Importing) UseEmit(emit event.Emit) {
	k.look.emit = emit
	k.imports.state.Use(api.EvFolderImport, emit, importEvery)
}

// folderImports is the import from a folder that runs or ran last.
type folderImports struct {
	state job.RunState[api.FolderImport, *api.FolderImport] // folderimport.progress; its run is the look

	mu   sync.Mutex  // of plan, run and step
	plan *importPlan // the plan made last
	run  *folderRun  // the copy started last: the one shown
	step c.StepID    // the step of undo the copy started last made; 0 before
}

// shows says whether run is the copy started last: a retry of an import
// before it goes on by its own tags, and changes nothing of what is shown.
func (x *folderImports) shows(run *folderRun) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.run == run
}

// FolderImportService is api.FolderImportAPI.
type FolderImportService struct {
	f  *Importing
	mu sync.Mutex // one Start, TagSkipped or SaveSkipped at a time
}

var _ api.FolderImportAPI = (*FolderImportService)(nil)

func NewFolderImportService(f *Importing) *FolderImportService {
	return &FolderImportService{f: f}
}

func errImportBusy() error {
	return apierr.New(api.APIBusy, api.ReasonImportBusy, "An import from a folder runs", nil)
}

// State is the import that runs or ran last.
func (s *FolderImportService) State() (api.FolderImport, error) {
	return s.f.imports.state.Snapshot(), nil
}

// Stop ends the look, or the copy: what was copied stays.
func (s *FolderImportService) Stop() error {
	x := &s.f.imports
	x.state.Run.Stop()
	now := x.state.Get()
	transfer, copying := now.Transfer, now.Phase == api.FolderImportCopying
	if copying && transfer != 0 {
		return s.f.Cancel(transfer)
	}
	return nil
}

// Plan checks the options and starts the look; it waits for a Start
// under way, so a look never replaces a plan being started.
func (s *FolderImportService) Plan(opts api.FolderImportOptions) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.f
	ctx := k.Owner(c.ByImport)
	opts.From, opts.Into = c.CleanDirPath(opts.From), c.CleanDirPath(opts.Into)
	library, err := k.importPlaces(ctx, opts)
	if err != nil {
		return err
	}
	k.rememberKinds(ctx, opts)
	return k.startLook(func(ctx context.Context) error {
		p, err := k.planImport(ctx, opts, library)
		if err != nil {
			return err
		}
		k.imports.ready(p)
		return nil
	}, opts, library)
}

// importPlaces checks From and Into (board 54, rule 2 and panel 13), and
// returns the library folder Into is in.
func (k *Importing) importPlaces(ctx context.Context, opts api.FolderImportOptions) (string, error) {
	for _, p := range []string{opts.From, opts.Into} {
		if !filepath.IsAbs(p) {
			return "", apierr.PathNotFull()
		}
		if e, err := k.Files.Stat(ctx, p); err != nil || (!e.Dir && !e.Link) {
			return "", apierr.Disk(p, errOr(err))
		}
	}
	library := k.LibraryRootOf(ctx, opts.Into)
	if library == "" {
		return "", apierr.New(api.APIInvalid, api.ReasonImportIntoOutside, "Into is not in a library folder", map[string]string{api.ValuePath: opts.Into})
	}
	if c.Within(opts.From, opts.Into) || c.Within(opts.Into, opts.From) {
		return "", apierr.New(api.APIInvalid, api.ReasonImportFromInto, "From is inside Into, or holds it", map[string]string{api.ValuePath: opts.From})
	}
	return library, nil
}

// errOr is err, or a folder not there for a path that is a file.
func errOr(err error) error {
	if err != nil {
		return err
	}
	return errNotAFolder
}

var errNotAFolder = errors.New("not a folder")

// startLook runs the look on the core's background work, unless an
// import runs.
func (k *Importing) startLook(look func(ctx context.Context) error, opts api.FolderImportOptions, library string) error {
	x := &k.imports
	if x.state.Get().Phase == api.FolderImportCopying {
		return errImportBusy()
	}
	started := x.state.Start(k.Run.Acting(context.Background(), c.ByImport, api.JobTransfer), &k.Life, job.RunStart[api.FolderImport]{
		Reset: func(now *api.FolderImport) {
			*now = api.FolderImport{
				ID: now.ID + 1, Phase: api.FolderImportLooking, From: opts.From, FromName: filepath.Base(opts.From),
				IntoName: filepath.Base(opts.Into), Library: library,
			}
		},
		Begun: func(api.FolderImport) { x.forgetPlan() },
		Work:  look,
		Ended: x.lookEnded,
	})
	if !started {
		return errImportBusy()
	}
	return nil
}

// forgetPlan drops the plan made last: a new look makes another.
func (x *folderImports) forgetPlan() {
	x.mu.Lock()
	x.plan = nil
	x.mu.Unlock()
}

// lookEnded records how a look ended; a plan made says so itself. Only a
// look under way changes: a copy started meanwhile keeps its phase.
func (x *folderImports) lookEnded(err error, stopped bool) {
	x.state.Change(true, func(now *api.FolderImport) {
		if !looking(now.Phase) {
			return
		}
		switch {
		case stopped:
			now.Phase = api.FolderImportStopped
		case err != nil:
			logger.Error("import from a folder", "err", err)
			now.Phase, now.Failure = api.FolderImportFailed, api.AsAPIError(err)
		}
	})
	x.state.Run.End()
}

// ready keeps the plan made and says so, while its look is the one under
// way.
func (x *folderImports) ready(p *importPlan) {
	plan := p.FolderImportPlan
	x.mu.Lock() // held across the change, so Start never sees Ready without the plan
	defer x.mu.Unlock()
	x.state.Change(true, func(now *api.FolderImport) {
		if looking(now.Phase) {
			now.Phase, now.Plan = api.FolderImportReady, &plan
			x.plan = p
		}
	})
}

// looking says whether phase is a look's: reading From, or waiting for
// the library folder's MD5s.
func looking(phase string) bool {
	return phase == api.FolderImportLooking || phase == api.FolderImportWaiting
}

// set changes the state and says so, at most every importEvery unless
// now.
func (x *folderImports) set(now bool, change func(f *api.FolderImport)) { x.state.Change(now, change) }
