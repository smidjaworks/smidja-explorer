package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// importTaggingRow is a tag a copy of an import from a folder waits for
// (ADR 0052 §3).
type importTaggingRow struct {
	bun.BaseModel `bun:"table:import_taggings"`

	Path  string `bun:"path,pk"`
	TagID int64  `bun:"tag_id,pk"`
}

// taggingChunk is how many rows or paths one statement takes.
const taggingChunk = 500

func (l *Library) PutImportTaggings(ctx context.Context, copies []c.ImportTagging) error {
	var rows []importTaggingRow
	for _, cp := range copies {
		for _, tag := range cp.Tags {
			rows = append(rows, importTaggingRow{Path: cp.Path, TagID: int64(tag)})
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for part := range slices.Chunk(rows, taggingChunk) {
			if _, err := tx.NewInsert().Model(&part).On("CONFLICT DO NOTHING").Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) ImportTaggings(ctx context.Context) ([]c.ImportTagging, error) {
	var rows []importTaggingRow
	if err := l.db.NewSelect().Model(&rows).Order("path", "tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	var out []c.ImportTagging
	for _, r := range rows {
		if n := len(out); n == 0 || out[n-1].Path != r.Path {
			out = append(out, c.ImportTagging{Path: r.Path})
		}
		last := &out[len(out)-1]
		last.Tags = append(last.Tags, c.TagID(r.TagID))
	}
	return out, nil
}

func (l *Library) DropImportTaggings(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for part := range slices.Chunk(paths, taggingChunk) {
			_, err := tx.NewDelete().Model((*importTaggingRow)(nil)).Where("path IN (?)", bun.List(part)).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
