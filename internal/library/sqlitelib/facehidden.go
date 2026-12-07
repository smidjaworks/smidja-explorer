package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The faces of groups of strangers the owner hid (ADR 0070 §4), each by
// its picture and box.

// faceHiddenRow is one row of the table face_hidden.
type faceHiddenRow struct {
	bun.BaseModel `bun:"table:face_hidden,alias:fh"`

	ID     int64   `bun:"id,pk,autoincrement"`
	FileID int64   `bun:"file_id"`
	X      float64 `bun:"x"`
	Y      float64 `bun:"y"`
	W      float64 `bun:"w"`
	H      float64 `bun:"h"`
}

func (r faceHiddenRow) spot() c.FaceSpot {
	return c.FaceSpot{File: c.FileID(r.FileID), Box: c.FaceBox{X: r.X, Y: r.Y, W: r.W, H: r.H}}
}

// SetFacesHidden stores the faces not hidden yet, in one step.
func (l *Library) SetFacesHidden(ctx context.Context, step c.StepID, faces []c.FaceSpot) error {
	for _, f := range faces {
		if !f.Box.Valid() {
			return c.ErrBadTagFace
		}
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		for _, f := range faces {
			if err := setFaceHidden(ctx, tx, f.Rounded()); err != nil {
				return err
			}
		}
		return nil
	})
}

// setFaceHidden inserts one face unless it is hidden already.
func setFaceHidden(ctx context.Context, tx bun.Tx, f c.FaceSpot) error {
	if err := mustExist(ctx, tx, "files", int64(f.File)); err != nil {
		return err
	}
	have, err := hiddenOn(ctx, tx, f.File)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(have, func(r faceHiddenRow) bool { return r.spot().Same(f) }) {
		return nil
	}
	row := faceHiddenRow{FileID: int64(f.File), X: f.Box.X, Y: f.Box.Y, W: f.Box.W, H: f.Box.H}
	_, err = tx.NewInsert().Model(&row).Exec(ctx)
	return err
}

// hiddenOn is the hidden faces of a picture.
func hiddenOn(ctx context.Context, tx bun.Tx, file c.FileID) ([]faceHiddenRow, error) {
	var rows []faceHiddenRow
	err := tx.NewSelect().Model(&rows).Where("file_id = ?", int64(file)).Scan(ctx)
	return rows, err
}

// ClearFacesHidden deletes the hidden faces that are the faces given.
func (l *Library) ClearFacesHidden(ctx context.Context, step c.StepID, faces []c.FaceSpot) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		for _, f := range faces {
			have, err := hiddenOn(ctx, tx, f.File)
			if err != nil {
				return err
			}
			for _, r := range have {
				if !r.spot().Same(f) {
					continue
				}
				if _, err := tx.NewDelete().Model((*faceHiddenRow)(nil)).Where("id = ?", r.ID).Exec(ctx); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// FacesHidden lists every hidden face, by picture, then by box.
func (l *Library) FacesHidden(ctx context.Context) ([]c.FaceSpot, error) {
	var rows []faceHiddenRow
	if err := l.db.NewSelect().Model(&rows).Order("file_id", "y", "x", "w", "h", "id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, faceHiddenRow.spot), nil
}
