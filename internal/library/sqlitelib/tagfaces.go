package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// A person recognised by face (ADR 0065 §6): the tag's switch, and the
// owner's answers for a face (board 147).

// tagFaceRow is one row of the table tag_faces.
type tagFaceRow struct {
	bun.BaseModel `bun:"table:tag_faces,alias:tf"`

	ID     int64   `bun:"id,pk,autoincrement"`
	FileID int64   `bun:"file_id"`
	TagID  int64   `bun:"tag_id"`
	X      float64 `bun:"x"`
	Y      float64 `bun:"y"`
	W      float64 `bun:"w"`
	H      float64 `bun:"h"`
	Answer string  `bun:"answer"`
}

func (r tagFaceRow) box() c.FaceBox { return c.FaceBox{X: r.X, Y: r.Y, W: r.W, H: r.H} }

func (r tagFaceRow) face() c.TagFace {
	return c.TagFace{File: c.FileID(r.FileID), Tag: c.TagID(r.TagID), Box: r.box(), Answer: c.FaceAnswer(r.Answer)}
}

func newTagFaceRow(f c.TagFace) tagFaceRow {
	return tagFaceRow{
		FileID: int64(f.File), TagID: int64(f.Tag), X: f.Box.X, Y: f.Box.Y, W: f.Box.W, H: f.Box.H,
		Answer: string(f.Answer),
	}
}

// SetTagByFace switches Recognise by face on or off for a tag.
func (l *Library) SetTagByFace(ctx context.Context, step c.StepID, tag c.TagID, on bool) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		var row tagRow
		err := tx.NewSelect().Model(&row).Where("id = ?", int64(tag)).Scan(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return c.ErrNoRow
		case err != nil:
			return err
		case on && row.Type != string(c.TagPerson):
			return c.ErrTagNotPerson
		case row.ByFace == on:
			return nil
		}
		return setColumn[tagRow](ctx, tx, "by_face", on, int64(tag))
	})
}

// dropUnfitByFace switches the tag's Recognise by face off when its new
// type is not a person's.
func dropUnfitByFace(ctx context.Context, tx bun.Tx, row tagRow) error {
	if row.Type == string(c.TagPerson) {
		return nil
	}
	_, err := tx.NewUpdate().Model((*tagRow)(nil)).Set("by_face = ?", false).
		Where("id = ?", row.ID).Where("by_face = ?", true).Exec(ctx)
	return err
}

// TagsByFace lists the tags with Recognise by face on, by ID.
func (l *Library) TagsByFace(ctx context.Context) ([]c.TagID, error) {
	ids := []int64{}
	err := l.db.NewSelect().Model((*tagRow)(nil)).Column("id").Where("by_face = ?", true).Order("id").Scan(ctx, &ids)
	return conv.Typed[c.TagID](ids), err
}

// TagsSaidByFace lists the tags with the owner's Yes for a face, by ID.
func (l *Library) TagsSaidByFace(ctx context.Context) ([]c.TagID, error) {
	ids := []int64{}
	err := l.db.NewSelect().Model((*tagFaceRow)(nil)).ColumnExpr("DISTINCT tag_id").
		Where("answer = ?", string(c.FaceYes)).Order("tag_id").Scan(ctx, &ids)
	return conv.Typed[c.TagID](ids), err
}

// SetTagFace stores the owner's answer for a face of a file and a tag, in
// place of the answers for the same face.
func (l *Library) SetTagFace(ctx context.Context, step c.StepID, f c.TagFace) error {
	if !f.Box.Valid() || !f.Answer.Valid() {
		return c.ErrBadTagFace
	}
	f.Box = f.Box.Rounded()
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(f.File)); err != nil {
			return err
		}
		if err := mustExist(ctx, tx, "tags", int64(f.Tag)); err != nil {
			return err
		}
		same, err := sameFaces(ctx, tx, f.File, f.Tag, f.Box)
		if err != nil {
			return err
		}
		if len(same) == 1 && same[0].face() == f {
			return nil
		}
		if err := deleteTagFaces(ctx, tx, same); err != nil {
			return err
		}
		row := newTagFaceRow(f)
		_, err = tx.NewInsert().Model(&row).Exec(ctx)
		return err
	})
}

// ClearTagFace takes away the answers of the file and tag for the face.
func (l *Library) ClearTagFace(ctx context.Context, step c.StepID, file c.FileID, tag c.TagID, box c.FaceBox) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		same, err := sameFaces(ctx, tx, file, tag, box)
		if err != nil {
			return err
		}
		return deleteTagFaces(ctx, tx, same)
	})
}

// sameFaces are the answers of the file and tag for the face of the box.
func sameFaces(ctx context.Context, tx bun.Tx, file c.FileID, tag c.TagID, box c.FaceBox) ([]tagFaceRow, error) {
	var rows []tagFaceRow
	if err := tx.NewSelect().Model(&rows).Where("file_id = ?", int64(file)).Where("tag_id = ?", int64(tag)).
		Order("id").Scan(ctx); err != nil {
		return nil, err
	}
	return keepRows(rows, func(r tagFaceRow) bool { return r.box().SameFace(box) }), nil
}

// keepRows are the rows the test holds for, in order.
func keepRows(rows []tagFaceRow, keep func(tagFaceRow) bool) []tagFaceRow {
	return slices.DeleteFunc(slices.Clone(rows), func(r tagFaceRow) bool { return !keep(r) })
}

// deleteTagFaces deletes the rows.
func deleteTagFaces(ctx context.Context, tx bun.Tx, rows []tagFaceRow) error {
	if len(rows) == 0 {
		return nil
	}
	ids := conv.Map(rows, func(r tagFaceRow) int64 { return r.ID })
	_, err := tx.NewDelete().Model((*tagFaceRow)(nil)).Where("id IN (?)", bun.List(ids)).Exec(ctx)
	return err
}

// TagFaces lists the answers of a tag, by file and then by box.
func (l *Library) TagFaces(ctx context.Context, tag c.TagID) ([]c.TagFace, error) {
	return l.tagFaces(ctx, "tag_id", int64(tag))
}

// FileTagFaces lists the answers of a file, by tag and then by box.
func (l *Library) FileTagFaces(ctx context.Context, file c.FileID) ([]c.TagFace, error) {
	return l.tagFaces(ctx, "file_id", int64(file))
}

// TagFacesOf lists the answers of the files given, by file.
func (l *Library) TagFacesOf(ctx context.Context, files []c.FileID) (map[c.FileID][]c.TagFace, error) {
	out := map[c.FileID][]c.TagFace{}
	err := eachChunk(files, func(part []int64) error {
		var rows []tagFaceRow
		if err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).
			Order("file_id", "tag_id", "y", "x", "id").Scan(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			out[c.FileID(r.FileID)] = append(out[c.FileID(r.FileID)], r.face())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// tagFaces reads the answers whose column, a name of this file, is the ID.
func (l *Library) tagFaces(ctx context.Context, column string, id int64) ([]c.TagFace, error) {
	var rows []tagFaceRow
	if err := l.db.NewSelect().Model(&rows).Where("? = ?", bun.Ident(column), id).
		Order("file_id", "tag_id", "y", "x", "id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, tagFaceRow.face), nil
}

// faceSide is one of the two a face's answer belongs to, its tag or its
// file: the column, and a row's ID on this side and on the other.
type faceSide struct {
	column    string
	of, other func(r tagFaceRow) int64
}

var (
	facesOfTag = faceSide{
		column: "tag_id",
		of:     func(r tagFaceRow) int64 { return r.TagID }, other: func(r tagFaceRow) int64 { return r.FileID },
	}
	facesOfFile = faceSide{
		column: "file_id",
		of:     func(r tagFaceRow) int64 { return r.FileID }, other: func(r tagFaceRow) int64 { return r.TagID },
	}
)

// moveTagFaces gives the answers of from, a tag or a file, to into; one
// for a face into has an answer for already is dropped.
func moveTagFaces(ctx context.Context, tx bun.Tx, side faceSide, from, into int64) error {
	var rows []tagFaceRow
	if err := tx.NewSelect().Model(&rows).
		Where("? IN (?, ?)", bun.Ident(side.column), from, into).Scan(ctx); err != nil {
		return err
	}
	kept := keepRows(rows, func(r tagFaceRow) bool { return side.of(r) == into })
	twice := keepRows(rows, func(r tagFaceRow) bool {
		return side.of(r) == from && slices.ContainsFunc(kept, func(k tagFaceRow) bool {
			return side.other(k) == side.other(r) && k.box().SameFace(r.box())
		})
	})
	if err := deleteTagFaces(ctx, tx, twice); err != nil {
		return err
	}
	_, err := tx.NewUpdate().Model((*tagFaceRow)(nil)).Set("? = ?", bun.Ident(side.column), into).
		Where("? = ?", bun.Ident(side.column), from).Exec(ctx)
	return err
}

// mergeTagFaces gives into the answers for faces of from, and from's
// switch when into is a person too.
func mergeTagFaces(ctx context.Context, tx bun.Tx, src, dst tagRow) error {
	if err := moveTagFaces(ctx, tx, facesOfTag, src.ID, dst.ID); err != nil {
		return err
	}
	if !src.ByFace || dst.ByFace || dst.Type != string(c.TagPerson) {
		return nil
	}
	return setColumn[tagRow](ctx, tx, "by_face", true, dst.ID)
}
