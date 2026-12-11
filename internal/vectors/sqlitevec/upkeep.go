package sqlitevec

import (
	"context"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/vectors"
)

// deleteStep is how many rows one step of DeleteModelData deletes: each
// step is its own short write (ADR 0047 §6).
const deleteStep = 5_000

func (s *Store) GetVectors(ctx context.Context, model string, files []c.FileID) (map[c.FileID][]c.ViewVector, error) {
	out := map[c.FileID][]c.ViewVector{}
	if len(files) == 0 {
		return out, nil
	}
	var rows []vectorRow
	err := s.DB.NewSelect().Model(&rows).
		Where("model_id = ?", model).
		Where("file_id IN (?)", bun.List(conv.Plain(files))).
		Order("file_id", "view_kind", "view_index").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		vec, err := vectors.Decode(row.Vec)
		if err != nil {
			return nil, err
		}
		file := c.FileID(row.FileID)
		out[file] = append(out[file], c.ViewVector{View: row.view(), Vec: vec})
	}
	return out, nil
}

// Models lists the models of every table.
func (s *Store) Models(ctx context.Context) ([]string, error) {
	var models []string
	err := s.DB.NewRaw(`SELECT DISTINCT model_id FROM vectors
		UNION SELECT DISTINCT model_id FROM cells
		UNION SELECT DISTINCT model_id FROM neighbours
		UNION SELECT DISTINCT model_id FROM lookalike_groups
		UNION SELECT DISTINCT model_id FROM tag_vectors
		UNION SELECT DISTINCT model_id FROM faces_seen
		UNION SELECT DISTINCT model_id FROM face_neighbours
		UNION SELECT DISTINCT model_id FROM face_groups
		ORDER BY 1`).Scan(ctx, &models)
	return models, err
}

// FilesOf lists the files of the model's vectors and, for a detector, of
// its looks.
func (s *Store) FilesOf(ctx context.Context, model string, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	looks := s.DB.NewSelect().Model((*faceSeenRow)(nil)).Column("file_id").
		Where("model_id = ?", model).Where("file_id > ?", int64(after))
	either := s.DB.NewSelect().Model((*vectorRow)(nil)).Column("file_id").
		Where("model_id = ?", model).Where("file_id > ?", int64(after)).
		Union(looks)
	err := s.DB.NewSelect().TableExpr("(?) AS f", either).Column("file_id").
		Order("file_id").Apply(sqlitedb.Limit(limit)).
		Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](ids), nil
}

// DeleteModelData deletes the model's rows of each table, deleteStep rows a
// transaction. A detector's looks go last: until then they say which
// pictures' face vectors go with its faces.
func (s *Store) DeleteModelData(ctx context.Context, model string) error {
	if err := s.deleteOrphanFaceVectors(ctx, model); err != nil {
		return err
	}
	tables := []any{
		(*vectorRow)(nil), (*cellRow)(nil), (*neighbourRow)(nil), (*groupRow)(nil), (*tagVectorRow)(nil),
		(*faceRow)(nil), (*faceSeenRow)(nil), (*faceListRow)(nil), (*faceGroupRow)(nil),
	}
	for _, table := range tables {
		if err := s.deleteInSteps(ctx, table, model); err != nil {
			return err
		}
	}
	return nil
}

// deleteInSteps deletes the rows of model from the table of a Bun model,
// a step at a time, until none is left.
func (s *Store) deleteInSteps(ctx context.Context, table any, model string) error {
	for {
		step := s.DB.NewSelect().Model(table).Column("rowid").Where("model_id = ?", model).Limit(deleteStep)
		res, err := s.DB.NewDelete().Model(table).Where("rowid IN (?)", step).Exec(ctx)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n < deleteStep {
			return err
		}
	}
}

// FileIDs lists the files with a row in any table, a layout too.
func (s *Store) FileIDs(ctx context.Context, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	err := s.DB.NewRaw(`SELECT file_id FROM vectors WHERE file_id > ?
		UNION SELECT file_id FROM neighbours WHERE file_id > ?
		UNION SELECT file_id FROM lookalike_groups WHERE file_id > ?
		UNION SELECT file_id FROM faces_seen WHERE file_id > ?
		UNION SELECT file_id FROM face_neighbours WHERE file_id > ?
		UNION SELECT file_id FROM face_groups WHERE file_id > ?
		UNION SELECT file_id FROM layouts WHERE file_id > ?
		ORDER BY file_id LIMIT ?`, int64(after), int64(after), int64(after), int64(after), int64(after), int64(after), int64(after), limit).Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](ids), nil
}

// modelBytes is the bytes of one model's vectors.
type modelBytes struct {
	Model string `bun:"model_id"`
	Bytes int64  `bun:"bytes"`
}

// ModelBytes sums each model's vectors, length() of a blob reading no
// vector, and each detector's faces at vectors.FaceBytes, counted from the
// looks.
func (s *Store) ModelBytes(ctx context.Context) (map[string]int64, error) {
	var rows, faces []modelBytes
	err := s.DB.NewSelect().Model((*vectorRow)(nil)).ColumnExpr("model_id, SUM(length(vec)) AS bytes").
		Group("model_id").Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	err = s.DB.NewSelect().Model((*faceSeenRow)(nil)).ColumnExpr("model_id, SUM(count) * ? AS bytes", vectors.FaceBytes).
		Group("model_id").Having("SUM(count) > 0").Scan(ctx, &faces)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows)+len(faces))
	for _, r := range append(rows, faces...) {
		out[r.Model] += r.Bytes
	}
	return out, nil
}
