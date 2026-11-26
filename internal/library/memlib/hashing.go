package memlib

import (
	"cmp"
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// Hashing in Go (ADR 0043): the MD5 of the files the worker's probe never
// reads, for file identity and the exact duplicates.

func (l *Library) Unhashed(ctx context.Context, skip []string, maxSize int64) ([]c.File, error) {
	inLib, err := l.libraryFiles(ctx)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	urgent := map[c.FileID]bool{}
	out := []c.File{}
	for id, f := range l.files {
		if f.MD5 != "" || f.Missing || !f.DeletedAt.IsZero() || slices.Contains(skip, c.FileExt(f.Name)) {
			continue
		}
		urgent[id] = l.fresh[id] && l.hasMissingTwin(f)
		if urgent[id] || (inLib[id] && (maxSize <= 0 || f.Size <= maxSize)) {
			out = append(out, *f)
		}
	}
	slices.SortFunc(out, func(a, b c.File) int {
		if urgent[a.ID] != urgent[b.ID] {
			if urgent[a.ID] {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.Size, b.Size), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// libraryFiles are the files of the library folders, as a recursive query
// with InLibrary and ShowHidden.
func (l *Library) libraryFiles(ctx context.Context) (map[c.FileID]bool, error) {
	roots, err := l.LibraryDirs(ctx)
	if err != nil || len(roots) == 0 {
		return map[c.FileID]bool{}, err
	}
	dirs := make([]c.DirID, len(roots))
	for i, d := range roots {
		dirs[i] = d.ID
	}
	ids, err := l.QueryIDs(ctx, c.Query{Dirs: dirs, Recursive: true, InLibrary: true, ShowHidden: true})
	set := make(map[c.FileID]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, err
}

// hasMissingTwin says whether a missing file, not deleted, with an MD5 has
// the size of f. The lock is held.
func (l *Library) hasMissingTwin(f *c.File) bool {
	for _, o := range l.files {
		if o.ID != f.ID && o.Missing && o.DeletedAt.IsZero() && o.MD5 != "" && o.Size == f.Size {
			return true
		}
	}
	return false
}

func (l *Library) SetMD5(_ context.Context, f c.File, md5 string) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	row := l.files[f.ID]
	if row == nil {
		return false, ErrNotFound
	}
	if row.MD5 != "" || row.Size != f.Size || !row.ModifiedAt.Equal(f.ModifiedAt) {
		return false, nil
	}
	row.MD5 = md5
	return true, nil
}
