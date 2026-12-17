package base

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The parts of the file groups (ADR 0083), which go where their lead goes.

// PartsOf are the parts of the groups some of the files lead, by the lead.
func (k *Base) PartsOf(ctx context.Context, files []c.FileID) (map[c.FileID][]c.GroupPart, error) {
	groups, err := k.Lib.FileGroups(ctx, files)
	if err != nil {
		return nil, err
	}
	out := map[c.FileID][]c.GroupPart{}
	for id, g := range groups {
		if g.Lead == id {
			out[id] = g.Parts
		}
	}
	return out, nil
}

// PartPaths are the paths of the parts of the groups some of the files at
// paths lead, by the key of the lead's path. One that cannot be read is
// logged, and its files go without their parts.
func (k *Base) PartPaths(ctx context.Context, paths []string) map[string][]string {
	rows, err := k.Lib.FilesAt(ctx, paths)
	if err != nil {
		logger.Error("read the files of a group", "err", err)
		return nil
	}
	parts, err := k.PartsOf(ctx, conv.Map(rows, func(f c.FileAt) c.FileID { return f.ID }))
	if err != nil {
		logger.Error("read the groups", "err", err)
		return nil
	}
	out := make(map[string][]string, len(parts))
	for _, f := range rows {
		if of := parts[f.ID]; len(of) > 0 {
			out[c.PathKey(f.Path)] = conv.Map(of, func(p c.GroupPart) string { return filepath.Join(filepath.Dir(f.Path), p.Name) })
		}
	}
	return out
}

// PartFiles are the files of the parts of the groups some of the files
// lead, without those given.
func (k *Base) PartFiles(ctx context.Context, files []c.FileID) ([]c.File, error) {
	parts, err := k.PartsOf(ctx, files)
	if err != nil || len(parts) == 0 {
		return nil, err
	}
	given := conv.Set(files)
	var ids []c.FileID
	for _, id := range files {
		for _, p := range parts[id] {
			if !given[p.File] {
				given[p.File] = true
				ids = append(ids, p.File)
			}
		}
	}
	return k.Lib.Files(ctx, ids)
}

// withGroups puts each row's group on it: how many of its files the window
// shows, the row's own among them. A group with no other shown is none.
func (k *Base) withGroups(ctx context.Context, rows []api.FileRow) error {
	groups, err := k.Lib.FileGroups(ctx, RowFiles(rows))
	if err != nil || len(groups) == 0 {
		return storeOr(err)
	}
	var all []c.FileID
	for _, g := range groups {
		all = append(all, g.Lead)
		for _, p := range g.Parts {
			all = append(all, p.File)
		}
	}
	hidden, err := k.HiddenFiles(ctx, conv.Distinct(all))
	if err != nil {
		return storeOr(err)
	}
	for i := range rows {
		g, ok := groups[c.FileID(rows[i].ID)]
		if !ok || hidden[g.Lead] {
			continue
		}
		files := 1
		for _, p := range g.Parts {
			if !hidden[p.File] && k.ListsName(p.Name) {
				files++
			}
		}
		if files > 1 {
			rows[i].Group = &api.GroupMark{Lead: int64(g.Lead), Files: files}
		}
	}
	return nil
}

// Unlisted are the files of these the window does not show: hidden as NSFW,
// or the app's own metadata files.
func (k *Base) Unlisted(ctx context.Context, files []c.File) (map[c.FileID]bool, error) {
	if len(files) == 0 {
		return nil, nil
	}
	hidden, err := k.HiddenFiles(ctx, conv.Map(files, func(f c.File) c.FileID { return f.ID }))
	if err != nil {
		return nil, err
	}
	out := map[c.FileID]bool{}
	for _, f := range files {
		if hidden[f.ID] || !k.ListsName(f.Name) {
			out[f.ID] = true
		}
	}
	return out, nil
}

// ListsName says whether the lists show a file by its name: the app's own
// metadata files only when the settings say so.
func (k *Base) ListsName(name string) bool {
	return !c.IsAppMetaFile(name) || k.AppFiles.Load()
}

func storeOr(err error) error {
	if err == nil {
		return nil
	}
	return apierr.Store(err, apierr.FileUnknown())
}
