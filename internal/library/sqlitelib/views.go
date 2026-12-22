package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Saved views (ADR 0046 §1): few, so each change numbers their positions
// again. A view's folder follows its row as a pin's does.

type savedViewRow struct {
	bun.BaseModel `bun:"table:saved_views,alias:sv"`

	ID        int64  `bun:"id,pk,autoincrement"`
	Name      string `bun:"name"`
	NameKey   string `bun:"name_key"`
	Query     string `bun:"query"`
	Position  int    `bun:"position"`
	CreatedAt int64  `bun:"created_at"`
	DirID     int64  `bun:"dir_id,nullzero"`
	Path      string `bun:"path"`
}

func newSavedViewRow(v c.SavedView) savedViewRow {
	return savedViewRow{
		ID: int64(v.ID), Name: v.Name, NameKey: tagkey.Fold(v.Name), Query: toJSON(v.Query),
		Path: v.Path, CreatedAt: nanos(v.Created),
	}
}

func (r savedViewRow) view() c.SavedView {
	return c.SavedView{
		ID: c.ViewID(r.ID), Name: r.Name, Query: fromJSON[c.SavedQuery](r.Query), Dir: c.DirID(r.DirID),
		Path: r.Path, Position: r.Position, Created: fromNanos(r.CreatedAt),
	}
}

func (l *Library) Views(ctx context.Context) ([]c.SavedView, error) {
	var rows []savedViewRow
	err := l.db.NewSelect().Model(&rows).ColumnExpr("sv.id, sv.name, sv.name_key, sv.query, sv.position, sv.created_at, sv.dir_id").
		ColumnExpr("coalesce(d.path, sv.path) AS path").
		Join("LEFT JOIN dirs AS d ON d.id = sv.dir_id").Order("sv.position", "sv.id").Scan(ctx)
	return conv.Map(rows, savedViewRow.view), err
}

func (l *Library) SaveView(ctx context.Context, step c.StepID, v c.SavedView) (c.SavedView, error) {
	if v.Created.IsZero() {
		v.Created = l.clock()
	}
	row := newSavedViewRow(v)
	row.ID = 0
	if row.NameKey == "" {
		return c.SavedView{}, c.ErrNoRow
	}
	err := l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := nameFree[savedViewRow](ctx, tx, row.NameKey, 0); err != nil {
			return err
		}
		if err := linkView(ctx, tx, &row); err != nil {
			return err
		}
		if err := tx.NewSelect().Model((*savedViewRow)(nil)).ColumnExpr("coalesce(max(position), -1) + 1").Scan(ctx, &row.Position); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&row).Exec(ctx)
		return err
	})
	return row.view(), err
}

// linkView sets the folder row a view follows from its path; none for a
// view of the whole library or a path without a row.
func linkView(ctx context.Context, db bun.IDB, row *savedViewRow) error {
	row.DirID = 0
	if row.Path == "" {
		return nil
	}
	id, err := dirAt(ctx, db, row.Path)
	row.DirID = id
	return err
}

func (l *Library) UpdateView(ctx context.Context, step c.StepID, v c.SavedView) error {
	row := newSavedViewRow(v)
	if row.NameKey == "" {
		return c.ErrNoRow
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "saved_views", row.ID); err != nil {
			return err
		}
		if err := nameFree[savedViewRow](ctx, tx, row.NameKey, row.ID); err != nil {
			return err
		}
		if err := linkView(ctx, tx, &row); err != nil {
			return err
		}
		_, err := tx.NewUpdate().Model(&row).Column("name", "name_key", "query", "dir_id", "path").WherePK().Exec(ctx)
		return err
	})
}

func (l *Library) MoveView(ctx context.Context, step c.StepID, id c.ViewID, to int) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "saved_views", int64(id)); err != nil {
			return err
		}
		return placeRows[savedViewRow](ctx, tx, int64(id), to)
	})
}

func (l *Library) DeleteView(ctx context.Context, step c.StepID, id c.ViewID) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := changed(tx.NewDelete().Model((*savedViewRow)(nil)).Where("id = ?", int64(id)).Exec(ctx)); err != nil {
			return err
		}
		return placeRows[savedViewRow](ctx, tx, 0, 0)
	})
}

// syncViewPaths writes the paths of the views' folders into the views,
// after a rename or a move in the app: the path a view keeps when its
// folder's row goes.
func syncViewPaths(ctx context.Context, tx bun.Tx) error {
	_, err := tx.NewUpdate().Model((*savedViewRow)(nil)).
		Set("path = (SELECT d.path FROM dirs AS d WHERE d.id = sv.dir_id)").
		Where("sv.dir_id IS NOT NULL").
		Where("sv.path IS NOT (SELECT d.path FROM dirs AS d WHERE d.id = sv.dir_id)").Exec(ctx)
	return err
}
