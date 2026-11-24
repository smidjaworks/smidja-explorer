package sqlitelib

import (
	"context"
	"path/filepath"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// scanChunk is how many files one INSERT statement carries.
const scanChunk = 500

func (l *Library) UpsertScan(ctx context.Context, dirPath string, entries []c.ScanEntry) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		dir, err := ensureDir(ctx, tx, dirPath)
		if err != nil {
			return err
		}
		dir.ListedAt, dir.Denied, dir.Missing = nanos(l.clock()), false, false
		if _, err := tx.NewUpdate().Model(&dir).Column("listed_at", "denied", "missing").WherePK().Exec(ctx); err != nil {
			return err
		}
		rows := mapSlice(entries, func(e c.ScanEntry) fileRow { return scanRow(dir.ID, e) })
		for len(rows) > 0 {
			n := min(scanChunk, len(rows))
			if err := upsertFiles(ctx, tx, rows[:n]); err != nil {
				return err
			}
			rows = rows[n:]
		}
		return nil
	})
}

// upsertFiles writes what a listing knows about each file and nothing else:
// a file already stored keeps its probe results, note and ID. A changed size
// or modified time means the content changed, so the file is to be probed
// again.
func upsertFiles(ctx context.Context, tx bun.Tx, rows []fileRow) error {
	_, err := tx.NewInsert().Model(&rows).
		Column("dir_id", "name", "name_key", "ext", "kind", "size", "created_at", "modified_at").
		On("CONFLICT (dir_id, name_key) DO UPDATE").
		Set("probed = f.probed AND f.size = EXCLUDED.size AND f.modified_at = EXCLUDED.modified_at").
		Set("name = EXCLUDED.name").
		Set("ext = EXCLUDED.ext").
		Set("kind = EXCLUDED.kind").
		Set("size = EXCLUDED.size").
		Set("created_at = EXCLUDED.created_at").
		Set("modified_at = EXCLUDED.modified_at").
		Set("missing = ?", false).
		Set("deleted_at = 0"). // back at its path: restored from the recycle bin
		Exec(ctx)
	return err
}

func (l *Library) MarkMissing(ctx context.Context, ids []c.FileID) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := l.db.NewUpdate().Model((*fileRow)(nil)).
		Set("missing = ?", true).Where("id IN (?)", bun.List(raw(ids))).Exec(ctx)
	return err
}

func (l *Library) MarkDeleted(ctx context.Context, ids []c.FileID, when time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := l.db.NewUpdate().Model((*fileRow)(nil)).
		Set("deleted_at = ?", nanos(when)).Where("id IN (?)", bun.List(raw(ids))).Exec(ctx)
	return err
}

func (l *Library) SetProbe(ctx context.Context, id c.FileID, p c.ProbeInfo) error {
	row := fileRow{
		ID: int64(id), Width: p.Width, Height: p.Height, DurationMs: p.DurationMs,
		MD5: p.MD5, PHash: int64(p.PHash), Format: p.Format, Probed: true,
	}
	return changed(l.db.NewUpdate().Model(&row).
		Column("width", "height", "duration_ms", "md5", "phash", "format", "probed").WherePK().Exec(ctx))
}

func (l *Library) SetNote(ctx context.Context, id c.FileID, note string) error {
	return changed(l.db.NewUpdate().Model((*fileRow)(nil)).
		Set("note = ?", note).Where("id = ?", int64(id)).Exec(ctx))
}

// Files returns the rows in the order of ids. An unknown ID is skipped.
func (l *Library) Files(ctx context.Context, ids []c.FileID) ([]c.File, error) {
	out := make([]c.File, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []fileRow
	if err := l.db.NewSelect().Model(&rows).Where("id IN (?)", bun.List(raw(ids))).Scan(ctx); err != nil {
		return nil, err
	}
	byID := make(map[c.FileID]fileRow, len(rows))
	for _, r := range rows {
		byID[c.FileID(r.ID)] = r
	}
	for _, id := range ids {
		if r, ok := byID[id]; ok {
			out = append(out, r.file())
		}
	}
	return out, nil
}

func (l *Library) Path(ctx context.Context, id c.FileID) (string, error) {
	var at struct {
		Dir  string `bun:"dir"`
		Name string `bun:"name"`
	}
	err := l.db.NewSelect().Model((*fileRow)(nil)).
		ColumnExpr("d.path AS dir").ColumnExpr("f.name AS name").
		Join("JOIN dirs AS d ON d.id = f.dir_id").
		Where("f.id = ?", int64(id)).Scan(ctx, &at)
	if err != nil {
		return "", found(err)
	}
	return filepath.Join(at.Dir, at.Name), nil
}
