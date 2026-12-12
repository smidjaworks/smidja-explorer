package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// What the library's pictures and its own tables take (board 70, Settings
// › Storage): sums in library.db, no walk of the disk.

// extRow is one extension's files and bytes.
type extRow struct {
	Ext   string `bun:"ext"`
	Files int    `bun:"files"`
	Bytes int64  `bun:"bytes"`
}

// ExtSpace sums the files below a library folder by extension: those in
// the library, on disk and not deleted, hidden ones too;
// nsfw says whether those that count as NSFW.
func (l *Library) ExtSpace(ctx context.Context, dir c.DirID, nsfw c.NsfwChoice) ([]c.ExtSpace, error) {
	var rows []extRow
	err := l.db.NewSelect().Model((*fileRow)(nil)).
		ColumnExpr("f.ext AS ext, count(*) AS files, COALESCE(SUM(f.size), 0) AS bytes").
		Where("f.deleted_at = 0").Where("NOT f.missing").
		Where("f.dir_id IN "+inLibrarySubtree, bun.List([]int64{int64(dir)}), true).
		Apply(func(q *bun.SelectQuery) *bun.SelectQuery { return takesNsfw(q, nsfw) }).
		Group("f.ext").OrderExpr("bytes DESC, ext").Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make([]c.ExtSpace, len(rows))
	for i, r := range rows {
		out[i] = c.ExtSpace(r)
	}
	return out, nil
}

// TableSpace is what each table of library.db takes, from SQLite's dbstat.
func (l *Library) TableSpace(ctx context.Context) ([]c.TableSpace, error) {
	tables, err := sqlitedb.TableSpace(ctx, l.db)
	if err != nil {
		return nil, err
	}
	out := make([]c.TableSpace, len(tables))
	for i, t := range tables {
		out[i] = c.TableSpace(t)
	}
	return out, nil
}
