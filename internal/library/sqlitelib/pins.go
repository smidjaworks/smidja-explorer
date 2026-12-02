package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The pins of the sidebar (ADR 0041). They are few, so each change reads
// them all and numbers their positions again in one transaction.

func (l *Library) Pins(ctx context.Context) ([]c.Pin, error) {
	rows, err := pinRows(ctx, l.db)
	if err != nil {
		return nil, err
	}
	live, err := livePaths(ctx, l.db, rows)
	if err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r pinRow) c.Pin {
		if path, ok := live[r.ID]; ok {
			r.Path = path
		}
		return r.pin()
	}), nil
}

func (l *Library) AddPin(ctx context.Context, p c.Pin, at int) (c.Pin, error) {
	row := pinRow{Kind: string(p.Kind), Path: p.Path, Label: p.Label, Icon: p.Icon, Tint: p.Tint, CreatedAt: nanos(l.clock())}
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := linkPin(ctx, tx, &row); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
		return placePin(ctx, tx, row.ID, at)
	})
	if err != nil {
		return c.Pin{}, err
	}
	return l.pin(ctx, row.ID)
}

// pin is one pin as Pins gives it.
func (l *Library) pin(ctx context.Context, id int64) (c.Pin, error) {
	pins, err := l.Pins(ctx)
	if err != nil {
		return c.Pin{}, err
	}
	for _, p := range pins {
		if int64(p.ID) == id {
			return p, nil
		}
	}
	return c.Pin{}, c.ErrNoRow
}

func (l *Library) UpdatePin(ctx context.Context, p c.Pin) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var row pinRow
		if err := tx.NewSelect().Model(&row).Where("id = ?", int64(p.ID)).Scan(ctx); err != nil {
			return found(err)
		}
		relink := (row.DirID == 0 && row.FileID == 0) || row.Path != p.Path || row.Kind != string(p.Kind)
		row.Kind, row.Path, row.Label, row.Icon, row.Tint = string(p.Kind), p.Path, p.Label, p.Icon, p.Tint
		if relink {
			if err := linkPin(ctx, tx, &row); err != nil {
				return err
			}
		}
		_, err := tx.NewUpdate().Model(&row).
			Column("kind", "dir_id", "file_id", "path", "label", "icon", "tint").WherePK().Exec(ctx)
		return err
	})
}

func (l *Library) MovePin(ctx context.Context, id c.PinID, to int) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "pins", int64(id)); err != nil {
			return err
		}
		return placePin(ctx, tx, int64(id), to)
	})
}

func (l *Library) RemovePin(ctx context.Context, id c.PinID) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := changed(tx.NewDelete().Model((*pinRow)(nil)).Where("id = ?", int64(id)).Exec(ctx)); err != nil {
			return err
		}
		return placePin(ctx, tx, 0, 0)
	})
}

// pinRows reads every pin by position.
func pinRows(ctx context.Context, db bun.IDB) ([]pinRow, error) {
	var rows []pinRow
	err := db.NewSelect().Model(&rows).Order("position", "id").Scan(ctx)
	return rows, err
}

// placePin puts the pin id at position to, held between 0 and the end, and
// numbers every pin from 0 in order. id 0 only numbers them again.
func placePin(ctx context.Context, tx bun.Tx, id int64, to int) error {
	rows, err := pinRows(ctx, tx)
	if err != nil {
		return err
	}
	ids := c.Reordered(conv.Map(rows, func(r pinRow) int64 { return r.ID }), id, to)
	for at, pin := range ids {
		if _, err := tx.NewUpdate().Model((*pinRow)(nil)).Set("position = ?", at).Where("id = ?", pin).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// linkPin sets the row a pin follows from its path: a folder by its path, a
// file by its folder and its name. Neither when the path has no row.
func linkPin(ctx context.Context, db bun.IDB, row *pinRow) error {
	row.DirID, row.FileID = 0, 0
	if c.PinKind(row.Kind) == c.PinDir {
		id, err := dirAt(ctx, db, row.Path)
		row.DirID = id
		return err
	}
	dir, err := dirAt(ctx, db, filepath.Dir(row.Path))
	if err != nil || dir == 0 {
		return err
	}
	var ids []int64
	err = db.NewSelect().Model((*fileRow)(nil)).Column("f.id").
		Where("f.dir_id = ?", dir).Where("f.name_key = ?", c.NameKey(filepath.Base(row.Path))).Scan(ctx, &ids)
	if err == nil && len(ids) > 0 {
		row.FileID = ids[0]
	}
	return err
}

// dirAt is the ID of the folder stored at a path; 0 when there is none.
func dirAt(ctx context.Context, db bun.IDB, path string) (int64, error) {
	var id int64
	err := db.NewSelect().Model((*dirRow)(nil)).Column("d.id").Where("d.path_key = ?", c.PathKey(path)).Scan(ctx, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// livePaths are the paths of the pins' rows now, by pin; a pin without a
// row is left out.
func livePaths(ctx context.Context, db bun.IDB, pins []pinRow) (map[int64]string, error) {
	out := map[int64]string{}
	for _, p := range pins {
		var err error
		switch {
		case p.DirID != 0:
			err = db.NewSelect().Model((*dirRow)(nil)).Column("d.path").Where("d.id = ?", p.DirID).Scan(ctx, &p.Path)
		case p.FileID != 0:
			var at struct {
				Dir  string `bun:"dir"`
				Name string `bun:"name"`
			}
			err = db.NewSelect().Model((*fileRow)(nil)).ColumnExpr("d.path AS dir").ColumnExpr("f.name AS name").
				Join("JOIN dirs AS d ON d.id = f.dir_id").Where("f.id = ?", p.FileID).Scan(ctx, &at)
			p.Path = filepath.Join(at.Dir, at.Name)
		default:
			continue
		}
		if err != nil {
			return nil, err
		}
		out[p.ID] = p.Path
	}
	return out, nil
}

// syncPinPaths writes the paths of the pins' rows into the pins, after a
// rename or a move in the app: the path a pin keeps when its row goes.
func syncPinPaths(ctx context.Context, tx bun.Tx) error {
	rows, err := pinRows(ctx, tx)
	if err != nil {
		return err
	}
	live, err := livePaths(ctx, tx, rows)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if path, ok := live[r.ID]; ok && path != r.Path {
			if _, err := tx.NewUpdate().Model((*pinRow)(nil)).Set("path = ?", path).Where("id = ?", r.ID).Exec(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}
