// Package sqlitelib is contracts.Library in a SQLite file, library.db
// (ADR 0003, 0029). It uses Bun over the pure-Go driver, so the app still
// builds without cgo.
//
// How the package is laid out:
//
//   - migrations/ holds the schema as numbered SQL files, each with an up
//     and a down script. They are compiled into the app and applied by Open.
//   - models.go holds one struct per table and the conversions to and from
//     the contracts types. Nothing outside this package sees a model.
//   - the other files implement one part of contracts.Library each.
//
// Every method that writes more than one statement runs in a transaction.
// Queries go through Bun's builder; SQL is written by hand only where the
// builder has no form for it (the recursive folder walks).
package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite" // the database/sql driver, registered as "sqlite"

	c "reflib/internal/contracts"
)

// FileName is the name of the library's file inside the data folder.
const FileName = "library.db"

// Library implements contracts.Library. Create it with Open.
type Library struct {
	db    *bun.DB
	clock func() time.Time

	mu      sync.Mutex
	visible map[c.FileID]int // file -> position in the last SetVisible call; never stored
}

var _ c.Library = (*Library)(nil)

// Open opens the library file, creating it and its folder if needed, and
// brings its schema up to date.
func Open(ctx context.Context, path string) (*Library, error) {
	db, err := connect(path)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if _, err := Migrate(ctx, db, path); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}
	return &Library{db: db, clock: time.Now, visible: map[c.FileID]int{}}, nil
}

// Connect opens the file without touching its schema. The migration tool
// uses it; the app uses Open.
func Connect(path string) (*bun.DB, error) { return connect(path) }

func connect(path string) (*bun.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// WAL lets the grid read while the scanner writes. A transaction takes
	// the write lock when it starts, so two writers queue up (for at most
	// busy_timeout) instead of failing halfway.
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

// Close flushes and closes the file.
func (l *Library) Close() error { return l.db.Close() }

// SetClock replaces the clock used for every timestamp. Tests use it.
func (l *Library) SetClock(now func() time.Time) { l.clock = now }

// inTx runs fn in one transaction: all of it is written, or none.
func (l *Library) inTx(ctx context.Context, fn func(ctx context.Context, tx bun.Tx) error) error {
	return l.db.RunInTx(ctx, nil, fn)
}

// found turns "no such row" into the error the contracts name.
func found(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return c.ErrNoRow
	}
	return err
}

// exists reports whether a table has a row with this ID.
func exists(ctx context.Context, db bun.IDB, table string, id int64) (bool, error) {
	return db.NewSelect().TableExpr(table).Where("id = ?", id).Exists(ctx)
}

// mustExist is exists as an error.
func mustExist(ctx context.Context, db bun.IDB, table string, id int64) error {
	ok, err := exists(ctx, db, table, id)
	if err == nil && !ok {
		return c.ErrNoRow
	}
	return err
}

// changed turns "the statement matched no row" into ErrNoRow.
func changed(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return c.ErrNoRow
	}
	return nil
}
