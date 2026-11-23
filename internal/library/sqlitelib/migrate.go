package sqlitelib

import (
	"context"
	"embed"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"reflib/internal/sqlitedb"
)

// The schema lives in migrations/ as pairs of up and down scripts; the form
// of the files and the rules are on sqlitedb.Schema. All three rules that
// protect the owner's data apply to the library: a migration is recorded
// only once it has run to the end; the file is copied before anything is
// applied to or rolled back from a library that already holds a schema; and
// a library written by a newer app is not opened.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrationsDir is where the migration files are, from the repository root.
const MigrationsDir = "internal/library/sqlitelib/migrations"

// Schema is the schema of library.db.
var Schema = sqlitedb.Schema{Files: migrationFiles, Dir: MigrationsDir, CopyBeforeChange: true}

// ErrNewerSchema means the file was written by a newer version of the app:
// it holds migrations this build does not know.
var ErrNewerSchema = sqlitedb.ErrNewerSchema

// BackupSuffix is added to the library's file name for the copy made before
// its schema is changed.
const BackupSuffix = sqlitedb.BackupSuffix

// Migrator returns the migrator over the migrations compiled into the app.
func Migrator(db *bun.DB) (*migrate.Migrator, error) { return Schema.Migrator(db) }

// Migrate applies every migration that has not been applied yet and returns
// the names of the ones it ran. path is the library's file, for the copy.
func Migrate(ctx context.Context, db *bun.DB, path string) ([]string, error) {
	return Schema.Migrate(ctx, db, path)
}

// Rollback undoes the last group of migrations: the ones one Migrate call
// applied together.
func Rollback(ctx context.Context, db *bun.DB, path string) ([]string, error) {
	return Schema.Rollback(ctx, db, path)
}
