package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/contracts"
	"reflib/internal/sqlitedb/dbcopy"
)

// The scheduled copy goes beside the file, or to a folder the owner chose
// (dbcopy.Places, ADR 0058). That folder is the owner's: the app removes
// there only a copy whose full path it recorded before writing it, never one
// it finds by its name.

// BackUpScheduled writes a scheduled copy of the open file at path where the
// record beside it says, and drops the older ones there past the last keep.
// It returns the copy's path.
func BackUpScheduled(ctx context.Context, db *bun.DB, path string, keep int) (string, error) {
	dir := filepath.Dir(path)
	places, err := dbcopy.ReadPlaces(dir)
	if err != nil {
		return "", err
	}
	if places.Folder == "" {
		return BackUpAs(ctx, db, path, dbcopy.Scheduled, keep)
	}
	all, err := dbcopy.List(path, dbcopy.Scheduled)
	if err != nil {
		return "", err
	}
	name := filepath.Join(places.Folder, filepath.Base(nameAfter(path, dbcopy.Scheduled, time.Now(), all)))
	if err := dbcopy.ChangePlaces(dir, func(p *dbcopy.Places) { p.Wrote = append(p.Wrote, name) }); err != nil {
		return "", fmt.Errorf("record the copy: %w", err)
	}
	if err := writeCopy(ctx, db, name, nil); err != nil {
		return "", fmt.Errorf("copy the file: %w", err)
	}
	if err := pruneWritten(path, places.Folder, max(keep, 1)); err != nil {
		logger.Warn("remove the older library copies", "folder", places.Folder, "err", err)
	}
	return name, nil
}

// pruneWritten drops the oldest copies the app wrote in folder until keep
// are left, but never the one a restore waits for, and forgets those no
// longer there. What else the folder holds is not looked at.
func pruneWritten(path, folder string, keep int) error {
	dir := filepath.Dir(path)
	places, err := dbcopy.ReadPlaces(dir)
	if err != nil {
		return err
	}
	there, gone, err := writtenIn(path, folder, places.Wrote)
	if err != nil {
		return err
	}
	pending := pendingCopy(path)
	extra := len(there) - keep
	for _, name := range there {
		if extra <= 0 {
			break
		}
		if contracts.SamePath(name, pending) {
			continue
		}
		if err := removeIfThere(name); err != nil {
			return errors.Join(err, forget(dir, gone))
		}
		gone = append(gone, name)
		extra--
	}
	return forget(dir, gone)
}

// writtenIn are the recorded copies in folder, the oldest first, and those
// gone from it; a half-written one of a copy that was stopped goes. A name
// that is no scheduled copy's is passed over, whatever the record says.
func writtenIn(path, folder string, wrote []string) (there, gone []string, err error) {
	for _, name := range wrote {
		kind, _, ok := dbcopy.Parse(path, name)
		if !ok || kind != dbcopy.Scheduled || !contracts.SamePath(filepath.Clean(filepath.Dir(name)), filepath.Clean(folder)) {
			continue
		}
		info, err := os.Lstat(name)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if err := removeIfThere(name + tmpSuffix); err != nil {
				return nil, nil, err
			}
			gone = append(gone, name)
		case err != nil:
			return nil, nil, err
		case info.Mode().IsRegular():
			there = append(there, name)
		}
	}
	slices.Sort(there) // the time is in the name
	return there, gone, nil
}

// forget takes copies no longer there off the record.
func forget(dir string, gone []string) error {
	if len(gone) == 0 {
		return nil
	}
	return dbcopy.ChangePlaces(dir, func(p *dbcopy.Places) {
		p.Wrote = slices.DeleteFunc(p.Wrote, func(name string) bool { return slices.Contains(gone, name) })
	})
}

// CanWrite says why no file can be made in folder; nil when one can. It
// makes an empty one and removes it again.
func CanWrite(folder string) error {
	f, err := os.CreateTemp(folder, "smidja-check-*.tmp")
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), removeIfThere(f.Name()))
}
