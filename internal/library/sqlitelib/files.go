package sqlitelib

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/sqlitedb"
)

func (l *Library) UpsertScan(ctx context.Context, dirPath string, entries []c.ScanEntry) (err error) {
	var areas c.Area
	defer l.changes.ToldAs(&areas, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		dir, err := ensureDir(ctx, tx, dirPath, nanos(l.clock()))
		if err != nil {
			return err
		}
		dir.ListedAt, dir.Denied, dir.Missing = nanos(l.clock()), false, false
		if _, err := tx.NewUpdate().Model(&dir).Column("listed_at", "denied", "missing").WherePK().Exec(ctx); err != nil {
			return err
		}
		seen := nanos(l.clock())
		rows := conv.Map(entries, func(e c.ScanEntry) fileRow {
			r := scanRow(dir.ID, e)
			r.SeenAt = seen
			return r
		})
		return sqlitedb.EachChunk(rows, func(part []fileRow) error {
			return l.upsertChunk(ctx, tx, dir.ID, part, &areas)
		})
	})
}

// upsertChunk writes one chunk of a listing, and forgets what was read from
// the files among them whose content changed. A new one that may be a file
// marked NSFW under another name is marked too (ADR 0079).
func (l *Library) upsertChunk(ctx context.Context, tx bun.Tx, dir int64, rows []fileRow, areas *c.Area) error {
	changed, added, err := changedFiles(ctx, tx, dir, rows, areas)
	if err != nil {
		return err
	}
	if err := upsertFiles(ctx, tx, rows); err != nil {
		return err
	}
	if err := l.keepNsfwOnNew(ctx, tx, dir, added); err != nil {
		return err
	}
	return contentChanged(ctx, tx, changed)
}

// changedFiles are the stored files of the listing whose size or modified
// time is not what the listing says: their content changed; added are the
// keys of those not stored. It marks the
// files area when the listing brings a file new or back, or changes one's
// hidden mark (ADR 0051 §1).
func changedFiles(ctx context.Context, tx bun.Tx, dir int64, rows []fileRow, areas *c.Area) (changed []int64, added []string, err error) {
	listed := make(map[string]fileRow, len(rows))
	keys := make([]string, 0, len(rows))
	for _, r := range rows {
		listed[r.NameKey] = r
		keys = append(keys, r.NameKey)
	}
	var stored []fileRow
	err = tx.NewSelect().Model(&stored).Column("id", "name_key", "size", "modified_at", "missing", "deleted_at", "hidden").
		Where("dir_id = ?", dir).Where("name_key IN (?)", bun.List(keys)).Scan(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(stored) < len(rows) {
		*areas = c.AreaFiles // a file new to the library
	}
	for _, s := range stored {
		now := listed[s.NameKey]
		delete(listed, s.NameKey)
		if s.Missing || s.DeletedAt != 0 || s.Hidden != now.Hidden {
			*areas = c.AreaFiles // it counts again, or its hidden mark changed
		}
		if now.Size != s.Size || now.ModifiedAt != s.ModifiedAt {
			changed = append(changed, s.ID)
		}
	}
	return changed, slices.Collect(maps.Keys(listed)), nil
}

// contentChanged clears the probe of files whose content changed and drops
// the evidence read from their bytes (c.ContentProducers) and their
// palettes (ADR 0057), made again from the new thumbnail; their vectors
// are listed stale.
func contentChanged(ctx context.Context, tx bun.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.NewUpdate().Model((*fileRow)(nil)).
		Set("probed = ?", false).Set("width = 0").Set("height = 0").Set("duration_ms = 0").
		Set("md5 = ''").Set("phash = 0").Set("format = ''").
		Set("standin_source = ''").Set("standin_width = 0").Set("standin_height = 0").
		Where("id IN (?)", bun.List(ids)).Exec(ctx)
	if err != nil {
		return err
	}
	_, err = tx.NewDelete().Model((*evidenceRow)(nil)).
		Where("file_id IN (?)", bun.List(ids)).
		Where("producer IN (?)", bun.List(c.ContentProducers)).Exec(ctx)
	if err != nil {
		return err
	}
	// Its colours go with it (palette_colours cascades).
	_, err = tx.NewDelete().Model((*paletteRow)(nil)).Where("file_id IN (?)", bun.List(ids)).Exec(ctx)
	if err != nil {
		return err
	}
	if err := markStaleVectors(ctx, tx, ids); err != nil {
		return err
	}
	return markDue(ctx, tx, ids, false)
}

// upsertFiles writes what a listing knows about each file and nothing else:
// a file already stored keeps its probe results, note and ID.
func upsertFiles(ctx context.Context, tx bun.Tx, rows []fileRow) error {
	_, err := tx.NewInsert().Model(&rows).
		Column("dir_id", "name", "name_key", "ext", "kind", "size", "created_at", "modified_at", "seen_at", "hidden", "fresh").
		On("CONFLICT (dir_id, name_key) DO UPDATE").
		Set("name = EXCLUDED.name").
		Set("ext = EXCLUDED.ext").
		Set("kind = EXCLUDED.kind").
		Set("size = EXCLUDED.size").
		Set("created_at = EXCLUDED.created_at").
		Set("modified_at = EXCLUDED.modified_at").
		Set("seen_at = EXCLUDED.seen_at").
		Set("hidden = EXCLUDED.hidden").
		Set("missing = ?", false).
		Set("missing_at = 0").
		Set("deleted_at = 0"). // back at its path: restored from the recycle bin
		Exec(ctx)
	return err
}

func (l *Library) MarkMissing(ctx context.Context, ids []c.FileID) error {
	return l.MarkGone(ctx, nil, ids)
}

func (l *Library) MarkGone(ctx context.Context, dirs []c.DirID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	if len(dirs) == 0 && len(files) == 0 {
		return nil
	}
	at := nanos(l.clock())
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := markDirsGone(ctx, tx, dirs, at); err != nil {
			return err
		}
		if len(files) > 0 {
			_, err := tx.NewUpdate().Model((*fileRow)(nil)).Set("missing = ?", true).Set("missing_at = ?", at).
				Where("id IN (?)", bun.List(conv.Plain(files))).Where("NOT missing").Exec(ctx)
			if err != nil {
				return err
			}
		}
		return l.keepNsfwOnGone(ctx, tx)
	})
}

func (l *Library) RemoveMissing(ctx context.Context, ids []c.FileID) (_ []c.FileID, err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	var gone []int64
	if len(ids) == 0 {
		return []c.FileID{}, nil
	}
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Model((*fileRow)(nil)).Column("f.id").
			Where("f.id IN (?)", bun.List(conv.Plain(ids))).Where("f.missing").Order("f.id").Scan(ctx, &gone)
		if err != nil || len(gone) == 0 {
			return err
		}
		return dropFileRows(ctx, tx, gone)
	})
	if err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](gone), nil
}

// dropFileRows deletes the rows of files with everything stored for them:
// all of it goes through the foreign keys, but for the jobs, which have none.
func dropFileRows(ctx context.Context, tx bun.Tx, ids []int64) error {
	if _, err := tx.NewDelete().Model((*jobRow)(nil)).Where("file_id IN (?)", bun.List(ids)).Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewDelete().Model((*fileRow)(nil)).Where("id IN (?)", bun.List(ids)).Exec(ctx)
	return err
}

func (l *Library) MarkDeleted(ctx context.Context, ids []c.FileID, when time.Time) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	if len(ids) == 0 {
		return nil
	}
	_, err = l.db.NewUpdate().Model((*fileRow)(nil)).
		Set("deleted_at = ?", nanos(when)).Where("id IN (?)", bun.List(conv.Plain(ids))).Exec(ctx)
	return err
}

func (l *Library) SetProbe(ctx context.Context, id c.FileID, p c.ProbeInfo) error {
	row := fileRow{
		ID: int64(id), Width: p.Width, Height: p.Height, DurationMs: p.DurationMs,
		MD5: p.MD5, PHash: int64(p.PHash), Format: p.Format, Probed: true,
		StandInSource: p.StandIn.Source, StandInWidth: p.StandIn.Width, StandInHeight: p.StandIn.Height,
	}
	return changed(l.db.NewUpdate().Model(&row).
		Column("width", "height", "duration_ms", "md5", "phash", "format", "probed",
			"standin_source", "standin_width", "standin_height").WherePK().Exec(ctx))
}

func (l *Library) SetVideoProbe(ctx context.Context, id c.FileID, p c.VideoProbe) error {
	row := fileRow{
		ID: int64(id), Width: p.Width, Height: p.Height, DurationMs: p.DurationMs, Format: p.Format, Probed: true,
	}
	return changed(l.db.NewUpdate().Model(&row).
		Column("width", "height", "duration_ms", "format", "probed").WherePK().Exec(ctx))
}

func (l *Library) SetDuration(ctx context.Context, id c.FileID, ms int64) error {
	return changed(l.db.NewUpdate().Model((*fileRow)(nil)).Set("duration_ms = ?", ms).
		Where("id = ?", int64(id)).Where("probed").Exec(ctx))
}

func (l *Library) ProbedByExtension(ctx context.Context, exts []string, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	if len(exts) == 0 || limit <= 0 {
		return nil, nil
	}
	err := l.db.NewSelect().Model((*fileRow)(nil)).Column("id").
		Where("id > ?", int64(after)).Where("ext IN (?)", bun.List(exts)).
		Where("probed").Where("deleted_at = 0").
		Order("id").Limit(int64(limit)).Scan(ctx, &ids)
	return conv.Typed[c.FileID](ids), err
}

func (l *Library) SetNote(ctx context.Context, step c.StepID, id c.FileID, note string) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return setColumn[fileRow](ctx, tx, "note", note, int64(id))
	})
}

func (l *Library) SetTurn(ctx context.Context, id c.FileID, turn int) error {
	return setColumn[fileRow](ctx, l.db, "turn", c.TurnOf(turn), int64(id))
}

// Files returns the rows in the order of ids. An unknown ID is skipped.
func (l *Library) Files(ctx context.Context, ids []c.FileID) ([]c.File, error) {
	out := make([]c.File, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []fileRow
	if err := l.db.NewSelect().Model(&rows).Where("id IN (?)", bun.List(conv.Plain(ids))).Scan(ctx); err != nil {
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

// ExistingFiles keeps the IDs that have a row, whatever its state.
func (l *Library) ExistingFiles(ctx context.Context, ids []c.FileID) ([]c.FileID, error) {
	found := []int64{}
	if len(ids) == 0 {
		return []c.FileID{}, nil
	}
	err := l.db.NewSelect().Model((*fileRow)(nil)).Column("f.id").
		Where("f.id IN (?)", bun.List(conv.Plain(ids))).Order("f.id").Scan(ctx, &found)
	if err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](found), nil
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
