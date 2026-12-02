package app

import (
	"context"
	"errors"
	"log"
	"path/filepath"
	"sync"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Import from a folder (board 54, ADR 0052): one at a time, held in
// folderImports. Plan starts the look on the core's background work; the
// owner answers the preview; Start hands the copy to the transfer engine,
// which tells the import of each file that lands (arrived) and of its end
// (finished).

// folderImports is the import from a folder that runs or ran last.
type folderImports struct {
	mu     sync.Mutex
	now    api.FolderImport
	cancel context.CancelFunc // the look's, while it runs
	plan   *importPlan        // the plan made last
	run    *folderRun         // the copy started last: its tags, kept for a retry
	step   c.StepID           // the step of undo the copy started last made; 0 before
	emit   Emit
	revs   sequence
	sent   throttle
}

// FolderImportService is api.FolderImportAPI.
type FolderImportService struct {
	core *Core
	mu   sync.Mutex // one Start, TagSkipped or SaveSkipped at a time
}

var _ api.FolderImportAPI = (*FolderImportService)(nil)

func NewFolderImportService(core *Core) *FolderImportService {
	return &FolderImportService{core: core}
}

func errImportBusy() error {
	return fail(api.APIBusy, api.ReasonImportBusy, "An import from a folder runs", nil)
}

// State is the import that runs or ran last.
func (s *FolderImportService) State() (api.FolderImport, error) {
	x := &s.core.folderImport
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.now, nil
}

// Stop ends the look, or the copy: what was copied stays.
func (s *FolderImportService) Stop() error {
	x := &s.core.folderImport
	x.mu.Lock()
	cancel, transfer := x.cancel, x.now.Transfer
	copying := x.now.Phase == api.FolderImportCopying
	x.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if copying && transfer != 0 {
		return transferError(s.core.Transfers.Cancel(transfer))
	}
	return nil
}

// Plan checks the options and starts the look.
func (s *FolderImportService) Plan(opts api.FolderImportOptions) error {
	k := s.core
	ctx := owner(c.ByImport)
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
		k.folderImport.ready(p)
		return nil
	}, opts, library)
}

// importPlaces checks From and Into (board 54, rule 2 and panel 13), and
// returns the library folder Into is in.
func (k *Core) importPlaces(ctx context.Context, opts api.FolderImportOptions) (string, error) {
	for _, p := range []string{opts.From, opts.Into} {
		if !filepath.IsAbs(p) {
			return "", errPathNotFull()
		}
		if e, err := k.Files.Stat(ctx, p); err != nil || (!e.Dir && !e.Link) {
			return "", diskError(p, errOr(err))
		}
	}
	library := k.libraryRootOf(ctx, opts.Into)
	if library == "" {
		return "", fail(api.APIInvalid, api.ReasonImportIntoOutside, "Into is not in a library folder", map[string]string{"path": opts.Into})
	}
	if c.Within(opts.From, opts.Into) || c.Within(opts.Into, opts.From) {
		return "", fail(api.APIInvalid, api.ReasonImportFromInto, "From is inside Into, or holds it", map[string]string{"path": opts.From})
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
func (k *Core) startLook(look func(ctx context.Context) error, opts api.FolderImportOptions, library string) error {
	x := &k.folderImport
	x.mu.Lock()
	if x.cancel != nil || x.now.Phase == api.FolderImportCopying {
		x.mu.Unlock()
		return errImportBusy()
	}
	ctx, cancel := context.WithCancel(c.Acting(context.Background(), c.ByImport, api.JobTransfer))
	x.cancel = cancel
	x.plan = nil
	x.now = api.FolderImport{
		ID: x.now.ID + 1, Phase: api.FolderImportLooking, From: opts.From, FromName: filepath.Base(opts.From),
		IntoName: filepath.Base(opts.Into), Library: library,
	}
	x.mu.Unlock()
	x.send(true)
	ok := k.life.Go(func(life context.Context) {
		stop := context.AfterFunc(life, cancel)
		defer stop()
		x.lookEnded(look(ctx), ctx.Err() != nil)
	})
	if !ok {
		x.lookEnded(errors.New("the app is stopping"), true)
	}
	return nil
}

// lookEnded records how a look ended; a plan made says so itself.
func (x *folderImports) lookEnded(err error, stopped bool) {
	x.mu.Lock()
	x.cancel = nil
	switch {
	case stopped:
		x.now.Phase = api.FolderImportStopped
	case err != nil:
		log.Printf("import from a folder: %v", err)
		x.now.Phase, x.now.Failure = api.FolderImportFailed, api.AsAPIError(err)
	}
	x.mu.Unlock()
	x.send(true)
}

// ready keeps the plan made and says so.
func (x *folderImports) ready(p *importPlan) {
	x.mu.Lock()
	x.plan = p
	plan := p.FolderImportPlan
	x.now.Phase, x.now.Plan = api.FolderImportReady, &plan
	x.mu.Unlock()
	x.send(true)
}

// set changes the state and says so, at most every exchangeEvery unless
// now.
func (x *folderImports) set(now bool, change func(f *api.FolderImport)) {
	x.mu.Lock()
	change(&x.now)
	x.mu.Unlock()
	x.send(now)
}

// send sends folderimport.progress.
func (x *folderImports) send(now bool) {
	if x.emit == nil || !x.sent.due(now) {
		return
	}
	x.revs.send(x.emit, api.EvFolderImport, func(rev api.Rev) (any, bool) {
		x.mu.Lock()
		defer x.mu.Unlock()
		f := x.now
		f.Rev = rev
		return f, true
	})
}
