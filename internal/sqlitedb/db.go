// Package sqlitedb is what the app's SQLite files have in common: how a file
// is opened and how its schema is changed (ADR 0029, 0031). library.db,
// thumbs.db and vectors.db each have a store package of their own, with
// their own migration files; they all open and migrate through this one.
package sqlitedb

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite" // the database/sql driver, registered as "sqlite"
)

// Open opens the file, creating it and its folder if needed, gives it the
// schema's page size and vacuum mode, and brings its schema up to date.
func Open(ctx context.Context, path string, schema Schema) (*bun.DB, error) {
	db, err := Connect(path)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := schema.applyLayout(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("lay out %s: %w", path, err)
	}
	if _, err := schema.Migrate(ctx, db, path); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}
	return db, nil
}

// Connect opens the file without touching its schema. The migration tool
// uses it; the stores use Open.
func Connect(path string) (*bun.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// WAL lets one part of the app read while another writes. A transaction
	// takes the write lock when it starts, so two writers queue up (for at
	// most busy_timeout) instead of failing halfway.
	opts := url.Values{}
	opts.Add("_pragma", "journal_mode(WAL)")
	opts.Add("_pragma", "synchronous(NORMAL)")
	opts.Add("_pragma", "foreign_keys(1)")
	opts.Add("_pragma", "busy_timeout(10000)")
	opts.Add("_txlock", "immediate")
	dsn := "file:" + filepath.ToSlash(path) + "?" + opts.Encode()

	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// ConnectReadOnly opens a file that must already be there, for reading
// only: nothing is created and nothing in it can be changed. The migration
// tool's status uses it.
func ConnectReadOnly(path string) (*bun.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("no database file at %s: %w", path, err)
	}
	opts := url.Values{}
	opts.Add("mode", "ro")
	opts.Add("_pragma", "busy_timeout(10000)")
	sqldb, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?"+opts.Encode())
	if err != nil {
		return nil, err
	}
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// connectImmutable opens a file that must be there and that nothing
// changes, a copy made before a migration: SQLite takes no lock and leaves
// no journal beside it, and reads no write-ahead log.
func connectImmutable(path string) (*bun.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("no database file at %s: %w", path, err)
	}
	opts := url.Values{}
	opts.Add("mode", "ro")
	opts.Add("immutable", "1")
	sqldb, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?"+opts.Encode())
	if err != nil {
		return nil, err
	}
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// IDs turns typed IDs into what a query takes: bun.List(sqlitedb.IDs(ids)).
func IDs[T ~int64](in []T) []int64 {
	out := make([]int64, len(in))
	for i, v := range in {
		out[i] = int64(v)
	}
	return out
}

// Typed is the way back: the IDs a query read, as their type.
func Typed[T ~int64](in []int64) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}
