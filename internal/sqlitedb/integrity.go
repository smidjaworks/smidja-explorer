package sqlitedb

import (
	"context"

	"github.com/uptrace/bun"
)

// IntegrityCheck runs SQLite's full check on a file, on a read connection,
// one table with its indexes at a time so that progress can say how far it
// is, then the quick check of the whole file for the pages no table owns.
// progress is told the steps done of all of them. A file found damaged is a
// *DamagedError with the first problem.
func IntegrityCheck(ctx context.Context, path string, progress func(done, total int)) error {
	db, err := ConnectReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	tables, err := tablesOf(ctx, db)
	if err != nil {
		return checkFailed(path, err)
	}
	total := len(tables) + 1
	for i, name := range tables {
		progress(i, total)
		if err := checkRows(ctx, db, path, "PRAGMA integrity_check(?)", bun.Ident(name)); err != nil {
			return err
		}
	}
	progress(len(tables), total)
	if err := checkRows(ctx, db, path, "PRAGMA quick_check"); err != nil {
		return err
	}
	progress(total, total)
	return nil
}

// tablesOf lists the tables of the file that are stored in it: the virtual
// tables are left out, their shadow tables are in.
func tablesOf(ctx context.Context, db *bun.DB) ([]string, error) {
	var names []string
	err := db.NewSelect().TableExpr("sqlite_schema").Column("name").
		Where("type = 'table'").Where("rootpage > 0").OrderExpr("name").Scan(ctx, &names)
	return names, err
}
