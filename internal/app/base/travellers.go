package base

import (
	"context"
	"path/filepath"
	"slices"

	"reflib/internal/conv"
	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// The files that always go with a file (c.Travellers, ADR 0083 §3): its
// companions, and a picture's or a video's source files, whatever the
// groups say.

// TravellersOf are the travellers on disk beside the files, as plain
// files, each once and none of the files themselves. Each is spelled as
// its folder lists it, so a rename keeps the case of its ending.
func (k *Base) TravellersOf(ctx context.Context, paths []string) []string {
	given := conv.Set(conv.Map(paths, c.PathKey))
	dirs := map[string]map[string]c.Entry{}
	var out []string
	for _, p := range paths {
		for _, t := range c.Travellers(p, formats.App().KindOf(p)) {
			e, ok := k.listedIn(ctx, dirs, t)
			key := c.PathKey(t)
			if ok && !given[key] && !e.Dir && !e.Link {
				given[key] = true
				out = append(out, filepath.Join(filepath.Dir(t), e.Name))
			}
		}
	}
	return out
}

// listedIn is the entry of the folder listing at path, the folder listed
// the first time.
func (k *Base) listedIn(ctx context.Context, dirs map[string]map[string]c.Entry, path string) (c.Entry, bool) {
	dir := filepath.Dir(path)
	entries, ok := dirs[c.PathKey(dir)]
	if !ok {
		entries = map[string]c.Entry{}
		list, err := k.Files.List(ctx, dir)
		if err != nil {
			logger.Warn("list a folder for the files that go with one", "folder", dir, "err", err)
		}
		for _, e := range list {
			entries[c.NameKey(e.Name)] = e
		}
		dirs[c.PathKey(dir)] = entries
	}
	e, ok := entries[c.NameKey(filepath.Base(path))]
	return e, ok
}

// GoingWith are the files that go when these do, without those given:
// the parts of the groups they lead (PartFiles), and the travellers of
// them all that the library has rows of (TravellerFiles).
func (k *Base) GoingWith(ctx context.Context, files []c.FileID) ([]c.File, error) {
	parts, err := k.PartFiles(ctx, files)
	if err != nil {
		return nil, err
	}
	all := append(slices.Clone(files), conv.Map(parts, func(f c.File) c.FileID { return f.ID })...)
	travellers, err := k.TravellerFiles(ctx, all)
	if err != nil {
		return nil, err
	}
	return append(parts, travellers...), nil
}

// TravellerFiles are the rows of the travellers of the files (c.Travellers)
// on disk as the library lists them, each once and none of the files
// themselves.
func (k *Base) TravellerFiles(ctx context.Context, files []c.FileID) ([]c.File, error) {
	rows, err := k.Lib.Files(ctx, files)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	paths, err := k.travellerPaths(ctx, rows)
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	found, err := k.Lib.FilesAt(ctx, paths)
	if err != nil {
		return nil, err
	}
	given := conv.Set(files)
	ids := []c.FileID{}
	for _, f := range found {
		if !given[f.ID] {
			given[f.ID] = true
			ids = append(ids, f.ID)
		}
	}
	return k.Lib.Files(ctx, ids)
}

// travellerPaths are the paths the travellers of the files would have,
// each folder read once.
func (k *Base) travellerPaths(ctx context.Context, rows []c.File) ([]string, error) {
	dirs := map[c.DirID]string{}
	var out []string
	for _, f := range rows {
		dir, ok := dirs[f.Dir]
		if !ok {
			d, err := k.Lib.Dir(ctx, f.Dir)
			if err != nil {
				return nil, err
			}
			dir, dirs[f.Dir] = d.Path, d.Path
		}
		out = append(out, c.Travellers(filepath.Join(dir, f.Name), f.Kind)...)
	}
	return out, nil
}
