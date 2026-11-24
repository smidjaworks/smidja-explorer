package app

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The library folders: which folders are marked, what may be marked
// (ADR 0025), and the walks that follow a change.

// within reports whether path is root or lies below it.
func within(path, root string) bool {
	p, r := pathKey(path), pathKey(root)
	if p == r {
		return true
	}
	if !strings.HasSuffix(r, string(filepath.Separator)) {
		r += string(filepath.Separator)
	}
	return strings.HasPrefix(p, r)
}

// mayBeLibrary is the rule of ADR 0025: a folder that exists, on a fixed
// local drive, and neither the data folder, inside it, nor above it.
func (k *Core) mayBeLibrary(path string) error {
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		err = fs.ErrNotExist
	}
	if err != nil {
		return diskError(path, err)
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
	if k.DataDir != "" && (within(path, k.DataDir) || within(k.DataDir, path)) {
		return errDataFolder(path)
	}
	return nil
}

// addLibrary marks a folder as a library folder and queues its walk.
// Marking a folder that is one already changes nothing; a folder inside a
// library folder is refused; library folders below the new one are taken
// in by it.
func (k *Core) addLibrary(ctx context.Context, path string) error {
	if !filepath.IsAbs(path) {
		return errPathNotFull()
	}
	path = c.CleanDirPath(path)
	if err := k.mayBeLibrary(path); err != nil {
		return err
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return storeError(err, errFolderUnknown())
	}
	for _, m := range marked {
		if pathKey(m.Path) == pathKey(path) {
			return nil
		}
		if within(path, m.Path) {
			return errAlreadyLibrary(path, m.Path)
		}
	}
	d, err := k.Lib.EnsureDir(ctx, path)
	if err == nil {
		err = k.Lib.SetLibrary(ctx, d.ID, true)
	}
	if err != nil {
		return storeError(err, errFolderUnknown())
	}
	if err := k.unmark(ctx, marked, func(m c.Dir) bool { return within(m.Path, path) }); err != nil {
		return err
	}
	k.Scans.Queue(path)
	return nil
}

// removeLibrary takes the mark off a folder. Its rows stay: the folder is
// then one that was visited. A folder that is not marked is left alone.
func (k *Core) removeLibrary(ctx context.Context, path string) error {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return storeError(err, errFolderUnknown())
	}
	return k.unmark(ctx, marked, func(m c.Dir) bool { return pathKey(m.Path) == pathKey(path) })
}

// unmark takes the mark off the chosen folders and stops their walks.
func (k *Core) unmark(ctx context.Context, marked []c.Dir, chosen func(c.Dir) bool) error {
	for _, m := range marked {
		if !chosen(m) {
			continue
		}
		if err := k.Lib.SetLibrary(ctx, m.ID, false); err != nil {
			return storeError(err, errFolderUnknown())
		}
		k.Scans.Drop(m.Path)
	}
	return nil
}

// libraryDirs lists the library folders with their file counts and how far
// their walks are.
func (k *Core) libraryDirs(ctx context.Context) ([]api.LibraryDir, error) {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.LibraryDir, 0, len(marked))
	for _, m := range marked {
		ids, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{m.ID}, Recursive: true})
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

// ScanLibrary queues a walk of every library folder: at start, and when the
// owner asks for a rescan.
func (k *Core) ScanLibrary(ctx context.Context) error {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return err
	}
	k.Scans.Queue(mapSlice(marked, func(d c.Dir) string { return d.Path })...)
	return nil
}
