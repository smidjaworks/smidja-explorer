package app

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// NavService is api.NavAPI: the folder tree and the address bar.
type NavService struct{ core *Core }

var _ api.NavAPI = (*NavService)(nil)

func NewNavService(core *Core) *NavService { return &NavService{core} }

// Roots lists the standard folders and the drives. The library folders
// arrive with settings.
func (s *NavService) Roots() (api.Roots, error) {
	ctx := context.Background()
	roots := api.Roots{Library: []api.DirNode{}, Known: []api.DirNode{}, Drives: []api.DirNode{}}
	places, err := s.core.Plat.Places()
	if err != nil {
		return roots, fail(api.APIInternal, "Could not list the drives: "+err.Error())
	}
	for _, p := range places {
		d, err := s.core.Lib.EnsureDir(ctx, p.Path)
		if err != nil {
			continue
		}
		n := s.core.dirNode(ctx, d)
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
	d, err := s.core.Lib.Dir(ctx, c.DirID(dir))
	if err != nil {
		return nil, fail(api.APINotFound, "This folder is no longer known")
	}
	if _, err := s.core.Scan.ScanDir(ctx, d.Path); err != nil {
		return nil, diskError(d.Path, err)
	}
	kids, err := s.core.Lib.ChildDirs(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	return s.core.dirNodes(ctx, kids), nil
}

// Open is the one call that takes a path typed by the user.
func (s *NavService) Open(ctx context.Context, path string) (api.Location, error) {
	if !filepath.IsAbs(path) {
		return api.Location{}, fail(api.APIInvalid, "Type a full path, such as C:\\Pictures")
	}
	return s.open(ctx, filepath.Clean(path))
}

func (s *NavService) OpenDir(ctx context.Context, dir int64) (api.Location, error) {
	d, err := s.core.Lib.Dir(ctx, c.DirID(dir))
	if err != nil {
		return api.Location{}, fail(api.APINotFound, "This folder is no longer known")
	}
	return s.open(ctx, d.Path)
}

func (s *NavService) open(ctx context.Context, path string) (api.Location, error) {
	d, err := s.core.Scan.ScanDir(ctx, path)
	if err != nil {
		return api.Location{}, diskError(path, err)
	}
	kids, err := s.core.Lib.ChildDirs(ctx, d.ID)
	if err != nil {
		return api.Location{}, err
	}
	loc := api.Location{Dir: s.core.dirNode(ctx, d), Dirs: s.core.dirNodes(ctx, kids), Crumbs: []api.DirNode{}}
	for at := d; ; {
		loc.Crumbs = append([]api.DirNode{s.core.dirNode(ctx, at)}, loc.Crumbs...)
		if at.Parent == 0 {
			break
		}
		if at, err = s.core.Lib.Dir(ctx, at.Parent); err != nil {
			break
		}
	}
	return loc, nil
}

// SetLibrary refuses a folder that is not on a fixed local drive (ADR 0025).
func (s *NavService) SetLibrary(dir int64, on bool) error {
	ctx := context.Background()
	d, err := s.core.Lib.Dir(ctx, c.DirID(dir))
	if err != nil {
		return fail(api.APINotFound, "This folder is no longer known")
	}
	if on {
		kind, err := s.core.Plat.DriveKind(d.Path)
		if err != nil || kind != "fixed" {
			return fail(api.APIInvalid, "Library folders must be on a drive inside this computer")
		}
	}
	return s.core.Lib.SetLibrary(ctx, d.ID, on)
}

// StopWalk has nothing to stop yet: the walk behind an expanded view is not built.
func (s *NavService) StopWalk(int64) error { return nil }
