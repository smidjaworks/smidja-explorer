package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// State is where the schema of a file stands against this build.
type State struct {
	// Applied is how many migrations the file holds; 0 for a new file.
	Applied int
	// Pending is how many migrations of this build the file does not hold.
	Pending int
	// Newer names the first migration the file holds that this build does
	// not know; empty unless the file was written by a newer app.
	Newer string
}

// Update reports whether opening the file would change the schema of a
// file that already holds one: an update of the app, not a new file.
func (s State) Update() bool { return s.Applied > 0 && s.Pending > 0 && s.Newer == "" }

// State reads where the file's schema stands without changing it. A file
// that is not there is new: nothing applied, everything pending.
func (s Schema) State(ctx context.Context, path string) (State, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return s.newFile()
	}
	db, err := Connect(path)
	if err != nil {
		return State{}, err
	}
	defer func() { _ = db.Close() }() // read only: a close that fails loses nothing
	m, err := s.Migrator(db)
	if err != nil {
		return State{}, err
	}
	if err := m.Init(ctx); err != nil { // creates the table of migrations only when it is not there
		return State{}, err
	}
	all, err := m.MigrationsWithStatus(ctx)
	if err != nil {
		return State{}, err
	}
	st := State{Applied: len(all.Applied()), Pending: len(all.Unapplied())}
	var newer *NewerError
	if err := refuseNewer(ctx, m, all); errors.As(err, &newer) {
		st.Newer = newer.Name
	} else if err != nil {
		return State{}, err
	}
	return st, nil
}

// newFile is the state of a file that does not exist yet.
func (s Schema) newFile() (State, error) {
	n, err := s.count()
	return State{Pending: n}, err
}

// count is how many migrations the schema has.
func (s Schema) count() (int, error) {
	files, err := fs.Sub(s.Files, "migrations")
	if err != nil {
		return 0, err
	}
	ups, err := fs.Glob(files, "*.up.sql")
	return len(ups), err
}

// FailedSuffix is added to the name of a file whose update failed, when the
// copy made before it is put back in its place.
const FailedSuffix = ".failed-update"

// PutCopyBack undoes a failed update of the file at path: the file, which
// may hold part of the update, is set aside as <path>.failed-update, and the
// copy made before the update takes its place. The copy itself stays.
// Nothing is deleted. The file must be closed.
func PutCopyBack(path string) error {
	backup := path + BackupSuffix
	if _, err := os.Stat(backup); err != nil {
		return fmt.Errorf("no copy to put back: %w", err)
	}
	for _, side := range []string{"", "-wal", "-shm"} {
		if err := setAside(path+side, path+FailedSuffix+side); err != nil {
			return err
		}
	}
	return copyFile(backup, path)
}

// setAside renames a file when it is there.
func setAside(from, to string) error {
	if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return os.Rename(from, to)
}

// copyFile copies from to a new file to, flushed to the disk.
func copyFile(from, to string) (err error) {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }() // read only
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
