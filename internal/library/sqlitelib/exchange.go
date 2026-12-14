package sqlitelib

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/sqlitedb"
)

// The export's reads and the import's writes (ADR 0046 §4, §5). Each read
// is one chunk of files, in reads of its own, so a long export holds no
// transaction open; each write is one chunk in one transaction of the
// import's step.

// holdsWork is the condition on a file f that it holds something of the
// owner's.
const holdsWork = `(f.note <> '' OR f.turn <> 0
	OR EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.state <> 'suggested')
	OR EXISTS (SELECT 1 FROM collection_files AS cf WHERE cf.file_id = f.id)
	OR EXISTS (SELECT 1 FROM file_sources AS fs WHERE fs.file_id = f.id)
	OR EXISTS (SELECT 1 FROM origins AS o WHERE o.file_id = f.id)
	OR EXISTS (SELECT 1 FROM batch_files AS bf JOIN batches AS b ON b.id = bf.batch_id WHERE bf.file_id = f.id AND b.label <> '')
	OR EXISTS (SELECT 1 FROM duplicate_answers AS da WHERE da.file_a = f.id)
	OR EXISTS (SELECT 1 FROM duplicate_answers AS da WHERE da.file_b = f.id)
	OR EXISTS (SELECT 1 FROM lookalike_dismissed AS ld WHERE ld.file_id = f.id)
	OR EXISTS (SELECT 1 FROM evidence AS oc WHERE oc.file_id = f.id AND oc.producer = 'manual' AND oc.kind = 'owner_caption')
	OR EXISTS (SELECT 1 FROM tag_faces AS tf WHERE tf.file_id = f.id)
	OR EXISTS (SELECT 1 FROM face_apart AS fa WHERE fa.file_a = f.id OR fa.file_b = f.id)
	OR EXISTS (SELECT 1 FROM face_hidden AS fh WHERE fh.file_id = f.id)
	OR EXISTS (SELECT 1 FROM face_marks AS fm WHERE fm.file_id = f.id)
	OR EXISTS (SELECT 1 FROM sequence_not AS sn WHERE sn.file_a = f.id OR sn.file_b = f.id)
	OR EXISTS (SELECT 1 FROM tag_pictures AS tp WHERE tp.file_id = f.id))`

// anchorOfExported is the condition on a file f that it is the anchor of
// a look-alike answer whose file is exported: not deleted, and, for one
// collection, in it. The import finds the anchor by its line.
const anchorOfExported = `EXISTS (SELECT 1 FROM lookalike_dismissed AS ld JOIN files AS lf ON lf.id = ld.file_id
	WHERE ld.anchor_id = f.id AND lf.deleted_at = 0
	AND (? = 0 OR EXISTS (SELECT 1 FROM collection_files AS lcf WHERE lcf.file_id = lf.id AND lcf.collection_id = ?)))`

// exportedIn is the condition on a file f that it is in the collection,
// or that no collection is asked for.
const exportedIn = `(? = 0 OR EXISTS (SELECT 1 FROM collection_files AS cf WHERE cf.file_id = f.id AND cf.collection_id = ?))`

func (l *Library) ExportIDs(ctx context.Context, in c.CollectionID) ([]c.FileID, error) {
	coll := int64(in)
	q := l.db.NewSelect().Model((*fileRow)(nil)).Column("f.id").Where("f.deleted_at = 0").
		WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where(holdsWork+" AND "+exportedIn, coll, coll).WhereOr(anchorOfExported, coll, coll)
		}).Order("f.id")
	ids := []int64{}
	if err := q.Scan(ctx, &ids); err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](ids), nil
}

// exportRow is the part of a file's row the export writes, with its folder.
type exportRow struct {
	ID         int64  `bun:"id"`
	Dir        string `bun:"dir"`
	Name       string `bun:"name"`
	Size       int64  `bun:"size"`
	CreatedAt  int64  `bun:"created_at"`
	ModifiedAt int64  `bun:"modified_at"`
	MD5        string `bun:"md5"`
	Note       string `bun:"note"`
	Turn       int    `bun:"turn"`
}

func (r exportRow) file() c.ExportFile {
	return c.ExportFile{
		ID: c.FileID(r.ID), Path: filepath.Join(r.Dir, r.Name), Size: r.Size, MD5: r.MD5,
		Created: fromNanos(r.CreatedAt), Modified: fromNanos(r.ModifiedAt), Note: r.Note, Turn: r.Turn,
		Tags: []c.FileTag{}, Sources: []c.Source{}, NotAlike: []c.FileID{},
	}
}

func (l *Library) ExportFiles(ctx context.Context, ids []c.FileID) ([]c.ExportFile, error) {
	byID := map[c.FileID]*c.ExportFile{}
	err := eachChunk(ids, func(part []int64) error {
		var rows []exportRow
		err := l.db.NewSelect().Model((*fileRow)(nil)).
			ColumnExpr("f.id, d.path AS dir, f.name, f.size, f.created_at, f.modified_at, f.md5, f.note, f.turn").
			Join("JOIN dirs AS d ON d.id = f.dir_id").Where("f.id IN (?)", bun.List(part)).Scan(ctx, &rows)
		if err != nil {
			return err
		}
		for _, r := range rows {
			f := r.file()
			byID[f.ID] = &f
		}
		return l.exportParts(ctx, part, byID)
	})
	if err != nil {
		return nil, err
	}
	out := make([]c.ExportFile, 0, len(byID))
	for _, id := range ids {
		if f, ok := byID[id]; ok {
			out = append(out, *f)
		}
	}
	return out, nil
}

// exportParts reads the tags, batches, sources, origins, look-alike
// answers and own descriptions of the files.
func (l *Library) exportParts(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	for _, read := range []func(context.Context, []int64, map[c.FileID]*c.ExportFile) error{
		l.exportTags, l.exportBatches, l.exportSources, l.exportOrigins, l.exportLookalikes, l.exportOwn,
	} {
		if err := read(ctx, part, byID); err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) exportTags(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	var rows []assignmentRow
	err := l.db.NewSelect().Model(&rows).Where("a.file_id IN (?)", bun.List(part)).
		Where("a.state <> ?", string(c.TagSuggested)).Order("a.file_id", "a.tag_id").Scan(ctx)
	for _, r := range rows {
		if f := byID[c.FileID(r.FileID)]; f != nil {
			f.Tags = append(f.Tags, c.FileTag{Tag: c.TagID(r.TagID), State: c.TagState(r.State)})
		}
	}
	return err
}

func (l *Library) exportLookalikes(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	var rows []lookalikeRow
	err := l.db.NewSelect().Model(&rows).Where("ld.file_id IN (?)", bun.List(part)).
		Order("ld.file_id", "ld.anchor_id").Scan(ctx)
	for _, r := range rows {
		if f := byID[c.FileID(r.FileID)]; f != nil {
			f.NotAlike = append(f.NotAlike, c.FileID(r.AnchorID))
		}
	}
	return err
}

// exportOwn reads the owner's own descriptions, never a model's.
func (l *Library) exportOwn(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	rows, err := ownCaptions(ctx, l.db, part)
	for _, r := range rows {
		if f := byID[c.FileID(r.FileID)]; f != nil {
			f.Own = c.OwnCaptionOf(r.evidence())
		}
	}
	return err
}

// ownCaptions are the rows of the owner's own descriptions of the files.
func ownCaptions(ctx context.Context, db bun.IDB, files []int64) ([]evidenceRow, error) {
	var rows []evidenceRow
	err := db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(files)).
		Where("producer = ?", c.ProducerManual).Where("kind = ?", string(c.EvidenceOwnCaption)).Order("id").Scan(ctx)
	return rows, err
}

func (l *Library) exportBatches(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	var rows []batchFileRow
	err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).Scan(ctx)
	for _, r := range rows {
		if f := byID[c.FileID(r.FileID)]; f != nil {
			f.Batch = c.BatchID(r.BatchID)
		}
	}
	return err
}

// sourceLink is one row of file_sources, read in the order it was made.
type sourceLink struct {
	FileID   int64 `bun:"file_id"`
	SourceID int64 `bun:"source_id"`
}

func (l *Library) exportSources(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	var links []sourceLink
	if err := l.db.NewSelect().Model((*fileSourceRow)(nil)).Column("file_id", "source_id").
		Where("file_id IN (?)", bun.List(part)).Order("seq").Scan(ctx, &links); err != nil || len(links) == 0 {
		return err
	}
	var rows []sourceRow
	if err := l.db.NewSelect().Model(&rows).
		Where("s.id IN (?)", bun.List(conv.Map(links, func(k sourceLink) int64 { return k.SourceID }))).Scan(ctx); err != nil {
		return err
	}
	sources := map[int64]c.Source{}
	for _, r := range rows {
		sources[r.ID] = r.source()
	}
	for _, k := range links {
		if f := byID[c.FileID(k.FileID)]; f != nil {
			f.Sources = append(f.Sources, sources[k.SourceID])
		}
	}
	return nil
}

func (l *Library) exportOrigins(ctx context.Context, part []int64, byID map[c.FileID]*c.ExportFile) error {
	var rows []originRow
	err := l.db.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(part)).Scan(ctx)
	for _, r := range rows {
		if f := byID[c.FileID(r.FileID)]; f != nil {
			f.Origin = &c.Origin{Zone: r.Zone, HostURL: r.HostURL, ReferrerURL: r.ReferrerURL}
		}
	}
	return err
}

// fileAtRow is a file an import may match.
type fileAtRow struct {
	ID         int64  `bun:"id"`
	Dir        string `bun:"dir"`
	Name       string `bun:"name"`
	Size       int64  `bun:"size"`
	MD5        string `bun:"md5"`
	ModifiedAt int64  `bun:"modified_at"`
}

func (r fileAtRow) at() c.FileAt {
	return c.FileAt{
		ID: c.FileID(r.ID), Path: filepath.Join(r.Dir, r.Name), Size: r.Size, MD5: r.MD5, Modified: fromNanos(r.ModifiedAt),
	}
}

// filesOnDisk selects the files an import may match, with their folders.
func (l *Library) filesOnDisk() *bun.SelectQuery {
	return l.db.NewSelect().Model((*fileRow)(nil)).
		ColumnExpr("f.id, d.path AS dir, f.name, f.size, f.md5, f.modified_at").
		Join("JOIN dirs AS d ON d.id = f.dir_id").Where("NOT f.missing").Where("f.deleted_at = 0")
}

func (l *Library) FilesByContent(ctx context.Context, keys []c.ContentKey) ([]c.FileAt, error) {
	want := map[c.ContentKey]bool{}
	for _, k := range keys {
		want[k] = true
	}
	out := []c.FileAt{}
	for part := range slices.Chunk(keys, sqlitedb.Chunk) {
		var rows []fileAtRow
		md5s := conv.Map(part, func(k c.ContentKey) string { return k.MD5 })
		if err := l.filesOnDisk().Where("f.md5 IN (?)", bun.List(md5s)).Where("f.md5 <> ''").Scan(ctx, &rows); err != nil {
			return nil, err
		}
		for _, r := range rows {
			if want[c.ContentKey{Size: r.Size, MD5: r.MD5}] {
				out = append(out, r.at())
			}
		}
	}
	return byFileID(out), nil
}

func (l *Library) FilesAt(ctx context.Context, paths []string) ([]c.FileAt, error) {
	want := map[string]bool{}
	for _, p := range paths {
		want[c.PathKey(p)] = true
	}
	out := []c.FileAt{}
	for part := range slices.Chunk(paths, sqlitedb.Chunk) {
		dirs := conv.Map(part, func(p string) string { return c.PathKey(filepath.Dir(p)) })
		names := conv.Map(part, func(p string) string { return c.NameKey(filepath.Base(p)) })
		var rows []fileAtRow
		if err := l.filesOnDisk().Where("d.path_key IN (?)", bun.List(dirs)).
			Where("f.name_key IN (?)", bun.List(names)).Scan(ctx, &rows); err != nil {
			return nil, err
		}
		for _, r := range rows {
			if at := r.at(); want[c.PathKey(at.Path)] {
				out = append(out, at)
			}
		}
	}
	return byFileID(out), nil
}

// byFileID sorts files by ID and drops the second of a file found twice.
func byFileID(files []c.FileAt) []c.FileAt {
	slices.SortFunc(files, func(a, b c.FileAt) int { return cmp.Compare(a.ID, b.ID) })
	return slices.CompactFunc(files, func(a, b c.FileAt) bool { return a.ID == b.ID })
}

func (l *Library) HashCounts(ctx context.Context, dirs []c.DirID, maxSize int64) (c.HashCount, error) {
	var n c.HashCount
	if len(dirs) == 0 {
		return n, nil
	}
	err := l.db.NewSelect().Model((*fileRow)(nil)).
		ColumnExpr("count(*) AS files").
		ColumnExpr("coalesce(sum(f.md5 <> '' OR (? > 0 AND f.size > ?)), 0) AS hashed", maxSize, maxSize).
		Where("NOT f.missing").Where("f.deleted_at = 0").
		Where("f.dir_id IN "+inSubtree, bun.List(conv.Plain(dirs)), true).
		Scan(ctx, &n.Files, &n.Hashed)
	return n, err
}

func (l *Library) ImportFiles(ctx context.Context, step c.StepID, files []c.ImportFile) (_ c.ImportCounts, err error) {
	defer l.changes.Told(c.AreaAll, &err)
	var n c.ImportCounts
	err = l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		n = c.ImportCounts{}
		rows, err := importTargets(ctx, tx, files)
		if err != nil || len(rows) == 0 {
			return err
		}
		known := make([]c.ImportFile, 0, len(rows))
		for _, in := range files {
			if _, ok := rows[in.File]; ok {
				known = append(known, in)
			}
		}
		n.Files = len(known)
		if n.NotesKept, err = importNotes(ctx, tx, known, rows); err != nil {
			return err
		}
		if n.DescriptionsKept, err = l.importOwn(ctx, tx, known); err != nil {
			return err
		}
		return l.importRest(ctx, tx, known)
	})
	return n, err
}

// importRest writes the known files' tags, sources and look-alike
// answers, and marks them for the merge.
func (l *Library) importRest(ctx context.Context, tx bun.Tx, known []c.ImportFile) error {
	if err := importTags(ctx, tx, known, l.clock()); err != nil {
		return err
	}
	if err := importSources(ctx, tx, known); err != nil {
		return err
	}
	if err := importLookalikes(ctx, tx, known); err != nil {
		return err
	}
	return markDue(ctx, tx, conv.Map(known, func(f c.ImportFile) c.FileID { return f.File }), false)
}

// importLookalikes writes each file's look-alike answers; an anchor that
// is not stored is left out.
func importLookalikes(ctx context.Context, tx bun.Tx, files []c.ImportFile) error {
	for _, in := range files {
		if len(in.NotAlike) == 0 {
			continue
		}
		anchors, err := storedFiles(ctx, tx, in.NotAlike)
		if err != nil {
			return err
		}
		for _, a := range anchors {
			if err := insertLookalikes(ctx, tx, c.FileID(a), []c.FileID{in.File}); err != nil {
				return err
			}
		}
	}
	return nil
}

// importTargets reads the note and turn of the files that are stored.
func importTargets(ctx context.Context, tx bun.Tx, files []c.ImportFile) (map[c.FileID]fileRow, error) {
	ids := conv.Map(files, func(f c.ImportFile) c.FileID { return f.File })
	out := map[c.FileID]fileRow{}
	err := eachChunk(ids, func(part []int64) error {
		var rows []fileRow
		err := tx.NewSelect().Model(&rows).Column("id", "note", "turn").Where("id IN (?)", bun.List(part)).Scan(ctx)
		for _, r := range rows {
			out[c.FileID(r.ID)] = r
		}
		return err
	})
	return out, err
}

// importNotes writes each note where the file has none, and the turn where
// it has none; it counts the different notes kept.
func importNotes(ctx context.Context, tx bun.Tx, files []c.ImportFile, rows map[c.FileID]fileRow) (int, error) {
	kept := 0
	for _, in := range files {
		row := rows[in.File]
		switch {
		case in.Note == "" || in.Note == row.Note:
		case row.Note == "":
			if err := setColumn[fileRow](ctx, tx, "note", in.Note, row.ID); err != nil {
				return kept, err
			}
		default:
			kept++
		}
		if turn := c.TurnOf(in.Turn); row.Turn == 0 && turn != 0 {
			if err := setColumn[fileRow](ctx, tx, "turn", turn, row.ID); err != nil {
				return kept, err
			}
		}
	}
	return kept, nil
}

// importOwn writes each own description where the file has none, as the
// owner's words of the time they wrote them; it counts the different ones
// kept.
func (l *Library) importOwn(ctx context.Context, tx bun.Tx, files []c.ImportFile) (int, error) {
	files = slices.DeleteFunc(slices.Clone(files), func(f c.ImportFile) bool { return f.Own.Text == "" })
	here := map[c.FileID]string{}
	err := eachChunk(conv.Map(files, func(f c.ImportFile) c.FileID { return f.File }), func(part []int64) error {
		rows, err := ownCaptions(ctx, tx, part)
		for _, r := range rows {
			here[c.FileID(r.FileID)] = c.OwnCaptionOf(r.evidence()).Text
		}
		return err
	})
	if err != nil {
		return 0, err
	}
	kept, put := 0, []c.Evidence{}
	for _, in := range files {
		switch was := here[in.File]; was {
		case "":
			put = append(put, c.OwnCaptionEvidence(in.File, in.Own))
		case in.Own.Text:
		default:
			kept++
		}
	}
	return kept, l.putEvidence(ctx, tx, put)
}

// importTags writes the owner's states a file does not have yet: over no
// row, or over a suggestion, whose producers are kept as a confirm keeps
// them.
func importTags(ctx context.Context, tx bun.Tx, files []c.ImportFile, now time.Time) error {
	tags, have, err := tagsHere(ctx, tx, files)
	if err != nil {
		return err
	}
	var rows []assignmentRow
	for _, in := range files {
		for _, t := range in.Tags {
			old, existed := have[[2]int64{int64(in.File), int64(t.Tag)}]
			if !tags[int64(t.Tag)] || t.State == c.TagSuggested || (existed && old.State != string(c.TagSuggested)) {
				continue
			}
			producers := []string{c.ProducerManual}
			if existed {
				producers = c.Answered(old.assignment().Producers, t.State)
			}
			rows = append(rows, newAssignmentRow(c.TagAssignment{
				File: in.File, Tag: t.Tag, State: t.State, Confidence: 1, Producers: producers, UpdatedAt: now,
			}))
		}
	}
	for part := range slices.Chunk(rows, sqlitedb.Chunk) {
		if _, err := tx.NewInsert().Model(&part).On("CONFLICT (file_id, tag_id) DO UPDATE").
			Set("state = EXCLUDED.state").Set("producers = EXCLUDED.producers").
			Set("updated_at = EXCLUDED.updated_at").Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// tagsHere reads which of the tags the files name are stored, and the
// rows the files have of them, by file and tag.
func tagsHere(ctx context.Context, tx bun.Tx, files []c.ImportFile) (map[int64]bool, map[[2]int64]assignmentRow, error) {
	var tagIDs []c.TagID
	for _, in := range files {
		for _, t := range in.Tags {
			tagIDs = append(tagIDs, t.Tag)
		}
	}
	tags := map[int64]bool{}
	err := eachChunk(slices.Compact(slices.Sorted(slices.Values(tagIDs))), func(part []int64) error {
		var ids []int64
		err := tx.NewSelect().Model((*tagRow)(nil)).Column("id").Where("id IN (?)", bun.List(part)).Scan(ctx, &ids)
		for _, id := range ids {
			tags[id] = true
		}
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	have := map[[2]int64]assignmentRow{}
	err = eachChunk(conv.Map(files, func(f c.ImportFile) c.FileID { return f.File }), func(part []int64) error {
		var rows []assignmentRow
		err := tx.NewSelect().Model(&rows).Where("a.file_id IN (?)", bun.List(part)).Scan(ctx)
		for _, r := range rows {
			have[[2]int64{r.FileID, r.TagID}] = r
		}
		return err
	})
	return tags, have, err
}

// importSources puts each file in its batch, keeps its origin, where it
// has none, and links its sources.
func importSources(ctx context.Context, tx bun.Tx, files []c.ImportFile) error {
	batches := map[int64]bool{}
	for _, in := range files {
		if err := importBatch(ctx, tx, in, batches); err != nil {
			return err
		}
		if in.Origin != nil {
			row := originRow{FileID: int64(in.File), Zone: in.Origin.Zone, HostURL: in.Origin.HostURL, ReferrerURL: in.Origin.ReferrerURL}
			if _, err := tx.NewInsert().Model(&row).On("CONFLICT (file_id) DO NOTHING").Exec(ctx); err != nil {
				return err
			}
		}
		for _, s := range in.Sources {
			if err := linkImported(ctx, tx, in.File, s); err != nil {
				return err
			}
		}
	}
	for id := range batches {
		if _, err := tx.NewUpdate().Model((*batchRow)(nil)).
			Set("file_count = (SELECT count(*) FROM batch_files AS bf WHERE bf.batch_id = ?)", id).
			Where("id = ?", id).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// importBatch puts a file in a batch that is stored, when it is in none.
func importBatch(ctx context.Context, tx bun.Tx, in c.ImportFile, touched map[int64]bool) error {
	if in.Batch == 0 {
		return nil
	}
	ok, err := exists(ctx, tx, "batches", int64(in.Batch))
	if err != nil || !ok {
		return err
	}
	row := batchFileRow{FileID: int64(in.File), BatchID: int64(in.Batch)}
	res, err := tx.NewInsert().Model(&row).On("CONFLICT (file_id) DO NOTHING").Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n > 0 {
		touched[int64(in.Batch)] = true
	}
	return nil
}

// linkImported links a source of another library to a file: the post
// stored here with its URLs, as it is, or a new one.
func linkImported(ctx context.Context, tx bun.Tx, file c.FileID, s c.Source) error {
	s.ID = 0
	row := newSourceRow(s)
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
