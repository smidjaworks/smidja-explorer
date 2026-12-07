package sqlitevec

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The groups of the faces no one is named for (ADR 0070 §5): each face's
// neighbour list and its place in a group, tied to the recogniser.

// faceListRow is one row of the table face_neighbours.
type faceListRow struct {
	bun.BaseModel `bun:"table:face_neighbours"`

	ModelID string `bun:"model_id,pk"`
	FileID  int64  `bun:"file_id,pk"`
	Idx     int64  `bun:"idx,pk"`
	List    []byte `bun:"list"` // vectors.EncodeFaceNeighbours
}

// faceGroupRow is one row of the table face_groups.
type faceGroupRow struct {
	bun.BaseModel `bun:"table:face_groups"`

	ModelID   string  `bun:"model_id,pk"`
	FileID    int64   `bun:"file_id,pk"`
	Idx       int64   `bun:"idx,pk"`
	GroupFile int64   `bun:"group_file"`
	GroupIdx  int64   `bun:"group_idx"`
	Alike     float64 `bun:"alike"`
}

func (r faceGroupRow) face() c.FaceRef { return c.FaceRef{File: c.FileID(r.FileID), Face: int(r.Idx)} }

func (r faceGroupRow) group() c.FaceRef {
	return c.FaceRef{File: c.FileID(r.GroupFile), Face: int(r.GroupIdx)}
}

func (s *Store) PutFaceNeighbours(ctx context.Context, model string, lists []c.FaceNeighbours, gone []c.FaceRef) error {
	rows := make([]faceListRow, len(lists))
	for i, n := range lists {
		rows[i] = faceListRow{ModelID: model, FileID: int64(n.Face.File), Idx: int64(n.Face.Face), List: vectors.EncodeFaceNeighbours(n.List)}
	}
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, f := range gone {
			_, err := tx.NewDelete().Model((*faceListRow)(nil)).Where("model_id = ?", model).
				Where("file_id = ?", int64(f.File)).Where("idx = ?", int64(f.Face)).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return insertRows(ctx, tx, rows)
	})
}

// EachFaceNeighbours reads the rows from an open cursor, as EachVector
// does.
func (s *Store) EachFaceNeighbours(ctx context.Context, model string, fn func(c.FaceNeighbours) error) error {
	rows, err := s.DB.NewSelect().Model((*faceListRow)(nil)).
		Where("model_id = ?", model).Order("file_id", "idx").Rows(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row faceListRow
		if err := s.DB.ScanRow(ctx, rows, &row); err != nil {
			return err
		}
		list, err := vectors.DecodeFaceNeighbours(row.List)
		if err != nil {
			return err
		}
		if err := fn(c.FaceNeighbours{Face: c.FaceRef{File: c.FileID(row.FileID), Face: int(row.Idx)}, List: list}); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Store) ReplaceFaceGroups(ctx context.Context, model string, groups []c.FaceGroup) error {
	var rows []faceGroupRow
	for _, g := range groups {
		for _, f := range g.Members {
			rows = append(rows, faceGroupRow{
				ModelID: model, FileID: int64(f.File), Idx: int64(f.Face),
				GroupFile: int64(g.Face.File), GroupIdx: int64(g.Face.Face), Alike: float64(vectors.FromHalf(vectors.ToHalf(g.Alike))),
			})
		}
	}
	return replaceAll(ctx, s.DB, model, rows)
}

func (s *Store) FaceGroups(ctx context.Context, model string) ([]c.FaceGroup, error) {
	var rows []faceGroupRow
	if err := s.DB.NewSelect().Model(&rows).Where("model_id = ?", model).Scan(ctx); err != nil {
		return nil, err
	}
	by := map[c.FaceRef]*c.FaceGroup{}
	for _, r := range rows {
		g, ok := by[r.group()]
		if !ok {
			g = &c.FaceGroup{Face: r.group(), Alike: float32(r.Alike)}
			by[r.group()] = g
		}
		g.Members = append(g.Members, r.face())
	}
	out := make([]c.FaceGroup, 0, len(by))
	for _, g := range by {
		slices.SortFunc(g.Members, c.FaceRef.Compare)
		g.Size = len(g.Members)
		out = append(out, *g)
	}
	vectors.SortFaceGroups(out)
	return out, nil
}

// deleteFaceGroupsOf deletes the files' lists and places in a group, and
// the groups they are the representative of, in the transaction.
func deleteFaceGroupsOf(ctx context.Context, tx bun.Tx, files []int64) error {
	ids := bun.List(files)
	if _, err := tx.NewDelete().Model((*faceListRow)(nil)).Where("file_id IN (?)", ids).Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewDelete().Model((*faceGroupRow)(nil)).Where("file_id IN (?) OR group_file IN (?)", ids, ids).Exec(ctx)
	return err
}
