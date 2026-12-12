package sqlitevec

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/vectors"
)

// The storage of look-alike groups (ADR 0047 §7): cells, neighbour lists
// and each file's group, tied to a model.

// cellRow is one row of the table cells.
type cellRow struct {
	bun.BaseModel `bun:"table:cells"`

	ModelID string `bun:"model_id,pk"`
	Cell    int64  `bun:"cell,pk"`
	Centre  []byte `bun:"centre"` // vectors.Encode
}

// neighbourRow is one row of the table neighbours.
type neighbourRow struct {
	bun.BaseModel `bun:"table:neighbours"`

	ModelID string `bun:"model_id,pk"`
	FileID  int64  `bun:"file_id,pk"`
	Cell    int64  `bun:"cell"`
	List    []byte `bun:"list"` // vectors.EncodeNeighbours
}

// groupRow is one row of the table lookalike_groups; GroupID is the
// group's medoid.
type groupRow struct {
	bun.BaseModel `bun:"table:lookalike_groups"`

	ModelID string  `bun:"model_id,pk"`
	FileID  int64   `bun:"file_id,pk"`
	GroupID int64   `bun:"group_id"`
	Alike   float64 `bun:"alike"` // the group's, on each of its rows
	Tau     float64 `bun:"tau"`   // the group's, on each of its rows
}

// replaceAll deletes the model's rows of a table and inserts rows in their
// place, in one transaction.
func replaceAll[R any](ctx context.Context, db *bun.DB, model string, rows []R) error {
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*R)(nil)).Where("model_id = ?", model).Exec(ctx); err != nil {
			return err
		}
		return insertRows(ctx, tx, rows)
	})
}

// insertRows inserts rows in parts of sqlitedb.Chunk, replacing a row with
// the same key.
func insertRows[R any](ctx context.Context, tx bun.Tx, rows []R) error {
	return sqlitedb.EachChunk(rows, func(part []R) error {
		_, err := tx.NewInsert().Model(&part).Replace().Exec(ctx)
		return err
	})
}

func (s *Store) PutCells(ctx context.Context, model string, centres [][]float32) error {
	rows := make([]cellRow, len(centres))
	for i, centre := range centres {
		rows[i] = cellRow{ModelID: model, Cell: int64(i), Centre: vectors.Encode(centre)}
	}
	return replaceAll(ctx, s.DB, model, rows)
}

func (s *Store) Cells(ctx context.Context, model string) ([][]float32, error) {
	var rows []cellRow
	if err := s.DB.NewSelect().Model(&rows).Where("model_id = ?", model).Order("cell").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([][]float32, len(rows))
	for i, row := range rows {
		centre, err := vectors.Decode(row.Centre)
		if err != nil {
			return nil, err
		}
		out[i] = centre
	}
	return out, nil
}

func (s *Store) PutNeighbours(ctx context.Context, model string, lists []c.Neighbours) error {
	rows := make([]neighbourRow, len(lists))
	for i, n := range lists {
		rows[i] = neighbourRow{ModelID: model, FileID: int64(n.File), Cell: int64(n.Cell), List: vectors.EncodeNeighbours(n.List)}
	}
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		return insertRows(ctx, tx, rows)
	})
}

// EachNeighbours reads the rows from an open cursor, as EachVector does.
func (s *Store) EachNeighbours(ctx context.Context, model string, fn func(c.Neighbours) error) error {
	rows, err := s.DB.NewSelect().Model((*neighbourRow)(nil)).
		Where("model_id = ?", model).Order("file_id").Rows(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row neighbourRow
		if err := s.DB.ScanRow(ctx, rows, &row); err != nil {
			return err
		}
		list, err := vectors.DecodeNeighbours(row.List)
		if err != nil {
			return err
		}
		if err := fn(c.Neighbours{File: c.FileID(row.FileID), Cell: int(row.Cell), List: list}); err != nil {
			return err
		}
	}
	return rows.Err()
}

// NeighboursOf reads the lists of the files given, a chunk at a time.
func (s *Store) NeighboursOf(ctx context.Context, model string, files []c.FileID) ([]c.Neighbours, error) {
	out := []c.Neighbours{}
	err := sqlitedb.EachChunk(files, func(part []c.FileID) error {
		var rows []neighbourRow
		err := s.DB.NewSelect().Model(&rows).Where("model_id = ?", model).
			Where("file_id IN (?)", bun.List(conv.Plain(part))).Scan(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			list, err := vectors.DecodeNeighbours(row.List)
			if err != nil {
				return err
			}
			out = append(out, c.Neighbours{File: c.FileID(row.FileID), Cell: int(row.Cell), List: list})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(out, func(a, b c.Neighbours) int { return cmp.Compare(a.File, b.File) })
	return out, nil
}

func (s *Store) ReplaceGroups(ctx context.Context, model string, groups []c.LookalikeGroup) error {
	var rows []groupRow
	for _, g := range groups {
		for _, f := range g.Members {
			rows = append(rows, groupRow{
				ModelID: model, FileID: int64(f), GroupID: int64(g.Medoid), Alike: float64(g.Alike), Tau: float64(g.Tau),
			})
		}
	}
	return replaceAll(ctx, s.DB, model, rows)
}

// groupSize is a group and its size, as Groups reads them.
type groupSize struct {
	GroupID int64   `bun:"group_id"`
	Size    int     `bun:"size"`
	Alike   float64 `bun:"alike"`
	Tau     float64 `bun:"tau"`
}

func (s *Store) Groups(ctx context.Context, model string, offset, limit int) ([]c.LookalikeGroup, error) {
	var sizes []groupSize
	err := s.DB.NewSelect().Model((*groupRow)(nil)).
		Column("group_id").ColumnExpr("COUNT(*) AS size").ColumnExpr("MAX(alike) AS alike").ColumnExpr("MAX(tau) AS tau").
		Where("model_id = ?", model).Group("group_id").
		OrderExpr("size DESC, group_id").Offset(int64(max(offset, 0))).Apply(sqlitedb.Limit(limit)).
		Scan(ctx, &sizes)
	if err != nil {
		return nil, err
	}
	out := make([]c.LookalikeGroup, len(sizes))
	for i, g := range sizes {
		out[i] = c.LookalikeGroup{Medoid: c.FileID(g.GroupID), Size: g.Size, Alike: float32(g.Alike), Tau: float32(g.Tau)}
	}
	return out, nil
}

func (s *Store) GroupOf(ctx context.Context, model string, file c.FileID) (c.LookalikeGroup, bool, error) {
	var place []groupRow
	err := s.DB.NewSelect().Model(&place).Column("group_id", "alike", "tau").
		Where("model_id = ?", model).Where("file_id = ?", int64(file)).
		Scan(ctx)
	if err != nil || len(place) == 0 {
		return c.LookalikeGroup{}, false, err
	}
	var members []int64
	if err = groupMembers(s.DB, model, place[0].GroupID).Scan(ctx, &members); err != nil {
		return c.LookalikeGroup{}, false, err
	}
	ids := conv.Typed[c.FileID](members)
	at := place[0]
	return c.LookalikeGroup{
		Medoid: c.FileID(at.GroupID), Size: len(ids), Members: ids, Alike: float32(at.Alike), Tau: float32(at.Tau),
	}, true, nil
}

// GroupFiles reads lookalike_groups_group (model_id, group_id, file_id)
// alone, in its order.
func (s *Store) GroupFiles(ctx context.Context, model string) (map[c.FileID][]c.FileID, error) {
	var rows []groupRow
	err := s.DB.NewSelect().Model(&rows).Column("group_id", "file_id").
		Where("model_id = ?", model).Order("group_id", "file_id").Scan(ctx)
	out := map[c.FileID][]c.FileID{}
	for _, r := range rows {
		out[c.FileID(r.GroupID)] = append(out[c.FileID(r.GroupID)], c.FileID(r.FileID))
	}
	return out, err
}

// groupMembers are a group's files in the order of their ID, read from
// lookalike_groups_group (model_id, group_id, file_id) alone.
func groupMembers(db bun.IDB, model string, group int64) *bun.SelectQuery {
	return db.NewSelect().Model((*groupRow)(nil)).Column("file_id").
		Where("model_id = ?", model).Where("group_id = ?", group).Order("file_id")
}
