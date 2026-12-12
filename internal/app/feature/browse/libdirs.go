package browse

import (
	"context"
	"io/fs"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/app/apierr"

	c "reflib/internal/contracts"
)

// The library folders: which folders are marked, what may be marked
// (ADR 0025), and the walks that follow a change.

// mayBeLibrary is the rule of ADR 0025: a folder that exists, on a fixed
// local drive, and neither the data folder nor the models folder, inside
// one, nor above one.
func (k *Browser) mayBeLibrary(ctx context.Context, path string) error {
	e, err := k.Files.Stat(ctx, path)
	if err == nil && !e.Dir && !e.Link {
		err = fs.ErrNotExist
	}
	if err != nil {
		return apierr.Disk(path, err)
	}
	switch kind, err := k.Plat.DriveKind(path); {
	case err != nil:
		return errNotLocalDrive()
	case kind == "network":
		return errOtherDrive(api.ReasonNetworkDrive, path)
	case kind == "removable":
		return errOtherDrive(api.ReasonRemovableDrive, path)
	case kind != "fixed":
		return errNotLocalDrive()
	}
	return k.apartFromApp(path)
}

// apartFromApp refuses a folder that is the data folder or the models
// folder, inside one or above one (board 160): the app's folders hold
// only the app's files, and a library folder never meets them.
func (k *Browser) apartFromApp(path string) error {
	if _, how := c.FirstOverlap(path, nonEmpty(k.DataDir)); how != c.Apart {
		return errAppFolder(api.ReasonLibraryInData, path)
	}
	if k.ModelsFolder == nil {
		return nil
	}
	if _, how := c.FirstOverlap(path, nonEmpty(k.ModelsFolder())); how != c.Apart {
		return errAppFolder(api.ReasonLibraryInModels, path)
	}
	return nil
}

// nonEmpty is the folder as a list, none when it is not set.
func nonEmpty(folder string) []string {
	if folder == "" {
		return nil
	}
	return []string{folder}
}

// AddLibrary marks a folder as a library folder and queues its walk.
// Marking a folder that is one already changes nothing; a folder inside a
// library folder is refused; library folders below the new one are taken
// in by it.
func (k *Browser) AddLibrary(ctx context.Context, path string) error {
	if !filepath.IsAbs(path) {
		return apierr.PathNotFull()
	}
	path = c.CleanDirPath(path)
	if err := k.mayBeLibrary(ctx, path); err != nil {
		return err
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	for _, m := range marked {
		if c.PathKey(m.Path) == c.PathKey(path) {
			return nil
		}
		if c.Within(path, m.Path) {
			return errAlreadyLibrary(path, m.Path)
		}
	}
	d, err := k.Lib.EnsureDir(ctx, path)
	if err == nil {
		err = k.Lib.SetLibrary(ctx, d.ID, true)
	}
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	if err := k.unmark(ctx, marked, func(m c.Dir) bool { return c.Within(m.Path, path) }); err != nil {
		return err
	}
	k.Scans.Queue(path)
	return nil
}

// RemoveLibrary takes the mark off a folder. Its rows stay: the folder is
// then one that was visited, with every folder below it, just now, so
// pruning gives them the whole wait. A folder that is not marked is left
// alone.
func (k *Browser) RemoveLibrary(ctx context.Context, path string) error {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	return k.unmark(ctx, marked, func(m c.Dir) bool { return c.PathKey(m.Path) == c.PathKey(path) })
}

// unmark takes the mark off the chosen folders and stops their walks.
func (k *Browser) unmark(ctx context.Context, marked []c.Dir, chosen func(c.Dir) bool) error {
	for _, m := range marked {
		if !chosen(m) {
			continue
		}
		if err := k.Lib.SetLibrary(ctx, m.ID, false); err != nil {
			return apierr.Store(err, apierr.FolderUnknown())
		}
		if err := k.Lib.VisitDir(ctx, m.ID, true); err != nil {
			return apierr.Store(err, apierr.FolderUnknown())
		}
		k.Scans.Drop(m.Path)
	}
	return nil
}

// LibraryDirs lists the library folders with their file counts and how far
// their walks are.
func (k *Browser) LibraryDirs(ctx context.Context) ([]api.LibraryDir, error) {
	marked, err := k.ShownLibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.LibraryDir, 0, len(marked))
	for _, m := range marked {
		ids, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{m.ID}, Recursive: true, InLibrary: true, ShowHidden: k.ShowsHidden(), Nsfw: k.Nsfw()})
		if err != nil {
			return nil, err
		}
		st := k.Scans.Status(m.Path)
		if st.State == "" {
			st.State = api.ScanReady
		}
		out = append(out, api.LibraryDir{ID: int64(m.ID), Path: m.Path, Files: len(ids), State: st.State, Scanned: st.Files})
	}
	return out, nil
}

func errNotLocalDrive() error {
	return apierr.New(api.APIInvalid, api.ReasonNotLocalDrive, "Library folders must be on a drive inside this computer", nil)
}

// errOtherDrive is the refusal of a folder on a network or removable drive.
func errOtherDrive(reason, path string) error {
	return apierr.New(api.APIInvalid, reason, "Library folders must be on a drive inside this computer: "+path, map[string]string{api.ValuePath: path})
}

// errAppFolder refuses a folder that meets the data folder
// (library_in_data) or the models folder (library_in_models).
func errAppFolder(reason, path string) error {
	return apierr.New(api.APIInvalid, reason,
		"The app keeps its own files here, so it cannot be a library folder: "+path, map[string]string{api.ValuePath: path})
}

func errAlreadyLibrary(path, library string) error {
	return apierr.New(api.APIInvalid, api.ReasonAlreadyLibrary,
		path+" is already in the library, inside "+library, map[string]string{api.ValuePath: path, "library": library})
}
