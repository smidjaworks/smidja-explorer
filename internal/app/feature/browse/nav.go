package browse

import (
	"context"
	"path/filepath"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// NavService is api.NavAPI: the folder tree and the address bar.
type NavService struct{ core *Browser }

var _ api.NavAPI = (*NavService)(nil)

func NewNavService(core *Browser) *NavService { return &NavService{core} }

// Roots lists the library folders, the standard folders and the drives.
func (s *NavService) Roots() (api.Roots, error) {
	ctx := s.core.Browse()
	roots := api.Roots{Library: []api.DirNode{}, Known: []api.DirNode{}, Drives: []api.DirNode{}}
	marked, err := s.core.ShownLibraryDirs(ctx)
	if err != nil {
		return roots, apierr.Store(err, apierr.FolderUnknown())
	}
	if roots.Library, err = s.core.libraryRoots(ctx, marked); err != nil {
		return roots, apierr.Store(err, apierr.FolderUnknown())
	}
	places, err := s.core.Plat.Places()
	if err != nil {
		return roots, apierr.WithDetail(api.APIInternal, api.ReasonDrivesFailed, "Could not list the drives", err)
	}
	for _, p := range places {
		d, err := s.core.Lib.EnsureDir(ctx, p.Path)
		if err != nil || s.core.HidesDir(d) {
			continue
		}
		n, err := s.core.dirNode(ctx, d) // one place at a time: each may be a drive of its own
		if err != nil {
			return roots, apierr.Store(err, apierr.FolderUnknown())
		}
		n.Name = p.Name
		if p.Kind == "drive" {
			roots.Drives = append(roots.Drives, n)
		} else {
			roots.Known = append(roots.Known, n)
		}
	}
	return roots, nil
}

func (s *NavService) Children(ctx context.Context, dir int64) ([]api.DirNode, error) {
	ctx = s.core.Browsing(ctx)
	d, err := s.core.Dir(ctx, dir)
	if err != nil {
		return nil, err
	}
	if _, err := s.core.Scan.ScanDir(ctx, d.Path); err != nil {
		if kids, away, err := s.core.awayChildren(ctx, d); away {
			return kids, err
		}
		return nil, apierr.Disk(d.Path, err)
	}
	return s.core.childDirs(ctx, d.ID)
}

// Open is the one call that takes a path typed by the user.
func (s *NavService) Open(ctx context.Context, path string) (api.Location, error) {
	ctx = s.core.Browsing(ctx)
	if !filepath.IsAbs(path) {
		return api.Location{}, apierr.PathNotFull()
	}
	return s.open(ctx, c.CleanDirPath(path))
}

func (s *NavService) OpenDir(ctx context.Context, dir int64) (api.Location, error) {
	ctx = s.core.Browsing(ctx)
	d, err := s.core.Dir(ctx, dir)
	if err != nil {
		return api.Location{}, err
	}
	return s.openRow(ctx, d)
}

// openRow opens a folder that has a row: from the row when the library
// keeps it current and it can be reached, else from a listing of the disk.
func (s *NavService) openRow(ctx context.Context, d c.Dir) (api.Location, error) {
	if keptCurrent(d) && base.Reach(ctx, s.core.Files, d.Path) == "" {
		return s.openStored(ctx, d)
	}
	return s.list(ctx, d.Path)
}

// keptCurrent says a folder's rows are kept in step with the disk while the
// app runs: a library folder listed before, which the library's watch
// follows. Such a folder opens from its rows; reading 12,000 entries again
// would cost several times the 100 ms an opening may take.
func keptCurrent(d c.Dir) bool {
	return d.Library && d.Excluded == "" && !d.Missing && !d.ListedAt.IsZero()
}

// checkAfter is how old a folder's last listing is before opening it lists
// it again as a check. The screen reads a folder again when it changed,
// which opens it again: a listing that new needs no check, which also ends
// that round.
const checkAfter = time.Minute

// openStored opens a folder from its stored rows. It only reads: the visit
// is written in the background, where it may wait for a listing's write
// without holding up the screen. When the folder's last listing is older
// than checkAfter, it is listed again there too and said changed, so the
// screen reads it again; the screen keeps its place.
func (s *NavService) openStored(ctx context.Context, d c.Dir) (api.Location, error) {
	s.core.Open.Follow(d)
	asked := ctx
	s.core.Life.Go(func(ctx context.Context) {
		ctx = base.SameActor(ctx, asked)
		if err := s.core.Lib.VisitDir(ctx, d.ID, false); err != nil && ctx.Err() == nil {
			logger.Error("record the visit", "path", d.Path, "err", err)
		}
		if time.Since(d.ListedAt) > checkAfter {
			s.check(ctx, d)
		}
	})
	return s.locate(ctx, d)
}

// check lists a folder opened from its rows again and says it changed.
func (s *NavService) check(ctx context.Context, d c.Dir) {
	if _, err := s.core.Scan.ScanDir(ctx, d.Path); err != nil {
		if ctx.Err() == nil {
			logger.Error("list the folder again after opening it", "path", d.Path, "err", err)
		}
		return
	}
	s.core.Scans.Changed([]c.DirID{d.ID}, false)
}

// open opens a folder by its path. A library folder already listed opens
// from its rows, as by its ID: opening a picture's folder from the Queue
// must not wait behind the work's writes for a listing of its own.
func (s *NavService) open(ctx context.Context, path string) (api.Location, error) {
	if d, err := s.core.Lib.DirByPath(ctx, path); err == nil {
		if err := s.core.ShownDir(ctx, d); err != nil {
			return api.Location{}, err
		}
		return s.openRow(ctx, d)
	}
	return s.list(ctx, path)
}

// list opens a folder from a listing of the disk, written to the store first.
func (s *NavService) list(ctx context.Context, path string) (api.Location, error) {
	d, err := s.core.Scan.ScanDir(ctx, path)
	if err != nil {
		if loc, away, err := s.core.awayLocation(ctx, path); away {
			return loc, err
		}
		return api.Location{}, apierr.Disk(path, err)
	}
	if err := s.core.ShownDir(ctx, d); err != nil {
		return api.Location{}, err // a folder never listed, below a marked one
	}
	if err := s.core.Lib.VisitDir(ctx, d.ID, false); err != nil {
		logger.Warn("record the visit", "path", path, "err", err) // the folder opens all the same
	}
	s.core.Open.Follow(d)
	return s.locate(ctx, d)
}

func (s *NavService) Stored(ctx context.Context, dir int64) (api.Location, error) {
	ctx = s.core.Browsing(ctx)
	d, err := s.core.Dir(ctx, dir)
	if err != nil {
		return api.Location{}, err
	}
	return s.locate(ctx, d)
}

// locate is a folder as the UI shows it, from its stored rows.
func (s *NavService) locate(ctx context.Context, d c.Dir) (api.Location, error) {
	kids, err := s.core.folderTiles(ctx, d.ID)
	if err != nil {
		return api.Location{}, err
	}
	node, err := s.core.dirNode(ctx, d) // on its own: the folder may be a drive of its own
	if err != nil {
		return api.Location{}, apierr.Store(err, apierr.FolderUnknown())
	}
	crumbs, err := s.core.dirNodes(ctx, s.core.ancestors(ctx, d))
	if err != nil {
		return api.Location{}, apierr.Store(err, apierr.FolderUnknown())
	}
	return api.Location{
		Dir:    node,
		Dirs:   kids,
		Crumbs: crumbs,
		Order:  OrderOut(d.Order),
		Shows:  d.Shows,
		MayAdd: s.core.mayAdd(ctx, d, node),
	}, nil
}

// SetOrder stores the order the owner picked in a folder (ADR 0035).
func (s *NavService) SetOrder(dir int64, order []api.SortBy) error {
	return apierr.Store(s.core.Lib.SetDirOrder(context.Background(), c.DirID(dir), OrderIn(order)), apierr.FolderUnknown())
}

// SetShows stores the kind filter picked in a folder (ADR 0020).
func (s *NavService) SetShows(dir int64, shows string) error {
	return apierr.Store(s.core.Lib.SetDirShows(context.Background(), c.DirID(dir), shows), apierr.FolderUnknown())
}

// Reveal shows a folder in the file manager.
func (s *NavService) Reveal(dir int64) error {
	d, err := s.core.Dir(context.Background(), dir)
	if err != nil {
		return err
	}
	if err := s.core.Files.Reveal(s.core.Owner(c.ByOpen), d.Path); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the folder", err)
	}
	return nil
}

// OrderIn is an order from the UI, with what an order may not hold left out.
func OrderIn(in []api.SortBy) []c.SortBy {
	return c.CleanOrder(conv.Map(in, func(b api.SortBy) c.SortBy {
		return c.SortBy{Key: c.SortKey(b.Key), Ascending: b.Ascending}
	}))
}

// OrderOut is an order for the UI; never nil, so it arrives as a list.
func OrderOut(in []c.SortBy) []api.SortBy {
	out := conv.Map(in, func(b c.SortBy) api.SortBy { return api.SortBy{Key: string(b.Key), Ascending: b.Ascending} })
	if out == nil {
		return []api.SortBy{}
	}
	return out
}
