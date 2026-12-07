package memlib

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Hashing in Go (ADR 0043): the MD5 of the files the worker's probe never
// reads, for file identity and the exact duplicates.

func (l *Library) UnhashedTwins(_ context.Context, skip []string) ([]c.File, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.File{}
	for id, f := range l.files {
		if unhashedOnDisk(f, skip) && l.fresh[id] && l.hasMissingTwin(f) {
			out = append(out, *f)
		}
	}
	slices.SortFunc(out, compareHashOrder)
	return out, nil
}

func (l *Library) Unhashed(ctx context.Context, skip []string, maxSize int64, after c.HashCursor, limit int) ([]c.File, error) {
	inLib, err := l.libraryFiles(ctx)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.File{}
	for id, f := range l.files {
		if unhashedOnDisk(f, skip) && inLib[id] && (maxSize <= 0 || f.Size <= maxSize) && compareHashOrder(*f, c.File{Size: after.Size, ID: after.ID}) > 0 {
			out = append(out, *f)
		}
	}
	slices.SortFunc(out, compareHashOrder)
	out = conv.First(out, limit)
	return out, nil
}

func (l *Library) CountUnhashed(ctx context.Context, skip []string, maxSize int64) (int, error) {
	files, err := l.Unhashed(ctx, skip, maxSize, c.HashCursor{}, -1)
	return len(files), err
}

// unhashedOnDisk says whether a file has no MD5, is on disk, is not
// deleted, is not of the extensions skip and is not a metadata file
// beside the pictures (the app's own and XMP sidecars).
func unhashedOnDisk(f *c.File, skip []string) bool {
	return f.MD5 == "" && !f.Missing && f.DeletedAt.IsZero() && !slices.Contains(skip, c.FileExt(f.Name)) &&
		!c.IsCompanionName(f.Name)
}

// compareHashOrder orders files by size, then by ID.
func compareHashOrder(a, b c.File) int {
	return cmp.Or(cmp.Compare(a.Size, b.Size), cmp.Compare(a.ID, b.ID))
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
		return false, c.ErrNoRow
	}
	if row.MD5 != "" || row.Size != f.Size || !row.ModifiedAt.Equal(f.ModifiedAt) {
		return false, nil
	}
	row.MD5 = md5
	return true, nil
}
