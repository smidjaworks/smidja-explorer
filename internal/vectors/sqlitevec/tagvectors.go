package sqlitevec

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/vectors"
)

// tagVectorRow is one row of the table tag_vectors (board 111).
type tagVectorRow struct {
	bun.BaseModel `bun:"table:tag_vectors"`

	ModelID string `bun:"model_id,pk"`
	TagID   int64  `bun:"tag_id,pk"`
	Hash    int64  `bun:"hash"`
	Vector  []byte `bun:"vector"` // vectors.Encode
}

func (s *Store) PutTagVectors(ctx context.Context, model string, vecs []c.TagVector) error {
	rows := conv.Map(vecs, func(v c.TagVector) tagVectorRow {
		return tagVectorRow{ModelID: model, TagID: int64(v.Tag), Hash: int64(v.Hash), Vector: vectors.Encode(v.Vec)}
	})
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		return insertRows(ctx, tx, rows)
	})
}

func (s *Store) TagVectors(ctx context.Context, model string) ([]c.TagVector, error) {
	var rows []tagVectorRow
	if err := s.DB.NewSelect().Model(&rows).Where("model_id = ?", model).Order("tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]c.TagVector, len(rows))
	for i, row := range rows {
		vec, err := vectors.Decode(row.Vector)
		if err != nil {
			return nil, err
		}
		out[i] = c.TagVector{Tag: c.TagID(row.TagID), Hash: uint32(row.Hash), Vec: vec}
	}
	return out, nil
}

func (s *Store) DeleteTagVectors(ctx context.Context, model string, tags []c.TagID) error {
	if len(tags) == 0 {
		return nil
	}
	_, err := s.DB.NewDelete().Model((*tagVectorRow)(nil)).
		Where("model_id = ?", model).Where("tag_id IN (?)", bun.List(conv.Plain(tags))).Exec(ctx)
	return err
}
