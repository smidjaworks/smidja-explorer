// Package sqlitelib is contracts.Library in a SQLite file, library.db
// (ADR 0003, 0029). It uses Bun over the pure-Go driver, so the app still
// builds without cgo.
//
// How the package is laid out:
//
//   - migrations/ holds the schema as numbered SQL files, each with an up
//     and a down script. They are compiled into the app and applied by Open.
//   - each table has one struct, its model, with the conversions to and from
//     the contracts types: the first of them in models.go (the files, their
//     sources, the tags, the jobs, the pins and the palettes), the others in
//     the file of their part. Nothing outside this package sees a model.
//   - namerule.go makes the keys of names and paths again when the library
//     is opened under the other name rule than it was made by (ADR 0011).
//   - nsfw.go has the marks NSFW and the one condition every query that
//     takes a c.NsfwChoice puts them in (ADR 0079).
//   - the other files implement one part of contracts.Library each.
//
// Every method that writes more than one statement runs in a transaction.
// Queries go through Bun's builder; SQL is written by hand only where the
// builder has no form for it or hides it (the recursive folder walks, the
// upserts and marks that select what they write, the full-text index, the
// joins whose order matters), in the method that runs it or in a constant
// beside it, never joined from input.
package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/library/changes"
	"reflib/internal/sqlitedb"
)

// FileName is the name of the library's file inside the data folder.
const FileName = "library.db"

// Library implements contracts.Library. Create it with Open.
type Library struct {
	db    *bun.DB
	path  string // of library.db, for its scheduled copies
	clock func() time.Time

	mu      sync.Mutex
	visible map[c.FileID]int // file -> position in the last SetVisible call; never stored

	seqIDs sequenceIDs // the IDs given to sequences

	changes changes.Teller // tells each write's areas (ADR 0051)
}

var _ c.Library = (*Library)(nil)

// Open opens the library file, creating it and its folder if needed, and
// brings its schema up to date; keys made by the other name rule are made
// again (namerule.go).
func Open(ctx context.Context, path string) (*Library, error) {
	db, err := sqlitedb.Open(ctx, path, Schema)
	if err != nil {
		return nil, err
	}
	if err := keepNameRule(ctx, db, c.NamesFoldCase()); err != nil {
		return nil, errors.Join(fmt.Errorf("make the library's keys for the name rule: %w", err), sqlitedb.Close(db))
	}
	return &Library{db: db, path: path, clock: time.Now, visible: map[c.FileID]int{}}, nil
}

// ScheduledCopy writes a whole copy of the file beside it, or in the folder
// the owner chose (sqlitedb/dbcopy), named as a scheduled copy, and keeps
// the last keep of them (ADR 0058, board 122). The start-up window offers
// the newest sound one when the file is damaged. It returns the copy's name.
func (l *Library) ScheduledCopy(ctx context.Context, keep int) (string, error) {
	return sqlitedb.BackUpScheduled(ctx, l.db, l.path, keep)
}

// Close flushes and closes the file.
func (l *Library) Close() error { return sqlitedb.Close(l.db) }

// OnChange sets the function told of each write's areas (ADR 0051).
func (l *Library) OnChange(fn func(c.Change)) { l.changes.OnChange(fn) }

// LastMarked is the Seq of the last write that marked any of the areas.
func (l *Library) LastMarked(areas c.Area) uint64 { return l.changes.LastMarked(areas) }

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

// setColumn sets one column of the row of model M with this ID; ErrNoRow
// when there is none. The column is a name written in this package.
func setColumn[M any](ctx context.Context, db bun.IDB, column string, value any, id int64) error {
	return changed(db.NewUpdate().Model((*M)(nil)).
		Set("? = ?", bun.Ident(column), value).Where("id = ?", id).Exec(ctx))
}

// rowsOfFile reads the rows of model R that belong to one file, in order,
// as T.
func rowsOfFile[R, T any](ctx context.Context, db bun.IDB, file c.FileID, order string, as func(R) T) ([]T, error) {
	var rows []R
	if err := db.NewSelect().Model(&rows).Where("file_id = ?", int64(file)).Order(order).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, as), nil
}

// rowsByFile reads the rows of model R that belong to the files, as T by
// file, each file's in the order of compare; of gives a row's file and T.
func rowsByFile[R, T any](
	ctx context.Context, db bun.IDB, files []c.FileID, of func(R) (int64, T), compare func(a, b T) int,
) (map[c.FileID][]T, error) {
	out := map[c.FileID][]T{}
	err := eachChunk(files, func(part []int64) error {
		var rows []R
		if err := db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			file, t := of(r)
			out[c.FileID(file)] = append(out[c.FileID(file)], t)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for file := range out {
		slices.SortFunc(out[file], compare)
	}
	return out, nil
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

// readTx runs fn in one read transaction: every statement of it reads the
// library as it was at its first. It takes no write lock (a read-only
// transaction begins DEFERRED whatever _txlock says).
func (l *Library) readTx(ctx context.Context, fn func(ctx context.Context, tx bun.Tx) error) error {
	return l.db.RunInTx(ctx, &sql.TxOptions{ReadOnly: true}, fn)
}
