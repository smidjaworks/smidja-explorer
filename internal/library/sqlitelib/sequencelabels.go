package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The labelled pairs of sequences (ADR 0061 §3).

type sequenceLabelRow struct {
	bun.BaseModel `bun:"table:sequence_labels,alias:sl"`

	ID         int64  `bun:"id,pk,autoincrement"`
	FileA      int64  `bun:"file_a"`
	FileB      int64  `bun:"file_b"`
	Same       bool   `bun:"same"`
	Source     string `bun:"source"`
	Missed     bool   `bun:"missed"`
	AnsweredAt int64  `bun:"answered_at"`
	Finder     string `bun:"finder"`
	Features   string `bun:"features"`
}

func (l *Library) SequenceLabels(ctx context.Context) ([]c.SequenceLabel, error) {
	var rows []sequenceLabelRow
	err := l.db.NewSelect().Model(&rows).Order("sl.id").Scan(ctx)
	return conv.Map(rows, func(r sequenceLabelRow) c.SequenceLabel {
		return c.SequenceLabel{
			A: c.FileID(r.FileA), B: c.FileID(r.FileB), Same: r.Same, Source: c.SequenceLabelSource(r.Source),
			Missed: r.Missed, At: fromNanos(r.AnsweredAt), Finder: r.Finder, Features: r.Features,
		}
	}), err
}

func (l *Library) RecordSequenceLabels(ctx context.Context, step c.StepID, labels []c.SequenceLabel) error {
	if len(labels) == 0 {
		return nil
	}
	rows, err := labelRows(labels)
	if err != nil {
		return err
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		for _, r := range rows {
			for _, f := range []int64{r.FileA, r.FileB} {
				if err := mustExist(ctx, tx, "files", f); err != nil {
					return err
				}
			}
		}
		_, err := tx.NewInsert().Model(&rows).Exec(ctx)
		return err
	})
}

// labelRows are the labels as rows, each pair A before B; a pair of one
// file is ErrBadSequence.
func labelRows(labels []c.SequenceLabel) ([]sequenceLabelRow, error) {
	rows := make([]sequenceLabelRow, len(labels))
	for i, lb := range labels {
		if lb.A == lb.B {
			return nil, c.ErrBadSequence
		}
		p := c.PairOf(lb.A, lb.B)
		features := lb.Features
		if features == "" {
			features = "{}"
		}
		rows[i] = sequenceLabelRow{
			FileA: int64(p.A), FileB: int64(p.B), Same: lb.Same, Source: string(lb.Source), Missed: lb.Missed,
			AnsweredAt: nanos(lb.At), Finder: lb.Finder, Features: features,
		}
	}
	return rows, nil
}
