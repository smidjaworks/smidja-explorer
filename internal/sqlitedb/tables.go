package sqlitedb

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/uptrace/bun"
)

// What each table of a file takes on disk (board 70, Settings › Storage):
// SQLite's dbstat table sums the pages of each b-tree, and every index is
// counted with its table. A full-text table's shadow tables (<name>_data,
// <name>_idx, ...) count as the full-text table. dbstat reads every page of
// the file: on a large library it takes seconds, so it runs in the
// background and never while a page waits.

// TableBytes is one table and the bytes of its pages, its indexes in.
type TableBytes struct {
	Name  string
	Bytes int64
}

// btreeRow is one b-tree of dbstat, with the table it belongs to.
type btreeRow struct {
	Name  string `bun:"name"`
	Table string `bun:"tbl"`
	Bytes int64  `bun:"bytes"`
}

// btrees is every b-tree of the main file with its bytes and its table; the
// file's own schema b-tree belongs to no table and is named by dbstat.
const btrees = `SELECT d.name AS name, COALESCE(m.tbl_name, d.name) AS tbl, SUM(d.pgsize) AS bytes
	FROM dbstat AS d LEFT JOIN sqlite_schema AS m ON m.name = d.name
	WHERE d.aggregate = TRUE
	GROUP BY d.name`

// virtualTables lists the full-text and other virtual tables of the file.
const virtualTables = `SELECT name FROM sqlite_schema WHERE type = 'table' AND sql LIKE 'CREATE VIRTUAL TABLE%'`

// TableSpace returns the bytes of each table of the file, its indexes and
// shadow tables in, largest first and then by name.
func TableSpace(ctx context.Context, db bun.IDB) ([]TableBytes, error) {
	var rows []btreeRow
	if err := db.NewRaw(btrees).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	var virtual []string
	if err := db.NewRaw(virtualTables).Scan(ctx, &virtual); err != nil {
		return nil, err
	}
	sums := map[string]int64{}
	for _, r := range rows {
		sums[ownerOf(r.Table, virtual)] += r.Bytes
	}
	out := make([]TableBytes, 0, len(sums))
	for name, bytes := range sums {
		out = append(out, TableBytes{Name: name, Bytes: bytes})
	}
	slices.SortFunc(out, func(a, b TableBytes) int {
		if a.Bytes != b.Bytes {
			return cmp.Compare(b.Bytes, a.Bytes)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out, nil
}

// ownerOf is the virtual table a shadow table belongs to, or the table
// itself.
func ownerOf(table string, virtual []string) string {
	for _, v := range virtual {
		if strings.HasPrefix(table, v+"_") {
			return v
		}
	}
	return table
}
