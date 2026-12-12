package sqlitelib

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// The pictures the owner gave tags (ADR 0078).

// tagPictureRow is one row of the table tag_pictures.
type tagPictureRow struct {
	bun.BaseModel `bun:"table:tag_pictures,alias:tp"`

	TagID  int64   `bun:"tag_id,pk"`
	From   string  `bun:"came_from"`
	FileID int64   `bun:"file_id"`
	Path   string  `bun:"path"`
	X      float64 `bun:"x"`
	Y      float64 `bun:"y"`
	W      float64 `bun:"w"`
	H      float64 `bun:"h"`
	Turn   int     `bun:"turn"`
	SetAt  int64   `bun:"set_at"`
	Cut    string  `bun:"cut"` // base64: the log of undo keeps rows as JSON
}

func (r tagPictureRow) picture() (c.TagPicture, error) {
	p := c.TagPicture{
		Tag: c.TagID(r.TagID), From: c.TagPictureFrom(r.From), File: c.FileID(r.FileID), Path: r.Path,
		Box: c.FaceBox{X: r.X, Y: r.Y, W: r.W, H: r.H}, Turn: r.Turn, SetAt: fromNanos(r.SetAt),
	}
	if r.Cut == "" {
		return p, nil
	}
	cut, err := base64.StdEncoding.DecodeString(r.Cut)
	if err != nil {
		return p, fmt.Errorf("the picture of tag %d: %w", r.TagID, err)
	}
	p.Cut = cut
	return p, nil
}

// TagPictures lists the pictures of tags, by tag, without their copies.
func (l *Library) TagPictures(ctx context.Context) ([]c.TagPicture, error) {
	var rows []tagPictureRow
	if err := l.db.NewSelect().Model(&rows).ExcludeColumn("cut").Order("tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]c.TagPicture, 0, len(rows))
	for _, r := range rows {
		p, err := r.picture()
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// TagPicture is a tag's picture with its copy.
func (l *Library) TagPicture(ctx context.Context, tag c.TagID) (c.TagPicture, error) {
	var row tagPictureRow
	if err := l.db.NewSelect().Model(&row).Where("tag_id = ?", int64(tag)).Scan(ctx); err != nil {
		return c.TagPicture{}, found(err)
	}
	return row.picture()
}

// SetTagPicture stores a tag's picture in place of the one before it.
func (l *Library) SetTagPicture(ctx context.Context, step c.StepID, p c.TagPicture) error {
	if !p.Valid() {
		return c.ErrBadTagPicture
	}
	box := p.Box.Rounded()
	row := tagPictureRow{
		TagID: int64(p.Tag), From: string(p.From), FileID: int64(p.File), Path: p.Path,
		X: box.X, Y: box.Y, W: box.W, H: box.H, Turn: c.TurnOf(p.Turn), SetAt: nanos(l.clock()),
		Cut: base64.StdEncoding.EncodeToString(p.Cut),
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", row.TagID); err != nil {
			return err
		}
		if row.FileID != 0 {
			if err := mustExist(ctx, tx, "files", row.FileID); err != nil {
				return err
			}
		}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (tag_id) DO UPDATE").
			Set("came_from = EXCLUDED.came_from, file_id = EXCLUDED.file_id, path = EXCLUDED.path").
			Set("x = EXCLUDED.x, y = EXCLUDED.y, w = EXCLUDED.w, h = EXCLUDED.h, turn = EXCLUDED.turn").
			Set("set_at = EXCLUDED.set_at, cut = EXCLUDED.cut").Exec(ctx)
		return err
	})
}

// ClearTagPicture takes a tag's picture away.
func (l *Library) ClearTagPicture(ctx context.Context, step c.StepID, tag c.TagID) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewDelete().Model((*tagPictureRow)(nil)).Where("tag_id = ?", int64(tag)).Exec(ctx)
		return err
	})
}

// mergeTagPicture gives into from's picture when into has none; from's own
// goes with it otherwise.
func mergeTagPicture(ctx context.Context, tx bun.Tx, from, into int64) error {
	has, err := tx.NewSelect().Model((*tagPictureRow)(nil)).Where("tag_id = ?", into).Exists(ctx)
	if err != nil || has {
		return err
	}
	_, err = tx.NewUpdate().Model((*tagPictureRow)(nil)).Set("tag_id = ?", into).Where("tag_id = ?", from).Exec(ctx)
	return err
}
