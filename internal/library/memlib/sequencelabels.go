package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The labelled pairs of sequences (ADR 0061 §3).

// labelKey is a labelled pair's row: its ID and its two files, so the
// undo log knows the files.
type labelKey struct {
	id   int64
	a, b c.FileID
}

func (l *Library) SequenceLabels(_ context.Context) ([]c.SequenceLabel, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := slices.SortedFunc(maps.Keys(l.seqLabels), func(x, y labelKey) int { return cmp.Compare(x.id, y.id) })
	out := make([]c.SequenceLabel, 0, len(keys))
	for _, k := range keys {
		out = append(out, l.seqLabels[k])
	}
	return out, nil
}

func (l *Library) RecordSequenceLabels(_ context.Context, step c.StepID, labels []c.SequenceLabel) error {
	if len(labels) == 0 {
		return nil
	}
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		for _, lb := range labels {
			if lb.A == lb.B {
				return c.ErrBadSequence
			}
			if l.files[lb.A] == nil || l.files[lb.B] == nil {
				return c.ErrNoRow
			}
		}
		for _, lb := range labels {
			p := c.PairOf(lb.A, lb.B)
			lb.A, lb.B, lb.At = p.A, p.B, fromNanos(nanos(lb.At))
			if lb.Features == "" {
				lb.Features = "{}"
			}
			l.nextLabel++
			l.seqLabels[labelKey{id: l.nextLabel, a: p.A, b: p.B}] = lb
		}
		return nil
	})
}
