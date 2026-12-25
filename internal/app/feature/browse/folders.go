package browse

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// FilePath is where a file the UI names is on disk; one hidden now is
// refused as File refuses it.
func (k *Browser) FilePath(ctx context.Context, id int64) (string, error) {
	if k.HidesNsfw() {
		if _, err := k.File(ctx, c.FileID(id)); err != nil {
			return "", err
		}
	}
	path, err := k.Lib.Path(ctx, c.FileID(id))
	return path, apierr.Store(err, apierr.FileUnknown())
}

// dirNode is one folder as the UI gets it.
func (k *Browser) dirNode(ctx context.Context, d c.Dir) (api.DirNode, error) {
	nodes, err := k.dirNodes(ctx, []c.Dir{d})
	if err != nil {
		return api.DirNode{}, err
	}
	return nodes[0], nil
}

// listedIDs are the IDs of the folders listed at least once.
func listedIDs(dirs []c.Dir) []c.DirID {
	listed := []c.DirID{}
	for _, d := range dirs {
		if !d.ListedAt.IsZero() {
			listed = append(listed, d.ID)
		}
	}
	return listed
}

// dirNodes are folders as the UI gets them. Which of them have subfolders
// is one read for all of them, and the kind of drive is asked once per
// drive.
func (k *Browser) dirNodes(ctx context.Context, dirs []c.Dir) ([]api.DirNode, error) {
	listed := listedIDs(dirs)
	kids, err := k.Lib.HasChildren(ctx, listed, k.ShowsHidden(), k.Nsfw())
	if err != nil {
		return nil, err
	}
	fixed, by := map[string]bool{}, k.nsfwFolders(ctx, dirs)
	return conv.Map(dirs, func(d c.Dir) api.DirNode {
			return api.DirNode{
				ID:           int64(d.ID),
				Parent:       int64(d.Parent),
				Name:         d.Name,
				Path:         d.Path,
				Library:      d.Library,
				Excluded:     d.Excluded != "",
				Denied:       d.Denied,
				ModifiedMs:   base.Ms(d.ModifiedAt),
				CanBeLibrary: k.onFixedDrive(fixed, d.Path),
				HasChildren:  d.ListedAt.IsZero() || kids[d.ID],
				Nsfw:         d.Nsfw,
				NsfwBy:       by[d.NsfwBy],
			}
		}),

		nil
}

// nsfwFolders are the marked folders the folders are NSFW by, by ID, each
// read once.
func (k *Browser) nsfwFolders(ctx context.Context, dirs []c.Dir) map[c.DirID]*api.NsfwFolder {
	out := map[c.DirID]*api.NsfwFolder{}
	for _, d := range dirs {
		if _, read := out[d.NsfwBy]; !read {
			out[d.NsfwBy] = k.NsfwFolder(ctx, d.NsfwBy)
		}
	}
	return out
}

// onFixedDrive says whether path is on a fixed drive, asking the platform
// once per drive; seen keeps the answers of one batch.
func (k *Browser) onFixedDrive(seen map[string]bool, path string) bool {
	vol := filepath.VolumeName(path)
	if vol == "" {
		vol = path // no drive in the path: asked for each
	}
	fixed, ok := seen[vol]
	if !ok {
		kind, err := k.Plat.DriveKind(path)
		fixed = err == nil && kind == "fixed"
		seen[vol] = fixed
	}
	return fixed
}

// shown reports whether the UI shows a folder: it is on disk, and it is not
// hidden nor marked NSFW unless the settings show such files.
func (k *Browser) shown(d c.Dir) bool {
	return !d.Missing && (!d.Hidden || k.ShowsHidden()) && !k.HidesDir(d)
}

// childDirs returns the subfolders the UI shows: those on disk, without the
// hidden ones unless the settings show them, nor those marked NSFW.
func (k *Browser) childDirs(ctx context.Context, parent c.DirID) ([]api.DirNode, error) {
	kids, err := k.ShownChildren(ctx, parent)
	if err != nil {
		return nil, err
	}
	return k.dirNodes(ctx, kids)
}

// ShownChildren are the subfolders the UI shows, as the store has them.
func (k *Browser) ShownChildren(ctx context.Context, parent c.DirID) ([]c.Dir, error) {
	kids, err := k.Lib.ChildDirs(ctx, parent)
	if err != nil {
		return nil, err
	}
	shown := kids[:0:0]
	for _, d := range kids {
		if k.shown(d) {
			shown = append(shown, d)
		}
	}
	return shown, nil
}

// folderTiles are the subfolders as tiles: each with the number of files
// directly in it, counted in one read for all of them. A folder never
// listed has no count, since the store does not know what it holds.
func (k *Browser) folderTiles(ctx context.Context, parent c.DirID) ([]api.DirNode, error) {
	kids, err := k.ShownChildren(ctx, parent)
	if err != nil {
		return nil, err
	}
	listed := listedIDs(kids)
	counts, err := k.Lib.FileCounts(ctx, listed, k.ShowsHidden(), k.FoldGroups.Load(), k.Nsfw())
	if err != nil {
		return nil, err
	}
	nodes, err := k.dirNodes(ctx, kids)
	if err != nil {
		return nil, err
	}
	for i, d := range kids {
		nodes[i].Counted = !d.ListedAt.IsZero()
		nodes[i].Files = counts[d.ID]
	}
	return nodes, nil
}

// Paths returns the full Paths of folders, then of files, in the order
// given. An ID the library does not know, or that is hidden now, is left out. The folder of a file
// is looked up once per folder, so a whole folder of files costs two reads.
func (k *Browser) Paths(ctx context.Context, files []c.FileID, dirs []c.DirID) ([]string, error) {
	out := make([]string, 0, len(files)+len(dirs))
	known := map[c.DirID]string{}
	dirPath := func(id c.DirID) (string, bool) {
		if p, ok := known[id]; ok {
			return p, p != ""
		}
		d, err := k.Lib.Dir(ctx, id)
		if err != nil || k.HidesDir(d) {
			known[id] = ""
			return "", false
		}
		known[id] = d.Path
		return d.Path, true
	}
	for _, id := range dirs {
		if p, ok := dirPath(id); ok {
			out = append(out, p)
		}
	}
	files, err := k.ShownFiles(ctx, files)
	if err != nil {
		return nil, err
	}
	rows, err := k.Lib.Files(ctx, files)
	if err != nil {
		return nil, err
	}
	for _, f := range rows {
		if p, ok := dirPath(f.Dir); ok {
			out = append(out, filepath.Join(p, f.Name))
		}
	}
	return out, nil
}

// ancestors returns the folders from the drive root down to d, d included.
// A parent that is no longer known ends the chain early.
func (k *Browser) ancestors(ctx context.Context, d c.Dir) []c.Dir {
	chain := []c.Dir{d}
	for at := d; at.Parent != 0; {
		up, err := k.Lib.Dir(ctx, at.Parent)
		if err != nil {
			break
		}
		chain = append([]c.Dir{up}, chain...)
		at = up
	}
	return chain
}
