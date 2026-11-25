package sqlitedb

import (
	"context"

	"github.com/uptrace/bun"
)

// The size of a file and the room in it that deleted rows left (ADR 0031,
// amended 2026-11-25). A file whose schema sets auto_vacuum to INCREMENTAL
// gives that room back to the disk with Shrink, a few pages at a time, so
// no write waits long behind it; in any other file Shrink frees nothing.

// pragmaInt reads a pragma that answers with one number: a fixed query.
func pragmaInt(ctx context.Context, db bun.IDB, query string) (int64, error) {
	var n int64
	err := db.NewRaw(query).Scan(ctx, &n)
	return n, err
}

// Space returns the size of the file and the bytes of its free pages, as
// the database sees them: pages still in the write-ahead log count.
func Space(ctx context.Context, db bun.IDB) (size, free int64, err error) {
	page, err := pragmaInt(ctx, db, "PRAGMA page_size")
	if err != nil {
		return 0, 0, err
	}
	pages, err := pragmaInt(ctx, db, "PRAGMA page_count")
	if err != nil {
		return 0, 0, err
	}
	freePages, err := pragmaInt(ctx, db, "PRAGMA freelist_count")
	if err != nil {
		return 0, 0, err
	}
	return pages * page, freePages * page, nil
}

// Shrink gives up to step bytes of free pages back to the disk and returns
// the bytes still free. A step that ends with none free also empties the
// write-ahead log, so the file on disk is the smaller size at once.
func Shrink(ctx context.Context, db *bun.DB, step int64) (int64, error) {
	page, err := pragmaInt(ctx, db, "PRAGMA page_size")
	if err != nil {
		return 0, err
	}
	pages := max(step/page, 1)
	if _, err := db.NewRaw("PRAGMA incremental_vacuum(?)", pages).Exec(ctx); err != nil {
		return 0, err
	}
	_, free, err := Space(ctx, db)
	if err != nil || free > 0 {
		return free, err
	}
	_, err = db.NewRaw("PRAGMA wal_checkpoint(TRUNCATE)").Exec(ctx)
	return 0, err
}
