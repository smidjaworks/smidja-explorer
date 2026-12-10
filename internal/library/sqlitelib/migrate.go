package sqlitelib

import (
	"embed"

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
var Schema = sqlitedb.Schema{Files: migrationFiles, Dir: MigrationsDir, CopyBeforeChange: true, Replaces: replaced}

// ErrNewerSchema means the file was written by a newer version of the app:
// it holds migrations this build does not know.
var ErrNewerSchema = sqlitedb.ErrNewerSchema
