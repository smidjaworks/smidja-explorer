package app

import (
	"context"
	"path/filepath"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Library folders that cannot be reached: a drive that is not connected, or
// a folder gone from a drive that is (board 8). Their rows stay and no walk
// touches them (index.ErrRootUnreadable); the tree and the grid show what is
// stored, greyed out. Also here, the other states of the open folder:
// whether it may be added to the library from the grid's banner (board 2),
// and how far its first listing is.

// UseListing sends listing.progress while a long listing of one folder is
// written, so the grid can count while the folder is first read (board 8).
func (k *Core) UseListing(emit Emit) {
	var revs sequence
	k.Scan.Listed = func(path string, files int) {
		revs.send(emit, api.EvListingProgress, func(rev api.Rev) (any, bool) {
			st := api.ListingStatus{Rev: rev, Path: path, Files: files}
			if d, err := k.Lib.EnsureDir(context.Background(), path); err == nil {
				st.Dir = int64(d.ID) // its row is there: the listing writes into it
			}
			return st, true
		})
	}
}

// reach says why a folder cannot be reached, an api.Unreachable constant;
// empty when it can.
func reach(ctx context.Context, files c.Files, path string) string {
	if _, err := files.Stat(ctx, path); err == nil {
		return ""
	}
	if _, err := files.Stat(ctx, filepath.VolumeName(path)+string(filepath.Separator)); err != nil {
		return api.UnreachableDrive
	}
	return api.UnreachableFolder
}

// awayRoot says why the library folder that holds path cannot be reached;
// empty when path is in none, or its library folder can be reached.
func (k *Core) awayRoot(ctx context.Context, path string) string {
	return awayIn(ctx, k.Lib, k.Files, path)
}

// awayIn is awayRoot over a store.
func awayIn(ctx context.Context, lib c.FileLookup, files c.Files, path string) string {
	marked, err := lib.LibraryDirs(ctx)
	if err != nil {
		return ""
	}
	for _, m := range marked {
		if c.Within(path, m.Path) {
			return reach(ctx, files, m.Path)
		}
	}
	return ""
}

// marked returns nodes with why each cannot be reached.
func marked(nodes []api.DirNode, why string) []api.DirNode {
	for i := range nodes {
		nodes[i].Unreachable = why
	}
	return nodes
}

// awayChildren are the stored subfolders of a folder in a library folder
// that cannot be reached; ok is false for any other folder.
func (k *Core) awayChildren(ctx context.Context, d c.Dir) (nodes []api.DirNode, ok bool, err error) {
	why := k.awayRoot(ctx, d.Path)
	if why == "" {
		return nil, false, nil
	}
	kids, err := k.childDirs(ctx, d.ID)
	return marked(kids, why), true, err
}

// awayLocation is a folder in a library folder that cannot be reached, as
// stored; ok is false for any other folder.
func (k *Core) awayLocation(ctx context.Context, path string) (loc api.Location, ok bool, err error) {
	why := k.awayRoot(ctx, path)
	if why == "" {
		return api.Location{}, false, nil
	}
	d, err := k.Lib.DirByPath(ctx, path) // as stored: its missing mark stays, and no row is made
	if err != nil {
		return api.Location{}, true, storeError(err, errFolderUnknown())
	}
	kids, _, err := k.awayChildren(ctx, d)
	if err != nil {
		return api.Location{}, true, storeError(err, errFolderUnknown())
	}
	node, err := k.dirNode(ctx, d)
	if err != nil {
		return api.Location{}, true, storeError(err, errFolderUnknown())
	}
	crumbs, err := k.dirNodes(ctx, k.ancestors(ctx, d))
	if err != nil {
		return api.Location{}, true, storeError(err, errFolderUnknown())
	}
	return api.Location{
		Dir:    marked([]api.DirNode{node}, why)[0],
		Dirs:   kids,
		Crumbs: crumbs,
		Order:  orderOut(d.Order),
		Shows:  d.Shows,
	}, true, nil
}

// libraryRoots are the nodes of the library folders, each marked when it
// cannot be reached.
func (k *Core) libraryRoots(ctx context.Context, dirs []c.Dir) ([]api.DirNode, error) {
	nodes, err := k.dirNodes(ctx, dirs)
	for i := range nodes {
		nodes[i].Unreachable = reach(ctx, k.Files, nodes[i].Path)
	}
	return nodes, err
}

// mayAdd reports whether a folder may be added to the library from the
// banner: outside every library folder, on a fixed drive, clear of the data
// folder (ADR 0025).
func (k *Core) mayAdd(ctx context.Context, d c.Dir, node api.DirNode) bool {
	if d.Library || !node.CanBeLibrary {
		return false
	}
	if k.DataDir != "" && (c.Within(d.Path, k.DataDir) || c.Within(k.DataDir, d.Path)) {
		return false
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return false
	}
	return !slices.ContainsFunc(marked, func(m c.Dir) bool { return c.Within(d.Path, m.Path) })
}
