package sqlitelib

import (
	"context"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Hashing in Go (ADR 0043): the MD5 of the files the worker's probe never
// reads, for file identity and the exact duplicates.

// missingTwin says whether the file f is fresh and has the size of a
// missing file, not deleted, with an MD5: one a new file may be. The sizes
// are a subquery that does not depend on f, so SQLite reads them once
// through files_missing, whose condition missing = TRUE repeats here.
const missingTwin = `(f.fresh AND f.size IN (SELECT m.size FROM files AS m
	WHERE m.missing = TRUE AND m.deleted_at = 0 AND m.md5 <> ''))`

func (l *Library) UnhashedTwins(ctx context.Context, skip []string) ([]c.File, error) {
	var rows []fileRow
	if err := twinsQuery(l.db.NewSelect().Model(&rows), skip).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, fileRow.file), nil
}

func (l *Library) Unhashed(ctx context.Context, skip []string, maxSize int64, after c.HashCursor, limit int) ([]c.File, error) {
	var rows []fileRow
	if err := unhashedQuery(l.db.NewSelect().Model(&rows), skip, maxSize, after, limit).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, fileRow.file), nil
}

func (l *Library) CountUnhashed(ctx context.Context, skip []string, maxSize int64) (int, error) {
	n, err := unhashedCountQuery(l.db.NewSelect().Model((*fileRow)(nil)), skip, maxSize).Count(ctx)
	return int(n), err
}

// unhashedCountQuery is the files of every page of Unhashed, read through
// files_unhashed alone.
func unhashedCountQuery(sel *bun.SelectQuery, skip []string, maxSize int64) *bun.SelectQuery {
	return unhashedLibrary(sel, skip, maxSize)
}

// unhashedOnDisk keeps the files with no MD5, on disk, not deleted, not
// of the extensions skip and not a metadata file beside the pictures (the
// app's own and XMP sidecars, contracts.IsCompanionName), which nothing
// compares (ADR 0061 §5, review 2026-12-04 D29). Its md5 = ” is the condition of the
// partial index files_unhashed, so SQLite can read them through it.
func unhashedOnDisk(sel *bun.SelectQuery, skip []string) *bun.SelectQuery {
	sel = sel.Where("f.md5 = ''").Where("NOT f.missing").Where("f.deleted_at = 0").
		Where("NOT (f.ext = ? OR (f.ext = 'json' AND f.name_key LIKE ?))", c.FileExt(c.XMPSuffix), "%"+c.AppMetaSuffix)
	if len(skip) > 0 {
		sel = sel.Where("f.ext NOT IN (?)", bun.List(skip))
	}
	return sel
}

// twinsQuery picks the files UnhashedTwins lists. A file that is not
// missing is never its own twin.
func twinsQuery(sel *bun.SelectQuery, skip []string) *bun.SelectQuery {
	return unhashedOnDisk(sel, skip).Where(missingTwin).Order("f.size", "f.id")
}

// unhashedQuery picks a page of the files Unhashed lists: in the library
// as sites and batches count it (marked or below a marked folder, not
// excluded; hidden files too, as for duplicates), up to maxSize, after
// the cursor, through files_unhashed in its order.
func unhashedQuery(sel *bun.SelectQuery, skip []string, maxSize int64, after c.HashCursor, limit int) *bun.SelectQuery {
	sel = unhashedLibrary(sel, skip, maxSize)
	if after != (c.HashCursor{}) {
		sel = sel.Where("(f.size, f.id) > (?, ?)", after.Size, int64(after.ID))
	}
	return sel.Apply(sqlitedb.Limit(limit)).Order("f.size", "f.id")
}

// unhashedLibrary keeps the library's files with no MD5 up to maxSize. The
// unary + keeps SQLite from reading them by the folders, which hold nearly
// every file, rather than by files_unhashed.
func unhashedLibrary(sel *bun.SelectQuery, skip []string, maxSize int64) *bun.SelectQuery {
	sel = unhashedOnDisk(sel, skip).Where("+f.dir_id IN " + inLibraries)
	if maxSize > 0 {
		sel = sel.Where("f.size <= ?", maxSize)
	}
	return sel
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
