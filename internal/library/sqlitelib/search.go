package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// The full-text index (ADR 0045). The triggers of the migration
// 20261127000020_search_index mark a file in search_due whenever a write
// changes its indexed text; markSubtree does it for the files below a
// folder that comes into or goes out of the library. The indexer reads the
// marks with SearchDue and writes the rows with SaveSearch.

// dueRow is one mark as SearchDue reads it.
type dueRow struct {
	Seq    int64 `bun:"seq"`
	FileID int64 `bun:"file_id"`
	Lib    bool  `bun:"lib"`
}

func (l *Library) SearchDue(ctx context.Context, limit int) ([]c.DueFile, error) {
	var rows []dueRow
	err := l.db.NewRaw(`SELECT d.seq, d.file_id, COALESCE(f.dir_id IN `+inLibraries+`, 0) AS lib
		FROM search_due AS d LEFT JOIN files AS f ON f.id = d.file_id
		ORDER BY d.seq LIMIT ?`, limit).Scan(ctx, &rows)
	return mapSlice(rows, func(r dueRow) c.DueFile {
		return c.DueFile{File: c.FileID(r.FileID), Mark: r.Seq, InLibrary: r.Lib}
	}), err
}

func (l *Library) SaveSearch(ctx context.Context, done []c.DueFile, docs []c.SearchDoc) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		written := map[c.FileID]bool{}
		for _, d := range docs {
			if err := writeSearchRow(ctx, tx, d); err != nil {
				return err
			}
			written[d.File] = true
		}
		for _, d := range done {
			if err := settle(ctx, tx, d, written[d.File]); err != nil {
				return err
			}
		}
		return nil
	})
}

// writeSearchRow writes a file's row, replacing the one it had, while the
// file exists: one purged since it was listed gets none.
func writeSearchRow(ctx context.Context, tx bun.Tx, d c.SearchDoc) error {
	_, err := tx.NewRaw(`INSERT OR REPLACE INTO search (rowid, name, note, tags, source, meta, sidecar, caption)
		SELECT ?, ?, ?, ?, ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM files WHERE id = ?)`,
		int64(d.File), d.Name, d.Note, d.Tags, d.Source, d.Meta, d.Sidecar, d.Caption, int64(d.File)).Exec(ctx)
	return err
}

// settle deletes the row of a done file that got none, and takes its mark
// off unless it was marked again since.
func settle(ctx context.Context, tx bun.Tx, d c.DueFile, written bool) error {
	if !written {
		if _, err := tx.NewRaw(`DELETE FROM search WHERE rowid = ?`, int64(d.File)).Exec(ctx); err != nil {
			return err
		}
	}
	_, err := tx.NewRaw(`DELETE FROM search_due WHERE file_id = ? AND seq <= ?`, int64(d.File), d.Mark).Exec(ctx)
	return err
}

// ResetSearch empties the index with FTS5's delete-all and marks every file.
func (l *Library) ResetSearch(ctx context.Context) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for _, q := range []string{
			`INSERT INTO search (search) VALUES ('delete-all')`,
			`DELETE FROM search_due`,
			`INSERT INTO search_due (file_id) SELECT id FROM files ORDER BY id`,
		} {
			if _, err := tx.NewRaw(q).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// coverageRow is what SearchCoverage counts.
type coverageRow struct {
	Files int `bun:"files"`
	Due   int `bun:"due"`
}

func (l *Library) SearchCoverage(ctx context.Context) (c.SearchCoverage, error) {
	var r coverageRow
	err := l.db.NewRaw(`SELECT COUNT(*) AS files, COUNT(d.file_id) AS due
		FROM files AS f LEFT JOIN search_due AS d ON d.file_id = f.id
		WHERE NOT f.missing AND f.deleted_at = 0 AND f.dir_id IN `+inLibraries).Scan(ctx, &r)
	return c.SearchCoverage{Files: r.Files, Indexed: r.Files - r.Due}, err
}

// markSubtree marks the files of a folder and of every folder below it:
// it came into the library or went out of it.
func markSubtree(ctx context.Context, db bun.IDB, dir int64) error {
	for _, q := range []string{
		`DELETE FROM search_due WHERE file_id IN (SELECT id FROM files WHERE dir_id IN ` + inSubtree + `)`,
		`INSERT INTO search_due (file_id) SELECT id FROM files WHERE dir_id IN ` + inSubtree + ` ORDER BY id`,
	} {
		if _, err := db.NewRaw(q, bun.List([]int64{dir}), true).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// setLibraryColumn sets own_library or excluded of a folder and, when the
// value changes, marks the files below it: they may come into the library
// or go out of it. ErrNoRow for an unknown folder.
func (l *Library) setLibraryColumn(ctx context.Context, column string, value any, id c.DirID) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().Model((*dirRow)(nil)).Set("? = ?", bun.Ident(column), value).
			Where("id = ?", int64(id)).Where("? IS NOT ?", bun.Ident(column), value).Exec(ctx)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		switch {
		case err != nil:
			return err
		case n > 0:
			return markSubtree(ctx, tx, int64(id))
		}
		return mustExist(ctx, tx, "dirs", int64(id))
	})
}
