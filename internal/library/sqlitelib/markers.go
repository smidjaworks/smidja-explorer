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

// staleVectorsRow is a file whose stored vectors are of what it was.
type staleVectorsRow struct {
	bun.BaseModel `bun:"table:stale_vectors,alias:sv"`

	FileID int64 `bun:"file_id,pk"`
}

// markStaleVectors lists the files' vectors stale, in the transaction that
// drops their evidence.
func markStaleVectors(ctx context.Context, tx bun.Tx, files []int64) error {
	return eachChunk(files, func(part []int64) error {
		rows := conv.Map(part, func(id int64) staleVectorsRow { return staleVectorsRow{FileID: id} })
		_, err := tx.NewInsert().Model(&rows).On("CONFLICT (file_id) DO NOTHING").Exec(ctx)
		return err
	})
}

func (l *Library) StaleVectors(ctx context.Context, limit int) ([]c.FileID, error) {
	var ids []int64
	err := l.db.NewSelect().Model((*staleVectorsRow)(nil)).Column("file_id").
		Order("file_id").Apply(sqlitedb.Limit(limit)).Scan(ctx, &ids)
	return conv.Typed[c.FileID](ids), err
}

func (l *Library) VectorsDropped(ctx context.Context, files []c.FileID) error {
	if len(files) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return eachChunk(files, func(part []int64) error {
			_, err := tx.NewDelete().Model((*staleVectorsRow)(nil)).Where("file_id IN (?)", bun.List(part)).Exec(ctx)
			return err
		})
	})
}
