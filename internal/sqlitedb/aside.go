package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"time"

	"reflib/internal/ownfiles"
)

// A damaged file is never deleted (ADR 0033, 0046): it is set aside as
// <file>.damaged-<when>, with its journal beside it under the same name, for
// a repair by hand or a later tool.
const (
	damagedInfix  = ".damaged-"
	damagedLayout = "20060102T150405Z"
)

// journals are the files SQLite keeps beside a database in WAL mode, as
// suffixes of its name.
var journals = []string{"", "-wal", "-shm"}

// DamagedName is the name a damaged file at path is set aside as at a time.
func DamagedName(path string, at time.Time) string {
	return asideName(path, damagedInfix, at)
}

// asideName is <path><infix><when>, the time in UTC to the second.
func asideName(path, infix string, at time.Time) string {
	return path + infix + at.UTC().Format(damagedLayout)
}

// SetAside renames the file at path, with its -wal and -shm, to
// DamagedName, a second later for each name already taken: nothing is ever
// replaced. It returns the new name. The file must be closed.
func SetAside(path string, at time.Time) (string, error) {
	return setAsideAs(path, damagedInfix, at)
}

// setAsideAs renames the file at path, with its journal, to the first
// <path><infix><when> from at on that no file has, and returns it.
func setAsideAs(path, infix string, at time.Time) (string, error) {
	name, err := freeName(path, infix, at)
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

// freeName is the first asideName from at on that no file has.
func freeName(path, infix string, at time.Time) (string, error) {
	for range 3600 {
		name := asideName(path, infix, at)
		taken, err := anyThere(name)
		if err != nil || !taken {
			return name, err
		}
		at = at.Add(time.Second)
	}
	return "", fmt.Errorf("no free name to set %s aside", path)
}

// anyThere reports whether the file or a journal of it is there.
func anyThere(name string) (bool, error) {
	for _, side := range journals {
		_, err := os.Stat(name + side)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}

// UseCopy puts a copy in the place of the damaged file at path: the file is
// set aside (SetAside) and the copy is copied to path. The copy stays where
// it is. It returns the name the damaged file now has.
func UseCopy(path, copyPath string, at time.Time) (string, error) {
	if err := mustBeFile(copyPath); err != nil {
		return "", err
	}
	aside, err := SetAside(path, at)
	if err != nil {
		return "", err
	}
	return aside, ownfiles.Copy(copyPath, path, ownfiles.CopyOptions{Exclusive: true})
}

// SoundBackup is the newest copy of the file at path made before a schema
// change that passes the quick check, and when it was made; empty when
// there is none. Checking a copy leaves nothing beside it.
func SoundBackup(ctx context.Context, path string) (string, time.Time, error) {
	all, err := Backups(path)
	if err != nil {
		return "", time.Time{}, err
	}
	for _, b := range slices.Backward(all) {
		if err := quickCheckCopy(ctx, b); err != nil {
			continue // a copy that does not pass is not offered
		}
		return b, BackupTime(path, b), nil
	}
	return "", time.Time{}, nil
}

// BackupTime is when a copy made before a schema change was made: the time
// in its name, or its modified time for the copy of older builds.
func BackupTime(path, backup string) time.Time {
	if t, ok := backupTime(path, backup); ok {
		return t
	}
	if info, err := os.Stat(backup); err == nil {
		return info.ModTime()
	}
	return time.Time{}
}
