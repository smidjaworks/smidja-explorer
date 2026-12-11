package index

import (
	"context"
	"path/filepath"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Files gone from a folder outside every library are forgotten, not kept
// as missing (ADR 0024): the library keeps the missing files of its own
// folders only. A browsed folder's rows are dropped with what was stored
// for them, and each file forgotten is told to Seen as SeenForgotten, so
// the file log records it.

// forget drops the rows of the files gone from the folder at path, those
// marked missing before among them, and of every file below the
// subfolders gone, which are marked missing as in a library folder (the
// tree leaves them out; PruneVisited takes them later). state is the
// folder's rows before the listing was written. It returns the changes
// seen, one per file forgotten.
func (s *Scanner) forget(ctx context.Context, path string, dirs []c.Dir, state []c.ScanKnown, files []c.ScanEntry) ([]c.Seen, error) {
	ids, seen := forgettable(path, state, files)
	if len(dirs) == 0 && len(ids) == 0 {
		return nil, nil
	}
	if err := s.Store.MarkGone(ctx, dirIDs(dirs), ids); err != nil {
		return nil, err
	}
	below, err := s.missingBelow(ctx, dirs)
	if err != nil {
		return nil, err
	}
	ids = append(ids, conv.Map(below, func(f c.File) c.FileID { return f.ID })...)
	gone, err := s.Store.RemoveMissing(ctx, ids)
	if err != nil {
		return nil, err
	}
	return append(seen, s.forgottenBelow(ctx, below, gone)...), nil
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
// the app's own too, with their rows.
func (s *Scanner) missingBelow(ctx context.Context, dirs []c.Dir) ([]c.File, error) {
	if len(dirs) == 0 {
		return nil, nil
	}
	ids, err := s.Store.QueryIDs(ctx, c.Query{Dirs: dirIDs(dirs), Recursive: true, Missing: true, ShowHidden: true, AppFiles: true})
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return s.Store.Files(ctx, ids)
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
