package app

import (
	"context"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The pictures and the drives of Settings › Storage: sums in library.db
// for each library folder, and the room on each drive the library uses.

// pictureSums is each library folder's files by extension, from library.db.
func (k *Core) pictureSums(ctx context.Context) ([]api.StorageFolder, error) {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.StorageFolder, 0, len(marked))
	for _, d := range marked {
		exts, err := k.Lib.ExtSpace(ctx, d.ID)
		if err != nil {
			return nil, err
		}
		f := api.StorageFolder{Path: d.Path, Exts: make([]api.StorageFormat, 0, len(exts))}
		for _, e := range exts {
			f.Files += e.Files
			f.Bytes += e.Bytes
			f.Exts = append(f.Exts, api.StorageFormat{Ext: e.Ext, Files: e.Files, Bytes: e.Bytes})
		}
		out = append(out, f)
	}
	return out, nil
}

// drives is each drive the data folder, the models folder and the library
// folders are on, in that order, once each. A path whose drive cannot be
// read is left out; a models folder not made yet is on the drive of the
// folder above it.
func (k *Core) drives(data, models string, folders []api.StorageFolder) []api.StorageDrive {
	out := []api.StorageDrive{}
	at := map[string]int{}
	add := func(path, holds string) {
		if path == "" {
			return
		}
		d, err := k.Plat.DriveSpace(path)
		if err != nil {
			return
		}
		key := c.PathKey(d.Root)
		i, ok := at[key]
		if !ok {
			i, at[key] = len(out), len(out)
			out = append(out, api.StorageDrive{Root: d.Root, Free: d.Free, Total: d.Total, Holds: []string{}})
		}
		if !slices.Contains(out[i].Holds, holds) {
			out[i].Holds = append(out[i].Holds, holds)
		}
	}
	add(data, api.DriveData)
	add(existingAbove(models), api.DriveModels)
	for _, f := range folders {
		add(f.Path, api.DriveLibrary)
	}
	return out
}
