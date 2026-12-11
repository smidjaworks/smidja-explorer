package sqlitelib

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The owner's marks on a picture's faces (ADR 0065 §8): not a face, and a
// face drawn, each by its picture and box.

// faceMarkRow is one row of the table face_marks.
type faceMarkRow struct {
	bun.BaseModel `bun:"table:face_marks,alias:fm"`

	ID     int64   `bun:"id,pk,autoincrement"`
	FileID int64   `bun:"file_id"`
	Kind   string  `bun:"kind"`
	X      float64 `bun:"x"`
	Y      float64 `bun:"y"`
	W      float64 `bun:"w"`
	H      float64 `bun:"h"`
	Points string  `bun:"points"`    // a face drawn's points as JSON, "" for none
	At     int64   `bun:"marked_at"` // when it was made, Unix nanoseconds; 0 not known
}

// mark is the row as the store's callers see it; points that do not read
// back are none.
func (r faceMarkRow) mark() c.FaceMark {
	m := c.FaceMark{File: c.FileID(r.FileID), Kind: c.FaceMarkKind(r.Kind), Box: c.FaceBox{X: r.X, Y: r.Y, W: r.W, H: r.H}, At: fromNanos(r.At)}
	if r.Points == "" {
		return m
	}
	var flat [2 * c.FacePoints]float64
	if json.Unmarshal([]byte(r.Points), &flat) != nil {
		return m
	}
	var pts [c.FacePoints]c.FacePoint
	for i := range pts {
		pts[i] = c.FacePoint{X: flat[2*i], Y: flat[2*i+1]}
	}
	m.Points = &pts
	return m
}

// markRow is the row of a mark, rounded.
func markRow(m c.FaceMark) (faceMarkRow, error) {
	row := faceMarkRow{FileID: int64(m.File), Kind: string(m.Kind), X: m.Box.X, Y: m.Box.Y, W: m.Box.W, H: m.Box.H, At: nanos(m.At)}
	if m.Points == nil {
		return row, nil
	}
	flat := make([]float64, 0, 2*c.FacePoints)
	for _, p := range m.Points {
		flat = append(flat, p.X, p.Y)
	}
	b, err := json.Marshal(flat)
	row.Points = string(b)
	return row, err
}

// SetFaceMark replaces the picture's mark of the kind on the same face, in
// one step.
func (l *Library) SetFaceMark(ctx context.Context, step c.StepID, m c.FaceMark) error {
	if !m.Valid() {
		return c.ErrBadTagFace
	}
	row, err := markRow(m.Rounded())
	if err != nil {
		return err
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", row.FileID); err != nil {
			return err
		}
		if err := clearMarks(ctx, tx, m.File, m.Kind, m.Box); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&row).Exec(ctx)
		return err
	})
}

// ClearFaceMark deletes the picture's marks of the kind on the face.
func (l *Library) ClearFaceMark(ctx context.Context, step c.StepID, file c.FileID, kind c.FaceMarkKind, box c.FaceBox) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return clearMarks(ctx, tx, file, kind, box)
	})
}

// clearMarks deletes the marks of the kind on the face of a picture.
func clearMarks(ctx context.Context, tx bun.Tx, file c.FileID, kind c.FaceMarkKind, box c.FaceBox) error {
	var rows []faceMarkRow
	if err := tx.NewSelect().Model(&rows).Where("file_id = ? AND kind = ?", int64(file), string(kind)).Scan(ctx); err != nil {
		return err
	}
	for _, r := range rows {
		if !r.mark().Marks(kind, box) {
			continue
		}
		if _, err := tx.NewDelete().Model((*faceMarkRow)(nil)).Where("id = ?", r.ID).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// FaceMarks lists the marks of the files given, by file.
func (l *Library) FaceMarks(ctx context.Context, files []c.FileID) (map[c.FileID][]c.FaceMark, error) {
	out := map[c.FileID][]c.FaceMark{}
	err := eachChunk(files, func(part []int64) error {
		var rows []faceMarkRow
		if err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			out[c.FileID(r.FileID)] = append(out[c.FileID(r.FileID)], r.mark())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for file := range out {
		slices.SortFunc(out[file], c.FaceMark.Compare)
	}
	return out, nil
}

// FaceMarkFiles lists the files with a mark of the kind, by ID.
func (l *Library) FaceMarkFiles(ctx context.Context, kind c.FaceMarkKind) ([]c.FileID, error) {
	ids := []int64{}
	err := l.db.NewSelect().Model((*faceMarkRow)(nil)).ColumnExpr("DISTINCT file_id").
		Where("kind = ?", string(kind)).Order("file_id").Scan(ctx, &ids)
	return conv.Typed[c.FileID](ids), err
}
