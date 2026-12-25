package sqlitelib

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// ---- origins ----

// putOrigin writes a file's recorded origin, as a read found it, over the
// one stored; one given to the file stays marked so.
func putOrigin(ctx context.Context, tx bun.Tx, file c.FileID, o c.Origin) error {
	row := originRow{FileID: int64(file), Zone: o.Zone, HostURL: o.HostURL, ReferrerURL: o.ReferrerURL}
	_, err := tx.NewInsert().Model(&row).
		On("CONFLICT (file_id) DO UPDATE").
		Set("zone = EXCLUDED.zone").
		Set("host_url = EXCLUDED.host_url").
		Set("referrer_url = EXCLUDED.referrer_url").
		Exec(ctx)
	return err
}

func (l *Library) OriginOf(ctx context.Context, file c.FileID) (c.Origin, bool, error) {
	var row originRow
	err := l.db.NewSelect().Model(&row).Where("file_id = ?", int64(file)).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Origin{}, false, nil
	}
	return c.Origin{Zone: row.Zone, HostURL: row.HostURL, ReferrerURL: row.ReferrerURL}, err == nil, err
}

// ---- sources ----

// PutSource stores a post. A post whose PostURL and MediaURL are already
// stored is replaced and keeps its ID.
func (l *Library) PutSource(ctx context.Context, s c.Source) (c.SourceID, error) {
	row := newSourceRow(s)
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if row.ID == 0 {
			id, err := storedPost(ctx, tx, row)
			if err != nil {
				return err
			}
			row.ID = id
		}
		if row.ID == 0 {
			_, err := tx.NewInsert().Model(&row).Exec(ctx)
			return err
		}
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (id) DO UPDATE").
			Set("site = EXCLUDED.site").Set("site_key = EXCLUDED.site_key").
			Set("post_url = EXCLUDED.post_url").Set("media_url = EXCLUDED.media_url").
			Set("author = EXCLUDED.author").Set("author_handle = EXCLUDED.author_handle").
			Set("caption = EXCLUDED.caption").Set("hashtags = EXCLUDED.hashtags").
			Set("site_tags = EXCLUDED.site_tags").Set("posted_at = EXCLUDED.posted_at").
			Set("fetched_at = EXCLUDED.fetched_at").
			Exec(ctx)
		return err
	})
	return c.SourceID(row.ID), err
}

func (l *Library) LinkSource(ctx context.Context, file c.FileID, source c.SourceID) (err error) {
	defer l.changes.Told(c.AreaSites, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(file)); err != nil {
			return err
		}
		if err := mustExist(ctx, tx, "sources", int64(source)); err != nil {
			return err
		}
		return linkRow(ctx, tx, file, int64(source), true)
	})
}

// storePost is the ID of a source of another library, or of one a read
// found: the post stored here with its addresses, as it is, or a new one.
func storePost(ctx context.Context, tx bun.Tx, s c.Source) (int64, error) {
	s.ID = 0
	row := newSourceRow(s)
	id, err := storedPost(ctx, tx, row)
	if err != nil || id != 0 {
		return id, err
	}
	_, err = tx.NewInsert().Model(&row).Exec(ctx)
	return row.ID, err
}

// linkRow links a stored source to a file, once. kept says the file was
// given it, and no read linked it: a link given stays given.
func linkRow(ctx context.Context, tx bun.Tx, file c.FileID, source int64, kept bool) error {
	link := fileSourceRow{FileID: int64(file), SourceID: source, Kept: kept}
	if _, err := tx.NewInsert().Model(&link).On("CONFLICT (file_id, source_id) DO NOTHING").Exec(ctx); err != nil || !kept {
		return err
	}
	_, err := tx.NewUpdate().Model((*fileSourceRow)(nil)).Set("kept = 1").Where("file_id = ?", int64(file)).
		Where("source_id = ?", source).Where("NOT kept").Exec(ctx)
	return err
}

// storedPost is the ID of the stored post with the row's addresses; 0 for
// none, or for a row without a post.
func storedPost(ctx context.Context, tx bun.Tx, row sourceRow) (int64, error) {
	if row.PostURL == "" {
		return 0, nil
	}
	var id int64
	err := tx.NewSelect().Model((*sourceRow)(nil)).Column("id").Apply(samePost(row)).Scan(ctx, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// SourcesOf returns a file's sources in the order they were linked.
func (l *Library) SourcesOf(ctx context.Context, file c.FileID) ([]c.Source, error) {
	var rows []sourceRow
	err := l.db.NewSelect().Model(&rows).
		Join("JOIN file_sources AS fs ON fs.source_id = s.id").
		Where("fs.file_id = ?", int64(file)).Order("fs.seq").Scan(ctx)
	if err != nil {
		return nil, err
	}
	return conv.Map(rows, sourceRow.source), nil
}

func (l *Library) SourceAuthors(ctx context.Context) ([]string, error) {
	authors := l.db.NewSelect().Model((*sourceRow)(nil)).ColumnExpr("s.author AS name").Where("s.author <> ''")
	handles := l.db.NewSelect().Model((*sourceRow)(nil)).ColumnExpr("s.author_handle AS name").Where("s.author_handle <> ''")
	out := []string{}
	err := l.db.NewSelect().TableExpr("(?) AS n", authors.Union(handles)).ColumnExpr("n.name").
		OrderExpr("n.name").Scan(ctx, &out)
	return out, err
}

// ---- batches ----

// CreateBatch stores the batch and puts the files in it. Files that are not
// stored are left out; a file already in a batch moves to this one.
func (l *Library) CreateBatch(ctx context.Context, b c.Batch, files []c.FileID) (_ c.BatchID, err error) {
	defer l.changes.Told(c.AreaBatches, &err)
	row := batchRow{Site: b.Site, DirID: int64(b.Dir), Label: b.Label, StartedAt: nanos(b.StartedAt), EndedAt: nanos(b.EndedAt)}
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
		known, err := storedFiles(ctx, tx, files)
		if err != nil || len(known) == 0 {
			return err
		}
		members := conv.Map(known, func(id int64) batchFileRow { return batchFileRow{FileID: id, BatchID: row.ID} })
		if _, err := tx.NewInsert().Model(&members).
			On("CONFLICT (file_id) DO UPDATE").Set("batch_id = EXCLUDED.batch_id").Exec(ctx); err != nil {
			return err
		}
		row.FileCount = len(known)
		_, err = tx.NewUpdate().Model(&row).Column("file_count").WherePK().Exec(ctx)
		return err
	})
	return c.BatchID(row.ID), err
}

// Batches returns the batches, newest first.
func (l *Library) Batches(ctx context.Context) ([]c.Batch, error) {
	var rows []batchRow
	if err := l.db.NewSelect().Model(&rows).Order("started_at DESC", "id DESC").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, batchRow.batch), nil
}

func (l *Library) LabelBatch(ctx context.Context, step c.StepID, id c.BatchID, label string) (err error) {
	defer l.changes.Told(c.AreaBatches, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return setColumn[batchRow](ctx, tx, "label", label, int64(id))
	})
}

// ---- evidence ----

// PutEvidence replaces rows with the same identity and keeps their IDs.
func (l *Library) PutEvidence(ctx context.Context, rows []c.Evidence) error {
	if len(rows) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for _, e := range rows {
			if err := mustExist(ctx, tx, "files", int64(e.File)); err != nil {
				return err
			}
		}
		return l.putEvidence(ctx, tx, rows)
	})
}

func (l *Library) PutEvidenceIfSame(ctx context.Context, rows []c.Evidence, read []c.FileVersion) ([]c.FileID, error) {
	var changed []c.FileID
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var err error
		if changed, err = notSame(ctx, tx, read); err != nil {
			return err
		}
		kept := slices.DeleteFunc(slices.Clone(rows), func(e c.Evidence) bool { return slices.Contains(changed, e.File) })
		for _, e := range kept {
			if err := mustExist(ctx, tx, "files", int64(e.File)); err != nil {
				return err
			}
		}
		if len(kept) == 0 {
			return nil
		}
		return l.putEvidence(ctx, tx, kept)
	})
	if err != nil {
		return nil, err
	}
	return changed, nil
}

// notSame are the files, by ID, that are no longer what was read of them,
// those not stored among them.
func notSame(ctx context.Context, tx bun.Tx, read []c.FileVersion) ([]c.FileID, error) {
	was := make(map[int64]c.FileVersion, len(read))
	for _, v := range read {
		was[int64(v.File)] = v
	}
	err := eachChunk(slices.Collect(maps.Keys(was)), func(part []int64) error {
		var stored []fileRow
		err := tx.NewSelect().Model(&stored).Column("id", "size", "modified_at").Where("id IN (?)", bun.List(part)).Scan(ctx)
		for _, f := range stored {
			if v := was[f.ID]; f.Size == v.Size && f.ModifiedAt == nanos(v.ModifiedAt) {
				delete(was, f.ID)
			}
		}
		return err
	})
	return conv.Typed[c.FileID](slices.Sorted(maps.Keys(was))), err
}

// putEvidence writes rows of stored files and marks them for the merge.
func (l *Library) putEvidence(ctx context.Context, tx bun.Tx, rows []c.Evidence) error {
	now := l.clock()
	for _, e := range rows {
		if e.CreatedAt.IsZero() {
			e.CreatedAt = now
		}
		row := newEvidenceRow(e)
		_, err := tx.NewInsert().Model(&row).
			On("CONFLICT (file_id, view_kind, view_index, view_time_ms, producer, model, kind, source_id) DO UPDATE").
			Set("payload = EXCLUDED.payload").
			Set("created_at = EXCLUDED.created_at").
			Exec(ctx)
		if err != nil {
			return err
		}
	}
	return markDue(ctx, tx, mergeTouched(rows), false)
}

// RewriteEvidence drops and puts in one transaction, passing over files
// not stored.
func (l *Library) RewriteEvidence(ctx context.Context, put []c.Evidence, drop []c.EvidenceDrop) error {
	if len(put) == 0 && len(drop) == 0 {
		return nil
	}
	files := make([]c.FileID, 0, len(put)+len(drop))
	for _, e := range put {
		files = append(files, e.File)
	}
	for _, d := range drop {
		files = append(files, d.File)
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		known, err := storedSet(ctx, tx, files)
		if err != nil {
			return err
		}
		if err := dropEvidence(ctx, tx, drop, known); err != nil {
			return err
		}
		return l.putEvidence(ctx, tx, slices.DeleteFunc(slices.Clone(put), func(e c.Evidence) bool { return !known[e.File] }))
	})
}

// dropEvidence removes the drops of stored files and marks them for the
// merge.
func dropEvidence(ctx context.Context, tx bun.Tx, drop []c.EvidenceDrop, known map[c.FileID]bool) error {
	var touched []c.FileID
	for _, d := range drop {
		if !known[d.File] {
			continue
		}
		if _, err := tx.NewDelete().Model((*evidenceRow)(nil)).Where("file_id = ?", int64(d.File)).
			Where("producer = ?", d.Producer).Where("model = ?", d.Model).Exec(ctx); err != nil {
			return err
		}
		touched = append(touched, d.File)
	}
	return markDue(ctx, tx, touched, false)
}

// storedSet says which of the files are stored.
func storedSet(ctx context.Context, db bun.IDB, files []c.FileID) (map[c.FileID]bool, error) {
	out := map[c.FileID]bool{}
	err := eachChunk(files, func(part []int64) error {
		var ids []int64
		err := db.NewSelect().Model((*fileRow)(nil)).Column("id").Where("id IN (?)", bun.List(part)).Scan(ctx, &ids)
		for _, id := range ids {
			out[c.FileID(id)] = true
		}
		return err
	})
	return out, err
}

// mergeTouched are the files of the rows that change what the merge
// reads: every row but a marker (ADR 0047 §10).
func mergeTouched(rows []c.Evidence) []c.FileID {
	var out []c.FileID
	for _, e := range rows {
		if !e.Kind.Marker() {
			out = append(out, e.File)
		}
	}
	return out
}

func (l *Library) DeleteEvidence(ctx context.Context, file c.FileID, producer, model string) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(file)); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*evidenceRow)(nil)).Where("file_id = ?", int64(file)).
			Where("producer = ?", producer).Where("model = ?", model).Exec(ctx); err != nil {
			return err
		}
		return markDue(ctx, tx, []c.FileID{file}, false)
	})
}

func (l *Library) DeleteEvidenceOf(ctx context.Context, files []c.FileID, producer, model string) error {
	if len(files) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		err := eachChunk(files, func(part []int64) error {
			_, err := tx.NewDelete().Model((*evidenceRow)(nil)).Where("file_id IN (?)", bun.List(part)).
				Where("producer = ?", producer).Where("model = ?", model).Exec(ctx)
			return err
		})
		if err != nil {
			return err
		}
		return markDue(ctx, tx, files, false)
	})
}

func (l *Library) EvidenceFiles(ctx context.Context, producer, model string, limit int) ([]c.FileID, error) {
	ids := []int64{}
	if limit <= 0 {
		return []c.FileID{}, nil
	}
	err := l.db.NewSelect().Model((*evidenceRow)(nil)).Distinct().Column("file_id").
		Where("model = ?", model).Where("producer = ?", producer).Order("file_id").Limit(int64(limit)).Scan(ctx, &ids)
	return conv.Typed[c.FileID](ids), err
}

func (l *Library) FilesWithEvidence(ctx context.Context, producer, model string, files []c.FileID) ([]c.FileID, error) {
	out := []c.FileID{}
	err := eachChunk(files, func(part []int64) error {
		var ids []int64
		err := l.db.NewSelect().Model((*evidenceRow)(nil)).Distinct().Column("file_id").
			Where("model = ?", model).Where("producer = ?", producer).Where("file_id IN (?)", bun.List(part)).
			Scan(ctx, &ids)
		out = append(out, conv.Typed[c.FileID](ids)...)
		return err
	})
	slices.Sort(out)
	return slices.Compact(out), err
}

func (l *Library) CountFilesWithEvidenceIn(ctx context.Context, producer, model string, q c.Query) (int, error) {
	sel, err := l.matching(q)
	if err != nil {
		return 0, err
	}
	return l.countOf(ctx, l.db.NewSelect().Model((*evidenceRow)(nil)).Distinct().Column("file_id").
		Where("model = ?", model).Where("producer = ?", producer).Where("file_id IN (?)", sel))
}

func (l *Library) EvidenceFor(ctx context.Context, file c.FileID) ([]c.Evidence, error) {
	return rowsOfFile(ctx, l.db, file, "id", evidenceRow.evidence)
}

func (l *Library) EvidenceOf(ctx context.Context, producer string, files []c.FileID) (map[c.FileID][]c.Evidence, error) {
	out := map[c.FileID][]c.Evidence{}
	err := eachChunk(files, func(part []int64) error {
		var rows []evidenceRow
		err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).
			Where("producer = ?", producer).Order("id").Scan(ctx)
		for _, r := range rows {
			e := r.evidence()
			out[e.File] = append(out[e.File], e)
		}
		return err
	})
	return out, err
}

// ---- sent log ----

func (l *Library) RecordSent(ctx context.Context, r c.SentRecord) error {
	if r.At.IsZero() {
		r.At = l.clock()
	}
	row := sentRow{FileID: int64(r.File), Producer: r.Producer, Host: r.Host, What: r.What, At: nanos(r.At)}
	_, err := l.db.NewInsert().Model(&row).Exec(ctx)
	return err
}

func (l *Library) RecordSents(ctx context.Context, rs []c.SentRecord) error {
	if len(rs) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		ids := conv.Map(rs, func(r c.SentRecord) int64 { return int64(r.File) })
		known := []int64{}
		if err := tx.NewSelect().Table("files").Column("id").Where("id IN (?)", bun.List(ids)).Scan(ctx, &known); err != nil {
			return err
		}
		has := conv.Set(known)
		rows := []sentRow{}
		for _, r := range rs {
			if !has[int64(r.File)] {
				continue
			}
			if r.At.IsZero() {
				r.At = l.clock()
			}
			rows = append(rows, sentRow{FileID: int64(r.File), Producer: r.Producer, Host: r.Host, What: r.What, At: nanos(r.At)})
		}
		if len(rows) == 0 {
			return nil
		}
		_, err := tx.NewInsert().Model(&rows).Exec(ctx)
		return err
	})
}

func (l *Library) SentFor(ctx context.Context, file c.FileID) ([]c.SentRecord, error) {
	return rowsOfFile(ctx, l.db, file, "id", sentRow.record)
}

// sentCountRow is one host's count as SentSummary reads it.
type sentCountRow struct {
	Host  string `bun:"host"`
	Files int    `bun:"files"`
}

func (l *Library) SentSummary(ctx context.Context, producer string, since time.Time) ([]c.SentCount, error) {
	rows := []sentCountRow{}
	err := l.db.NewSelect().Table("sent_log").ColumnExpr("host, COUNT(DISTINCT file_id) AS files").
		Where("producer = ?", producer).Where("at >= ?", nanos(since)).
		Group("host").OrderExpr("files DESC, host").Scan(ctx, &rows)
	return conv.Map(rows, func(r sentCountRow) c.SentCount { return c.SentCount{Host: r.Host, Files: r.Files} }), err
}

func (l *Library) PruneSent(ctx context.Context, before time.Time) (int, error) {
	res, err := l.db.NewDelete().Table("sent_log").Where("at < ?", nanos(before)).Exec(ctx)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// samePost keeps the stored post with the row's addresses. The term
// post_url <> ” is what lets SQLite use the partial index sources_post
// for a bound address; without it each lookup read every source, and
// reading the sources of a large library slowed down file by file.
func samePost(row sourceRow) func(*bun.SelectQuery) *bun.SelectQuery {
	return func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where("post_url <> ''").Where("post_url = ?", row.PostURL).Where("media_url = ?", row.MediaURL)
	}
}
