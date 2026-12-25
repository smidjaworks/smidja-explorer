package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The tag manager's changes to the vocabulary (ADR 0034).

// DeleteAlias removes the alias with this text.
func (l *Library) DeleteAlias(ctx context.Context, step c.StepID, text string) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return changed(tx.NewDelete().Model((*aliasRow)(nil)).Where("text = ?", text).Exec(ctx))
	})
}

// DeleteTag removes a tag; its aliases, assignments and series rows go with
// it (the foreign keys).
func (l *Library) DeleteTag(ctx context.Context, step c.StepID, tag c.TagID) (err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|c.AreaReview, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := notBuiltin(ctx, tx, tag); err != nil {
			return err
		}
		return changed(tx.NewDelete().Model((*tagRow)(nil)).Where("id = ?", int64(tag)).Exec(ctx))
	})
}

// DeleteEmptyTags deletes every tag that no file carries, confirmed or
// suggested, but for one that comes with the app; of only alone unless it is
// nil.
func (l *Library) DeleteEmptyTags(ctx context.Context, step c.StepID, only []c.TagID) (_ []c.TagID, err error) {
	defer l.changes.Told(c.AreaTags, &err)
	var ids []int64
	err = l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		used := tx.NewSelect().Model((*assignmentRow)(nil)).Column("a.tag_id").
			Where("a.state IN (?)", bun.List([]c.TagState{c.TagConfirmed, c.TagSuggested}))
		if err := tx.NewSelect().Model((*tagRow)(nil)).Column("t.id").
			Where("t.id NOT IN (?)", used).Where("t.builtin = ''").Order("t.id").Scan(ctx, &ids); err != nil {
			return err
		}
		if only != nil {
			may := conv.Set(only)
			ids = slices.DeleteFunc(ids, func(id int64) bool { return !may[c.TagID(id)] })
		}
		if len(ids) == 0 {
			return nil
		}
		_, err := tx.NewDelete().Model((*tagRow)(nil)).Where("id IN (?)", bun.List(ids)).Exec(ctx)
		return err
	})
	return conv.Typed[c.TagID](ids), err
}

// stateRank orders the states of a tag on a file for a merge: a choice to
// keep, then a choice to take off, then a suggestion.
func stateRank(alias string) string {
	return "CASE " + alias + ".state WHEN 'confirmed' THEN 2 WHEN 'rejected' THEN 1 ELSE 0 END"
}

// MergeTags folds from into into, in one transaction.
func (l *Library) MergeTags(ctx context.Context, step c.StepID, from, into c.TagID) (err error) {
	areas := c.AreaTags | c.AreaSuggestions | c.AreaReview
	defer l.changes.ToldAs(&areas, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		src, dst, err := mergePair(ctx, tx, from, into)
		if err != nil {
			return err
		}
		if dst.Builtin == c.TagNsfw {
			areas |= c.AreaFiles // the files of from count as NSFW now
		}
		if err := mergeAssignments(ctx, tx, src.ID, dst.ID); err != nil {
			return err
		}
		if err := mergeAliases(ctx, tx, src, dst); err != nil {
			return err
		}
		if err := mergeTagFields(ctx, tx, src, dst); err != nil {
			return err
		}
		if err := mergeTagLinks(ctx, tx, c.TagID(src.ID), c.TagID(dst.ID)); err != nil {
			return err
		}
		if err := mergeTagFaces(ctx, tx, src, dst); err != nil {
			return err
		}
		if err := mergeTagPicture(ctx, tx, src.ID, dst.ID); err != nil {
			return err
		}
		if err := dropPairs(ctx, tx, src.ID, dst.ID); err != nil {
			return err
		}
		if err := mergeImportTaggings(ctx, tx, src.ID, dst.ID); err != nil {
			return err
		}
		_, err = tx.NewDelete().Model((*tagRow)(nil)).Where("id = ?", src.ID).Exec(ctx)
		return err
	})
}

// ---- the counts and pairs of the tag manager's second half (ADR 0045 §9) ----

// SuggestedCounts counts, per tag, the library files on disk that have it suggested.
func (l *Library) SuggestedCounts(ctx context.Context, nsfw c.NsfwChoice) (map[c.TagID]int, error) {
	var rows []tagCount
	err := onLibraryDisk(l.db.NewSelect().Model((*assignmentRow)(nil)).ColumnExpr("a.tag_id, COUNT(*) AS n"), "a.file_id", nsfw).
		Where("a.state = ?", c.TagSuggested).Group("a.tag_id").Scan(ctx, &rows)
	out := make(map[c.TagID]int, len(rows))
	for _, r := range rows {
		out[c.TagID(r.Tag)] = r.N
	}
	return out, err
}

type notDuplicateRow struct {
	bun.BaseModel `bun:"table:tag_not_duplicates,alias:nd"`

	TagA       int64 `bun:"tag_a,pk"`
	TagB       int64 `bun:"tag_b,pk"`
	AnsweredAt int64 `bun:"answered_at"`
}

func (l *Library) NotDuplicates(ctx context.Context) ([]c.TagPair, error) {
	var rows []notDuplicateRow
	err := l.db.NewSelect().Model(&rows).Order("tag_a", "tag_b").Scan(ctx)
	return conv.Map(rows, func(r notDuplicateRow) c.TagPair {
		return c.TagPair{A: c.TagID(r.TagA), B: c.TagID(r.TagB)}
	}), err
}

func (l *Library) SetNotDuplicate(ctx context.Context, step c.StepID, p c.TagPair) error {
	p = c.NewTagPair(p.A, p.B)
	if p.A == p.B {
		return c.ErrNoRow
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		for _, id := range []c.TagID{p.A, p.B} {
			if err := mustExist(ctx, tx, "tags", int64(id)); err != nil {
				return err
			}
		}
		row := notDuplicateRow{TagA: int64(p.A), TagB: int64(p.B), AnsweredAt: nanos(l.clock())}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (tag_a, tag_b) DO NOTHING").Exec(ctx)
		return err
	})
}

// dropPairs deletes the pairs answered "Not the same" of the tags.
func dropPairs(ctx context.Context, tx bun.Tx, tags ...int64) error {
	_, err := tx.NewDelete().Model((*notDuplicateRow)(nil)).
		Where("tag_a IN (?) OR tag_b IN (?)", bun.List(tags), bun.List(tags)).Exec(ctx)
	return err
}

// mergePair reads the two tags of a merge; both must exist and differ.
func mergePair(ctx context.Context, tx bun.Tx, from, into c.TagID) (src, dst tagRow, err error) {
	if from == into {
		return src, dst, c.ErrNoRow
	}
	var rows []tagRow
	if err := tx.NewSelect().Model(&rows).Where("id IN (?)", bun.List([]int64{int64(from), int64(into)})).Scan(ctx); err != nil {
		return src, dst, err
	}
	if len(rows) != 2 {
		return src, dst, c.ErrNoRow
	}
	if rows[0].ID == int64(into) {
		rows[0], rows[1] = rows[1], rows[0]
	}
	if rows[0].Builtin != "" {
		return src, dst, c.ErrBuiltinTag
	}
	return rows[0], rows[1], nil
}

// mergeAssignments moves the rows of from to into. Where a file has both,
// into's row goes first if from's state is stronger; the rows of from left
// over go with the tag.
func mergeAssignments(ctx context.Context, tx bun.Tx, from, into int64) error {
	stronger := tx.NewSelect().TableExpr("file_tags AS x").ColumnExpr("1").
		Where("x.tag_id = ?", from).Where("x.file_id = a.file_id").
		Where(stateRank("x") + " > " + stateRank("a"))
	if _, err := tx.NewDelete().Model((*assignmentRow)(nil)).Where("a.tag_id = ?", into).
		Where("EXISTS (?)", stronger).Exec(ctx); err != nil {
		return err
	}
	held := tx.NewSelect().TableExpr("file_tags AS y").Column("y.file_id").Where("y.tag_id = ?", into)
	_, err := tx.NewUpdate().Model((*assignmentRow)(nil)).Set("tag_id = ?", into).
		Where("a.tag_id = ?", from).Where("a.file_id NOT IN (?)", held).Exec(ctx)
	return err
}

// mergeAliases gives into the aliases of from and from's name as one more.
func mergeAliases(ctx context.Context, tx bun.Tx, src, dst tagRow) error {
	if _, err := tx.NewUpdate().Model((*aliasRow)(nil)).Set("tag_id = ?", dst.ID).
		Where("tag_id = ?", src.ID).Exec(ctx); err != nil {
		return err
	}
	text := tagkey.Alias(src.Name)
	if text == "" || text == tagkey.Alias(dst.Name) || text == c.NsfwKey {
		return nil
	}
	row := aliasRow{Text: text, TagID: dst.ID, Origin: string(c.AliasMerge)}
	_, err := tx.NewInsert().Model(&row).On("CONFLICT (text) DO NOTHING").Exec(ctx)
	return err
}

// mergeTagFields keeps from's description on into if into has none, and
// moves the characters of from to into when into is a series.
func mergeTagFields(ctx context.Context, tx bun.Tx, src, dst tagRow) error {
	if dst.Description == "" && src.Description != "" {
		if _, err := tx.NewUpdate().Model((*tagRow)(nil)).Set("description = ?", src.Description).
			Where("id = ?", dst.ID).Exec(ctx); err != nil {
			return err
		}
	}
	if dst.Type != string(c.TagSeries) {
		return nil
	}
	return moveCharacters(ctx, tx, src.ID, dst.ID)
}
