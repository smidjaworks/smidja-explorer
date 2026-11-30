package sqlitedb

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Schema is the schema of one database file, as migrations. A store package
// keeps them in its folder migrations/ as pairs of files:
//
//	<yyyymmddhhmmss>_<name>.tx.up.sql     applies the change
//	<yyyymmddhhmmss>_<name>.tx.down.sql   undoes it
//
// ".tx" runs the file in one transaction. Statements are separated by a line
// holding "--bun:split". A migration that has shipped is never edited: a
// change to the schema is a new pair of files (`task db:new -- <name>`).
//
// The applied migrations are recorded in the table bun_migrations; the last
// name in it is the schema version. Two rules hold for every file: a
// migration is recorded only once it has run to the end, and a file written
// by a newer app is not opened. The third, the copy, is CopyBeforeChange.
type Schema struct {
	// Files holds the folder "migrations" with the scripts, usually an
	// embed.FS of the store package.
	Files fs.FS
	// Dir is where that folder is, from the repository root. Only the
	// migration tool uses it, to write a new pair of scripts.
	Dir string
	// CopyBeforeChange copies the file to
	// <path>.before-migration-<when>.bak before a migration or a rollback
	// touches a file that already has a schema; the last KeepBackups copies
	// are kept (backup.go).
	// It is set for data that cannot be made again (library.db) and left
	// off for the files that can (thumbs.db, vectors.db), which are large
	// and would only be copied to be thrown away (ADR 0031).
	CopyBeforeChange bool
	// PageSize, when not 0, is the page size the file is kept at, a power of
	// two from 512 to 65536; IncrementalVacuum keeps it in auto_vacuum
	// INCREMENTAL, so Shrink can give room back. Open sets both before the
	// first migration, and rebuilds a file that has others (layout.go).
	// vectors.db uses them: 32 KB pages hold 13 rows of 1,152 halves where
	// 4 KB pages hold one (ADR 0031, 0047 §6).
	PageSize          int
	IncrementalVacuum bool
}

// ErrNewerSchema means the file was written by a newer version of the app:
// it holds migrations this build does not know.
var ErrNewerSchema = errors.New("the file was written by a newer version of the app")

// NewerError is ErrNewerSchema with the first migration this build does not
// know.
type NewerError struct{ Name string }

func (e *NewerError) Error() string {
	return fmt.Sprintf("%v (it has migration %s)", ErrNewerSchema, e.Name)
}

func (e *NewerError) Is(target error) bool { return target == ErrNewerSchema }

// Migrator returns the migrator over the schema's migrations.
func (s Schema) Migrator(db *bun.DB) (*migrate.Migrator, error) {
	set, err := s.migrations()
	if err != nil {
		return nil, err
	}
	return migrate.NewMigrator(db, set, migrate.WithMarkAppliedOnSuccess(true)), nil
}

// migrations is the set of the schema's scripts.
func (s Schema) migrations() (*migrate.Migrations, error) {
	files, err := fs.Sub(s.Files, "migrations")
	if err != nil {
		return nil, err
	}
	set := migrate.NewMigrations(migrate.WithMigrationsDirectory(s.Dir))
	if err := set.Discover(files); err != nil {
		return nil, err
	}
	return set, nil
}

// Version is how many migrations the schema has: the format of the file
// this build writes, which the diagnostics page shows.
func (s Schema) Version() (int, error) {
	ups, err := fs.Glob(s.Files, "migrations/*.up.sql")
	return len(ups), err
}

// Migrate applies every migration that has not been applied yet and returns
// the names of the ones it ran. path is the database file, for the copy.
func (s Schema) Migrate(ctx context.Context, db *bun.DB, path string) ([]string, error) {
	return s.change(ctx, db, path, migrate.MigrationSlice.Unapplied, (*migrate.Migrator).Migrate)
}

// Rollback undoes the last group of migrations: the ones one Migrate call
// applied together.
func (s Schema) Rollback(ctx context.Context, db *bun.DB, path string) ([]string, error) {
	return s.change(ctx, db, path, migrate.MigrationSlice.Applied, (*migrate.Migrator).Rollback)
}

// change is what Migrate and Rollback share: the lock, the check for a newer
// schema, and the copy of a file that already holds one. affected picks the
// migrations the step would touch; with none, nothing happens at all.
func (s Schema) change(
	ctx context.Context, db *bun.DB, path string,
	affected func(migrate.MigrationSlice) migrate.MigrationSlice,
	step func(*migrate.Migrator, context.Context, ...migrate.MigrationOption) (*migrate.MigrationGroup, error),
) ([]string, error) {
	m, err := s.Migrator(db)
	if err != nil {
		return nil, err
	}
	if err := m.Init(ctx); err != nil {
		return nil, err
	}
	if err := m.Lock(ctx); err != nil {
		return nil, err
	}
	defer m.Unlock(ctx) //nolint:errcheck // nothing to do about a lock that would not release

	all, err := m.MigrationsWithStatus(ctx)
	if err != nil {
		return nil, err
	}
	if err := refuseNewer(ctx, m, all); err != nil {
		return nil, err
	}
	if len(affected(all)) == 0 {
		return []string{}, nil
	}
	if s.CopyBeforeChange && len(all.Applied()) > 0 { // an empty file holds nothing worth copying
		if err := backUp(ctx, db, path); err != nil {
			return nil, err
		}
	}
	group, err := step(m, ctx)
	return migrationNames(group), err
}

// refuseNewer fails when the file holds a migration this build does not know.
func refuseNewer(ctx context.Context, m *migrate.Migrator, known migrate.MigrationSlice) error {
	applied, err := m.AppliedMigrations(ctx)
	if err != nil {
		return err
	}
	names := map[string]bool{}
	for _, mig := range known {
		names[mig.Name] = true
	}
	for _, mig := range applied {
		if !names[mig.Name] {
			return &NewerError{Name: mig.Name}
		}
	}
	return nil
}

// backUp writes a complete, consistent copy of the file, whatever is still
// in its write-ahead log, under a new name, then drops the copies older than
// the last KeepBackups. The copy is written to a temporary name and renamed
// only once it is whole, so a failed copy never takes an earlier one's place.
func backUp(ctx context.Context, db *bun.DB, path string) error {
	name, err := nextBackupName(path, time.Now())
	if err != nil {
		return err
	}
	tmp := name + ".tmp"
	if err := removeIfThere(tmp); err != nil { // left by a copy that was stopped
		return err
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		_ = removeIfThere(tmp)
		return fmt.Errorf("copy the file before changing its schema: %w", err)
	}
	if err := os.Rename(tmp, name); err != nil {
		_ = removeIfThere(tmp)
		return err
	}
	return pruneBackups(path)
}

// pruneBackups drops the copies of the file older than the last KeepBackups.
// These are files the app made itself.
func pruneBackups(path string) error {
	all, err := Backups(path)
	if err != nil {
		return err
	}
	for len(all) > KeepBackups {
		if err := removeIfThere(all[0]); err != nil {
			return err
		}
		all = all[1:]
	}
	return nil
}

// removeIfThere removes a file the app made itself, when it is there.
func removeIfThere(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func migrationNames(group *migrate.MigrationGroup) []string {
	names := []string{}
	if group == nil {
		return names
	}
	for _, mig := range group.Migrations {
		names = append(names, mig.Name+"_"+mig.Comment)
	}
	return names
}
