package outside

import (
	"context"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// SizeCounts says what a search by a picture's size left out (board 114):
// the files the scope and the other terms allow whose size is not known,
// those of them not read yet, and, when none has the sizes, how many the
// other terms allow. Nothing without a size term.
func (k *Sentences) SizeCounts(ctx context.Context, q c.Query, found int, size *api.SizeState) error {
	if !q.Sized() {
		return nil
	}
	others := q
	others.Sizes, others.Order = nil, nil
	unsized := others
	unsized.Unsized = true
	var err error
	if size.Unknown, err = k.countOf(ctx, unsized); err != nil {
		return err
	}
	unsized.Unprobed = true
	if size.Unread, err = k.countOf(ctx, unsized); err != nil || found > 0 {
		return err
	}
	size.Others, err = k.countOf(ctx, others)
	return err
}

// countOf is how many files a query matches.
func (k *Sentences) countOf(ctx context.Context, q c.Query) (int, error) {
	ids, err := k.Lib.QueryIDs(ctx, q)
	return len(ids), err
}
