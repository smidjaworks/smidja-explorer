package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Favourites and collections (ADR 0046 §2). The collections are few; each
// change numbers their positions again. A collection's files keep an order
// that may have gaps: a file taken out leaves its place, so a removal
// writes one row.

type collectionRow struct {
	bun.BaseModel `bun:"table:collections,alias:cl"`

	ID        int64  `bun:"id,pk,autoincrement"`
	Name      string `bun:"name"`
	NameKey   string `bun:"name_key"`
	Builtin   string `bun:"builtin"`
	Position  int    `bun:"position"`
	CreatedAt int64  `bun:"created_at"`
	Files     int    `bun:"files,scanonly"`
	Missing   int    `bun:"missing,scanonly"`
}

func (r collectionRow) collection() c.Collection {
	return c.Collection{
		ID: c.CollectionID(r.ID), Name: r.Name, Builtin: r.Builtin, Position: r.Position,
		Created: fromNanos(r.CreatedAt), Files: r.Files, Missing: r.Missing,
	}
}

type collectionFileRow struct {
	bun.BaseModel `bun:"table:collection_files,alias:cf"`

	CollectionID int64 `bun:"collection_id,pk"`
	FileID       int64 `bun:"file_id,pk"`
	AddedAt      int64 `bun:"added_at"`
	Position     int   `bun:"position"`
}

func (l *Library) Collections(ctx context.Context) ([]c.Collection, error) {
	var rows []collectionRow
	counts := l.db.NewSelect().TableExpr("collection_files AS n").
		ColumnExpr("n.collection_id, count(*) AS files, sum(f.missing) AS missing").
		Join("JOIN files AS f ON f.id = n.file_id").Where("f.deleted_at = 0").Group("n.collection_id")
	err := l.db.NewSelect().Model(&rows).ColumnExpr("cl.*").
		ColumnExpr("coalesce(k.files, 0) AS files, coalesce(k.missing, 0) AS missing").
		Join("LEFT JOIN (?) AS k ON k.collection_id = cl.id", counts).
		Order("cl.position", "cl.id").Scan(ctx)
	return conv.Map(rows, collectionRow.collection), err
}

func (l *Library) CreateCollection(ctx context.Context, step c.StepID, name string) (c.Collection, error) {
	row := collectionRow{Name: name, NameKey: tagkey.Fold(name), CreatedAt: nanos(l.clock())}
	if row.NameKey == "" {
		return c.Collection{}, c.ErrNoRow
	}
	err := l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := nameFree[collectionRow](ctx, tx, row.NameKey, 0); err != nil {
			return err
		}
		var last int
		if err := tx.NewSelect().Model((*collectionRow)(nil)).ColumnExpr("coalesce(max(position), -1)").Scan(ctx, &last); err != nil {
			return err
		}
		row.Position = last + 1
		_, err := tx.NewInsert().Model(&row).Exec(ctx)
		return err
	})
	return row.collection(), err
}

// nameFree is ErrNameTaken when a row of M other than id has the name key.
func nameFree[M any](ctx context.Context, tx bun.Tx, nameKey string, id int64) error {
	taken, err := tx.NewSelect().Model((*M)(nil)).Where("name_key = ?", nameKey).Where("id <> ?", id).Exists(ctx)
	if err == nil && taken {
		return c.ErrNameTaken
	}
	return err
}

// ownCollection checks the collection is one the owner may rename, move or
// delete.
func ownCollection(ctx context.Context, tx bun.Tx, id c.CollectionID) error {
	var row collectionRow
	if err := tx.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
		return found(err)
	}
	if row.Builtin != "" {
		return c.ErrBuiltin
	}
	return nil
}

func (l *Library) RenameCollection(ctx context.Context, step c.StepID, id c.CollectionID, name string) error {
	nameKey := tagkey.Fold(name)
	if nameKey == "" {
		return c.ErrNoRow
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := ownCollection(ctx, tx, id); err != nil {
			return err
		}
		if err := nameFree[collectionRow](ctx, tx, nameKey, int64(id)); err != nil {
			return err
		}
		_, err := tx.NewUpdate().Model((*collectionRow)(nil)).Set("name = ?", name).Set("name_key = ?", nameKey).
			Where("id = ?", int64(id)).Exec(ctx)
		return err
	})
}

func (l *Library) MoveCollection(ctx context.Context, step c.StepID, id c.CollectionID, to int) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := ownCollection(ctx, tx, id); err != nil {
			return err
		}
		return placeRows[collectionRow](ctx, tx, int64(id), max(to, 1))
	})
}

func (l *Library) DeleteCollection(ctx context.Context, step c.StepID, id c.CollectionID) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := ownCollection(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*collectionRow)(nil)).Where("id = ?", int64(id)).Exec(ctx); err != nil {
			return err
		}
		return placeRows[collectionRow](ctx, tx, 0, 0)
	})
}

// placeRows puts the row id of M at position to, held between 0 and the
// end, and numbers every row from 0 in order, writing only the rows whose
// position changes. id 0 only numbers them again.
func placeRows[M any](ctx context.Context, tx bun.Tx, id int64, to int) error {
	var rows []struct {
		ID       int64 `bun:"id"`
		Position int   `bun:"position"`
	}
	if err := tx.NewSelect().Model((*M)(nil)).Column("id", "position").Order("position", "id").Scan(ctx, &rows); err != nil {
		return err
	}
	was := map[int64]int{}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		was[r.ID], ids[i] = r.Position, r.ID
	}
	for at, row := range c.Reordered(ids, id, to) {
		if was[row] == at {
			continue
		}
		if _, err := tx.NewUpdate().Model((*M)(nil)).Set("position = ?", at).Where("id = ?", row).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) AddToCollection(ctx context.Context, step c.StepID, id c.CollectionID, files []c.FileID) (int, error) {
	var added int
	err := l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "collections", int64(id)); err != nil {
			return err
		}
		fresh, err := notInCollection(ctx, tx, id, files)
		if err != nil || len(fresh) == 0 {
			return err
		}
		var last int
		if err := tx.NewSelect().Model((*collectionFileRow)(nil)).ColumnExpr("coalesce(max(position), -1)").
			Where("collection_id = ?", int64(id)).Scan(ctx, &last); err != nil {
			return err
		}
		now := nanos(l.clock())
		rows := make([]collectionFileRow, len(fresh))
		for i, f := range fresh {
			rows[i] = collectionFileRow{CollectionID: int64(id), FileID: f, AddedAt: now, Position: last + 1 + i}
		}
		added = len(rows)
		for part := range slices.Chunk(rows, sqlitedb.Chunk) {
			if _, err := tx.NewInsert().Model(&part).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	return added, err
}

// notInCollection are the files, in the order given and each once, that
// have a row and are not in the collection yet.
func notInCollection(ctx context.Context, tx bun.Tx, id c.CollectionID, files []c.FileID) ([]int64, error) {
	known, err := storedFiles(ctx, tx, files)
	if err != nil || len(known) == 0 {
		return nil, err
	}
	var in []int64
	if err := tx.NewSelect().Model((*collectionFileRow)(nil)).Column("file_id").Where("collection_id = ?", int64(id)).
		Where("file_id IN (?)", bun.List(known)).Scan(ctx, &in); err != nil {
		return nil, err
	}
	skip := map[int64]bool{}
	for _, f := range in {
		skip[f] = true
	}
	stored := map[int64]bool{}
	for _, f := range known {
		stored[f] = true
	}
	out := []int64{}
	for _, f := range conv.Plain(files) {
		if stored[f] && !skip[f] {
			out = append(out, f)
			skip[f] = true
		}
	}
	return out, nil
}

func (l *Library) RemoveFromCollection(ctx context.Context, step c.StepID, id c.CollectionID, files []c.FileID) (int, error) {
	var n int64
	err := l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "collections", int64(id)); err != nil || len(files) == 0 {
			return err
		}
		res, err := tx.NewDelete().Model((*collectionFileRow)(nil)).Where("collection_id = ?", int64(id)).
			Where("file_id IN (?)", bun.List(conv.Plain(files))).Exec(ctx)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return int(n), err
}

func (l *Library) ReorderCollection(ctx context.Context, step c.StepID, id c.CollectionID, files []c.FileID, to int) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "collections", int64(id)); err != nil {
			return err
		}
		var rows []collectionFileRow
		if err := tx.NewSelect().Model(&rows).Where("collection_id = ?", int64(id)).Order("position", "file_id").Scan(ctx); err != nil {
			return err
		}
		order := c.ReorderedBlock(conv.Map(rows, func(r collectionFileRow) c.FileID { return c.FileID(r.FileID) }), files, to)
		for at, f := range order {
			if rows[at].FileID == int64(f) && rows[at].Position == at {
				continue
			}
			if _, err := tx.NewUpdate().Model((*collectionFileRow)(nil)).Set("position = ?", at).
				Where("collection_id = ?", int64(id)).Where("file_id = ?", int64(f)).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) CollectionFiles(ctx context.Context, id c.CollectionID) ([]c.FileID, error) {
	var ids []int64
	err := l.db.NewSelect().Model((*collectionFileRow)(nil)).Column("cf.file_id").
		Join("JOIN files AS f ON f.id = cf.file_id").Where("cf.collection_id = ?", int64(id)).
		Where("f.deleted_at = 0").Order("cf.position", "cf.file_id").Scan(ctx, &ids)
	return conv.Map(ids, func(id int64) c.FileID { return c.FileID(id) }), err
}

func (l *Library) CollectionsOf(ctx context.Context, file c.FileID) ([]c.CollectionID, error) {
	var ids []int64
	err := l.db.NewSelect().Model((*collectionFileRow)(nil)).Column("cf.collection_id").
		Join("JOIN collections AS cl ON cl.id = cf.collection_id").Where("cf.file_id = ?", int64(file)).
		Order("cl.position", "cl.id").Scan(ctx, &ids)
	return conv.Map(ids, func(id int64) c.CollectionID { return c.CollectionID(id) }), err
}
