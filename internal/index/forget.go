package index

import (
	"context"
	"path/filepath"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Files gone from a folder outside every library are forgotten, not kept
// as missing (ADR 0024): the library keeps the missing files of its own
// folders only. A browsed folder's rows are dropped with what was stored
// for them, and each file forgotten is told to Seen as SeenForgotten, so
// the file log records it. Nothing at or below a library folder is ever
// forgotten (review 2026-12-11): a library folder renamed, or on a drive
// briefly away, whose parent is browsed, keeps its rows, marked missing,
// and so does an excluded folder inside a library. So does a file that
// counts as NSFW, wherever it is (nsfw.go).

// forget drops the rows of the files gone from the folder at path, those
// marked missing before among them, and of every file below the
// subfolders gone, which are marked missing as in a library folder (the
// tree leaves them out; PruneVisited takes them later). The files at or
// below a library folder (roots) are only marked missing, never dropped.
// state is the folder's rows before the listing was written. It returns
// the changes seen, one per file forgotten.
func (s *Scanner) forget(ctx context.Context, path string, roots, dirs []c.Dir, state []c.ScanKnown, files []c.ScanEntry) ([]c.Seen, error) {
	ids, seen := forgettable(path, state, files)
	if len(dirs) == 0 && len(ids) == 0 {
		return nil, nil
	}
	if err := s.Store.MarkGone(ctx, dirIDs(dirs), ids); err != nil {
		return nil, err
	}
	below, err := s.missingBelow(ctx, dirs, roots)
	if err != nil {
		return nil, err
	}
	ids = append(ids, conv.Map(below, func(f c.File) c.FileID { return f.ID })...)
	kept, err := s.Store.NsfwOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	drop, told := dropped(ids, seen, kept)
	gone, err := s.Store.RemoveMissing(ctx, drop)
	if err != nil {
		return nil, err
	}
	return append(told, s.forgottenBelow(ctx, below, gone)...), nil
}

// dropped are the files to forget, with the changes seen of the folder's
// own, which are the first of ids: those that count as NSFW stay, marked
// missing, to be known again wherever they turn up (nsfw.go).
func dropped(ids []c.FileID, seen []c.Seen, kept map[c.FileID]c.FileNsfw) ([]c.FileID, []c.Seen) {
	if len(kept) == 0 {
		return ids, seen
	}
	var drop []c.FileID
	var told []c.Seen
	for i, id := range ids {
		if kept[id].Counts() {
			continue
		}
		drop = append(drop, id)
		if i < len(seen) {
			told = append(told, seen[i])
		}
	}
	return drop, told
}

// forgettable are the folder's rows the disk no longer has, but for those
// deleted by the app, which the purge takes: those gone now and those
// marked missing before. Each comes with its change seen.
func forgettable(path string, state []c.ScanKnown, files []c.ScanEntry) ([]c.FileID, []c.Seen) {
	onDisk := make(map[string]bool, len(files))
	for _, e := range files {
		onDisk[c.NameKey(e.Name)] = true
	}
	var ids []c.FileID
	var seen []c.Seen
	for _, k := range state {
		if !k.Deleted && !onDisk[c.NameKey(k.Name)] {
			ids = append(ids, k.ID)
			seen = append(seen, c.Seen{Op: c.SeenForgotten, Path: filepath.Join(path, k.Name)})
		}
	}
	return ids, seen
}

// missingBelow are the missing files below the folders, hidden ones and
// the app's own too, with their rows; those at or below a library folder
// (roots) are left out.
func (s *Scanner) missingBelow(ctx context.Context, dirs, roots []c.Dir) ([]c.File, error) {
	if len(dirs) == 0 {
		return nil, nil
	}
	q := c.Query{Dirs: dirIDs(dirs), Recursive: true, Missing: true, ShowHidden: true, AppFiles: true, NotUnder: dirIDs(roots)}
	ids, err := s.Store.QueryIDs(ctx, q)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return s.Store.Files(ctx, ids)
}

// underLibrary reports whether the folder at path is a library folder or
// lies below one, an excluded folder among them.
func underLibrary(path string, roots []c.Dir) bool {
	return slices.ContainsFunc(roots, func(r c.Dir) bool { return c.Within(path, r.Path) })
}

// forgottenBelow is the change seen of each file below a gone subfolder
// that was forgotten, at its path; one whose folder is not known is left
// out.
func (s *Scanner) forgottenBelow(ctx context.Context, below []c.File, gone []c.FileID) []c.Seen {
	dropped := make(map[c.FileID]bool, len(gone))
	for _, id := range gone {
		dropped[id] = true
	}
	paths := map[c.DirID]string{}
	var seen []c.Seen
	for _, f := range below {
		if !dropped[f.ID] {
			continue
		}
		dir, ok := paths[f.Dir]
		if !ok {
			if d, err := s.Store.Dir(ctx, f.Dir); err == nil {
				dir = d.Path
			}
			paths[f.Dir] = dir
		}
		if dir != "" {
			seen = append(seen, c.Seen{Op: c.SeenForgotten, Path: filepath.Join(dir, f.Name)})
		}
	}
	return seen
}
