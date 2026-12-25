package sqlitelib

import (
	"context"
	"slices"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The merge of phase 3 (ADR 0045 §6): which files are due, what the merge
// reads of them, and its results, each file's replaced in one transaction.

type mergeDueRow struct {
	bun.BaseModel `bun:"table:merge_due,alias:md"`

	Seq    int64 `bun:"seq,pk,autoincrement"`
	FileID int64 `bun:"file_id"`
	Front  bool  `bun:"front"`
}

// markDueSQL marks files due: a new row, with a new seq, replaces the one a
// file had, and keeps its front once set.
const markDueSQL = `INSERT OR REPLACE INTO merge_due (file_id, front)
	SELECT f.id, MAX(?, COALESCE((SELECT d.front FROM merge_due AS d WHERE d.file_id = f.id), 0))
	FROM files AS f WHERE f.id IN (?) ORDER BY f.id`

// markAllDueSQL marks every file of the library folders on disk due.
const markAllDueSQL = `INSERT OR REPLACE INTO merge_due (file_id, front)
	SELECT f.id, COALESCE((SELECT d.front FROM merge_due AS d WHERE d.file_id = f.id), 0)
	FROM files AS f WHERE ` + countedFile + ` ORDER BY f.id`

// markDue marks the files due in the order of their IDs, in the caller's
// transaction.
func markDue[T ~int64](ctx context.Context, db bun.IDB, files []T, front bool) error {
	return eachChunk(slices.Sorted(slices.Values(files)), func(part []int64) error {
		_, err := db.NewRaw(markDueSQL, front, bun.List(part)).Exec(ctx)
		return err
	})
}

func (l *Library) MarkMergeDue(ctx context.Context, files []c.FileID, front bool) error {
	if len(files) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error { return markDue(ctx, tx, files, front) })
}

func (l *Library) MarkAllMergeDue(ctx context.Context) error {
	_, err := l.db.NewRaw(markAllDueSQL).Exec(ctx)
	return err
}

func (l *Library) MarkMergeDueFor(ctx context.Context, tags []c.TagID, keys []string) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error { return markDueFor(ctx, tx, tags, keys) })
}

// markDueFor marks the files the tags and keys touch due, first, in the
// caller's transaction.
func markDueFor(ctx context.Context, tx bun.Tx, tags []c.TagID, keys []string) error {
	files, err := touchedBy(ctx, tx, tags, keys)
	if err != nil {
		return err
	}
	return markDue(ctx, tx, files, true)
}

// touchedBy is the files a change of these tags and keys touches: with a
// suggestion of a tag or an item naming one, or a new name of a key.
func touchedBy(ctx context.Context, tx bun.IDB, tags []c.TagID, keys []string) ([]int64, error) {
	var files []int64
	add := func(q *bun.SelectQuery) error {
		var ids []int64
		err := q.Scan(ctx, &ids)
		files = append(files, ids...)
		return err
	}
	for _, t := range tags {
		if err := add(tx.NewSelect().Model((*assignmentRow)(nil)).Column("a.file_id").
			Where("a.tag_id = ?", int64(t)).Where("a.state = ?", c.TagSuggested)); err != nil {
			return nil, err
		}
		if err := add(tx.NewSelect().Model((*reviewRow)(nil)).Column("file_id").
			Where("kind IN (?)", bun.List([]c.ReviewKind{c.ReviewUnsure, c.ReviewConflict})).
			Where("instr(key, ?) > 0", c.ReviewKey([]c.TagID{t}))); err != nil {
			return nil, err
		}
	}
	if len(keys) > 0 {
		if err := add(tx.NewSelect().Model((*reviewRow)(nil)).Column("file_id").
			Where("kind = ?", c.ReviewUnresolved).Where("key IN (?)", bun.List(keys))); err != nil {
			return nil, err
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

func (l *Library) IsMergeDue(ctx context.Context, file c.FileID) (bool, error) {
	return l.db.NewSelect().Model((*mergeDueRow)(nil)).
		Join("JOIN files AS f ON f.id = md.file_id").
		Where("md.file_id = ?", int64(file)).
		Where(countedFile).
		Exists(ctx)
}

func (l *Library) CountMergeDue(ctx context.Context) (int, error) {
	n, err := l.db.NewSelect().Model((*mergeDueRow)(nil)).
		Join("JOIN files AS f ON f.id = md.file_id").
		Where(countedFile).
		Count(ctx)
	return int(n), err
}

// takenMark is a mark with whether its file is merged now.
type takenMark struct {
	Seq    int64 `bun:"seq"`
	FileID int64 `bun:"file_id"`
	Merged bool  `bun:"merged"`
}

func (l *Library) MergeDue(ctx context.Context, limit int) ([]c.MergeTicket, error) {
	var out []c.MergeTicket
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for {
			rows, err := takenMarks(ctx, tx, limit)
			if err != nil {
				return err
			}
			var drop []int64
			out = []c.MergeTicket{}
			for _, r := range rows {
				if r.Merged {
					out = append(out, c.MergeTicket{File: c.FileID(r.FileID), Mark: r.Seq})
				} else {
					drop = append(drop, r.Seq)
				}
			}
			if len(drop) == 0 {
				return nil
			}
			// Drop the marks of files the merge does not read and look again.
			if _, err := tx.NewDelete().Model((*mergeDueRow)(nil)).Where("seq IN (?)", bun.List(drop)).Exec(ctx); err != nil {
				return err
			}
		}
	})
	return out, err
}

// takenMarks reads the first marks in the order of the take, beyond those
// already taken, with whether the file is one the merge reads.
func takenMarks(ctx context.Context, tx bun.Tx, limit int) ([]takenMark, error) {
	var rows []takenMark
	err := tx.NewSelect().Model((*mergeDueRow)(nil)).Column("md.seq", "md.file_id").
		ColumnExpr("("+countedFile+") AS merged").
		Join("JOIN files AS f ON f.id = md.file_id").
		OrderExpr("md.front DESC, md.seq").Apply(sqlitedb.Limit(limit)).Scan(ctx, &rows)
	return rows, err
}

func (l *Library) MergeInputs(ctx context.Context, files []c.FileID) ([]c.MergeInput, error) {
	byFile := map[c.FileID]*c.MergeInput{}
	err := eachChunk(files, func(part []int64) error {
		return l.readInputs(ctx, part, byFile)
	})
	if err != nil {
		return nil, err
	}
	out := []c.MergeInput{}
	for _, f := range files {
		if in, ok := byFile[f]; ok {
			out = append(out, *in)
			delete(byFile, f)
		}
	}
	return out, nil
}

// readInputs reads the kind, the evidence and the decided tags of the files.
func (l *Library) readInputs(ctx context.Context, files []int64, into map[c.FileID]*c.MergeInput) error {
	var rows []fileRow
	if err := l.db.NewSelect().Model(&rows).Column("id", "kind").Where("id IN (?)", bun.List(files)).Scan(ctx); err != nil {
		return err
	}
	known := make([]int64, len(rows))
	for i, r := range rows {
		known[i] = r.ID
		into[c.FileID(r.ID)] = &c.MergeInput{
			File: c.FileID(r.ID), Kind: c.MediaKind(r.Kind), Evidence: []c.Evidence{}, Decided: []c.TagAssignment{},
		}
	}
	var ev []evidenceRow
	if err := l.db.NewSelect().Model(&ev).Where("file_id IN (?)", bun.List(known)).Order("file_id", "id").Scan(ctx); err != nil {
		return err
	}
	for _, r := range ev {
		in := into[c.FileID(r.FileID)]
		in.Evidence = append(in.Evidence, r.evidence())
	}
	var decided []assignmentRow
	if err := l.db.NewSelect().Model(&decided).Where("a.file_id IN (?)", bun.List(known)).
		Where("a.state <> ?", c.TagSuggested).Order("a.file_id", "a.tag_id").Scan(ctx); err != nil {
		return err
	}
	for _, r := range decided {
		in := into[c.FileID(r.FileID)]
		in.Decided = append(in.Decided, r.assignment())
	}
	return nil
}

func (l *Library) SaveMerges(ctx context.Context, out []c.MergeOutput) (_ []c.FileID, err error) {
	defer l.changes.Told(c.AreaSuggestions|c.AreaReview, &err)
	var changedFiles []c.FileID
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		changedFiles = nil
		for _, o := range out {
			ok, err := exists(ctx, tx, "files", int64(o.File))
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			differs, err := l.replaceMerge(ctx, tx, o.File, o.Result)
			if err != nil {
				return err
			}
			if differs {
				changedFiles = append(changedFiles, o.File)
			}
			if _, err := tx.NewDelete().Model((*mergeDueRow)(nil)).Where("file_id = ?", int64(o.File)).
				Where("seq = ?", o.Mark).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	slices.Sort(changedFiles)
	return slices.Compact(changedFiles), err
}

// mergeShape is what a file's merge left: its suggestions and its review
// items, without their IDs and times, to compare two merges by.
type mergeShape struct {
	Suggested []assignmentRow
	Items     []reviewRow
}

// replaceMerge swaps the file's suggested rows and review items (but the
// kept ones: new_tag, recheck) for the result's, and says whether they differ.
func (l *Library) replaceMerge(ctx context.Context, tx bun.Tx, file c.FileID, r c.MergeResult) (bool, error) {
	before, err := shapeOf(ctx, tx, file)
	if err != nil {
		return false, err
	}
	if _, err := tx.NewDelete().Model((*assignmentRow)(nil)).
		Where("file_id = ?", int64(file)).Where("state = ?", c.TagSuggested).Exec(ctx); err != nil {
		return false, err
	}
	if _, err := tx.NewDelete().Model((*reviewRow)(nil)).Where("file_id = ?", int64(file)).
		Where("kind NOT IN (?)", bun.List(c.KeptReviewKinds)).Exec(ctx); err != nil {
		return false, err
	}
	if err := l.suggest(ctx, tx, file, r.Assignments); err != nil {
		return false, err
	}
	review, err := gated(ctx, tx, r.Review)
	if err != nil {
		return false, err
	}
	if len(review) > 0 {
		items := conv.Map(review, func(item c.ReviewItem) reviewRow { return newReviewRow(file, item) })
		if _, err := tx.NewInsert().Model(&items).Exec(ctx); err != nil {
			return false, err
		}
	}
	after, err := shapeOf(ctx, tx, file)
	return toJSON(before) != toJSON(after), err
}

// shapeOf reads what the merge left on a file.
func shapeOf(ctx context.Context, tx bun.Tx, file c.FileID) (mergeShape, error) {
	var s mergeShape
	if err := tx.NewSelect().Model(&s.Suggested).Column("tag_id", "confidence", "producers").
		Where("file_id = ?", int64(file)).Where("state = ?", c.TagSuggested).Order("tag_id").Scan(ctx); err != nil {
		return s, err
	}
	err := tx.NewSelect().Model(&s.Items).Column("kind", "type", "candidates", "raw", "proposed", "key", "score", "kind_source").
		Where("file_id = ?", int64(file)).Where("kind NOT IN (?)", bun.List(c.KeptReviewKinds)).Order("kind", "key").Scan(ctx)
	return s, err
}
