package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// The files a stand-in adapter reads (ADR 0056): read again when an
// adapter for their extension comes or changes.

// standInJobs are the kinds of job a stand-in feeds.
var standInJobs = []c.JobKind{c.JobThumbnail, c.JobDescribe}

func (l *Library) RetryFailedByExtension(ctx context.Context, exts []string) (int, error) {
	if len(exts) == 0 {
		return 0, nil
	}
	var n int64
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().Model((*jobRow)(nil)).
			Set("state = ?", c.JobPending).Set("attempts = 0").Set("last_error = ''").
			Set("not_before = 0").Set("suspect = ?", false).Set("aside = ?", false).
			Where("kind IN (?)", bun.List(standInJobs)).Where("state = ?", c.JobFailed).
			Where("file_id IN (SELECT id FROM files WHERE ext IN (?))", bun.List(exts)).Exec(ctx)
		if err != nil {
			return err
		}
		if n, err = res.RowsAffected(); err != nil {
			return err
		}
		_, err = tx.NewUpdate().Model((*fileRow)(nil)).Set("probed = ?", false).
			Where("ext IN (?)", bun.List(exts)).Where("probed").Exec(ctx)
		return err
	})
	return int(n), err
}

func (l *Library) SetKindByExtension(ctx context.Context, exts []string, kind c.MediaKind) (n int, err error) {
	if len(exts) == 0 {
		return 0, nil
	}
	defer l.changes.Told(c.AreaFiles, &err)
	res, err := l.db.NewUpdate().Model((*fileRow)(nil)).Set("kind = ?", kind).
		Where("ext IN (?)", bun.List(exts)).Where("kind <> ?", kind).Exec(ctx)
	if err != nil {
		return 0, err
	}
	rows, err := res.RowsAffected()
	return int(rows), err
}

func (l *Library) DropDescribedByExtension(ctx context.Context, exts []string) (int, error) {
	if len(exts) == 0 {
		return 0, nil
	}
	var files []int64
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Model((*evidenceRow)(nil)).Distinct().Column("file_id").
			Where("producer IN (?)", bun.List(c.DescribedProducers)).
			Where("file_id IN (SELECT id FROM files WHERE ext IN (?))", bun.List(exts)).
			Scan(ctx, &files)
		if err != nil || len(files) == 0 {
			return err
		}
		err = eachChunk(files, func(part []int64) error {
			_, err := tx.NewDelete().Model((*evidenceRow)(nil)).Where("file_id IN (?)", bun.List(part)).
				Where("producer IN (?)", bun.List(c.DescribedProducers)).Exec(ctx)
			return err
		})
		if err != nil {
			return err
		}
		if err := markStaleVectors(ctx, tx, files); err != nil {
			return err
		}
		return markDue(ctx, tx, files, false)
	})
	return len(files), err
}
