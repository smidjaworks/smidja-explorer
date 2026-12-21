package sqlitelib

import (
	"context"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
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
		Where("f2.deleted_at = 0").Where("f2.dir_id IN "+inLibraries).Where("f2.created_at BETWEEN ? AND ?", lo, hi)
	var rows []batchItemRow
	err := l.db.NewSelect().TableExpr("files AS f").
		ColumnExpr("f.id, f.dir_id, f.created_at, sr.site").
		ColumnExpr("COALESCE(bf.batch_id, 0) AS batch_id, COALESCE(b.label, '') AS label").
		Join("JOIN source_reads AS sr ON sr.file_id = f.id").
		Join("LEFT JOIN batch_files AS bf ON bf.file_id = f.id").
		Join("LEFT JOIN batches AS b ON b.id = bf.batch_id").
		Where("f.deleted_at = 0").Where("f.dir_id IN "+inLibraries).
		WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("f.created_at BETWEEN ? AND ?", lo, hi).WhereOr("bf.batch_id IN (?)", touched)
		}).
		OrderExpr("f.created_at, f.id").Scan(ctx, &rows)
	return conv.Map(rows, batchItemRow.item), err
}

func (l *Library) SaveBatches(ctx context.Context, scope []c.BatchID, groups []c.BatchGroup) (err error) {
	defer l.changes.Told(c.AreaBatches, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		open, err := unlabelledBatches(ctx, tx, scope)
		if err != nil {
			return err
		}
		if err := clearLibraryMembers(ctx, tx, slices.Collect(maps.Keys(open))); err != nil {
			return err
		}
		others, err := batchesOf(ctx, tx, groups)
		if err != nil {
			return err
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
		if err := recount(ctx, tx, kept); err != nil {
			return err
		}
		return dropEmptied(ctx, tx, append(slices.Collect(maps.Keys(open)), others...))
	})
}

// batchesOf are the unlabelled batches the files of the groups are in
// still: batches outside the scope, which the groups take files from.
func batchesOf(ctx context.Context, tx bun.Tx, groups []c.BatchGroup) ([]int64, error) {
	var files []c.FileID
	for _, g := range groups {
		files = append(files, g.Files...)
	}
	set := map[int64]bool{}
	err := eachChunk(files, func(part []int64) error {
		var ids []int64
		err := tx.NewSelect().TableExpr("batch_files AS bf").ColumnExpr("DISTINCT bf.batch_id").
			Join("JOIN batches AS b ON b.id = bf.batch_id").
			Where("bf.file_id IN (?)", bun.List(part)).Where("b.label = ''").Scan(ctx, &ids)
		for _, id := range ids {
			set[id] = true
		}
		return err
	})
	return slices.Collect(maps.Keys(set)), err
}

// dropEmptied recounts the batches and deletes those left with no file.
func dropEmptied(ctx context.Context, tx bun.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if err := recount(ctx, tx, ids); err != nil {
		return err
	}
	return eachChunk(conv.Typed[c.BatchID](ids), func(part []int64) error {
		_, err := tx.NewDelete().Table("batches").Where("id IN (?)", bun.List(part)).
			Where("NOT EXISTS (SELECT 1 FROM batch_files AS bf WHERE bf.batch_id = batches.id)").Exec(ctx)
		return err
	})
}

// clearLibraryMembers takes the library files out of the batches; a file
// outside the library keeps its batch, hidden until its folder is back.
func clearLibraryMembers(ctx context.Context, tx bun.Tx, batches []int64) error {
	if len(batches) == 0 {
		return nil
	}
	_, err := tx.NewDelete().Model((*batchFileRow)(nil)).Where("batch_id IN (?)", bun.List(batches)).
		Where("file_id IN (SELECT id FROM files WHERE dir_id IN " + inLibraries + ")").Exec(ctx)
	return err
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
	members := conv.Map(files, func(id int64) batchFileRow { return batchFileRow{FileID: id, BatchID: row.ID} })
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
	return eachChunk(conv.Typed[c.BatchID](ids), func(part []int64) error {
		_, err := tx.NewUpdate().Table("batches").
			Set("file_count = (SELECT COUNT(*) FROM batch_files AS bf WHERE bf.batch_id = batches.id)").
			Where("id IN (?)", bun.List(part)).Exec(ctx)
		return err
	})
}

// batchOnDisk is the files of batch b that are on disk in a library
// folder, those nsfw takes; the query that uses it joins batches as b.
func batchOnDisk(nsfw c.NsfwChoice) string {
	return `FROM batch_files AS bf JOIN files AS f ON f.id = bf.file_id
	WHERE bf.batch_id = b.id AND ` + countedFile + " AND " + nsfwTest(nsfw)
}

// libraryBatches selects the batches with the number of their files on
// disk in a library folder; a batch with none is left out. Each batch is
// counted on its own, so a page newest first reads the batches it lists
// and stops: grouping every batch's files first made each page cost as
// much as the whole library.
func (l *Library) libraryBatches(nsfw c.NsfwChoice) *bun.SelectQuery {
	return l.db.NewSelect().TableExpr("batches AS b").
		ColumnExpr("b.id, b.site, b.dir_id, b.label, b.started_at, b.ended_at").
		ColumnExpr("(SELECT COUNT(*) " + batchOnDisk(nsfw) + ") AS file_count").
		Where("EXISTS (SELECT 1 " + batchOnDisk(nsfw) + ")")
}

func (l *Library) BatchPage(ctx context.Context, offset, limit int, nsfw c.NsfwChoice) ([]c.Batch, int, error) {
	var total int
	err := l.db.NewSelect().TableExpr("batches AS b").ColumnExpr("COUNT(*)").
		Where("EXISTS (SELECT 1 "+batchOnDisk(nsfw)+")").Scan(ctx, &total)
	if err != nil {
		return nil, 0, err
	}
	var rows []batchRow
	err = l.libraryBatches(nsfw).OrderExpr("b.started_at DESC, b.id DESC").
		Offset(int64(max(offset, 0))).Apply(sqlitedb.Limit(limit)).Scan(ctx, &rows)
	if err != nil {
		return nil, 0, err
	}
	return conv.Map(rows, batchRow.batch), total, nil
}

// Batch is one batch, counted as BatchPage counts.
func (l *Library) Batch(ctx context.Context, id c.BatchID, nsfw c.NsfwChoice) (c.Batch, bool, error) {
	var rows []batchRow
	err := l.libraryBatches(nsfw).Where("b.id = ?", int64(id)).Scan(ctx, &rows)
	if err != nil || len(rows) == 0 {
		return c.Batch{}, false, err
	}
	return rows[0].batch(), true, nil
}

// BatchOf is the batch of a file in a library folder, counted as BatchPage counts.
func (l *Library) BatchOf(ctx context.Context, file c.FileID, nsfw c.NsfwChoice) (c.Batch, bool, error) {
	var rows []batchRow
	err := l.libraryBatches(nsfw).
		Where("b.id = (SELECT x.batch_id FROM batch_files AS x WHERE x.file_id = ?)", int64(file)).
		Where("EXISTS (SELECT 1 FROM files AS ff WHERE ff.id = ? AND ff.dir_id IN "+inLibraries+")", int64(file)).
		Scan(ctx, &rows)
	if err != nil || len(rows) == 0 {
		return c.Batch{}, false, err
	}
	return rows[0].batch(), true, nil
}

// ---- the list of batches (design board 52) ----

// batchDirPath is the path of a batch's folder; empty when it is gone.
const batchDirPath = `COALESCE((SELECT d.path FROM dirs AS d WHERE d.id = b.dir_id), '')`

// batchName is what a list sorted by name sorts on: the label, else the
// folder's path, folded.
const batchName = `tag_fold(CASE WHEN b.label <> '' THEN b.label ELSE ` + batchDirPath + ` END)`

// pickBatches narrows a query over batches AS b to those q picks.
func pickBatches(sel *bun.SelectQuery, q c.BatchQuery) *bun.SelectQuery {
	if q.Find != "" {
		sel = sel.WhereGroup(" AND ", func(w *bun.SelectQuery) *bun.SelectQuery {
			w = w.Where("instr(tag_fold(b.label), ?) > 0", q.Find).
				WhereOr("b.label = '' AND instr(tag_fold("+batchDirPath+"), ?) > 0", q.Find)
			if len(q.FindSites) > 0 {
				w = w.WhereOr("b.site IN (?)", bun.List(q.FindSites))
			}
			return w
		})
	}
	switch q.Site {
	case "":
	case c.SiteUnknown:
		sel = sel.Where("b.site = ''")
	default:
		sel = sel.Where("b.site = ?", q.Site)
	}
	if !q.From.IsZero() {
		sel = sel.Where("b.started_at >= ?", nanos(q.From))
	}
	if !q.To.IsZero() {
		sel = sel.Where("b.started_at < ?", nanos(q.To))
	}
	return sel
}

// batchOrder is the ORDER BY of a list: its key, then the start and the
// ID the same way round. The batches with no site come last by site.
func batchOrder(o c.BatchOrder, ascending bool) []string {
	way, tie := " DESC", "b.started_at DESC, b.id DESC"
	if ascending {
		way, tie = " ASC", "b.started_at ASC, b.id ASC"
	}
	switch o {
	case c.BatchBySite:
		return []string{"b.site = ''", "b.site" + way, tie}
	case c.BatchByFiles:
		return []string{"file_count" + way, tie}
	case c.BatchByName:
		return []string{batchName + way, tie}
	default:
		return []string{tie}
	}
}

func (l *Library) BatchList(ctx context.Context, q c.BatchQuery) ([]c.Batch, error) {
	limit := int64(q.Limit)
	if limit <= 0 { // all; written, since SQLite takes no OFFSET without a LIMIT
		limit = math.MaxInt64
	}
	var rows []batchRow
	err := pickBatches(l.libraryBatches(q.Nsfw), q).OrderExpr(strings.Join(batchOrder(q.Order, q.Ascending), ", ")).
		Offset(int64(max(q.Offset, 0))).Limit(limit).Scan(ctx, &rows)
	return conv.Map(rows, batchRow.batch), err
}

func (l *Library) BatchBriefs(ctx context.Context, q c.BatchQuery) ([]c.BatchBrief, error) {
	var rows []struct {
		Site      string `bun:"site"`
		StartedAt int64  `bun:"started_at"`
	}
	err := pickBatches(l.db.NewSelect().TableExpr("batches AS b").ColumnExpr("b.site, b.started_at").
		Where("EXISTS (SELECT 1 "+batchOnDisk(q.Nsfw)+")"), q).Scan(ctx, &rows)
	out := make([]c.BatchBrief, 0, len(rows))
	for _, r := range rows {
		out = append(out, c.BatchBrief{Site: r.Site, StartedAt: fromNanos(r.StartedAt)})
	}
	return out, err
}

// batchPicture is one small picture of a row of the Batches tab.
type batchPicture struct {
	Batch int64 `bun:"batch_id"`
	File  int64 `bun:"file_id"`
}

func (l *Library) BatchPictures(ctx context.Context, ids []c.BatchID, per int, nsfw c.NsfwChoice) (map[c.BatchID][]c.FileID, error) {
	out := map[c.BatchID][]c.FileID{}
	if per <= 0 {
		return out, nil
	}
	err := eachChunk(ids, func(part []int64) error {
		var rows []batchPicture
		if err := batchPicturesQuery(l.db, part, per, nsfw).Scan(ctx, &rows); err != nil {
			return err
		}
		for _, r := range rows {
			out[c.BatchID(r.Batch)] = append(out[c.BatchID(r.Batch)], c.FileID(r.File))
		}
		return nil
	})
	return out, err
}

// batchPicturesQuery numbers the pictures of each batch on disk in a
// library folder by creation time and ID, and keeps the first per of
// each: the batch's members by its index, each file by its key.
func batchPicturesQuery(db bun.IDB, batches []int64, per int, nsfw c.NsfwChoice) *bun.SelectQuery {
	ranked := db.NewSelect().TableExpr("batch_files AS bf").Join("JOIN files AS f ON f.id = bf.file_id").
		ColumnExpr("bf.batch_id, bf.file_id").
		ColumnExpr("ROW_NUMBER() OVER (PARTITION BY bf.batch_id ORDER BY f.created_at, f.id) AS n").
		Where("bf.batch_id IN (?)", bun.List(batches)).
		Where("f.kind = ?", string(c.KindImage)).
		Where(countedFile)
	ranked = takesNsfw(ranked, nsfw)
	return db.NewSelect().TableExpr("(?) AS r", ranked).ColumnExpr("r.batch_id, r.file_id").
		Where("r.n <= ?", per).OrderExpr("r.batch_id, r.n")
}
