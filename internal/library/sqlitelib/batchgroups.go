package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// The batches as the grouping makes them (ADR 0043).

type batchItemRow struct {
	ID      int64  `bun:"id"`
	DirID   int64  `bun:"dir_id"`
	Created int64  `bun:"created_at"`
	Site    string `bun:"site"`
	BatchID int64  `bun:"batch_id"`
	Label   string `bun:"label"`
}

func (r batchItemRow) item() c.BatchItem {
	return c.BatchItem{
		File: c.FileID(r.ID), Dir: c.DirID(r.DirID), Created: fromNanos(r.Created), Site: r.Site,
		Batch: c.BatchID(r.BatchID), Labelled: r.Label != "",
	}
}

// span is the stored form of a time range; a zero end is no end.
func span(from, to time.Time) (lo, hi int64) {
	hi = int64(math.MaxInt64)
	if !to.IsZero() {
		hi = nanos(to)
	}
	return nanos(from), hi
}

func (l *Library) BatchItems(ctx context.Context, from, to time.Time) ([]c.BatchItem, error) {
	lo, hi := span(from, to)
	touched := l.db.NewSelect().TableExpr("files AS f2").ColumnExpr("bf2.batch_id").
		Join("JOIN source_reads AS sr2 ON sr2.file_id = f2.id").
		Join("JOIN batch_files AS bf2 ON bf2.file_id = f2.id").
		Where("f2.deleted_at = 0").Where("f2.created_at BETWEEN ? AND ?", lo, hi)
	var rows []batchItemRow
	err := l.db.NewSelect().TableExpr("files AS f").
		ColumnExpr("f.id, f.dir_id, f.created_at, sr.site").
		ColumnExpr("COALESCE(bf.batch_id, 0) AS batch_id, COALESCE(b.label, '') AS label").
		Join("JOIN source_reads AS sr ON sr.file_id = f.id").
		Join("LEFT JOIN batch_files AS bf ON bf.file_id = f.id").
		Join("LEFT JOIN batches AS b ON b.id = bf.batch_id").
		Where("f.deleted_at = 0").
		WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("f.created_at BETWEEN ? AND ?", lo, hi).WhereOr("bf.batch_id IN (?)", touched)
		}).
		OrderExpr("f.created_at, f.id").Scan(ctx, &rows)
	return mapSlice(rows, batchItemRow.item), err
}

func (l *Library) SaveBatches(ctx context.Context, scope []c.BatchID, groups []c.BatchGroup) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		open, err := unlabelledBatches(ctx, tx, scope)
		if err != nil {
			return err
		}
		if len(open) > 0 {
			if _, err := tx.NewDelete().Model((*batchFileRow)(nil)).
				Where("batch_id IN (?)", bun.List(keys(open))).Exec(ctx); err != nil {
				return err
			}
		}
		kept := []int64{}
		for _, g := range groups {
			id, err := saveGroup(ctx, tx, g, open)
			if err != nil {
				return err
			}
			if id != 0 {
				kept = append(kept, id)
				delete(open, id)
			}
		}
		if err := recount(ctx, tx, kept); err != nil || len(open) == 0 {
			return err
		}
		_, err = tx.NewDelete().Model((*batchRow)(nil)).Where("id IN (?)", bun.List(keys(open))).Exec(ctx)
		return err
	})
}

// unlabelledBatches are those of the batches that have no label, as a set.
func unlabelledBatches(ctx context.Context, tx bun.Tx, scope []c.BatchID) (map[int64]bool, error) {
	open := map[int64]bool{}
	err := eachChunk(scope, func(part []int64) error {
		var ids []int64
		err := tx.NewSelect().Model((*batchRow)(nil)).Column("id").
			Where("id IN (?)", bun.List(part)).Where("label = ''").Scan(ctx, &ids)
		for _, id := range ids {
			open[id] = true
		}
		return err
	})
	return open, err
}

// saveGroup writes one group: as the open batch it names, or as a new one.
// The files in a labelled batch stay there. It returns the batch's ID, or 0
// when no file was left for it.
func saveGroup(ctx context.Context, tx bun.Tx, g c.BatchGroup, open map[int64]bool) (int64, error) {
	files, err := freeFiles(ctx, tx, g.Files)
	if err != nil || len(files) == 0 {
		return 0, err
	}
	row := batchRow{Site: g.Site, DirID: int64(g.Dir), StartedAt: nanos(g.StartedAt), EndedAt: nanos(g.EndedAt)}
	if open[int64(g.ID)] {
		row.ID = int64(g.ID)
		_, err = tx.NewUpdate().Model(&row).Column("site", "dir_id", "started_at", "ended_at").WherePK().Exec(ctx)
	} else {
		_, err = tx.NewInsert().Model(&row).Exec(ctx)
	}
	if err != nil {
		return 0, err
	}
	members := mapSlice(files, func(id int64) batchFileRow { return batchFileRow{FileID: id, BatchID: row.ID} })
	_, err = tx.NewInsert().Model(&members).On("CONFLICT (file_id) DO UPDATE").Set("batch_id = EXCLUDED.batch_id").Exec(ctx)
	return row.ID, err
}

// freeFiles are those of the files that are stored and in no labelled batch.
func freeFiles(ctx context.Context, tx bun.Tx, files []c.FileID) ([]int64, error) {
	out := []int64{}
	err := eachChunk(files, func(part []int64) error {
		var ids []int64
		err := tx.NewSelect().Model((*fileRow)(nil)).Column("f.id").
			Where("f.id IN (?)", bun.List(part)).
			Where(`NOT EXISTS (SELECT 1 FROM batch_files AS bf JOIN batches AS b ON b.id = bf.batch_id
				WHERE bf.file_id = f.id AND b.label <> '')`).
			OrderExpr("f.id").Scan(ctx, &ids)
		out = append(out, ids...)
		return err
	})
	return out, err
}

// recount sets the file count of the batches from their members.
func recount(ctx context.Context, tx bun.Tx, ids []int64) error {
	return eachChunk(sqlitedb.Typed[c.BatchID](ids), func(part []int64) error {
		_, err := tx.NewUpdate().Table("batches").
			Set("file_count = (SELECT COUNT(*) FROM batch_files AS bf WHERE bf.batch_id = batches.id)").
			Where("id IN (?)", bun.List(part)).Exec(ctx)
		return err
	})
}

// keys are the members of a set, in no order.
func keys(set map[int64]bool) []int64 {
	out := make([]int64, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	return out
}

func (l *Library) BatchPage(ctx context.Context, offset, limit int) ([]c.Batch, int, error) {
	total, err := l.db.NewSelect().Model((*batchRow)(nil)).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []batchRow
	q := l.db.NewSelect().Model(&rows).Order("started_at DESC", "id DESC").Offset(int64(max(offset, 0)))
	if limit < 0 {
		limit = -1
	}
	if err := q.Limit(int64(limit)).Scan(ctx); err != nil {
		return nil, 0, err
	}
	return mapSlice(rows, batchRow.batch), int(total), nil
}

func (l *Library) BatchOf(ctx context.Context, file c.FileID) (c.Batch, bool, error) {
	var row batchRow
	err := l.db.NewSelect().Model(&row).
		Where("id = (SELECT bf.batch_id FROM batch_files AS bf WHERE bf.file_id = ?)", int64(file)).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Batch{}, false, nil
	}
	return row.batch(), err == nil, err
}
