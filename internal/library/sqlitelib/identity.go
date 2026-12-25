package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// File identity (ADR 0043): a file moved outside the app takes the row it
// had when it went missing.

func (l *Library) ClaimNew(ctx context.Context, id c.FileID) (_ []c.File, err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	var twins []fileRow
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var row fileRow
		if err := tx.NewSelect().Model(&row).Column("id", "size", "md5", "fresh").
			Where("id = ?", int64(id)).Scan(ctx); err != nil {
			return found(err)
		}
		if !row.Fresh || row.MD5 == "" { // a file with no MD5 stays new until it has one
			return nil
		}
		if err := setColumn[fileRow](ctx, tx, "fresh", false, row.ID); err != nil {
			return err
		}
		return missingTwins(tx.NewSelect().Model(&twins), row).Scan(ctx)
	})
	if err != nil {
		return nil, err
	}
	return conv.Map(twins, fileRow.file), nil
}

// missingTwins selects the missing files, not deleted, with the size and
// MD5 of row, by ID. md5 <> ” lets SQLite use the partial index files_md5.
func missingTwins(q *bun.SelectQuery, row fileRow) *bun.SelectQuery {
	return q.Where("f.md5 <> ''").Where("f.md5 = ?", row.MD5).Where("f.size = ?", row.Size).
		Where("f.missing").Where("f.deleted_at = 0").Where("f.id <> ?", row.ID).Order("f.id")
}

func (l *Library) AttachFile(ctx context.Context, found, missing c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return l.attachFile(ctx, tx, int64(found), int64(missing))
	})
}

// attachFile folds the found file's row into the missing one's, which then
// stands where the found file is.
func (l *Library) attachFile(ctx context.Context, tx bun.Tx, found, missing int64) error {
	from, into, err := attachPair(ctx, tx, found, missing)
	if err != nil {
		return err
	}
	if err := l.keepNsfwOnAttach(ctx, tx, from, into); err != nil {
		return err
	}
	if err := foldFileRows(ctx, tx, from.ID, into.ID); err != nil {
		return err
	}
	if err := moveAnswers(ctx, tx, from.ID, into.ID); err != nil {
		return err
	}
	if err := moveGroups(ctx, tx, from.ID, into.ID); err != nil {
		return err
	}
	if _, err := tx.NewDelete().Model((*fileRow)(nil)).Where("id = ?", from.ID).Exec(ctx); err != nil {
		return err
	}
	if err := takePlace(ctx, tx, from, into); err != nil {
		return err
	}
	if err := leaveForeignBatch(ctx, tx, into.ID); err != nil {
		return err
	}
	if err := markDue(ctx, tx, []int64{into.ID}, false); err != nil {
		return err
	}
	return syncPinPaths(ctx, tx)
}

// moveAnswers gives into the duplicate answers of from, each pair put in
// order; a pair into has an answer for already keeps it, and a pair of
// into with itself is dropped. The answers of from then go with its row.
func moveAnswers(ctx context.Context, tx bun.Tx, from, into int64) error {
	_, err := tx.NewRaw(`INSERT INTO duplicate_answers (file_a, file_b, answer, answered_at)
		SELECT MIN(?, o.other), MAX(?, o.other), o.answer, o.answered_at FROM (
			SELECT CASE WHEN file_a = ? THEN file_b ELSE file_a END AS other, answer, answered_at
			FROM duplicate_answers WHERE file_a = ? OR file_b = ?
		) AS o WHERE o.other <> ?
		ON CONFLICT DO NOTHING`, into, into, from, from, from, into).Exec(ctx)
	return err
}

// leaveForeignBatch takes a file out of an unlabelled batch of a folder
// other than its own, since a batch never spans two folders (ADR 0043); a
// batch left with no file goes. A labelled batch keeps it: the owner made
// that batch, and a grouping never changes it.
func leaveForeignBatch(ctx context.Context, tx bun.Tx, file int64) error {
	var ids []int64
	err := tx.NewSelect().TableExpr("batch_files AS bf").ColumnExpr("bf.batch_id").
		Join("JOIN batches AS b ON b.id = bf.batch_id").Join("JOIN files AS f ON f.id = bf.file_id").
		Where("bf.file_id = ?", file).Where("b.label = ''").Where("b.dir_id <> 0").Where("b.dir_id <> f.dir_id").
		Scan(ctx, &ids)
	if err != nil || len(ids) == 0 {
		return err
	}
	if _, err := tx.NewDelete().Model((*batchFileRow)(nil)).Where("file_id = ?", file).Exec(ctx); err != nil {
		return err
	}
	return dropEmptied(ctx, tx, ids)
}

// attachPair reads the two rows of an attach: found, and the missing row
// that takes its place.
func attachPair(ctx context.Context, tx bun.Tx, file, twin int64) (from, into fileRow, err error) {
	if from, into, err = twoRows(ctx, tx, file, twin); err != nil {
		return from, into, err
	}
	if !into.Missing || into.DeletedAt != 0 { // a row deleted in the app stays deleted
		return from, into, c.ErrNotMissing
	}
	return from, into, nil
}

// twoRows reads the rows of two files; ErrNoRow when either is unknown or
// they are the same.
func twoRows(ctx context.Context, tx bun.Tx, a, b int64) (ra, rb fileRow, err error) {
	if a == b {
		return ra, rb, c.ErrNoRow
	}
	if err := tx.NewSelect().Model(&ra).Where("id = ?", a).Scan(ctx); err != nil {
		return ra, rb, found(err)
	}
	if err := tx.NewSelect().Model(&rb).Where("id = ?", b).Scan(ctx); err != nil {
		return ra, rb, found(err)
	}
	return ra, rb, nil
}

// takePlace gives the row into the place, the listing and the probe of the
// file from, whose row is gone, and the note and turn of both.
func takePlace(ctx context.Context, tx bun.Tx, from, into fileRow) error {
	row := from
	row.ID = into.ID
	row.Note = c.JoinNotes(into.Note, from.Note)
	row.Turn = into.Turn
	if row.Turn == 0 {
		row.Turn = from.Turn
	}
	row.Fresh = false
	_, err := tx.NewUpdate().Model(&row).ExcludeColumn("id").WherePK().Exec(ctx)
	return err
}

// The tables that hold rows of a file, and the columns that, with the file,
// make a row unique: a row of the found file that clashes with one of the
// row kept is dropped. Without columns, a file has one row at most.
var (
	keptTables = []struct {
		table string
		key   []string
	}{
		{"evidence", []string{"view_kind", "view_index", "view_time_ms", "producer", "model", "kind", "source_id"}},
		{"file_sources", []string{"source_id"}},
		{"origins", nil},
		{"batch_files", nil},
		{"collection_files", []string{"collection_id"}},
		{"extension_results", []string{"extension_id", "hook"}},
	}
	// movedTables have no key: every row moves.
	movedTables = []string{"review_items", "sent_log", "pins", "face_hidden", "face_marks", "tag_pictures"}
	jobKey      = []string{"kind", "producer", "model", "arg"}
)

// foldFileRows moves what is stored for the file from to the file into,
// jobs included.
func foldFileRows(ctx context.Context, tx bun.Tx, from, into int64) error {
	if err := foldOwned(ctx, tx, from, into); err != nil {
		return err
	}
	// The found file's jobs are the ones that run now: a job of the
	// missing row waited for a file that was not there.
	if err := dropClashes(ctx, tx, "jobs", jobKey, into, from); err != nil {
		return err
	}
	return moveRows(ctx, tx, "jobs", from, into)
}

// foldOwned moves what is stored for the file from to the file into, but
// for its jobs: tags, the answers for faces, then the rows of keptTables and movedTables; into's
// row wins a clash. Attaching a file and removing a duplicate share it.
func foldOwned(ctx context.Context, tx bun.Tx, from, into int64) error {
	if err := foldTags(ctx, tx, from, into); err != nil {
		return err
	}
	if err := moveTagFaces(ctx, tx, facesOfFile, from, into); err != nil {
		return err
	}
	if err := foldFacesApart(ctx, tx, from, into); err != nil {
		return err
	}
	if err := keepGiven(ctx, tx, from, into); err != nil {
		return err
	}
	for _, t := range keptTables {
		if err := dropClashes(ctx, tx, t.table, t.key, from, into); err != nil {
			return err
		}
		if err := moveRows(ctx, tx, t.table, from, into); err != nil {
			return err
		}
	}
	for _, table := range movedTables {
		if err := moveRows(ctx, tx, table, from, into); err != nil {
			return err
		}
	}
	return nil
}

// keepGiven marks the links of into to the sources from was given, before
// from's own links to them are dropped as clashes.
func keepGiven(ctx context.Context, tx bun.Tx, from, into int64) error {
	_, err := tx.NewUpdate().Model((*fileSourceRow)(nil)).Set("kept = 1").Where("file_id = ?", into).Where("NOT kept").
		Where("source_id IN (SELECT g.source_id FROM file_sources AS g WHERE g.file_id = ? AND g.kept)", from).Exec(ctx)
	return err
}

// foldTags moves the tags of from to into; where both have a tag, the
// stronger state stays, into's on a tie.
func foldTags(ctx context.Context, tx bun.Tx, from, into int64) error {
	stronger := tx.NewSelect().TableExpr("file_tags AS x").ColumnExpr("1").
		Where("x.file_id = ?", from).Where("x.tag_id = a.tag_id").
		Where(stateRank("x") + " > " + stateRank("a"))
	if _, err := tx.NewDelete().Model((*assignmentRow)(nil)).Where("a.file_id = ?", into).
		Where("EXISTS (?)", stronger).Exec(ctx); err != nil {
		return err
	}
	if err := dropClashes(ctx, tx, "file_tags", []string{"tag_id"}, from, into); err != nil {
		return err
	}
	return moveRows(ctx, tx, "file_tags", from, into)
}

// dropClashes deletes the rows of table that belong to drop and match a
// row of other on every column of key: the rows a move from drop to other
// would make twice.
func dropClashes(ctx context.Context, tx bun.Tx, table string, key []string, drop, other int64) error {
	clash := tx.NewSelect().TableExpr("? AS k", bun.Ident(table)).ColumnExpr("1").Where("k.file_id = ?", other)
	for _, col := range key {
		clash = clash.Where("k.? = o.?", bun.Ident(col), bun.Ident(col))
	}
	_, err := tx.NewDelete().TableExpr("? AS o", bun.Ident(table)).
		Where("o.file_id = ?", drop).Where("EXISTS (?)", clash).Exec(ctx)
	return err
}

// moveRows gives the rows of table that belong to from to into.
func moveRows(ctx context.Context, tx bun.Tx, table string, from, into int64) error {
	_, err := rowsMoved(tx, table, from, into).Exec(ctx)
	return err
}

// rowsMoved is the update of moveRows. No file has the ID 0; file_id <> 0
// lets SQLite use the partial index tag_pictures_file.
func rowsMoved(db bun.IDB, table string, from, into int64) *bun.UpdateQuery {
	return db.NewUpdate().TableExpr("?", bun.Ident(table)).
		Set("file_id = ?", into).Where("file_id = ?", from).Where("file_id <> 0")
}

func (l *Library) AddIdentityChoice(ctx context.Context, found c.FileID, candidates []c.FileID) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(found)); err != nil {
			return err
		}
		if err := allExist(ctx, tx, candidates); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*identityChoiceRow)(nil)).Where("file_id = ?", int64(found)).Exec(ctx); err != nil {
			return err
		}
		rows := conv.Map(candidates, func(id c.FileID) identityChoiceRow {
			return identityChoiceRow{FileID: int64(found), CandidateID: int64(id)}
		})
		if len(rows) == 0 {
			return nil
		}
		_, err := tx.NewInsert().Model(&rows).On("CONFLICT DO NOTHING").Exec(ctx)
		return err
	})
}

func (l *Library) IdentityChoices(ctx context.Context) ([]c.IdentityChoice, error) {
	var rows []identityChoiceRow
	err := l.db.NewSelect().Model(&rows).
		Join("JOIN files AS f ON f.id = ic.candidate_id").Where("f.missing").Where("f.deleted_at = 0").
		Order("ic.file_id", "ic.candidate_id").Scan(ctx)
	if err != nil {
		return nil, err
	}
	out := []c.IdentityChoice{}
	for _, r := range rows {
		if n := len(out); n == 0 || out[n-1].File != c.FileID(r.FileID) {
			out = append(out, c.IdentityChoice{File: c.FileID(r.FileID)})
		}
		last := &out[len(out)-1]
		last.Candidates = append(last.Candidates, c.FileID(r.CandidateID))
	}
	return out, nil
}

func (l *Library) ResolveIdentityChoice(ctx context.Context, found, chosen c.FileID) (err error) {
	var areas c.Area // the files, when a candidate takes the found file, as AttachFile
	defer l.changes.ToldAs(&areas, &err)
	if chosen != 0 {
		areas = c.AreaFiles
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		q := tx.NewSelect().Model((*identityChoiceRow)(nil)).Where("file_id = ?", int64(found))
		if chosen != 0 {
			q = q.Where("candidate_id = ?", int64(chosen))
		}
		if err := mustHave(q.Exists(ctx)); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*identityChoiceRow)(nil)).Where("file_id = ?", int64(found)).Exec(ctx); err != nil {
			return err
		}
		if chosen == 0 {
			return nil
		}
		return l.attachFile(ctx, tx, int64(found), int64(chosen))
	})
}

// mustHave is an answer of Exists as an error: ErrNoRow when it found none.
func mustHave(ok bool, err error) error {
	if err == nil && !ok {
		return c.ErrNoRow
	}
	return err
}
