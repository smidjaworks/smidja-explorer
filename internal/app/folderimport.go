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
	state runState[api.FolderImport, *api.FolderImport] // folderimport.progress; its run is the look

	mu   sync.Mutex  // of plan, run and step
	plan *importPlan // the plan made last
	run  *folderRun  // the copy started last: its tags, kept for a retry
	step c.StepID    // the step of undo the copy started last made; 0 before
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
	return s.core.folderImport.state.Snapshot(), nil
}

// Stop ends the look, or the copy: what was copied stays.
func (s *FolderImportService) Stop() error {
	x := &s.core.folderImport
	x.state.Run.Stop()
	now := x.state.Get()
	transfer, copying := now.Transfer, now.Phase == api.FolderImportCopying
	if copying && transfer != 0 {
		return transferError(s.core.Transfers.Cancel(transfer))
	}
	return nil
}

// Plan checks the options and starts the look; it waits for a Start
// under way, so a look never replaces a plan being started.
func (s *FolderImportService) Plan(opts api.FolderImportOptions) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.core
	ctx := s.core.Owner(c.ByImport)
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
		return "", fail(api.APIInvalid, api.ReasonImportIntoOutside, "Into is not in a library folder", map[string]string{api.ValuePath: opts.Into})
	}
	if c.Within(opts.From, opts.Into) || c.Within(opts.Into, opts.From) {
		return "", fail(api.APIInvalid, api.ReasonImportFromInto, "From is inside Into, or holds it", map[string]string{api.ValuePath: opts.From})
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
	if x.state.Get().Phase == api.FolderImportCopying {
		return errImportBusy()
	}
	started := x.state.Start(k.Run.Acting(context.Background(), c.ByImport, api.JobTransfer), &k.Life, runStart[api.FolderImport]{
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
			log.Printf("import from a folder: %v", err)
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

// set changes the state and says so, at most every exchanges.Every unless
// now.
func (x *folderImports) set(now bool, change func(f *api.FolderImport)) { x.state.Change(now, change) }
