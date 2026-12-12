package datafolder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"

	c "reflib/internal/contracts"
)

// The folder the scheduled copies go to (C18, ADR 0058, board 122): beside
// library.db until the owner chooses one, on another drive for instance. It
// is kept in the data folder's copies-folder.json, not in the library, so a
// lost library is restored from it. The copies made before stay where they
// are and are still offered. A folder that cannot be reached when a copy is
// due is looked for again at the next look; no copy is made elsewhere.

// copyError is a copy not made, with why: an api.CopyFailed constant.
type copyError struct {
	why string
	err error
}

func (e *copyError) Error() string { return e.err.Error() }
func (e *copyError) Unwrap() error { return e.err }

// ready says why a copy cannot be made now, before the library is checked
// and read: its folder is away, or its drive has no room for it.
func (u *Copies) ready() error {
	dir := filepath.Dir(u.path)
	places, err := dbcopy.ReadPlaces(dir)
	if err != nil {
		return err
	}
	if places.Folder != "" {
		dir = places.Folder
		if err := folderThere(dir); err != nil {
			return &copyError{api.CopyFailedAway, err}
		}
	}
	if u.Free == nil {
		return nil
	}
	free, err := u.Free(dir)
	if err != nil {
		return nil // not known: the copy itself says whether it fits
	}
	if need := fileBytes(u.path); free < need {
		return &copyError{api.CopyFailedFull, fmt.Errorf("%d bytes free in %s, the copy takes %d", free, dir, need)}
	}
	return nil
}

// folderThere is an error unless path is a folder that can be reached.
func folderThere(path string) error {
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		err = fmt.Errorf("%s is not a folder", path)
	}
	return err
}

// failed keeps why a copy was not made, for the settings, and logs it. The
// same reason again, at the next look while the folder is still away, is
// neither logged nor dated anew, unless the owner asked for the copy.
func (u *Copies) failed(ctx context.Context, err error, asked bool) {
	run := newFailure(err)
	was, rerr := setting.Read[CopyRun](ctx, u.store, keyCopyFailed)
	last, lerr := setting.Read[CopyRun](ctx, u.store, keyCopyLast)
	if !asked && rerr == nil && lerr == nil && was.Failed == run.Failed && was.At.After(last.At) {
		return
	}
	logger.Error("library copy failed", "reason", run.Failed, "err", err)
	if err := setting.Write(ctx, u.store, keyCopyFailed, run); err != nil {
		logger.Error("record the library copy failure", "err", err)
	}
	u.changed()
}

// Choose makes folder the one the copies go to from now on, "" beside
// library.db, and has the app look whether one is due. What went wrong with
// the folder before is no longer said.
func (u *Copies) Choose(ctx context.Context, folder string) error {
	if err := dbcopy.Choose(filepath.Dir(u.path), folder); err != nil {
		return err
	}
	was, err := setting.Read[CopyRun](ctx, u.store, keyCopyFailed)
	if err == nil && was.Failed != "" && was.Failed != api.CopyFailedCheck {
		err = setting.Write(ctx, u.store, keyCopyFailed, CopyRun{})
	}
	if err != nil {
		logger.Warn("clear the library copy failure", "err", err)
	}
	logger.Info("library copies go to a new folder", "folder", folder)
	u.changed()
	u.Kick()
	return nil
}

// SetCopiesFolder has the scheduled copies go to the folder at path, ""
// or the data folder for beside library.db. It refuses a folder inside a
// library folder or inside the data folder, one that is not there or takes
// no file, and one on a drive without room for a copy.
func (d *Data) SetCopiesFolder(path string) error {
	if d.Copies == nil {
		return apierr.NotBuilt()
	}
	if path != "" {
		if !filepath.IsAbs(path) {
			return apierr.PathNotFull()
		}
		path = c.CleanDirPath(path)
		if c.PathKey(path) == c.PathKey(filepath.Dir(d.Copies.path)) {
			path = ""
		} else if err := d.checkCopiesFolder(path); err != nil {
			return err
		}
	}
	if err := d.Copies.Choose(context.Background(), path); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonCopiesNotSaved, "Could not record the folder of the copies", err)
	}
	return nil
}

// checkCopiesFolder refuses a folder the copies cannot go to.
func (d *Data) checkCopiesFolder(path string) error {
	at := map[string]string{api.ValuePath: path}
	if c.Within(path, filepath.Dir(d.Copies.path)) {
		return apierr.New(api.APIInvalid, api.ReasonCopiesInData, "A folder inside the data folder: "+path, at)
	}
	libraries, err := d.LibraryPaths(context.Background())
	if err != nil {
		return err
	}
	for _, library := range libraries {
		if c.Within(path, library) {
			at[api.ValueLibrary] = library
			return apierr.New(api.APIInvalid, api.ReasonCopiesInLibrary, path+" is inside the library folder "+library, at)
		}
	}
	if err := folderThere(path); err != nil {
		return apierr.Disk(path, err)
	}
	if err := sqlitedb.CanWrite(path); err != nil {
		return apierr.New(api.APIFileSystem, api.ReasonCopiesUnwritable, "No file can be made in "+path+": "+err.Error(), at)
	}
	free, err := d.Plat.FreeSpace(path)
	if need := fileBytes(d.Copies.path); err == nil && free < need+need/10 {
		return apierr.New(api.APIInvalid, api.ReasonCopiesNoSpace, "Not enough free space for a copy: "+path, at)
	}
	return nil
}

// apartFromCopies refuses the data folder moved to a folder the copies go
// or went to: there the app could not tell its own copies from another
// library's.
func (d *Data) apartFromCopies(to string) error {
	places, err := dbcopy.ReadPlaces(d.DataDir)
	if err != nil {
		logger.Warn("read the folder of the copies", "err", err)
		return nil
	}
	for _, folder := range places.Folders() {
		if c.Within(folder, to) {
			return apierr.New(api.APIInvalid, api.ReasonMoveCopies, "The copies of the library are kept there: "+to, map[string]string{api.ValuePath: to})
		}
	}
	return nil
}

// carryPlaces writes in to the record of where the copies go that from
// holds; one that cannot be read is left behind and logged.
func carryPlaces(from, to string) (dbcopy.Places, error) {
	places, err := dbcopy.ReadPlaces(from)
	if err != nil {
		logger.Warn("the folder of the copies does not move with the data folder", "err", err)
		return dbcopy.Places{}, nil
	}
	if places.Folder == "" && len(places.Earlier) == 0 {
		if _, err := os.Stat(filepath.Join(to, dbcopy.PlacesFile)); errors.Is(err, os.ErrNotExist) {
			return places, nil
		}
	}
	return places, dbcopy.WritePlaces(to, places)
}
