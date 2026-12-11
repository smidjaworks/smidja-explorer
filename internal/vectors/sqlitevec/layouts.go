package sqlitevec

import (
	"context"
	"database/sql"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// layoutRow is one row of the table layouts (ADR 0077).
type layoutRow struct {
	bun.BaseModel `bun:"table:layouts"`

	FileID  int64  `bun:"file_id,pk"`
	Version int64  `bun:"version"`
	Cells   []byte `bun:"cells"` // internal/layout's Map
}

func (s *Store) PutLayout(ctx context.Context, file c.FileID, version int, cells []byte) error {
	row := layoutRow{FileID: int64(file), Version: int64(version), Cells: slices.Clone(cells)}
	_, err := s.DB.NewInsert().Model(&row).On("CONFLICT (file_id) DO UPDATE").
		Set("version = EXCLUDED.version").Set("cells = EXCLUDED.cells").Exec(ctx)
	return err
}

func (s *Store) Layouts(ctx context.Context, version int, files []c.FileID) (map[c.FileID][]byte, error) {
	out := map[c.FileID][]byte{}
	if len(files) == 0 {
		return out, nil
	}
	var rows []layoutRow
	err := s.DB.NewSelect().Model(&rows).
		Where("version = ?", version).Where("file_id IN (?)", bun.List(conv.Plain(files))).Scan(ctx)
	for _, r := range rows {
		out[c.FileID(r.FileID)] = r.Cells
	}
	return out, err
}

func (s *Store) EachLayout(ctx context.Context, version int, fn func(file c.FileID, cells []byte) error) error {
	rows, err := s.DB.NewSelect().Model((*layoutRow)(nil)).Column("file_id", "cells").
		Where("version = ?", version).Order("file_id").Rows(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	return eachLayoutRow(rows, fn)
}

// eachLayoutRow hands each row read to fn, stopping at its first error.
func eachLayoutRow(rows *sql.Rows, fn func(file c.FileID, cells []byte) error) error {
	for rows.Next() {
		var file int64
		var cells []byte
		if err := rows.Scan(&file, &cells); err != nil {
			return err
		}
		if err := fn(c.FileID(file), cells); err != nil {
			return err
		}
	}
	return rows.Err()
}
