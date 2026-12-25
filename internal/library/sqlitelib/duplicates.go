package sqlitelib

import (
	"context"
	"slices"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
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
	dirs := conv.Map(roots, func(d c.Dir) c.DirID { return d.ID })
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
	return conv.Map(rows, func(r hashRow) c.FileHash {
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
	var rows []duplicateAnswerRow
	for _, pair := range c.PairsOf(files) {
		rows = append(rows, duplicateAnswerRow{
			FileA: int64(pair.A), FileB: int64(pair.B), Answer: string(answer), AnsweredAt: at,
		})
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
		Where("f.id IN (?)", bun.List(conv.Plain(files))).Count(ctx)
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
		if err := giveSources(ctx, tx, from.ID); err != nil {
			return err
		}
		if err := foldOwned(ctx, tx, from.ID, into.ID); err != nil {
			return err
		}
		if err := l.foldAnswers(ctx, tx, from.ID, into.ID); err != nil {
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

// giveSources marks the sources and the origin of a removed copy as given:
// the file they are folded into has no record of them on disk, so its next
// read must leave them.
func giveSources(ctx context.Context, tx bun.Tx, removed int64) error {
	if _, err := tx.NewUpdate().Model((*fileSourceRow)(nil)).Set("kept = 1").
		Where("file_id = ?", removed).Where("NOT kept").Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewUpdate().Model((*originRow)(nil)).Set("kept = 1").
		Where("file_id = ?", removed).Where("NOT kept").Exec(ctx)
	return err
}

// foldAnswers gives into what the owner answered of the removed copy with
// other files (duplicates, look-alikes, not in one sequence) and its step
// of a sequence. The removed row stays, so nothing goes by a cascade.
func (l *Library) foldAnswers(ctx context.Context, tx bun.Tx, removed, into int64) error {
	if err := moveAnswers(ctx, tx, removed, into); err != nil {
		return err
	}
	for _, q := range []*bun.RawQuery{
		tx.NewRaw("DELETE FROM duplicate_answers WHERE file_a = ? OR file_b = ?", removed, removed),
		tx.NewRaw(`INSERT INTO sequence_not (file_a, file_b) SELECT MIN(?, o.other), MAX(?, o.other) FROM (
			SELECT CASE WHEN file_a = ? THEN file_b ELSE file_a END AS other FROM sequence_not WHERE file_a = ? OR file_b = ?
			) AS o WHERE o.other <> ? ON CONFLICT DO NOTHING`, into, into, removed, removed, removed, into),
		tx.NewRaw("DELETE FROM sequence_not WHERE file_a = ? OR file_b = ?", removed, removed),
		tx.NewRaw(`INSERT INTO lookalike_dismissed (file_id, anchor_id)
			SELECT CASE WHEN file_id = ? THEN ? ELSE file_id END, CASE WHEN anchor_id = ? THEN ? ELSE anchor_id END
			FROM lookalike_dismissed WHERE (file_id = ? AND anchor_id <> ?) OR (anchor_id = ? AND file_id <> ?)
			ON CONFLICT DO NOTHING`, removed, into, removed, into, removed, into, removed, into),
		tx.NewRaw("DELETE FROM lookalike_dismissed WHERE file_id = ? OR anchor_id = ?", removed, removed),
	} {
		if _, err := q.Exec(ctx); err != nil {
			return err
		}
	}
	return l.foldStep(ctx, tx, removed, into)
}

// foldStep gives into the confirmed step the removed copy was of a
// sequence, with its position and role, unless into is a confirmed step
// already. A suggested or offered step of the copy is the finder's and
// stays with its row, for the finder to find again without it; one of into
// gives way. A sequence left with one step goes.
func (l *Library) foldStep(ctx context.Context, tx bun.Tx, removed, into int64) error {
	var steps []struct {
		FileID     int64 `bun:"file_id"`
		SequenceID int64 `bun:"sequence_id"`
		Suggested  bool  `bun:"suggested"`
		Sure       bool  `bun:"sure"`
	}
	err := tx.NewSelect().Model((*sequenceStepRow)(nil)).Column("ss.file_id", "ss.sequence_id").
		ColumnExpr("q.state = ? AS suggested", string(c.SequenceSuggested)).
		ColumnExpr("(q.state = ? AND NOT ss.offered) AS sure", string(c.SequenceConfirmed)).
		Join("JOIN sequences AS q ON q.id = ss.sequence_id").
		Where("ss.file_id IN (?, ?)", removed, into).OrderExpr("ss.file_id = ?", into).Scan(ctx, &steps)
	if err != nil || len(steps) == 0 || steps[0].FileID != removed || !steps[0].Sure {
		return err
	}
	moves := len(steps) == 1 || !steps[1].Sure
	drop := removed
	if moves {
		drop = into
	}
	if _, err := tx.NewDelete().Model((*sequenceStepRow)(nil)).Where("file_id = ?", drop).Exec(ctx); err != nil {
		return err
	}
	if moves {
		if err := moveRows(ctx, tx, "sequence_steps", removed, into); err != nil {
			return err
		}
	}
	ids := []int64{}
	for i, s := range steps {
		// A suggested sequence into leaves is touched too, so the undo's log
		// says it was one (undofound.go).
		if i == 0 || s.Suggested {
			if err := touchSequence(ctx, tx, s.SequenceID, nanos(l.clock())); err != nil {
				return err
			}
		}
		ids = append(ids, s.SequenceID)
	}
	return dropShort(ctx, tx, ids)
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
	return conv.Typed[c.FileID](gone), nil
}

// deletedBefore selects the IDs of the files deleted in the app before
// the time, through files_deleted.
func deletedBefore(q *bun.SelectQuery, before time.Time) *bun.SelectQuery {
	return q.Model((*fileRow)(nil)).Column("f.id").Where("f.deleted_at <> 0").Where("f.deleted_at < ?", nanos(before))
}
