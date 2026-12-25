package sqlitedb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/contracts"
	"reflib/internal/sqlitedb/dbcopy"
)

// Copies of a file are kept beside it, named by dbcopy: the copy made
// before a schema change, the last KeepBackups kept; the scheduled copy,
// made while the app runs, as many kept as the setting says (board 122),
// beside the file or in a folder the owner chose (scheduled.go);
// and the file as it was before a restore, as KeepBeforeRestore says. The
// start-up window offers the newest sound copy of the first two kinds when
// the file is damaged. The copy a restore waits for is never pruned.

// KeepBackups is how many copies made before a schema change are kept for
// each file.
const KeepBackups = 3

// tmpSuffix is a copy being written, renamed only once it is whole.
const tmpSuffix = ".tmp"

// sound are the kinds of copy a damaged file can be put back from.
var sound = []string{dbcopy.Update, dbcopy.Scheduled}

// BackupName is the name of the copy of the file at path made before a
// schema change at a time.
func BackupName(path string, at time.Time) string { return dbcopy.Name(path, dbcopy.Update, at) }

// Backups lists the copies of the file at path made before a schema change
// or on the schedule, the oldest first. A missing folder holds none.
func Backups(path string) ([]string, error) { return paths(dbcopy.List(path, sound...)) }

// ScheduledCopies lists the scheduled copies of the file at path, the
// oldest first.
func ScheduledCopies(path string) ([]string, error) {
	return paths(dbcopy.List(path, dbcopy.Scheduled))
}

// paths are the copies' paths.
func paths(all []dbcopy.Copy, err error) ([]string, error) {
	if err != nil {
		return nil, err
	}
	out := make([]string, len(all))
	for i, c := range all {
		out[i] = c.Path
	}
	return out, nil
}

// NewestBackup is the copy of the file at path made last before a schema
// change; empty when there is none.
func NewestBackup(path string) (string, error) {
	all, err := dbcopy.List(path, dbcopy.Update)
	return dbcopy.Newest(all).Path, err
}

// BackupSince is the copy of the file at path made before a schema change
// since before, which was NewestBackup then: the copy of the update that
// ran meanwhile. It is empty when that update made none; a copy of an
// earlier one is never taken for it.
func BackupSince(path, before string) (string, error) {
	newest, err := NewestBackup(path)
	if err != nil || newest == before {
		return "", err
	}
	return newest, nil
}

// nextName is the name for a new copy of a kind: now, or a millisecond
// after the newest copy of any kind when a clock set back or a quick
// second copy would sort the new one before it.
func nextName(path, kind string, now time.Time) (string, error) {
	all, err := dbcopy.Beside(path, dbcopy.Kinds...)
	if err != nil {
		return "", err
	}
	return nameAfter(path, kind, now, all), nil
}

// nameAfter is the name of a copy made now, after every one of all.
func nameAfter(path, kind string, now time.Time, all []dbcopy.Copy) string {
	for _, c := range all {
		if _, stamped, ok := dbcopy.Parse(path, c.Path); ok && !now.After(stamped) {
			now = stamped.Add(time.Millisecond)
		}
	}
	return dbcopy.Name(path, kind, now)
}

// BackUpAs writes a complete, consistent copy of the open file at path
// beside it as a copy of the kind, a dbcopy kind, then drops the copies of
// that kind older than the last keep (at least one). Copies of the other
// kinds are left as they are. It returns the copy's name.
func BackUpAs(ctx context.Context, db *bun.DB, path, kind string, keep int) (string, error) {
	name, err := nextName(path, kind, time.Now())
	if err != nil {
		return "", err
	}
	if err := writeCopy(ctx, db, name, nil); err != nil {
		return "", fmt.Errorf("copy the file: %w", err)
	}
	return name, pruneCopies(path, kind, max(keep, 1))
}

// backUp writes the copy made before a schema change, without the lock of
// the migrations, which is held meanwhile, and drops those older than the
// last KeepBackups.
func backUp(ctx context.Context, db *bun.DB, path string) error {
	name, err := nextName(path, dbcopy.Update, time.Now())
	if err == nil {
		err = writeCopy(ctx, db, name, unlockCopy)
	}
	if err != nil {
		return fmt.Errorf("copy the file before changing its schema: %w", err)
	}
	return pruneCopies(path, dbcopy.Update, KeepBackups)
}

// writeCopy writes a complete, consistent copy of the file, whatever is
// still in its write-ahead log, as name, which no file has. The copy is
// written to a temporary name and renamed only once it is whole, so a
// failed copy never takes an earlier one's place. finish, when set, changes
// the copy before that.
func writeCopy(ctx context.Context, db *bun.DB, name string, finish func(ctx context.Context, path string) error) error {
	tmp := name + tmpSuffix
	if err := removeIfThere(tmp); err != nil { // left by a copy that was stopped
		return err
	}
	_, err := db.ExecContext(ctx, "VACUUM INTO ?", tmp)
	if err == nil && finish != nil {
		err = finish(ctx, tmp)
	}
	if err != nil {
		_ = removeIfThere(tmp)
		return err
	}
	if err := os.Rename(tmp, name); err != nil {
		_ = removeIfThere(tmp)
		return err
	}
	return nil
}

// pruneCopies drops the oldest copies of the kind beside the file until
// keep are left. These are files the app made itself. The copy a restore waits for is
// never dropped (review 2026-12-04, A2); it counts among those kept.
func pruneCopies(path, kind string, keep int) error {
	all, err := dbcopy.Beside(path, kind)
	if err != nil {
		return err
	}
	pending := pendingCopy(path)
	extra := len(all) - keep
	for _, c := range all {
		if extra <= 0 {
			break
		}
		if contracts.SamePath(c.Path, pending) {
			continue
		}
		if err := removeIfThere(c.Path); err != nil {
			return err
		}
		extra--
	}
	return nil
}

// WrittenSoFar is how many bytes of a scheduled copy of the file at path
// are written so far: the size of its unfinished copy, 0 when none is
// being written.
func WrittenSoFar(path string) int64 {
	dir := filepath.Dir(path)
	if p, err := dbcopy.ReadPlaces(dir); err == nil && p.Folder != "" {
		dir = p.Folder
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	var n int64
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), tmpSuffix)
		if name == e.Name() {
			continue
		}
		if kind, _, ok := dbcopy.Parse(path, name); ok && kind == dbcopy.Scheduled {
			if info, err := e.Info(); err == nil {
				n += info.Size()
			}
		}
	}
	return n
}
