package sqlitelib

import (
	"context"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The markers of what vectors.db holds, for its repair (ADR 0027, 0047
// §17): the embeddings', and the face models' (ADR 0065 §5). They are
// read through the index evidence_model.

// markers selects the marker rows, of one model when it is not empty.
func (l *Library) markers(model string) *bun.SelectQuery {
	q := l.db.NewSelect().Model((*evidenceRow)(nil)).
		Where("producer IN (?)", bun.List(c.MarkerProducers)).Where("kind = ?", string(c.EvidenceEmbedding))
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
	err := l.markers(model).Distinct().Column("file_id").Where("file_id > ?", int64(after)).
		Order("file_id").Apply(sqlitedb.Limit(limit)).Scan(ctx, &ids)
	return conv.Typed[c.FileID](ids), err
}
