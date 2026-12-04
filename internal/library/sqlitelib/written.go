package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// The metadata files the app wrote (ADR 0061 §5.4), by the key of their
// path.

type writtenRow struct {
	bun.BaseModel `bun:"table:written_files,alias:wf"`

	PathKey   string `bun:"path_key,pk"`
	Path      string `bun:"path"`
	MD5       string `bun:"md5"`
	Size      int64  `bun:"size"`
	Modified  int64  `bun:"modified"`
	WrittenAt int64  `bun:"written_at"`
	StepID    int64  `bun:"step_id"`
	Before    []byte `bun:"before"`
}

// writtenChunk is how many paths one statement names.
const writtenChunk = 500

func (l *Library) RecordWritten(ctx context.Context, files []c.WrittenFile) error {
	if len(files) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for part := range slices.Chunk(files, writtenChunk) {
			rows := make([]writtenRow, 0, len(part))
			for _, f := range part {
				rows = append(rows, writtenRow{
					PathKey: c.PathKey(f.Path), Path: f.Path, MD5: f.MD5, Size: f.Size, Modified: nanos(f.Modified),
					WrittenAt: nanos(f.WrittenAt), StepID: int64(f.Step), Before: f.Before,
				})
			}
			_, err := tx.NewInsert().Model(&rows).On("CONFLICT (path_key) DO UPDATE").
				Set("path = EXCLUDED.path, md5 = EXCLUDED.md5, size = EXCLUDED.size, modified = EXCLUDED.modified").
				Set("written_at = EXCLUDED.written_at, step_id = EXCLUDED.step_id, before = EXCLUDED.before").
				Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) WrittenFiles(ctx context.Context, paths []string) (map[string]c.WrittenFile, error) {
	out := map[string]c.WrittenFile{}
	for part := range slices.Chunk(keysOf(paths), writtenChunk) {
		var rows []writtenRow
		if err := l.db.NewSelect().Model(&rows).Where("path_key IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.PathKey] = c.WrittenFile{
				Path: r.Path, MD5: r.MD5, Size: r.Size, Modified: fromNanos(r.Modified), WrittenAt: fromNanos(r.WrittenAt),
				Step: c.StepID(r.StepID), Before: r.Before,
			}
		}
	}
	return out, nil
}

func (l *Library) ForgetWritten(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for part := range slices.Chunk(keysOf(paths), writtenChunk) {
			if _, err := tx.NewDelete().Model((*writtenRow)(nil)).Where("path_key IN (?)", bun.List(part)).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// keysOf are the paths' keys, each once.
func keysOf(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, c.PathKey(p))
	}
	slices.Sort(out)
	return slices.Compact(out)
}
