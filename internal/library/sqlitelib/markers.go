package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The embeddings' markers, for the repair of vectors.db (ADR 0027, 0047
// §17). They are read through the index evidence_model.

// markers selects the marker rows, of one model when it is not empty.
func (l *Library) markers(model string) *bun.SelectQuery {
	q := l.db.NewSelect().Model((*evidenceRow)(nil)).
		Where("producer = ?", c.ProducerEmbedder).Where("kind = ?", string(c.EvidenceEmbedding))
	if model != "" {
		q = q.Where("model = ?", model)
	}
	return q
}

func (l *Library) MarkerModels(ctx context.Context) ([]string, error) {
	out := []string{}
	err := l.markers("").Distinct().Column("model").Order("model").Scan(ctx, &out)
	return out, err
}

func (l *Library) CountMarkers(ctx context.Context, model string) (int, error) {
	n, err := l.markers(model).Count(ctx)
	return int(n), err
}

func (l *Library) MarkedFiles(ctx context.Context, model string, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	if limit <= 0 {
		return []c.FileID{}, nil
	}
	err := l.markers(model).Distinct().Column("file_id").Where("file_id > ?", int64(after)).
		Order("file_id").Limit(int64(limit)).Scan(ctx, &ids)
	return conv.Map(ids, func(id int64) c.FileID { return c.FileID(id) }), err
}
