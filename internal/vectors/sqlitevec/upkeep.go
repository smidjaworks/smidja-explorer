package sqlitevec

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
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
	err := s.db.NewSelect().Model(&rows).
		Where("model_id = ?", model).
		Where("file_id IN (?)", bun.List(sqlitedb.IDs(files))).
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
	err := s.db.NewRaw(`SELECT DISTINCT model_id FROM vectors
		UNION SELECT DISTINCT model_id FROM cells
		UNION SELECT DISTINCT model_id FROM neighbours
		UNION SELECT DISTINCT model_id FROM lookalike_groups
		ORDER BY 1`).Scan(ctx, &models)
	return models, err
}

func (s *Store) FilesOf(ctx context.Context, model string, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	err := s.db.NewSelect().Model((*vectorRow)(nil)).Distinct().Column("file_id").
		Where("model_id = ?", model).Where("file_id > ?", int64(after)).
		Order("file_id").Limit(int64(limit)).
		Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	return sqlitedb.Typed[c.FileID](ids), nil
}

// DeleteModelData deletes the model's rows of each table, deleteStep rows a
// transaction.
func (s *Store) DeleteModelData(ctx context.Context, model string) error {
	for _, table := range []any{(*vectorRow)(nil), (*cellRow)(nil), (*neighbourRow)(nil), (*groupRow)(nil)} {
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
		step := s.db.NewSelect().Model(table).Column("rowid").Where("model_id = ?", model).Limit(deleteStep)
		res, err := s.db.NewDelete().Model(table).Where("rowid IN (?)", step).Exec(ctx)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n < deleteStep {
			return err
		}
	}
}

// FileIDs lists the files with a row in any table.
func (s *Store) FileIDs(ctx context.Context, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	err := s.db.NewRaw(`SELECT file_id FROM vectors WHERE file_id > ?
		UNION SELECT file_id FROM neighbours WHERE file_id > ?
		UNION SELECT file_id FROM lookalike_groups WHERE file_id > ?
		ORDER BY file_id LIMIT ?`, int64(after), int64(after), int64(after), limit).Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	return sqlitedb.Typed[c.FileID](ids), nil
}

// Space is the size of vectors.db and the room deleted rows left in it.
func (s *Store) Space(ctx context.Context) (c.StoreSpace, error) {
	size, free, err := sqlitedb.Space(ctx, s.db)
	return c.StoreSpace{Bytes: size, Free: free}, err
}

// modelBytes is the bytes of one model's vectors.
type modelBytes struct {
	Model string `bun:"model_id"`
	Bytes int64  `bun:"bytes"`
}

// ModelBytes sums each model's vectors; length() of a blob reads no vector.
func (s *Store) ModelBytes(ctx context.Context) (map[string]int64, error) {
	var rows []modelBytes
	err := s.db.NewSelect().Model((*vectorRow)(nil)).ColumnExpr("model_id, SUM(length(vec)) AS bytes").
		Group("model_id").Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.Model] = r.Bytes
	}
	return out, nil
}

// Compact gives free pages back to the disk, step bytes at most; the file's
// auto_vacuum is INCREMENTAL (Schema), so each step is short.
func (s *Store) Compact(ctx context.Context, step int64) (int64, error) {
	return sqlitedb.Shrink(ctx, s.db, step)
}
