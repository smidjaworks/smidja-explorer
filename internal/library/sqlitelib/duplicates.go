package sqlitelib

import (
	"context"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// Duplicates (ADR 0043) and the purge of deleted rows (ADR 0024).

// duplicateAnswerRow is the owner's answer for two files offered as
// duplicates, the lower ID first.
type duplicateAnswerRow struct {
	bun.BaseModel `bun:"table:duplicate_answers,alias:da"`

	FileA      int64  `bun:"file_a,pk"`
	FileB      int64  `bun:"file_b,pk"`
	Answer     string `bun:"answer"`
	AnsweredAt int64  `bun:"answered_at"`
}

// hashRow is what DuplicateHashes reads of a file.
type hashRow struct {
	ID    int64  `bun:"id"`
	Size  int64  `bun:"size"`
	MD5   string `bun:"md5"`
	PHash int64  `bun:"phash"`
}

// answerChunk is how many pairs one insert writes: four values each, well
// below SQLite's limit on the values of a statement.
const answerChunk = 500

func (l *Library) DuplicateHashes(ctx context.Context) ([]c.FileHash, error) {
	roots, err := l.LibraryDirs(ctx)
	if err != nil || len(roots) == 0 {
		return []c.FileHash{}, err
	}
	dirs := mapSlice(roots, func(d c.Dir) c.DirID { return d.ID })
	sel, err := l.matching(c.Query{Dirs: dirs, Recursive: true, InLibrary: true, ShowHidden: true})
	if err != nil {
		return nil, err
	}
	rows := []hashRow{}
	err = sel.Column("f.size", "f.md5", "f.phash").
		Where("(f.md5 <> '' OR f.phash <> 0)").Order("f.id").Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return mapSlice(rows, func(r hashRow) c.FileHash {
		return c.FileHash{ID: c.FileID(r.ID), Size: r.Size, MD5: r.MD5, PHash: uint64(r.PHash)}
	}), nil
}

func (l *Library) AnswerDuplicates(ctx context.Context, step c.StepID, files []c.FileID, answer c.DuplicateAnswer) error {
	rows := answerRows(files, answer, nanos(l.clock()))
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := allExist(ctx, tx, files); err != nil {
			return err
		}
		return putAnswers(ctx, tx, rows)
	})
}

func (l *Library) AnswerCopy(ctx context.Context, step c.StepID, file c.FileID, others []c.FileID, answer c.DuplicateAnswer) error {
	at := nanos(l.clock())
	var rows []duplicateAnswerRow
	for _, o := range others {
		if o != file {
			p := c.PairOf(file, o)
			rows = append(rows, duplicateAnswerRow{FileA: int64(p.A), FileB: int64(p.B), Answer: string(answer), AnsweredAt: at})
		}
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := allExist(ctx, tx, append([]c.FileID{file}, others...)); err != nil {
			return err
		}
		if answer == "" {
			return forgetAnswers(ctx, tx, file, others)
		}
		return putAnswers(ctx, tx, rows)
	})
}

// forgetAnswers drops the answers of a file's pairs with the others.
func forgetAnswers(ctx context.Context, tx bun.Tx, file c.FileID, others []c.FileID) error {
	for _, o := range others {
		p := c.PairOf(file, o)
		if _, err := tx.NewDelete().Model((*duplicateAnswerRow)(nil)).
			Where("file_a = ?", int64(p.A)).Where("file_b = ?", int64(p.B)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// putAnswers writes answer rows, replacing those of the same pairs, a
// chunk at a time.
func putAnswers(ctx context.Context, tx bun.Tx, rows []duplicateAnswerRow) error {
	for len(rows) > 0 {
		n := min(answerChunk, len(rows))
		part := rows[:n]
		if _, err := tx.NewInsert().Model(&part).
			On("CONFLICT (file_a, file_b) DO UPDATE").
			Set("answer = EXCLUDED.answer").Set("answered_at = EXCLUDED.answered_at").
			Exec(ctx); err != nil {
			return err
		}
		rows = rows[n:]
	}
	return nil
}

// answerRows is a row for every pair of the files, each pair once.
func answerRows(files []c.FileID, answer c.DuplicateAnswer, at int64) []duplicateAnswerRow {
	seen := map[c.DuplicatePair]bool{}
	var rows []duplicateAnswerRow
	for i, a := range files {
		for _, b := range files[i+1:] {
			pair := c.PairOf(a, b)
			if a == b || seen[pair] {
				continue
			}
			seen[pair] = true
			rows = append(rows, duplicateAnswerRow{
				FileA: int64(pair.A), FileB: int64(pair.B), Answer: string(answer), AnsweredAt: at,
			})
		}
	}
	return rows
}

// allExist is ErrNoRow when one of the files has no row.
func allExist(ctx context.Context, tx bun.Tx, files []c.FileID) error {
	want := map[c.FileID]bool{}
	for _, id := range files {
		want[id] = true
	}
	n, err := tx.NewSelect().Model((*fileRow)(nil)).
		Where("f.id IN (?)", bun.List(sqlitedb.IDs(files))).Count(ctx)
	if err == nil && n != int64(len(want)) {
		return c.ErrNoRow
	}
	return err
}

func (l *Library) DuplicateAnswers(ctx context.Context) (map[c.DuplicatePair]c.DuplicateAnswer, error) {
	var rows []duplicateAnswerRow
	if err := l.db.NewSelect().Model(&rows).Scan(ctx); err != nil {
		return nil, err
	}
	out := make(map[c.DuplicatePair]c.DuplicateAnswer, len(rows))
	for _, r := range rows {
		out[c.DuplicatePair{A: c.FileID(r.FileA), B: c.FileID(r.FileB)}] = c.DuplicateAnswer(r.Answer)
	}
	return out, nil
}

func (l *Library) MergeDuplicate(ctx context.Context, step c.StepID, removed, kept c.FileID) (err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		from, into, err := twoRows(ctx, tx, int64(removed), int64(kept))
		if err != nil {
			return err
		}
		if err := foldOwned(ctx, tx, from.ID, into.ID); err != nil {
			return err
		}
		// A removed copy has no work left.
		if _, err := tx.NewDelete().Model((*jobRow)(nil)).Where("file_id = ?", from.ID).Exec(ctx); err != nil {
			return err
		}
		if err := setColumn[fileRow](ctx, tx, "note", c.JoinNotes(into.Note, from.Note), into.ID); err != nil {
			return err
		}
		if err := setColumn[fileRow](ctx, tx, "note", "", from.ID); err != nil {
			return err
		}
		if err := mergeReads(ctx, tx, from.ID, into.ID); err != nil {
			return err
		}
		if err := markDue(ctx, tx, []int64{into.ID}, false); err != nil {
			return err
		}
		return syncPinPaths(ctx, tx)
	})
}

// mergeReads has the kept file's sources read again, now that it holds
// the removed copy's, and drops the removed copy's read; the kept file
// leaves a batch of another folder it took from the copy.
func mergeReads(ctx context.Context, tx bun.Tx, removed, kept int64) error {
	if _, err := tx.NewUpdate().Model((*sourceReadRow)(nil)).Set("version = ''").Where("file_id = ?", kept).Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.NewDelete().Model((*sourceReadRow)(nil)).Where("file_id = ?", removed).Exec(ctx); err != nil {
		return err
	}
	return leaveForeignBatch(ctx, tx, kept)
}

func (l *Library) PurgeDeleted(ctx context.Context, before time.Time) (_ []c.FileID, err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	gone := []int64{}
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		err := deletedBefore(tx.NewSelect(), before).Scan(ctx, &gone)
		if err != nil || len(gone) == 0 {
			return err
		}
		slices.Sort(gone) // in Go: an ORDER BY f.id would pass over files_deleted
		return dropFileRows(ctx, tx, gone)
	})
	if err != nil {
		return nil, err
	}
	return sqlitedb.Typed[c.FileID](gone), nil
}

// deletedBefore selects the IDs of the files deleted in the app before
// the time, through files_deleted.
func deletedBefore(q *bun.SelectQuery, before time.Time) *bun.SelectQuery {
	return q.Model((*fileRow)(nil)).Column("f.id").Where("f.deleted_at <> 0").Where("f.deleted_at < ?", nanos(before))
}
