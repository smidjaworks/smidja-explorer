package datafolder

import (
	"context"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The pictures and the drives of Settings › Storage: sums in library.db
// for each library folder, and the room on each drive the library uses.

// pictureSums is each library folder's files by extension, from library.db.
func (d *Data) pictureSums(ctx context.Context) ([]api.StorageFolder, error) {
	marked, err := d.ShownLibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.StorageFolder, 0, len(marked))
	for _, dir := range marked {
		exts, err := d.Lib.ExtSpace(ctx, dir.ID, d.Nsfw())
		if err != nil {
			return nil, err
		}
		f := api.StorageFolder{Path: dir.Path, Exts: make([]api.StorageFormat, 0, len(exts))}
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
func (d *Data) drives(data, models string, folders []api.StorageFolder) []api.StorageDrive {
	out := []api.StorageDrive{}
	at := map[string]int{}
	add := func(path, holds string) {
		if path == "" {
			return
		}
		space, err := d.Plat.DriveSpace(path)
		if err != nil {
			return
		}
		key := c.PathKey(space.Root)
		i, ok := at[key]
		if !ok {
			i, at[key] = len(out), len(out)
			out = append(out, api.StorageDrive{Root: space.Root, Free: space.Free, Total: space.Total, Holds: []string{}})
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
