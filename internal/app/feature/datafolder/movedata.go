package datafolder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/datafiles"
	"reflib/internal/ownfiles"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"

	c "reflib/internal/contracts"
)

// Moving the data folder (design board 7 and the board "Start-up", ADR 0017):
// the settings choose the folder and record it in the bootstrap file, the
// app starts again, and before it opens a database the start-up window
// copies the databases, checks every copy and only then switches to them.
// The old folder is kept as it is; the app names it until the owner hides
// the note, and never deletes it. The folder chosen must be empty: the app
// removes some files of its data folder by name, and none of the owner's
// may ever carry one.

// failedSuffix marks the copies of a move that did not pass: renamed, so
// the folder no longer holds a library, and never deleted.
const failedSuffix = datafiles.FailedCopySuffix

// ChooseTarget asks for a folder to move the data folder to and checks
// it. Nothing is recorded yet.
func (d *Data) ChooseTarget(title string) (api.MoveTarget, error) {
	if d.Pick == nil {
		return api.MoveTarget{}, apierr.NotBuilt()
	}
	path, err := d.Pick(title)
	if err != nil || path == "" {
		if err != nil {
			logger.Error("data folder dialog", "err", err)
		}
		return api.MoveTarget{}, nil
	}
	path = c.CleanDirPath(path)
	need := movedBytes(d.DataDir)
	if err := d.checkMoveTarget(path, need); err != nil {
		return api.MoveTarget{}, err
	}
	return api.MoveTarget{Path: path, Bytes: need}, nil
}

// MoveTo records the move in the bootstrap file and starts the app
// again; the copy is made at that start, before any database is opened.
func (d *Data) MoveTo(path string) error {
	if !filepath.IsAbs(path) {
		return apierr.PathNotFull()
	}
	path = c.CleanDirPath(path)
	if err := d.checkMoveTarget(path, movedBytes(d.DataDir)); err != nil {
		return err
	}
	err := d.changeFolder(func(now *DataFolder) error {
		f := now.settled() // recorded for the next start; this one keeps its own
		f.Path, f.MoveTo = d.DataDir, path
		return f.save()
	})
	if err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonDataFolderNotSaved, "Could not record the data folder", err)
	}
	logger.Info("data folder moves at the next start", "from", d.DataDir, "to", path)
	if d.Restart != nil {
		d.Restart()
	}
	return nil
}

// OpenKeptCopy opens the old data folder a move kept.
func (d *Data) OpenKeptCopy() error {
	kept := d.folder().KeptCopy
	if kept == "" {
		return nil
	}
	if err := d.Files.OpenWithSystem(d.Owner(c.ByOpen), kept); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonOpenFailed, "Could not open the old data folder", err)
	}
	return nil
}

// HideKeptCopy stops naming the old data folder. The folder is not touched.
func (d *Data) HideKeptCopy() error {
	var kept string
	err := d.changeFolder(func(f *DataFolder) error {
		kept, f.KeptCopy = f.KeptCopy, ""
		if kept == "" {
			return nil
		}
		return f.settled().save()
	})
	if err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonDataFolderNotSaved, "Could not record the data folder", err)
	}
	if kept != "" {
		logger.Info("note on the old data folder hidden; the folder stays", "path", kept)
	}
	return nil
}

// checkMoveTarget refuses a folder the data folder cannot move to: the one
// in use, one inside it, one that holds databases already, one that is not
// a folder, one inside a library folder or above one (board 160), one the
// library's copies go to, one that
// holds anything not the app's, and one on a drive without room for need
// and a tenth more. The data folder holds only the
// app's files: some it removes by name, and a folder of the owner's must
// never hold such a name (ADR 0033).
func (d *Data) checkMoveTarget(to string, need int64) error {
	at := map[string]string{api.ValuePath: to}
	switch {
	case c.PathKey(to) == c.PathKey(d.DataDir):
		return apierr.New(api.APIInvalid, api.ReasonMoveSameFolder, "The data folder is there already: "+to, at)
	case c.Within(to, d.DataDir):
		return apierr.New(api.APIInvalid, api.ReasonMoveInside, "A folder inside the data folder: "+to, at)
	case len(DatabaseFiles(to)) > 0:
		return apierr.New(api.APIInvalid, api.ReasonMoveHasLibrary, "This folder holds a library already: "+to, at)
	}
	if err := d.apartFromLibrary(to); err != nil {
		return err
	}
	if err := d.apartFromCopies(to); err != nil {
		return err
	}
	if err := emptyFolder(to); err != nil {
		return err
	}
	return d.checkMoveRoom(to, need)
}

// apartFromLibrary refuses a folder inside a library folder or above one.
func (d *Data) apartFromLibrary(to string) error {
	libraries, err := d.LibraryPaths(context.Background())
	if err != nil {
		return err
	}
	return apierr.MoveMeetsLibrary(to, libraries)
}

// emptyFolder refuses a path that is not a folder, and a folder that holds
// anything but files of the app's, such as the copies a failed move set
// aside.
func emptyFolder(to string) error {
	entries, err := os.ReadDir(to)
	if err != nil {
		if info, serr := os.Stat(to); serr == nil && !info.IsDir() {
			err = fmt.Errorf("%s is not a folder", to)
		}
		return apierr.Disk(to, err)
	}
	for _, e := range entries {
		if e.IsDir() || datafiles.Of(e.Name()) == datafiles.Foreign {
			return apierr.New(api.APIInvalid, api.ReasonMoveNotEmpty, "This folder is not empty: "+to, map[string]string{api.ValuePath: to})
		}
	}
	return nil
}

// checkMoveRoom refuses a drive without room for need and a tenth more; a
// drive whose room cannot be read is taken.
func (d *Data) checkMoveRoom(to string, need int64) error {
	free, err := d.Plat.FreeSpace(to)
	if err != nil {
		logger.Warn("free space not read", "path", to, "err", err)
		return nil
	}
	if free < need+need/10 {
		return apierr.New(api.APIInvalid, api.ReasonMoveNoSpace, "Not enough free space for the data folder: "+to, map[string]string{api.ValuePath: to})
	}
	return nil
}

// moveError is a move that did not happen, with the reason the app shows.
type moveError struct {
	reason string // api.MoveCopyFailed or api.MoveCheckFailed
	err    error
}

func (e *moveError) Error() string { return e.reason + ": " + e.err.Error() }
func (e *moveError) Unwrap() error { return e.err }

// MoveReason is the reason a move failed, as DataFolderInfo.MoveFailed says it.
func MoveReason(err error) string {
	if m, ok := errors.AsType[*moveError](err); ok {
		return m.reason
	}
	return api.MoveCopyFailed
}

// CopyDataFolder copies the databases of from into to, with the library's
// copies, and checks every database; then the record of where the copies go
// is written in to, and a restore waiting in from waits in to, for the copy
// there. When a copy fails or does not pass its check,
// every copy made is renamed with failedSuffix, so that to holds no
// library, and nothing is deleted. Nothing in from is changed. progress is
// called as the copy goes.
func CopyDataFolder(ctx context.Context, from, to string, progress func(api.MoveProgress)) error {
	files := movedFiles(from)
	err := copyAll(from, to, files, progress)
	if err != nil {
		err = &moveError{api.MoveCopyFailed, err}
	} else if err = checkAll(ctx, to, files, progress); err != nil {
		err = &moveError{api.MoveCheckFailed, err}
	} else if err = carryRecords(from, to, files); err != nil {
		err = &moveError{api.MoveCopyFailed, err}
	}
	if err != nil {
		setAside(to, files)
	}
	return err
}

// copyKinds are the library's copies a move carries with the databases:
// those Settings › Backup and transfer lists and a restore can choose.
var copyKinds = []datafiles.Kind{datafiles.UpdateCopy, datafiles.Scheduled, datafiles.BeforeRestore}

// movedFiles are the files a move copies: the databases with their
// journals, and the library's finished copies, by internal/datafiles' list.
func movedFiles(dir string) []DBFile {
	files := DatabaseFiles(dir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return files
	}
	for _, e := range entries {
		name := e.Name()
		if !slices.Contains(copyKinds, datafiles.Of(name)) || strings.HasSuffix(strings.ToLower(name), ".tmp") {
			continue
		}
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, DBFile{Name: name, Size: info.Size()})
		}
	}
	return files
}

// movedBytes adds up the files a move copies.
func movedBytes(dir string) int64 {
	var total int64
	for _, f := range movedFiles(dir) {
		total += f.Size
	}
	return total
}

// carryRecords writes in to where the copies go and the restore that waits,
// as from has them.
func carryRecords(from, to string, files []DBFile) error {
	places, err := carryPlaces(from, to)
	if err != nil {
		return err
	}
	return carryRestore(from, to, files, places)
}

// carryRestore writes in to the restore waiting in from, its path made the
// copy's in to; a copy in a folder the owner chose for them stays where it
// is, and a restore of any other that was not carried is not.
func carryRestore(from, to string, files []DBFile, places dbcopy.Places) error {
	p, err := dbcopy.ReadPending(from)
	if err != nil || !p.Waiting() {
		return err
	}
	if slices.ContainsFunc(places.Folders(), func(f string) bool { return c.PathKey(f) == c.PathKey(filepath.Dir(p.Path)) }) {
		return dbcopy.WritePending(to, p)
	}
	name := filepath.Base(p.Path)
	if c.PathKey(filepath.Dir(p.Path)) != c.PathKey(from) || !slices.ContainsFunc(files, func(f DBFile) bool { return c.SameName(f.Name, name) }) {
		logger.Warn("restore does not move with the data folder", "path", p.Path)
		return nil
	}
	p.Path = filepath.Join(to, name)
	return dbcopy.WritePending(to, p)
}

// copyAll copies the files one by one, counting the bytes for progress.
func copyAll(from, to string, files []DBFile, progress func(api.MoveProgress)) error {
	var total, done int64
	for _, f := range files {
		total += f.Size
	}
	for _, f := range files {
		step := func(n int64) {
			done += n
			progress(api.MoveProgress{File: f.Name, Done: done, Total: total})
		}
		if err := ownfiles.Copy(filepath.Join(from, f.Name), filepath.Join(to, f.Name), ownfiles.CopyOptions{Progress: step}); err != nil {
			return err
		}
	}
	return nil
}

// checkAll runs SQLite's check on every database copied. A journal is
// folded into its database as the check opens it.
func checkAll(ctx context.Context, to string, files []DBFile, progress func(api.MoveProgress)) error {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	for _, f := range files {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".db") {
			continue
		}
		progress(api.MoveProgress{File: f.Name, Checking: true, Done: total, Total: total})
		if err := sqlitedb.QuickCheck(ctx, filepath.Join(to, f.Name)); err != nil {
			return err
		}
	}
	return nil
}

// setAside renames the copies a failed move made, so the folder they are in
// holds no library. A name that is not there was not copied.
func setAside(to string, files []DBFile) {
	for _, f := range files {
		path := filepath.Join(to, f.Name)
		if _, err := os.Lstat(path); err != nil {
			continue
		}
		if err := os.Rename(path, path+failedSuffix); err != nil {
			logger.Error("set a file aside", "path", path, "err", err)
		}
	}
}
