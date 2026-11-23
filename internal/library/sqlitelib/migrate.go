package sqlitelib

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// The schema lives in migrations/ as pairs of files:
//
//	<yyyymmddhhmmss>_<name>.tx.up.sql     applies the change
//	<yyyymmddhhmmss>_<name>.tx.down.sql   undoes it
//
// ".tx" runs the file in one transaction. Statements are separated by a line
// holding "--bun:split". A migration that has shipped is never edited: a
// change to the schema is a new pair of files (`task db:new -- <name>`).
//
// The applied migrations are recorded in the table bun_migrations; the last
// name in it is the schema version. Three rules protect the owner's data:
// a migration is recorded only once it has run to the end; the file is
// copied before anything is applied to or rolled back from a library that
// already holds a schema; and a library written by a newer app is not opened.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrationsDir is where the migration files are, from the repository root.
const MigrationsDir = "internal/library/sqlitelib/migrations"

// ErrNewerSchema means the file was written by a newer version of the app:
// it holds migrations this build does not know.
var ErrNewerSchema = errors.New("the library was written by a newer version of the app")

// Migrator returns the migrator over the migrations compiled into the app.
func Migrator(db *bun.DB) (*migrate.Migrator, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	set := migrate.NewMigrations(migrate.WithMigrationsDirectory(MigrationsDir))
	if err := set.Discover(files); err != nil {
		return nil, err
	}
	return migrate.NewMigrator(db, set, migrate.WithMarkAppliedOnSuccess(true)), nil
}

// Migrate applies every migration that has not been applied yet and returns
// the names of the ones it ran. path is the library's file, for the copy.
func Migrate(ctx context.Context, db *bun.DB, path string) ([]string, error) {
	return change(ctx, db, path, migrate.MigrationSlice.Unapplied, (*migrate.Migrator).Migrate)
}

// Rollback undoes the last group of migrations: the ones one Migrate call
// applied together.
func Rollback(ctx context.Context, db *bun.DB, path string) ([]string, error) {
	return change(ctx, db, path, migrate.MigrationSlice.Applied, (*migrate.Migrator).Rollback)
}

// change is what Migrate and Rollback share: the lock, the check for a newer
// schema, and the copy of a library that already holds one. affected picks
// the migrations the step would touch; with none, nothing happens at all.
func change(
	ctx context.Context, db *bun.DB, path string,
	affected func(migrate.MigrationSlice) migrate.MigrationSlice,
	step func(*migrate.Migrator, context.Context, ...migrate.MigrationOption) (*migrate.MigrationGroup, error),
) ([]string, error) {
	m, err := Migrator(db)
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
	if len(all.Applied()) > 0 { // an empty file holds nothing worth copying
		if err := copyTo(ctx, db, path+BackupSuffix); err != nil {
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
			return fmt.Errorf("%w (it has migration %s)", ErrNewerSchema, mig.Name)
		}
	}
	return nil
}

// BackupSuffix is added to the library's file name for the copy made before
// its schema is changed.
const BackupSuffix = ".before-migration.bak"

// copyTo writes a complete, consistent copy of the library, whatever is
// still in its write-ahead log. It replaces the copy from last time.
func copyTo(ctx context.Context, db *bun.DB, backup string) error {
	if err := os.Remove(backup); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", backup); err != nil {
		return fmt.Errorf("copy the library before changing its schema: %w", err)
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
