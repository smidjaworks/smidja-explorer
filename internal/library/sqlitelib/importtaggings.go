package sqlitelib

import (
	"context"
	"slices"

	"reflib/internal/conv"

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

// PutImportTaggings keeps the copies' tags; a tag that does not exist is
// skipped, as it is when it goes later (the foreign key).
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
		rows, err := withTags(ctx, tx, rows)
		if err != nil {
			return err
		}
		for part := range slices.Chunk(rows, taggingChunk) {
			if _, err := tx.NewInsert().Model(&part).On("CONFLICT DO NOTHING").Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// withTags is rows less those of a tag that does not exist.
func withTags(ctx context.Context, tx bun.Tx, rows []importTaggingRow) ([]importTaggingRow, error) {
	tags := slices.Compact(slices.Sorted(slices.Values(conv.Map(rows, func(r importTaggingRow) int64 { return r.TagID }))))
	var found []int64
	for part := range slices.Chunk(tags, taggingChunk) {
		var ids []int64
		if err := tx.NewSelect().Model((*tagRow)(nil)).Column("t.id").Where("t.id IN (?)", bun.List(part)).Scan(ctx, &ids); err != nil {
			return nil, err
		}
		found = append(found, ids...)
	}
	return slices.DeleteFunc(rows, func(r importTaggingRow) bool { return !slices.Contains(found, r.TagID) }), nil
}

// mergeImportTaggings has the copies that wait for src wait for dst: a
// merge keeps what they were to get (src's rows go with src).
func mergeImportTaggings(ctx context.Context, tx bun.Tx, src, dst int64) error {
	_, err := tx.NewRaw(`INSERT INTO import_taggings (path, tag_id)
		SELECT path, ? FROM import_taggings WHERE tag_id = ? ON CONFLICT DO NOTHING`, dst, src).Exec(ctx)
	return err
}

func (l *Library) ImportTaggings(ctx context.Context) ([]c.ImportTagging, error) {
	var rows []importTaggingRow
	if err := l.db.NewSelect().Model(&rows).Order("path", "tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	out := []c.ImportTagging{}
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
