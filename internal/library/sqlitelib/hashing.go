package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// Hashing in Go (ADR 0043): the MD5 of the files the worker's probe never
// reads, for file identity and the exact duplicates.

// missingTwin says whether the file f is fresh and has the size of a
// missing file, not deleted, with an MD5: one a new file may be. The sizes
// are a subquery that does not depend on f, so SQLite reads them once
// through files_missing, whose condition missing = TRUE repeats here.
const missingTwin = `(f.fresh AND f.size IN (SELECT m.size FROM files AS m
	WHERE m.missing = TRUE AND m.deleted_at = 0 AND m.md5 <> ''))`

func (l *Library) Unhashed(ctx context.Context, skip []string, maxSize int64) ([]c.File, error) {
	var rows []fileRow
	if err := unhashedQuery(l.db.NewSelect().Model(&rows), skip, maxSize).Scan(ctx); err != nil {
		return nil, err
	}
	return mapSlice(rows, fileRow.file), nil
}

// unhashedQuery picks the files Unhashed lists: those with no MD5, not
// missing or deleted, and not of the extensions skip; a new file with the
// size of a missing one first, then the library's up to maxSize, smallest
// first. A file that is not missing is never its own twin.
func unhashedQuery(sel *bun.SelectQuery, skip []string, maxSize int64) *bun.SelectQuery {
	sel = sel.Where("f.md5 = ''").Where("NOT f.missing").Where("f.deleted_at = 0")
	if len(skip) > 0 {
		sel = sel.Where("f.ext NOT IN (?)", bun.List(skip))
	}
	// In the library as sites and batches count it: marked or below a
	// marked folder, not excluded; hidden files too, as for duplicates.
	sel = sel.WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where(missingTwin).WhereGroup(" OR ", func(q *bun.SelectQuery) *bun.SelectQuery {
			q = q.Where("f.dir_id IN " + inLibraries)
			if maxSize > 0 {
				q = q.Where("f.size <= ?", maxSize)
			}
			return q
		})
	})
	return sel.OrderExpr(missingTwin+" DESC").Order("f.size", "f.id")
}

func (l *Library) SetMD5(ctx context.Context, f c.File, md5 string) (bool, error) {
	wrote := false
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(f.ID)); err != nil {
			return err
		}
		res, err := tx.NewUpdate().Model((*fileRow)(nil)).Set("md5 = ?", md5).
			Where("id = ?", int64(f.ID)).Where("md5 = ''").
			Where("size = ?", f.Size).Where("modified_at = ?", nanos(f.ModifiedAt)).Exec(ctx)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		wrote = n > 0
		return err
	})
	return wrote, err
}
