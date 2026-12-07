package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The owner's answers that two faces are not the same person (ADR 0070
// §4), each face by its picture and box.

// faceApartRow is one row of the table face_apart.
type faceApartRow struct {
	bun.BaseModel `bun:"table:face_apart,alias:fa"`

	ID    int64   `bun:"id,pk,autoincrement"`
	FileA int64   `bun:"file_a"`
	XA    float64 `bun:"xa"`
	YA    float64 `bun:"ya"`
	WA    float64 `bun:"wa"`
	HA    float64 `bun:"ha"`
	FileB int64   `bun:"file_b"`
	XB    float64 `bun:"xb"`
	YB    float64 `bun:"yb"`
	WB    float64 `bun:"wb"`
	HB    float64 `bun:"hb"`
}

func (r faceApartRow) pair() c.FaceApart {
	return c.FaceApart{
		A: c.FaceSpot{File: c.FileID(r.FileA), Box: c.FaceBox{X: r.XA, Y: r.YA, W: r.WA, H: r.HA}},
		B: c.FaceSpot{File: c.FileID(r.FileB), Box: c.FaceBox{X: r.XB, Y: r.YB, W: r.WB, H: r.HB}},
	}
}

func newFaceApartRow(p c.FaceApart) faceApartRow {
	a, b := p.A.Box, p.B.Box
	return faceApartRow{
		FileA: int64(p.A.File), XA: a.X, YA: a.Y, WA: a.W, HA: a.H,
		FileB: int64(p.B.File), XB: b.X, YB: b.Y, WB: b.W, HB: b.H,
	}
}

// SetFacesApart stores the pairs not stored yet, in one step.
func (l *Library) SetFacesApart(ctx context.Context, step c.StepID, pairs []c.FaceApart) error {
	for _, p := range pairs {
		if !p.Valid() {
			return c.ErrBadTagFace
		}
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		for _, p := range pairs {
			if err := setFaceApart(ctx, tx, p.Rounded()); err != nil {
				return err
			}
		}
		return nil
	})
}

// setFaceApart inserts one pair unless its two faces have one already.
func setFaceApart(ctx context.Context, tx bun.Tx, p c.FaceApart) error {
	for _, f := range []c.FileID{p.A.File, p.B.File} {
		if err := mustExist(ctx, tx, "files", int64(f)); err != nil {
			return err
		}
	}
	var rows []faceApartRow
	err := tx.NewSelect().Model(&rows).
		Where("(file_a = ? AND file_b = ?) OR (file_a = ? AND file_b = ?)",
			int64(p.A.File), int64(p.B.File), int64(p.B.File), int64(p.A.File)).Scan(ctx)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(rows, func(r faceApartRow) bool { return r.pair().Same(p) }) {
		return nil
	}
	row := newFaceApartRow(p)
	_, err = tx.NewInsert().Model(&row).Exec(ctx)
	return err
}

// FacesApart lists every pair, by A, then by B.
func (l *Library) FacesApart(ctx context.Context) ([]c.FaceApart, error) {
	var rows []faceApartRow
	if err := l.db.NewSelect().Model(&rows).Order("file_a", "ya", "xa", "file_b", "yb", "xb", "id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, faceApartRow.pair), nil
}

// foldFacesApart gives into the answers of from, on either side.
func foldFacesApart(ctx context.Context, tx bun.Tx, from, into int64) error {
	for _, col := range []string{"file_a", "file_b"} {
		_, err := tx.NewUpdate().Model((*faceApartRow)(nil)).Set("? = ?", bun.Ident(col), into).
			Where("? = ?", bun.Ident(col), from).Exec(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
