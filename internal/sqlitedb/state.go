package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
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
	all, newer, err := s.Read(ctx, db)
	if err != nil {
		return State{}, err
	}
	return State{Applied: len(all.Applied()), Pending: len(all.Unapplied()), Newer: newer}, nil
}

// migrationsTable is where bun records the applied migrations.
const migrationsTable = "bun_migrations"

// Read lists the schema's migrations, the applied ones with when they ran,
// and names the first migration the file holds that this build does not
// know (empty when there is none). It writes nothing: a file without the
// table of migrations holds none.
func (s Schema) Read(ctx context.Context, db *bun.DB) (migrate.MigrationSlice, string, error) {
	var tables int
	err := db.NewSelect().TableExpr("sqlite_master").ColumnExpr("COUNT(*)").
		Where("type = 'table'").Where("name = ?", migrationsTable).Scan(ctx, &tables)
	if err != nil {
		return nil, "", err
	}
	if tables == 0 {
		set, err := s.migrations()
		if err != nil {
			return nil, "", err
		}
		return set.Sorted(), "", nil
	}
	return s.readApplied(ctx, db)
}

// readApplied is Read for a file that has the table of migrations.
func (s Schema) readApplied(ctx context.Context, db *bun.DB) (migrate.MigrationSlice, string, error) {
	m, err := s.Migrator(db)
	if err != nil {
		return nil, "", err
	}
	all, err := m.MigrationsWithStatus(ctx)
	if err != nil {
		return nil, "", err
	}
	var newer *NewerError
	if err := refuseNewer(ctx, m, all); errors.As(err, &newer) {
		return all, newer.Name, nil
	} else if err != nil {
		return nil, "", err
	}
	return all, "", nil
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

// FailedInfix names a file whose update failed, set aside when the copy
// made before it is put back: <file>.failed-update-<when>.
const FailedInfix = ".failed-update-"

// PutCopyBack undoes a failed update of the file at path: the file, which
// may hold part of the update, is set aside with its journal as
// <path>.failed-update-<when>, a second later for each name already taken,
// so an earlier failed file is never replaced; the newest copy made before
// a schema change takes its place. The copy itself stays. Nothing is
// deleted. The file must be closed. It returns the failed file's new name.
func PutCopyBack(path string) (string, error) {
	backup, err := NewestBackup(path)
	if err != nil {
		return "", err
	}
	if backup == "" {
		return "", fmt.Errorf("no copy of %s to put back", path)
	}
	aside, err := setAsideAs(path, FailedInfix, time.Now())
	if err != nil {
		return "", err
	}
	return aside, copyFile(backup, path)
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
