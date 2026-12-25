package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/ownfiles"
	"reflib/internal/sqlitedb/dbcopy"
)

// A restore the owner chose (board 122) puts a copy in the file's place at
// the next start, before the file is opened. The copy is checked first; the
// file as it was, its log folded into it first, is kept beside it as the
// newest before-restore copy, so a restore is undone the same way. The copy
// stays where it is.
//
// A file never meets another file's log: the log and the shared memory go
// aside before the file, and any left at the file's place go aside before
// the copy takes it, since SQLite would play an old log into the copy.

// restoringSuffix is a database on its way into the file's place: written
// whole under a temporary name (tmpSuffix) and given this one before the
// file is moved, so a restore cut short is finished by FinishRestore and
// never leaves the place empty, nor a part of a file in it.
const restoringSuffix = ".restoring"

// KeepBeforeRestore is how many before-restore copies a restore keeps: the
// newest ones, and besides them always the oldest, the file as it was
// before the first restore of a series (review 2026-12-04, A3).
const KeepBeforeRestore = 3

// renameInto puts the copy in the file's place; a test makes it fail.
var renameInto = os.Rename

// sidesFirst are a database's files in the order they are moved: the log
// and the shared memory before the file, so that no file is ever left
// beside another's log.
var sidesFirst = []string{"-wal", "-shm", ""}

// CheckCopy is the quick check of a copy. A copy with a log beside it, a
// before-restore copy kept after an unclean end, has the log folded in
// first, so the check and a restore see all of it.
func CheckCopy(ctx context.Context, copyPath string) error {
	if err := mustBeFile(copyPath); err != nil {
		return err
	}
	if err := foldLog(ctx, copyPath); err != nil {
		return err
	}
	return quickCheckCopy(ctx, copyPath)
}

// Restore puts the copy at copyPath in the place of the closed file at
// path: the copy is copied beside the file, the file's log is folded into
// it, the file with its journal is renamed to the before-restore name of
// at, and the copy takes the file's name. When that last step fails, the
// file as it was goes back. Older before-restore copies are pruned by
// KeepBeforeRestore. It returns the name the file as it was now has; ""
// when there was no file.
func Restore(path, copyPath string, at time.Time) (string, error) {
	if err := mustBeFile(copyPath); err != nil {
		return "", err
	}
	restoring := path + restoringSuffix
	if err := bring(restoring, copyFrom(copyPath)); err != nil {
		return "", err
	}
	if err := foldLog(context.Background(), path); err != nil {
		logger.Warn("restore: fold the journal; it is kept beside the file as it was", "path", path, "err", err)
	}
	kept, err := keepAsWas(path, at)
	if err != nil {
		return "", err
	}
	if err := renameInto(restoring, path); err != nil {
		return "", putBack(path, kept, err)
	}
	pruneBeforeRestore(path)
	return kept, nil
}

// bring makes the database that is to take a file's place, as restoring:
// write writes it under a temporary name, which it leaves once it is whole.
// What an earlier one that was stopped left goes first.
func bring(restoring string, write func(to string) error) error {
	tmp := restoring + tmpSuffix
	for _, left := range []string{restoring, tmp} {
		if err := removeSet(left); err != nil {
			return err
		}
	}
	err := write(tmp)
	if err == nil {
		err = os.Rename(tmp, restoring)
	}
	if err != nil {
		_ = removeSet(tmp) // the app's own, and no use to anyone
	}
	return err
}

// copyFrom writes a copy of the closed database at copyPath.
func copyFrom(copyPath string) func(to string) error {
	return func(to string) error {
		if err := ownfiles.Copy(copyPath, to, ownfiles.CopyOptions{Exclusive: true}); err != nil {
			return fmt.Errorf("copy %s: %w", copyPath, err)
		}
		return nil
	}
}

// placeCopy puts a copy of the database at copyPath in the place of the
// closed file at path, as place does.
func placeCopy(path, copyPath, infix string, at time.Time) (string, error) {
	if err := mustBeFile(copyPath); err != nil {
		return "", err
	}
	return place(path, infix, at, copyFrom(copyPath))
}

// place puts the database write writes in the place of the closed file at
// path. It is written beside the file first, so a full disk is found before
// anything has moved; then the file is set aside with its journal as
// <path><infix><when>, and the new one takes its name. When a step fails
// the file is back in its place; cut short between the last two,
// FinishRestore does the last. It returns the file's new name, empty when
// there was none.
func place(path, infix string, at time.Time, write func(to string) error) (string, error) {
	restoring := path + restoringSuffix
	if err := bring(restoring, write); err != nil {
		return "", err
	}
	aside, err := setAsideAs(path, infix, at)
	if err != nil {
		_ = removeIfThere(restoring)
		return "", err
	}
	if err := renameInto(restoring, path); err != nil {
		err = putBack(path, aside, err)
		if Exists(path) { // else FinishRestore puts the new one there
			_ = removeIfThere(restoring)
		}
		return "", err
	}
	return aside, nil
}

// putBack moves the file as it was back to path after the copy could not
// take its place, so "keep the library as it was" keeps it.
func putBack(path, kept string, cause error) error {
	if kept == "" {
		return cause
	}
	if err := moveSet(kept, path); err != nil {
		return errors.Join(cause, fmt.Errorf("put %s back: %w", kept, err))
	}
	return cause
}

// keepAsWas renames the file at path with its log and shared memory, log
// first, to its before-restore name: those of them that are there, so a
// log without its file goes aside too. It returns the name; "" when there
// was no file.
func keepAsWas(path string, at time.Time) (string, error) {
	there, err := anyThere(path)
	if err != nil || !there {
		return "", err
	}
	name, err := nextName(path, dbcopy.BeforeRestore, at)
	if err != nil {
		return "", err
	}
	if err := moveSet(path, name); err != nil {
		return "", err
	}
	if !Exists(name) {
		return "", nil // only a log was there
	}
	return name, nil
}

// moveSet renames a database's files that are there from one name to
// another, log first; when one fails, those moved go back.
func moveSet(from, to string) error {
	var moved []string
	for _, side := range sidesFirst {
		if err := setAside(from+side, to+side); err != nil {
			for _, back := range moved {
				_ = setAside(to+back, from+back)
			}
			return err
		}
		moved = append(moved, side)
	}
	return nil
}

// FinishRestore finishes a restore cut short between moving the file and
// putting the copy in its place: with no file at path and a whole copy on
// its way, any log left at path goes aside and the copy takes the place.
// It says whether it did. With the file in its place, a copy a killed
// restore left on its way goes, so it never takes the place of a file lost
// long after; not while a restore waits, which writes its own first and
// may be under way in another process.
func FinishRestore(path string) (bool, error) {
	restoring := path + restoringSuffix
	if Exists(path) {
		if p, err := dbcopy.ReadPending(filepath.Dir(path)); err != nil || p.Waiting() {
			return false, err
		}
		return false, removeSet(restoring)
	}
	if _, err := os.Stat(restoring); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if _, err := keepAsWas(path, time.Now()); err != nil {
		return false, err
	}
	if err := os.Rename(restoring, path); err != nil {
		return false, err
	}
	pruneBeforeRestore(path)
	return true, nil
}

// CancelRestore undoes what a restore that failed did to the file at path:
// when the file is not in its place, the newest before-restore copy, the
// file as it was, goes back; the copy on its way, the app's own, goes.
func CancelRestore(path string) error {
	if !Exists(path) {
		all, err := dbcopy.List(path, dbcopy.BeforeRestore)
		if err != nil {
			return err
		}
		if newest := dbcopy.Newest(all); newest.Path != "" {
			if err := moveSet(newest.Path, path); err != nil {
				return err
			}
		}
	}
	if !Exists(path) {
		return nil // nothing to go back to: the copy on its way stays, FinishRestore puts it in place
	}
	return removeIfThere(path + restoringSuffix)
}

// foldLog copies the log beside the file at path into it and empties the
// log, when there is one: the file is then whole on its own. A file
// without a log is not opened, nor one that is not a database at all,
// whose log is kept as it is.
func foldLog(ctx context.Context, path string) error {
	if !Exists(path+"-wal") || !isDatabase(path) {
		return nil
	}
	db, err := Connect(path)
	if err != nil {
		return err
	}
	defer db.Close()
	var busy, frames, done int
	if err := db.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &frames, &done); err != nil {
		return err
	}
	if busy != 0 {
		return fmt.Errorf("the log of %s is in use", filepath.Base(path))
	}
	return nil
}

// sqliteHeader begins every SQLite database file.
const sqliteHeader = "SQLite format 3\x00"

// isDatabase says whether the file at path begins as a database does.
func isDatabase(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, len(sqliteHeader))
	_, err = io.ReadFull(f, head)
	return err == nil && string(head) == sqliteHeader
}

// RemoveBeforeRestore removes the file as it was before a restore, with its
// journal: the owner's choice in Settings › Storage. These are files the
// app made itself. The copy a restore waits for is kept. It says how many
// copies went.
func RemoveBeforeRestore(path string) (int, error) {
	all, err := dbcopy.List(path, dbcopy.BeforeRestore)
	if err != nil {
		return 0, err
	}
	pending := pendingCopy(path)
	n := 0
	for _, c := range all {
		if contracts.SamePath(c.Path, pending) {
			continue
		}
		if err := removeSet(c.Path); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// pruneBeforeRestore drops the before-restore copies past KeepBeforeRestore,
// the oldest first, but never the oldest of all nor the copy a restore
// waits for. A failure is logged: the copies stay.
func pruneBeforeRestore(path string) {
	all, err := dbcopy.List(path, dbcopy.BeforeRestore)
	if err != nil || len(all) <= KeepBeforeRestore+1 {
		return
	}
	pending := pendingCopy(path)
	extra := len(all) - (KeepBeforeRestore + 1)
	for _, c := range all[1:] {
		if extra == 0 {
			return
		}
		if contracts.SamePath(c.Path, pending) {
			continue
		}
		if err := removeSet(c.Path); err != nil {
			logger.Warn("restore: remove the older copy", "path", c.Path, "err", err)
			return
		}
		extra--
	}
}

// removeSet removes a copy with its journal: files the app made itself.
func removeSet(path string) error {
	for _, side := range journals {
		if err := removeIfThere(path + side); err != nil {
			return err
		}
	}
	return nil
}

// pendingCopy is the copy a restore in the folder of the file at path waits
// for; "" when none does or the record cannot be read.
func pendingCopy(path string) string {
	p, err := dbcopy.ReadPending(filepath.Dir(path))
	if err != nil {
		return ""
	}
	return p.Path
}
