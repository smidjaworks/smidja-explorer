package sqlitelib

import (
	"context"
	"encoding/json"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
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
	return conv.Map(rows, func(r dueRow) c.DueFile {
		return c.DueFile{File: c.FileID(r.FileID), Mark: r.Seq, InLibrary: r.Lib}
	}), err
}

// SaveSearch writes a chunk in two statements whatever its size, the rows
// and then the marks, besides one for each done file that gets no row.
func (l *Library) SaveSearch(ctx context.Context, done []c.DueFile, docs []c.SearchDoc) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := writeSearchRows(ctx, tx, docs); err != nil {
			return err
		}
		written := make(map[c.FileID]bool, len(docs))
		for _, d := range docs {
			written[d.File] = true
		}
		for _, d := range done {
			if err := dropSearchRow(ctx, tx, d, written[d.File]); err != nil {
				return err
			}
		}
		return takeMarksOff(ctx, tx, done)
	})
}

// writeSearchRows writes the files' rows in one statement, each replacing
// the one it had, while its file exists: one purged since it was listed
// gets none. The rows go in as one JSON array, a parameter.
func writeSearchRows(ctx context.Context, tx bun.Tx, docs []c.SearchDoc) error {
	if len(docs) == 0 {
		return nil
	}
	rows, err := json.Marshal(docs)
	if err != nil {
		return err
	}
	_, err = tx.NewRaw(`INSERT OR REPLACE INTO search (rowid, name, note, tags, source, meta, sidecar, caption)
		SELECT json_extract(d.value, '$.File'), json_extract(d.value, '$.Name'), json_extract(d.value, '$.Note'),
			json_extract(d.value, '$.Tags'), json_extract(d.value, '$.Source'), json_extract(d.value, '$.Meta'),
			json_extract(d.value, '$.Sidecar'), json_extract(d.value, '$.Caption')
		FROM json_each(?) AS d
		WHERE EXISTS (SELECT 1 FROM files WHERE id = json_extract(d.value, '$.File'))
		ORDER BY d.key`, string(rows)).Exec(ctx)
	return err
}

// dropSearchRow deletes the row of a done file that got none.
func dropSearchRow(ctx context.Context, tx bun.Tx, d c.DueFile, written bool) error {
	if written {
		return nil
	}
	_, err := tx.NewRaw(`DELETE FROM search WHERE rowid = ?`, int64(d.File)).Exec(ctx)
	return err
}

// takeMarksOff takes the done files' marks off in one statement. A file
// marked again since it was listed has a new seq (its mark is taken off
// and made again), so the seq listed no longer names its mark: it stays due.
func takeMarksOff(ctx context.Context, tx bun.Tx, done []c.DueFile) error {
	if len(done) == 0 {
		return nil
	}
	seqs := make([]int64, len(done))
	for i, d := range done {
		seqs[i] = d.Mark
	}
	_, err := tx.NewRaw(`DELETE FROM search_due WHERE seq IN (?)`, bun.List(seqs)).Exec(ctx)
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
