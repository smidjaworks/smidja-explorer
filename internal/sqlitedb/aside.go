package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"time"

	"reflib/internal/sqlitedb/dbcopy"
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
// <path><infix><when> from at on that no file has, and returns it; empty
// when nothing is at path. When one of them cannot be moved, all stay.
func setAsideAs(path, infix string, at time.Time) (string, error) {
	there, err := anyThere(path)
	if err != nil || !there {
		return "", err
	}
	name, err := freeName(path, infix, at)
	if err != nil {
		return "", err
	}
	if err := moveSet(path, name); err != nil {
		return "", err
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
// it is. It returns the name the damaged file now has; on an error the file
// is still in its place.
func UseCopy(path, copyPath string, at time.Time) (string, error) {
	return placeCopy(path, copyPath, damagedInfix, at)
}

// StartNew puts a new database, which makeAt makes and closes at the path it
// is given, in the place of the damaged file at path, set aside as SetAside
// does, or where there is no file. It returns the damaged file's new name,
// empty when there was none; on an error the file is still in its place.
func StartNew(path string, at time.Time, makeAt func(path string) error) (string, error) {
	return place(path, damagedInfix, at, makeAt)
}

// SoundBackup is the newest copy of the file at path, made before a schema
// change or on the schedule, that passes the quick check, and when it was
// made; empty when there is none. Checking a copy leaves nothing beside it.
func SoundBackup(ctx context.Context, path string) (string, time.Time, error) {
	all, err := dbcopy.List(path, sound...)
	if err != nil {
		return "", time.Time{}, err
	}
	for _, b := range slices.Backward(all) {
		if err := quickCheckCopy(ctx, b.Path); err != nil {
			continue // a copy that does not pass is not offered
		}
		return b.Path, b.Made, nil
	}
	return "", time.Time{}, nil
}
