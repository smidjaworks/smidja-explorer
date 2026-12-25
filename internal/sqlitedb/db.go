// Package sqlitedb is what the app's SQLite files have in common: how a file
// is opened and how its schema is changed (ADR 0029, 0031). library.db,
// thumbs.db and vectors.db each have a store package of their own, with
// their own migration files; they all open and migrate through this one.
// Each schema starts from a baseline; baseline.go adopts a file made before
// it, which records the migrations the baseline replaced.
//
// Four files open through it: library.db, thumbs.db, vectors.db and
// textvectors.db. OpenEmbedded (embedded.go) opens a database a file of the
// owner's carries (.clip's) from its bytes in memory, read only and
// defensive (ADR 0056). The copies of library.db and the restore of one are
// backup.go, scheduled.go (those in a folder the owner chose) and
// restore.go; dbcopy names them and keeps restore.json, the restore waiting
// for the next start, and copies-folder.json, where they go (board 122). Every query of a file
// Open opened is counted in internal/metrics under the file's name, and as
// slow past REFLIB_SLOW_QUERY_MS or 250 ms (slowlog.go, ADR 0075).
//
// A schema: Schema and its migrations (migrate.go), what a file holds of it,
// read without a change (state.go), the lock its changes take (lock.go), and the page size and journal it asks
// for (layout.go). A file's health: the check at the opening (check.go), the
// whole check (integrity.go), what an error says of the disk (fault.go), and
// a damaged file set aside (aside.go). Its upkeep: the write-ahead log
// folded in (checkpoint.go), the free space given back (space.go), the space
// by table (tables.go) and the IDs never given twice (ids.go). For the
// stores' queries: Store, what each store package embeds (store.go), Limit
// (limit.go), EachChunk (chunk.go), the folding functions given to SQLite
// (fold.go), and an argument Bun could not form logged (formlog.go).
package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite" // the database/sql driver, registered as "sqlite"

	"reflib/internal/applog"
)

var logger = applog.For("db")

// Open opens the file, creating it and its folder if needed, gives it the
// schema's page size and vacuum mode, and brings its schema up to date.
// Its queries are counted in the metrics under its name (slowlog.go).
//
// The write-ahead log is copied into the file in the background
// (CheckpointEvery); the store closes the file with Close.
func Open(ctx context.Context, path string, schema Schema) (*bun.DB, error) {
	db, err := connect(path, true)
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
	store := withMetrics(db, path) // the store's queries from here on, not the migrations or the checkpoints
	startCheckpoints(store, db, CheckpointEvery)
	return store, nil
}

// Connect opens the file without touching its schema. The migration tool
// uses it; the stores use Open. SQLite copies the log into the file itself.
func Connect(path string) (*bun.DB, error) { return connect(path, false) }

// connect opens the file; inBackground leaves the copying of the log to
// the checkpointer.
func connect(path string, inBackground bool) (*bun.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// WAL lets one part of the app read while another writes. A transaction
	// takes the write lock when it starts, so two writers queue up (for at
	// most busy_timeout) instead of failing halfway. For a store the log is
	// copied into the file in the background (CheckpointEvery), not by a
	// writer.
	//
	// Reads go through a memory map of the file, shared by every connection
	// and the system's cache: with SQLite's own cache of 2 MB a connection
	// read the pages of a large library again from the file at each count.
	opts := url.Values{}
	opts.Add("_pragma", "journal_mode(WAL)")
	opts.Add("_pragma", "synchronous(NORMAL)")
	opts.Add("_pragma", "foreign_keys(1)")
	opts.Add("_pragma", "busy_timeout(10000)")
	opts.Add("_pragma", fmt.Sprintf("mmap_size(%d)", mmapSize))
	if inBackground {
		opts.Add("_pragma", "wal_autocheckpoint(0)")
	}
	opts.Add("_txlock", "immediate")
	dsn := fileURI(path, opts)

	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	return withSlowLog(newDB(sqldb)), nil
}

// fileURI is the URI SQLite opens the file at path by, with opts. SQLite
// reads %HH in the path as an escape and ends it at '?' or '#', which a
// folder's name on Windows may hold: those three are escaped.
func fileURI(path string, opts url.Values) string {
	escaped := strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23").Replace(filepath.ToSlash(path))
	return "file:" + escaped + "?" + opts.Encode()
}

// mmapSize is how much of a file is read through the memory map: 1 GiB,
// address space only, of a 64-bit process.
const mmapSize = 1 << 30

// ConnectReadOnly opens a file that must already be there, for reading
// only: nothing is created and nothing in it can be changed. The migration
// tool's status uses it.
func ConnectReadOnly(path string) (*bun.DB, error) {
	return openReadOnly(path, "_pragma", "busy_timeout(10000)")
}

// connectImmutable opens a file that must be there and that nothing
// changes, a copy made before a migration: SQLite takes no lock and leaves
// no journal beside it, and reads no write-ahead log.
func connectImmutable(path string) (*bun.DB, error) {
	return openReadOnly(path, "immutable", "1")
}

// openReadOnly opens a file that must be there for reading only, with one
// option more.
func openReadOnly(path, option, value string) (*bun.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("no database file at %s: %w", path, err)
	}
	opts := url.Values{}
	opts.Add("mode", "ro")
	opts.Add(option, value)
	sqldb, err := sql.Open("sqlite", fileURI(path, opts))
	if err != nil {
		return nil, err
	}
	return newDB(sqldb), nil
}

// Exists reports whether a database file is at path: anything there but a
// path that is not (an error reading it counts as there, so a database
// that cannot be read is not taken for none).
func Exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// newDB is bun over sqldb, with the log of a value bun could not write.
func newDB(sqldb *sql.DB) *bun.DB {
	return bun.NewDB(sqldb, sqlitedialect.New()).WithQueryHook(formLog{})
}
