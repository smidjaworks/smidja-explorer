package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// The hook of the search index (ADR 0045 §8) for the tags a file carries:
// every write that changes which tags a file carries confirmed, or the
// name or the aliases of a tag files carry confirmed, calls
// indexedTextChanged with those files inside its transaction. The search
// index adds itself to indexedTextHooks (it marks the files in search_due).
//
// The writes that call it: SetState, TakeOff, SettleTags (the review's
// answers), PutTag changing a tag, PutAlias, DeleteAlias, MergeTags and
// DeleteTag.

// indexedTextHooks run with the files whose indexed tag text changed.
var indexedTextHooks []func(ctx context.Context, tx bun.IDB, files []int64) error

// indexedTextChanged runs the hooks for the files.
func indexedTextChanged(ctx context.Context, tx bun.IDB, files []int64) error {
	if len(files) == 0 {
		return nil
	}
	for _, hook := range indexedTextHooks {
		if err := hook(ctx, tx, files); err != nil {
			return err
		}
	}
	return nil
}

// tagTextChanged runs the hooks for the files that carry one of the tags
// confirmed: its name or its aliases changed.
func tagTextChanged(ctx context.Context, tx bun.IDB, tags ...c.TagID) error {
	if len(indexedTextHooks) == 0 || len(tags) == 0 {
		return nil
	}
	var files []int64
	if err := tx.NewSelect().Model((*assignmentRow)(nil)).Column("a.file_id").Distinct().
		Where("a.tag_id IN (?)", bun.List(tags)).Where("a.state = ?", c.TagConfirmed).
		Order("a.file_id").Scan(ctx, &files); err != nil {
		return err
	}
	return indexedTextChanged(ctx, tx, files)
}
