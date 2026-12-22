package sqlitelib

import (
	"context"
	"slices"
	"time"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The owner's rules that put a tag on by the classifier's score, and what
// they tagged (ADR 0085).

type autoRuleRow struct {
	bun.BaseModel `bun:"table:auto_rules,alias:ar"`

	TagID   int64 `bun:"tag_id,pk"`
	Percent int   `bun:"percent"`
	Active  bool  `bun:"active"`
}

func (r autoRuleRow) rule() c.AutoRule {
	return c.AutoRule{Tag: c.TagID(r.TagID), Percent: r.Percent, On: r.Active}
}

type autoTaggedRow struct {
	bun.BaseModel `bun:"table:auto_tagged,alias:g"`

	TagID  int64 `bun:"tag_id,pk"`
	FileID int64 `bun:"file_id,pk"`
	Run    int64 `bun:"run"`
}

// notRuleMade keeps the rows of file_tags, as a, but those c.RuleMade
// names: a tag a rule put on that the owner has not answered for.
const notRuleMade = `NOT (a.state = 'confirmed' AND instr(a.producers, '"auto_tag"') > 0 AND instr(a.producers, '"manual"') = 0)`

func (l *Library) AutoRules(ctx context.Context) ([]c.AutoRule, error) {
	var rows []autoRuleRow
	err := l.db.NewSelect().Model(&rows).Order("ar.tag_id").Scan(ctx)
	return conv.Map(rows, autoRuleRow.rule), err
}

func (l *Library) PutAutoRule(ctx context.Context, r c.AutoRule) error {
	if err := r.Valid(); err != nil {
		return err
	}
	row := autoRuleRow{TagID: int64(r.Tag), Percent: r.Percent, Active: r.On}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(r.Tag)); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&row).On("CONFLICT (tag_id) DO UPDATE").
			Set("percent = EXCLUDED.percent").Set("active = EXCLUDED.active").Exec(ctx); err != nil || !r.On {
			return err
		}
		files, err := touchedBy(ctx, tx, []c.TagID{r.Tag}, nil)
		if err != nil {
			return err
		}
		return markDue(ctx, tx, files, true)
	})
}

func (l *Library) DeleteAutoRule(ctx context.Context, tag c.TagID) error {
	_, err := l.db.NewDelete().Model((*autoRuleRow)(nil)).Where("tag_id = ?", int64(tag)).Exec(ctx)
	return err
}

func (l *Library) AutoTag(ctx context.Context, run time.Time, tags []c.TagAssignment) (_ []c.FileID, err error) {
	areas := c.AreaTags | c.AreaSuggestions
	defer l.changes.ToldAs(&areas, &err)
	var tagged []c.FileID
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		tagged = nil
		for _, a := range tags {
			on, err := l.autoTag(ctx, tx, run, a)
			if err != nil {
				return err
			}
			if on {
				tagged = append(tagged, a.File)
			}
		}
		marks, err := nsfwArea(ctx, tx, conv.Map(tags, func(a c.TagAssignment) int64 { return int64(a.Tag) })...)
		if err != nil {
			return err
		}
		areas |= marks
		slices.Sort(tagged)
		tagged = slices.Compact(tagged)
		return markDue(ctx, tx, tagged, false)
	})
	return tagged, err
}

// autoTag puts one tag on its file, unless the owner answered for it or a
// rule put it there before; it says whether it did.
func (l *Library) autoTag(ctx context.Context, tx bun.Tx, run time.Time, a c.TagAssignment) (bool, error) {
	for table, id := range map[string]int64{"files": int64(a.File), "tags": int64(a.Tag)} {
		if ok, err := exists(ctx, tx, table, id); err != nil || !ok {
			return false, err
		}
	}
	answered, err := tx.NewSelect().Model((*assignmentRow)(nil)).Where("a.file_id = ?", int64(a.File)).
		Where("a.tag_id = ?", int64(a.Tag)).Where("a.state <> ?", c.TagSuggested).Exists(ctx)
	if err != nil || answered {
		return false, err
	}
	was := autoTaggedRow{TagID: int64(a.Tag), FileID: int64(a.File), Run: nanos(run)}
	res, err := tx.NewInsert().Model(&was).On("CONFLICT (tag_id, file_id) DO NOTHING").Exec(ctx)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return false, err
	}
	a.State, a.UpdatedAt = c.TagConfirmed, l.clock()
	a.Producers = append(slices.Clone(a.Producers), c.ProducerAutoTag)
	row := newAssignmentRow(a)
	_, err = tx.NewInsert().Model(&row).On("CONFLICT (file_id, tag_id) DO UPDATE").
		Set("state = EXCLUDED.state").Set("confidence = EXCLUDED.confidence").
		Set("producers = EXCLUDED.producers").Set("updated_at = EXCLUDED.updated_at").Exec(ctx)
	return err == nil, err
}

// ruleTagged selects what a tag's rule put on, as g, that is still the
// rule's, the tag on the file as a.
func ruleTagged(db bun.IDB, tag c.TagID) *bun.SelectQuery {
	return db.NewSelect().Model((*autoTaggedRow)(nil)).
		Join("JOIN file_tags AS a ON a.file_id = g.file_id AND a.tag_id = g.tag_id").
		Where("g.tag_id = ?", int64(tag)).Where("a.state = ?", c.TagConfirmed).Where("NOT " + notRuleMade)
}

func (l *Library) AutoRuns(ctx context.Context, tag c.TagID, limit int) ([]c.AutoRun, error) {
	var rows []struct {
		Run   int64 `bun:"run"`
		Files int   `bun:"files"`
	}
	err := ruleTagged(l.db, tag).ColumnExpr("g.run, COUNT(*) AS files").Group("g.run").
		OrderExpr("g.run DESC").Apply(sqlitedb.Limit(limit)).Scan(ctx, &rows)
	out := make([]c.AutoRun, len(rows))
	for i, r := range rows {
		out[i] = c.AutoRun{Tag: tag, At: fromNanos(r.Run), Files: r.Files}
	}
	return out, err
}

func (l *Library) TakeBackAutoRun(ctx context.Context, step c.StepID, tag c.TagID, run time.Time) (files []c.FileID, err error) {
	areas := c.AreaTags | c.AreaSuggestions
	defer l.changes.ToldAs(&areas, &err)
	err = l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		files = []c.FileID{}
		if err := ruleTagged(tx, tag).ColumnExpr("g.file_id").Where("g.run = ?", nanos(run)).
			Order("g.file_id").Scan(ctx, &files); err != nil {
			return err
		}
		marks, err := nsfwArea(ctx, tx, int64(tag))
		if err != nil {
			return err
		}
		areas |= marks
		if err := eachChunk(files, func(part []int64) error { return dropAssignments(ctx, tx, tag, part) }); err != nil {
			return err
		}
		return markDue(ctx, tx, files, true)
	})
	return files, err
}
