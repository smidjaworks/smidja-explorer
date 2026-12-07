package sqlitevec

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/vectors"
)

// faceRow is one row of the table faces (ADR 0065 §5).
type faceRow struct {
	bun.BaseModel `bun:"table:faces"`

	ModelID string  `bun:"model_id,pk"`
	FileID  int64   `bun:"file_id,pk"`
	Idx     int64   `bun:"idx,pk"` // from 1: the ViewFace vector's index
	X       float64 `bun:"x"`
	Y       float64 `bun:"y"`
	W       float64 `bun:"w"`
	H       float64 `bun:"h"`
	Score   float64 `bun:"score"`
	Points  []byte  `bun:"points"` // vectors.EncodePoints
	Drawn   bool    `bun:"drawn"`  // a face the owner drew (ADR 0065 §8)
}

func (r faceRow) face() (c.Face, error) {
	points, err := vectors.DecodePoints(r.Points)
	return c.Face{X: r.X, Y: r.Y, W: r.W, H: r.H, Score: r.Score, Points: points, Drawn: r.Drawn}, err
}

// faceSeenRow is one row of the table faces_seen: a detector's look at a
// file, the size of the picture it read and how many faces it found.
type faceSeenRow struct {
	bun.BaseModel `bun:"table:faces_seen"`

	ModelID string `bun:"model_id,pk"`
	FileID  int64  `bun:"file_id,pk"`
	Width   int64  `bun:"width"`
	Height  int64  `bun:"height"`
	Count   int64  `bun:"count"`
}

// PutFaces replaces the detector's rows of the file and deletes the file's
// face vectors of every model, in one transaction.
func (s *Store) PutFaces(ctx context.Context, model string, file c.FileID, found c.FileFaces) error {
	if err := found.Check(); err != nil {
		return err
	}
	rows := make([]faceRow, len(found.Faces))
	for i, f := range found.Faces {
		rows[i] = faceRow{
			ModelID: model, FileID: int64(file), Idx: int64(i + 1),
			X: f.X, Y: f.Y, W: f.W, H: f.H, Score: f.Score, Points: vectors.EncodePoints(f.Points), Drawn: f.Drawn,
		}
	}
	seen := faceSeenRow{
		ModelID: model, FileID: int64(file),
		Width: int64(found.Width), Height: int64(found.Height), Count: int64(len(rows)),
	}
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewDelete().Model((*faceRow)(nil)).
			Where("model_id = ?", model).Where("file_id = ?", int64(file)).Exec(ctx)
		if err != nil {
			return err
		}
		_, err = tx.NewDelete().Model((*vectorRow)(nil)).
			Where("file_id = ?", int64(file)).Where("view_kind = ?", string(c.ViewFace)).Exec(ctx)
		if err != nil {
			return err
		}
		if err := deleteFaceGroupsOf(ctx, tx, []int64{int64(file)}); err != nil {
			return err
		}
		if err := insertRows(ctx, tx, rows); err != nil {
			return err
		}
		_, err = tx.NewInsert().Model(&seen).Replace().Exec(ctx)
		return err
	})
}

// AddFace puts the face after the picture's last and counts it in the
// look, in one transaction.
func (s *Store) AddFace(ctx context.Context, model string, file c.FileID, face c.Face) (int, error) {
	var n int
	err := s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var seen faceSeenRow
		err := tx.NewSelect().Model(&seen).Where("model_id = ?", model).Where("file_id = ?", int64(file)).Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return c.ErrNoRow
		}
		if err != nil {
			return err
		}
		probe := c.FileFaces{Width: int(seen.Width), Height: int(seen.Height), Faces: []c.Face{face}}
		if seen.Count >= c.MaxFacesPerFile || probe.Check() != nil {
			return c.ErrBadFaces
		}
		n = int(seen.Count) + 1
		row := faceRow{
			ModelID: model, FileID: int64(file), Idx: int64(n),
			X: face.X, Y: face.Y, W: face.W, H: face.H, Score: face.Score, Points: vectors.EncodePoints(face.Points), Drawn: face.Drawn,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
		seen.Count = int64(n)
		_, err = tx.NewUpdate().Model(&seen).WherePK().Column("count").Exec(ctx)
		return err
	})
	return n, err
}

// Faces reads the looks first, so a file looked at without a face is
// there with its size, then the faces by number.
func (s *Store) Faces(ctx context.Context, model string, files []c.FileID) (map[c.FileID]c.FileFaces, error) {
	seen, err := s.seen(ctx, model, files)
	if err != nil || len(seen) == 0 {
		return map[c.FileID]c.FileFaces{}, err
	}
	out := make(map[c.FileID]c.FileFaces, len(seen))
	for _, look := range seen {
		out[c.FileID(look.FileID)] = c.FileFaces{Width: int(look.Width), Height: int(look.Height)}
	}
	var rows []faceRow
	err = s.DB.NewSelect().Model(&rows).
		Where("model_id = ?", model).
		Where("file_id IN (?)", bun.List(conv.Plain(files))).
		Order("file_id", "idx").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		face, err := row.face()
		if err != nil {
			return nil, err
		}
		found := out[c.FileID(row.FileID)]
		found.Faces = append(found.Faces, face)
		out[c.FileID(row.FileID)] = found
	}
	return out, nil
}

func (s *Store) FacesSeen(ctx context.Context, model string, files []c.FileID) (map[c.FileID]int, error) {
	rows, err := s.seen(ctx, model, files)
	if err != nil {
		return nil, err
	}
	out := make(map[c.FileID]int, len(rows))
	for _, row := range rows {
		out[c.FileID(row.FileID)] = int(row.Count)
	}
	return out, nil
}

// seen reads the detector's looks at the files.
func (s *Store) seen(ctx context.Context, model string, files []c.FileID) ([]faceSeenRow, error) {
	if len(files) == 0 {
		return nil, nil
	}
	var rows []faceSeenRow
	err := s.DB.NewSelect().Model(&rows).
		Where("model_id = ?", model).
		Where("file_id IN (?)", bun.List(conv.Plain(files))).
		Scan(ctx)
	return rows, err
}

// faceCounts is CountFaces' one row.
type faceCounts struct {
	Files     int `bun:"files"`
	WithFaces int `bun:"with_faces"`
	Faces     int `bun:"faces"`
}

// CountFaces reads the detector's looks alone, by their key.
func (s *Store) CountFaces(ctx context.Context, model string) (c.FaceCounts, error) {
	var n faceCounts
	err := s.DB.NewSelect().Model((*faceSeenRow)(nil)).
		ColumnExpr("COUNT(*) AS files").
		ColumnExpr("COUNT(CASE WHEN count > 0 THEN 1 END) AS with_faces").
		ColumnExpr("COALESCE(SUM(count), 0) AS faces").
		Where("model_id = ?", model).
		Scan(ctx, &n)
	return c.FaceCounts(n), err
}

// deleteOrphanFaceVectors deletes, in steps, the face vectors of the files
// the detector has looked at and no other detector has: once its faces go
// their numbers name nothing.
func (s *Store) deleteOrphanFaceVectors(ctx context.Context, detector string) error {
	for {
		other := s.DB.NewSelect().TableExpr("faces_seen AS o").ColumnExpr("1").
			Where("o.file_id = v.file_id").Where("o.model_id <> ?", detector)
		step := s.DB.NewSelect().TableExpr("vectors AS v").ColumnExpr("v.rowid").
			Where("v.view_kind = ?", string(c.ViewFace)).
			Where("v.file_id IN (SELECT file_id FROM faces_seen WHERE model_id = ?)", detector).
			Where("NOT EXISTS (?)", other).
			Limit(deleteStep)
		res, err := s.DB.NewDelete().Model((*vectorRow)(nil)).Where("rowid IN (?)", step).Exec(ctx)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n < deleteStep {
			return err
		}
	}
}
