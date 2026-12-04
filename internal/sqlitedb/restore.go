package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"reflib/internal/ownfiles"
	"reflib/internal/sqlitedb/dbcopy"
)

// A restore the owner chose (board 122) puts a copy in the file's place at
// the next start, before the file is opened. The copy is checked first; the
// file as it was is kept beside it as the newest before-restore copy, so a
// restore is undone the same way. The copy stays where it is.

// restoringSuffix is the copy on its way into the file's place: written
// whole before the file is moved, so a restore cut short is finished by
// FinishRestore and never leaves the place empty.
const restoringSuffix = ".restoring"

// CheckCopy is the quick check of a copy, which leaves nothing beside it.
func CheckCopy(ctx context.Context, copyPath string) error {
	if err := mustBeFile(copyPath); err != nil {
		return err
	}
	return quickCheckCopy(ctx, copyPath)
}

// Restore puts the copy at copyPath in the place of the closed file at
// path: the copy is copied beside the file, the file with its journal is
// renamed to the before-restore name of at, the older before-restore copies
// go, and the copy takes the file's name. It returns the name the file as
// it was now has; "" when there was no file.
func Restore(path, copyPath string, at time.Time) (string, error) {
	if err := mustBeFile(copyPath); err != nil {
		return "", err
	}
	restoring := path + restoringSuffix
	if err := removeIfThere(restoring); err != nil { // left by a restore that was stopped
		return "", err
	}
	if err := ownfiles.Copy(copyPath, restoring, ownfiles.CopyOptions{Exclusive: true}); err != nil {
		return "", fmt.Errorf("copy %s: %w", copyPath, err)
	}
	if _, err := RemoveBeforeRestore(path); err != nil {
		return "", err
	}
	kept, err := keepAsWas(path, at)
	if err != nil {
		return "", err
	}
	return kept, os.Rename(restoring, path)
}

// keepAsWas renames the file at path, with its journal, to its
// before-restore name; "" when there is no file.
func keepAsWas(path string, at time.Time) (string, error) {
	if !Exists(path) {
		return "", nil
	}
	name, err := nextName(path, dbcopy.BeforeRestore, at)
	if err != nil {
		return "", err
	}
	for _, side := range journals {
		if err := setAside(path+side, name+side); err != nil {
			return "", err
		}
	}
	return name, nil
}

// FinishRestore finishes a restore cut short between moving the file and
// putting the copy in its place: with no file at path and a whole copy on
// its way, the copy takes the place. It says whether it did.
func FinishRestore(path string) (bool, error) {
	restoring := path + restoringSuffix
	if Exists(path) {
		return false, nil
	}
	if _, err := os.Stat(restoring); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, os.Rename(restoring, path)
}

// RemoveBeforeRestore removes the file as it was before a restore, with its
// journal: the owner's choice in Settings › Storage. These are files the
// app made itself. It says how many copies went.
func RemoveBeforeRestore(path string) (int, error) {
	all, err := dbcopy.List(path, dbcopy.BeforeRestore)
	if err != nil {
		return 0, err
	}
	for _, c := range all {
		for _, side := range journals {
			if err := removeIfThere(c.Path + side); err != nil {
				return 0, err
			}
		}
	}
	return len(all), nil
}
