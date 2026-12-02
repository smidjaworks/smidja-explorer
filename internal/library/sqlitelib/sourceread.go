package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// The reading of sources (ADR 0043): what the last read of each file
// settled on, and what it found, saved in one transaction.

type sourceReadRow struct {
	bun.BaseModel `bun:"table:source_reads,alias:sr"`

	FileID     int64   `bun:"file_id,pk"`
	Version    string  `bun:"version"`
	Site       string  `bun:"site"`
	Confidence float64 `bun:"confidence"`
	ReadAt     int64   `bun:"read_at"`
}

// inLibraries is a list of folder IDs for an IN test: every folder in a
// library today, the marked ones and those below them, without the excluded
// folders and what is below them (ADR 0043: sites and batches cover the
// library folders only). Files outside keep what was read of them, hidden.
const inLibraries = `(
	WITH RECURSIVE lib (id) AS (
		SELECT id FROM dirs WHERE own_library
		UNION
		SELECT d.id FROM dirs AS d JOIN lib ON d.parent_id = lib.id WHERE d.excluded = '' OR d.own_library
	)
	SELECT id FROM lib
)`

// idChunk is how many IDs one IN list holds.
const idChunk = 500

// eachChunk calls fn with the IDs in parts of idChunk.
func eachChunk[T ~int64](ids []T, fn func(part []int64) error) error {
	for start := 0; start < len(ids); start += idChunk {
		if err := fn(sqlitedb.IDs(ids[start:min(start+idChunk, len(ids))])); err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) SourcesUnread(ctx context.Context, version string, ids []c.FileID) ([]c.FileID, error) {
	read := map[c.FileID]bool{}
	err := eachChunk(ids, func(part []int64) error {
		var done []int64
		err := l.db.NewSelect().Model((*sourceReadRow)(nil)).Column("file_id").
			Where("file_id IN (?)", bun.List(part)).Where("version = ?", version).Scan(ctx, &done)
		for _, id := range done {
			read[c.FileID(id)] = true
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	out := []c.FileID{}
	for _, id := range ids {
		if !read[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func (l *Library) SaveSourceRead(ctx context.Context, r c.SourceRead) (err error) {
	defer l.changes.Told(c.AreaSites, &err)
	now := l.clock()
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(r.File)); err != nil {
			return err
		}
		if err := saveOrigin(ctx, tx, r); err != nil {
			return err
		}
		if err := replaceSourceEvidence(ctx, tx, r, now); err != nil {
			return err
		}
		if err := relinkSources(ctx, tx, r); err != nil {
			return err
		}
		if err := markDue(ctx, tx, []c.FileID{r.File}, false); err != nil {
			return err
		}
		row := sourceReadRow{FileID: int64(r.File), Version: r.Version, Site: r.Site, Confidence: r.Confidence, ReadAt: nanos(now)}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (file_id) DO UPDATE").
			Set("version = EXCLUDED.version").Set("site = EXCLUDED.site").
			Set("confidence = EXCLUDED.confidence").Set("read_at = EXCLUDED.read_at").Exec(ctx)
		return err
	})
}

// saveOrigin stores the recorded origin of a read, or removes the stored
// one when nothing is recorded any more.
func saveOrigin(ctx context.Context, tx bun.Tx, r c.SourceRead) error {
	if r.HasOrigin {
		return putOrigin(ctx, tx, r.File, r.Origin)
	}
	_, err := tx.NewDelete().Model((*originRow)(nil)).Where("file_id = ?", int64(r.File)).Exec(ctx)
	return err
}

// replaceSourceEvidence swaps the file's evidence of the producers a read
// writes for the read's.
func replaceSourceEvidence(ctx context.Context, tx bun.Tx, r c.SourceRead, now time.Time) error {
	if _, err := tx.NewDelete().Model((*evidenceRow)(nil)).Where("file_id = ?", int64(r.File)).
		Where("producer IN (?)", bun.List(c.SourceProducers)).Exec(ctx); err != nil {
		return err
	}
	if len(r.Evidence) == 0 {
		return nil
	}
	rows := make([]evidenceRow, 0, len(r.Evidence))
	for _, e := range r.Evidence {
		e.File = r.File
		if e.CreatedAt.IsZero() {
			e.CreatedAt = now
		}
		rows = append(rows, newEvidenceRow(e))
	}
	_, err := tx.NewInsert().Model(&rows).Exec(ctx)
	return err
}

// relinkSources unlinks the sources an earlier read linked, links the
// read's, and deletes those of the earlier ones no file links any more.
// A source that was fetched (FetchedAt set) is never unlinked here.
func relinkSources(ctx context.Context, tx bun.Tx, r c.SourceRead) error {
	var old []int64
	err := tx.NewSelect().TableExpr("file_sources AS fs").ColumnExpr("fs.source_id").
		Join("JOIN sources AS s ON s.id = fs.source_id").
		Where("fs.file_id = ?", int64(r.File)).Where("s.fetched_at = 0").Scan(ctx, &old)
	if err != nil {
		return err
	}
	if len(old) > 0 {
		if _, err := tx.NewDelete().Model((*fileSourceRow)(nil)).Where("file_id = ?", int64(r.File)).
			Where("source_id IN (?)", bun.List(old)).Exec(ctx); err != nil {
			return err
		}
	}
	for _, s := range r.Sources {
		if err := linkDerived(ctx, tx, r.File, s); err != nil {
			return err
		}
	}
	if len(old) == 0 {
		return nil
	}
	_, err = tx.NewDelete().Model((*sourceRow)(nil)).Where("s.id IN (?)", bun.List(old)).Where("s.fetched_at = 0").
		Where("NOT EXISTS (SELECT 1 FROM file_sources AS fs WHERE fs.source_id = s.id)").Exec(ctx)
	return err
}

// linkDerived links a file to a source a read found: the stored post with
// the same addresses, as it is, or a new row.
func linkDerived(ctx context.Context, tx bun.Tx, file c.FileID, s c.Source) error {
	row := newSourceRow(s)
	row.ID, row.FetchedAt = 0, 0
	if row.PostURL != "" {
		err := tx.NewSelect().Model((*sourceRow)(nil)).Column("id").
			Apply(samePost(row)).Scan(ctx, &row.ID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	if row.ID == 0 {
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
	}
	link := fileSourceRow{FileID: int64(file), SourceID: row.ID}
	_, err := tx.NewInsert().Model(&link).On("CONFLICT (file_id, source_id) DO NOTHING").Exec(ctx)
	return err
}

func (l *Library) ResetSourceReads(ctx context.Context, ids []c.FileID) (err error) {
	defer l.changes.Told(c.AreaSites, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return eachChunk(ids, func(part []int64) error {
			_, err := tx.NewUpdate().Model((*sourceReadRow)(nil)).Set("version = ''").
				Where("file_id IN (?)", bun.List(part)).Exec(ctx)
			return err
		})
	})
}

func (l *Library) SiteOf(ctx context.Context, file c.FileID) (c.FileSite, bool, error) {
	var row sourceReadRow
	err := l.db.NewSelect().Model(&row).Where("file_id = ?", int64(file)).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return c.FileSite{}, false, nil
	}
	if err != nil {
		return c.FileSite{}, false, err
	}
	return row.site(), true, nil
}

func (l *Library) SitesOf(ctx context.Context, files []c.FileID) (map[c.FileID]c.FileSite, error) {
	out := make(map[c.FileID]c.FileSite, len(files))
	err := eachChunk(files, func(part []int64) error {
		var rows []sourceReadRow
		if err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return err
		}
		for _, row := range rows {
			out[c.FileID(row.FileID)] = row.site()
		}
		return nil
	})
	return out, err
}

// site is what a read settled on.
func (row sourceReadRow) site() c.FileSite {
	return c.FileSite{Site: row.Site, Confidence: row.Confidence, Version: row.Version, ReadAt: fromNanos(row.ReadAt)}
}

func (l *Library) SiteCounts(ctx context.Context) ([]c.SiteCount, error) {
	var rows []struct {
		Site  string `bun:"site"`
		Files int    `bun:"files"`
	}
	err := l.db.NewSelect().Model((*sourceReadRow)(nil)).Column("sr.site").ColumnExpr("COUNT(*) AS files").
		Join("JOIN files AS f ON f.id = sr.file_id").
		Where("f.missing = FALSE").Where("f.deleted_at = 0").Where("f.dir_id IN "+inLibraries).
		Group("sr.site").Order("sr.site").Scan(ctx, &rows)
	out := make([]c.SiteCount, 0, len(rows))
	for _, r := range rows {
		out = append(out, c.SiteCount{Site: r.Site, Files: r.Files})
	}
	return out, err
}
