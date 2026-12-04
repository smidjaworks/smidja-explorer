package sqlitedb

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
)

// After an older copy of a file takes its place, the IDs it hands out next
// must not be ones the files beside it still key rows by (review
// 2026-12-04, A5): its AUTOINCREMENT sequence is raised past the highest
// such ID, so a new row never reads another's data.

// HighestIn is the highest value of the column in any table of the closed
// file at path that has it, read only; 0 when no table has it, or there is
// no file.
func HighestIn(ctx context.Context, path, column string) (int64, error) {
	if !Exists(path) {
		return 0, nil
	}
	db, err := ConnectReadOnly(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var tables []string
	err = db.NewSelect().TableExpr("sqlite_master AS m").
		ColumnExpr("m.name").
		Where("m.type = 'table'").
		Where("EXISTS (SELECT 1 FROM pragma_table_info(m.name) AS c WHERE c.name = ?)", column).
		Scan(ctx, &tables)
	if err != nil {
		return 0, err
	}
	var high int64
	for _, table := range tables {
		var n int64
		if err := db.QueryRowContext(ctx, "SELECT coalesce(max(?), 0) FROM ?", bun.Ident(column), bun.Ident(table)).Scan(&n); err != nil {
			return 0, fmt.Errorf("%s.%s: %w", table, column, err)
		}
		high = max(high, n)
	}
	return high, nil
}

// RaiseSequence makes the next ID the closed file at path hands out in
// table, an AUTOINCREMENT table, greater than floor. It says whether it
// raised it.
func RaiseSequence(ctx context.Context, path, table string, floor int64) (bool, error) {
	if floor <= 0 {
		return false, nil
	}
	db, err := Connect(path)
	if err != nil {
		return false, err
	}
	defer db.Close()
	var seq int64
	err = db.QueryRowContext(ctx, "SELECT coalesce(max(seq), 0) FROM sqlite_sequence WHERE name = ?", table).Scan(&seq)
	if err != nil || seq >= floor {
		return false, err
	}
	res, err := db.ExecContext(ctx, "UPDATE sqlite_sequence SET seq = ? WHERE name = ?", floor, table)
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_, err = db.ExecContext(ctx, "INSERT INTO sqlite_sequence (name, seq) VALUES (?, ?)", table, floor)
	}
	return err == nil, err
}
