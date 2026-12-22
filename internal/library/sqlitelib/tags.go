package sqlitelib

import (
	"context"
	"database/sql"
	"errors"

	"reflib/internal/sqlitedb"
	"reflib/internal/tags/tagkey"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Tags lists the tags of one type sorted by name; an empty type lists all.
func (l *Library) Tags(ctx context.Context, t c.TagType) ([]c.Tag, error) {
	var rows []tagRow
	q := l.db.NewSelect().Model(&rows).Order("name", "id")
	if t != "" {
		q = q.Where("type = ?", string(t))
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	tags := conv.Map(rows, tagRow.tag)
	return tags, withSeries(ctx, l.db, tags)
}

// TagsByID reads the tags of the IDs, without their series.
func (l *Library) TagsByID(ctx context.Context, ids []c.TagID) (map[c.TagID]c.Tag, error) {
	out := map[c.TagID]c.Tag{}
	err := eachChunk(ids, func(part []int64) error {
		var rows []tagRow
		if err := l.db.NewSelect().Model(&rows).Where("id IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			out[c.TagID(r.ID)] = r.tag()
		}
		return nil
	})
	return out, err
}

// TagNamed finds the tag of a type by its name's key, as PutTag does.
func (l *Library) TagNamed(ctx context.Context, t c.TagType, name string) (c.TagID, error) {
	id, err := tagNamed(ctx, l.db, string(t), tagkey.Fold(name))
	return c.TagID(id), found(err)
}

// tagNamed is the tag of a type with a name key; the name of a tag that
// comes with the app is that tag whatever the type. sql.ErrNoRows for none.
// Two reads, each by its index: as one with OR it read every tag.
func tagNamed(ctx context.Context, db bun.IDB, t, key string) (int64, error) {
	var id int64
	err := builtinNamed(db, key).Scan(ctx, &id)
	if errors.Is(err, sql.ErrNoRows) {
		err = typedNamed(db, t, key).Scan(ctx, &id)
	}
	return id, err
}

// builtinNamed selects the tag that comes with the app with a name key.
func builtinNamed(db bun.IDB, key string) *bun.SelectQuery {
	return db.NewSelect().Model((*tagRow)(nil)).Column("id").Where("builtin <> ''").Where("name_key = ?", key).Limit(1)
}

// typedNamed selects the tag of a type with a name key.
func typedNamed(db bun.IDB, t, key string) *bun.SelectQuery {
	return db.NewSelect().Model((*tagRow)(nil)).Column("id").Where("type = ?", t).Where("name_key = ?", key)
}

// PutTag creates a tag, or updates the one with the given ID. Creating a tag
// whose type and name already exist returns the existing ID.
func (l *Library) PutTag(ctx context.Context, step c.StepID, t c.Tag) (c.TagID, error) {
	row := newTagRow(t)
	if row.ID != 0 {
		return t.ID, l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error { return changeTag(ctx, tx, row) })
	}
	err := l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		id, err := tagNamed(ctx, tx, row.Type, row.NameKey)
		if !errors.Is(err, sql.ErrNoRows) {
			row.ID = id
			return err // found, or failed
		}
		_, err = tx.NewInsert().Model(&row).Exec(ctx)
		return err
	})
	return c.TagID(row.ID), err
}

// changeTag writes the type and name of a tag, unless another tag of that
// type, or one that comes with the app, has the name; the series rows its
// new type cannot have go.
func changeTag(ctx context.Context, tx bun.Tx, row tagRow) error {
	if err := notBuiltin(ctx, tx, c.TagID(row.ID)); err != nil {
		return err
	}
	switch id, err := tagNamed(ctx, tx, row.Type, row.NameKey); {
	case errors.Is(err, sql.ErrNoRows): // the name is free
	case err != nil:
		return err
	case id != row.ID:
		return c.ErrTagTaken
	}
	if err := changed(tx.NewUpdate().Model(&row).Column("type", "name", "name_key").WherePK().Exec(ctx)); err != nil {
		return err
	}
	if err := dropUnfitByFace(ctx, tx, row); err != nil {
		return err
	}
	return dropUnfitSeries(ctx, tx, row)
}

// PutAlias stores an alias with its origin and site; one another tag has
// is refused, not moved (ADR 0049 §3).
func (l *Library) PutAlias(ctx context.Context, step c.StepID, a c.Alias) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(a.Tag)); err != nil {
			return err
		}
		owner, err := aliasOwner(ctx, tx, a.Text)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			row := newAliasRow(a)
			_, err = tx.NewInsert().Model(&row).Exec(ctx)
			return err
		case err != nil:
			return err
		case owner != int64(a.Tag):
			return &c.AliasTakenError{Tag: c.TagID(owner)}
		}
		return nil
	})
}

// aliasOwner is the tag that has the text as another name, or as its own
// when it comes with the app; sql.ErrNoRows for none.
func aliasOwner(ctx context.Context, tx bun.Tx, text string) (int64, error) {
	var owner int64
	err := builtinNamed(tx, text).Scan(ctx, &owner)
	if !errors.Is(err, sql.ErrNoRows) {
		return owner, err
	}
	err = tx.NewSelect().Model((*aliasRow)(nil)).Column("tag_id").Where("text = ?", text).Scan(ctx, &owner)
	return owner, err
}

// Assignments returns a file's tags in every state, ordered by tag ID.
func (l *Library) Assignments(ctx context.Context, file c.FileID) ([]c.TagAssignment, error) {
	return rowsOfFile(ctx, l.db, file, "tag_id", assignmentRow.assignment)
}

// suggest writes the suggested tags of a file. A tag the owner has confirmed
// or rejected is already there and is never changed: the insert skips it.
func (l *Library) suggest(ctx context.Context, tx bun.Tx, file c.FileID, proposed []c.TagAssignment) error {
	if len(proposed) == 0 {
		return nil
	}
	now := l.clock()
	rows := conv.Map(proposed, func(a c.TagAssignment) assignmentRow {
		a.File, a.State = file, c.TagSuggested
		if a.UpdatedAt.IsZero() {
			a.UpdatedAt = now
		}
		return newAssignmentRow(a)
	})
	_, err := tx.NewInsert().Model(&rows).On("CONFLICT (file_id, tag_id) DO NOTHING").Exec(ctx)
	return err
}

// SetState is the owner confirming, rejecting or adding a tag by hand. A tag
// that was only suggested keeps its confidence and producers, a confirmed
// one with ProducerManual beside them (c.Answered); a new one is the owner's
// own.
func (l *Library) SetState(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) (err error) {
	areas := c.AreaTags | c.AreaSuggestions
	defer l.changes.ToldAs(&areas, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(tag)); err != nil {
			return err
		}
		marks, err := nsfwArea(ctx, tx, int64(tag))
		if err != nil {
			return err
		}
		areas |= marks
		known, err := storedFiles(ctx, tx, files)
		if err != nil || len(known) == 0 {
			return err
		}
		producers, err := handProducers(ctx, tx, known, tag, s)
		if err != nil {
			return err
		}
		now := l.clock()
		rows := conv.Map(known, func(id int64) assignmentRow {
			return newAssignmentRow(c.TagAssignment{
				File: c.FileID(id), Tag: tag, State: s, Confidence: 1,
				Producers: producers[id], UpdatedAt: now,
			})
		})
		_, err = tx.NewInsert().Model(&rows).
			On("CONFLICT (file_id, tag_id) DO UPDATE").
			Set("state = EXCLUDED.state").
			Set("producers = EXCLUDED.producers").
			Set("updated_at = EXCLUDED.updated_at").
			Exec(ctx)
		if err != nil || s != c.TagConfirmed {
			return err
		}
		return dropRuledMedia(ctx, tx, known, tag)
	})
}

// ReviewItems returns open items of one kind, oldest first; an empty kind
// returns every kind.
func (l *Library) ReviewItems(ctx context.Context, kind c.ReviewKind, limit int) ([]c.ReviewItem, error) {
	var rows []reviewRow
	q := l.db.NewSelect().Model(&rows).Order("id")
	if kind != "" {
		q = q.Where("kind = ?", string(kind))
	}
	if err := q.Apply(sqlitedb.Limit(limit)).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, reviewRow.item), nil
}

func (l *Library) ResolveReview(ctx context.Context, id c.ReviewID) (err error) {
	defer l.changes.Told(c.AreaReview, &err)
	return changed(l.db.NewDelete().Model((*reviewRow)(nil)).Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) PutRecheck(ctx context.Context, items []c.ReviewItem) (err error) {
	defer l.changes.Told(c.AreaReview, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for _, item := range items {
			if err := putRecheck(ctx, tx, item); err != nil {
				return err
			}
		}
		return nil
	})
}

// putRecheck writes one Check again item in place of the one of its file
// and key; an unknown file is left out.
func putRecheck(ctx context.Context, tx bun.Tx, item c.ReviewItem) error {
	var known int
	if err := tx.NewSelect().Model((*fileRow)(nil)).ColumnExpr("COUNT(*)").
		Where("id = ?", int64(item.File)).Scan(ctx, &known); err != nil || known == 0 {
		return err
	}
	if _, err := tx.NewDelete().Model((*reviewRow)(nil)).Where("file_id = ?", int64(item.File)).
		Where("kind = ?", c.ReviewRecheck).Where("key = ?", item.Key).Exec(ctx); err != nil {
		return err
	}
	item.Kind = c.ReviewRecheck
	row := newReviewRow(item.File, item)
	_, err := tx.NewInsert().Model(&row).Exec(ctx)
	return err
}

func (l *Library) ResolveRecheck(ctx context.Context, files []c.FileID, tag c.TagID) error {
	if len(files) == 0 {
		return nil
	}
	return eachChunk(files, func(part []int64) error {
		_, err := l.db.NewDelete().Model((*reviewRow)(nil)).Where("kind = ?", c.ReviewRecheck).
			Where("key = ?", c.ReviewKey([]c.TagID{tag})).Where("file_id IN (?)", bun.List(part)).Exec(ctx)
		l.changes.Told(c.AreaReview, &err) // each part is told when it is written
		return err
	})
}

// TakeOff is the owner taking a tag off files by hand (ADR 0034). A row only
// the owner supported goes; any other is rejected, so it is not suggested
// again. A file without the tag is left as it is.
func (l *Library) TakeOff(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID) (err error) {
	areas := c.AreaTags | c.AreaSuggestions
	defer l.changes.ToldAs(&areas, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(tag)); err != nil {
			return err
		}
		marks, err := nsfwArea(ctx, tx, int64(tag))
		if err != nil {
			return err
		}
		areas |= marks
		if len(files) == 0 {
			return nil
		}
		var rows []assignmentRow
		if err := tx.NewSelect().Model(&rows).Where("tag_id = ?", int64(tag)).
			Where("file_id IN (?)", bun.List(conv.Plain(files))).Scan(ctx); err != nil {
			return err
		}
		var drop, reject []int64
		for _, r := range rows {
			if c.OnlyTheOwner(fromJSON[[]string](r.Producers)) {
				drop = append(drop, r.FileID)
			} else {
				reject = append(reject, r.FileID)
			}
		}
		if err := dropAssignments(ctx, tx, tag, drop); err != nil {
			return err
		}
		return l.rejectAssignments(ctx, tx, tag, reject)
	})
}

func dropAssignments(ctx context.Context, tx bun.Tx, tag c.TagID, files []int64) error {
	if len(files) == 0 {
		return nil
	}
	_, err := tx.NewDelete().Model((*assignmentRow)(nil)).Where("tag_id = ?", int64(tag)).
		Where("file_id IN (?)", bun.List(files)).Exec(ctx)
	return err
}

func (l *Library) rejectAssignments(ctx context.Context, tx bun.Tx, tag c.TagID, files []int64) error {
	if len(files) == 0 {
		return nil
	}
	_, err := tx.NewUpdate().Model((*assignmentRow)(nil)).
		Set("state = ?", c.TagRejected).Set("updated_at = ?", nanos(l.clock())).
		Where("tag_id = ?", int64(tag)).Where("file_id IN (?)", bun.List(files)).Exec(ctx)
	return err
}

// tagCount is one line of a count of tags.
type tagCount struct {
	Tag int64 `bun:"tag_id"`
	N   int   `bun:"n"`
}

// countConfirmed counts the confirmed tags of the files the condition picks.
func (l *Library) countConfirmed(ctx context.Context, files string, arg any) (map[c.TagID]int, error) {
	var rows []tagCount
	if err := l.db.NewSelect().TableExpr("file_tags AS a").ColumnExpr("a.tag_id, count(*) AS n").
		Where("a.state = ?", c.TagConfirmed).Where(files, arg).Group("a.tag_id").Scan(ctx, &rows); err != nil {
		return nil, err
	}
	out := make(map[c.TagID]int, len(rows))
	for _, r := range rows {
		out[c.TagID(r.Tag)] = r.N
	}
	return out, nil
}

// CountTags says, for each tag, how many of the files carry it confirmed.
func (l *Library) CountTags(ctx context.Context, files []c.FileID) (map[c.TagID]int, error) {
	if len(files) == 0 {
		return map[c.TagID]int{}, nil
	}
	return l.countConfirmed(ctx, "a.file_id IN (?)", bun.List(conv.Plain(files)))
}

// CountTagsIn counts the confirmed tags over the files a query matches.
func (l *Library) CountTagsIn(ctx context.Context, q c.Query) (map[c.TagID]int, error) {
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	if !broad(q) {
		return l.countConfirmed(ctx, "a.file_id IN (?)", sel)
	}
	var rows []tagCount
	if err := l.db.NewRaw(confirmedLeftOut, c.TagConfirmed, c.TagConfirmed, sel).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	out := make(map[c.TagID]int, len(rows))
	for _, r := range rows {
		out[c.TagID(r.Tag)] = r.N
	}
	return out, nil
}

// broad says whether a query keeps all files, or all of the library's, but
// for their state: none deleted, missing, hidden or, left out, NSFW. Its counts are read as
// those of every file less those of the few files it leaves out (leftOut),
// from the index of the tags alone; read file by file they are 0.2 to 0.6 s
// at 150,000 files. Either way gives the same counts for any query.
func broad(q c.Query) bool {
	return len(q.Dirs) == 0 && q.Collection == 0 && !q.Missing && !q.Unprobed && q.Nsfw != c.NsfwOnly && len(q.Kinds) == 0 && len(q.Exts) == 0 && len(q.Only) == 0 &&
		len(q.Words) == 0 && q.Site == "" && q.Batch == 0 && !q.NeedsReview && len(q.Sequences) == 0 && !q.FoldSequences &&
		len(q.AllTags)+len(q.AnyTags)+len(q.NoTags)+len(q.TagSets)+len(q.SuggestedTags)+len(q.Media)+len(q.NoMedia)+len(q.MediaKinds)+len(q.NoMediaKinds)+
			len(q.People)+len(q.NoPeople)+len(q.FaceUnsure) == 0
}

// leftOut is the files the query (?) does not match.
const leftOut = `SELECT x.id FROM files AS x EXCEPT ?`

// confirmedLeftOut counts, per tag, the files that have it confirmed, less
// those of them the query (?) leaves out; one statement, so both counts
// see the same library.
const confirmedLeftOut = `SELECT u.tag_id, SUM(u.n) AS n FROM (
	SELECT a.tag_id, count(*) AS n FROM file_tags AS a WHERE a.state = ? GROUP BY a.tag_id
	UNION ALL
	SELECT a.tag_id, -count(*) FROM file_tags AS a WHERE a.state = ? AND a.file_id IN (` + leftOut + `) GROUP BY a.tag_id
) AS u GROUP BY u.tag_id HAVING SUM(u.n) > 0`

// tagUseCount is one line of a count of tags confirmed and suggested.
type tagUseCount struct {
	Tag       int64 `bun:"tag_id"`
	Confirmed int   `bun:"confirmed"`
	Suggested int   `bun:"suggested"`
}

// unsureTag is the tag of a Not sure item, read from its key (",12,").
const unsureTag = `CAST(substr(r.key, 2, length(r.key) - 2) AS INTEGER)`

// tagUses counts, per tag, the files of the set (?) that have it confirmed,
// and those that have it suggested or as a Not sure item; a Not sure item
// of a tag the file has a row of, rejected or not, does not count again.
const tagUses = `SELECT u.tag_id, SUM(u.state = ?) AS confirmed, SUM(u.state <> ?) AS suggested FROM (
	SELECT a.tag_id, a.state FROM file_tags AS a WHERE a.state IN (?) AND a.file_id IN (?)
	UNION ALL
	SELECT ` + unsureTag + ` AS tag_id, ? AS state FROM review_items AS r
	WHERE r.kind = ? AND r.file_id IN (?)
	AND NOT EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = r.file_id AND a.tag_id = ` + unsureTag + `)
) AS u GROUP BY u.tag_id`

// tagUsesLeftOut is tagUses for a broad query: the uses of every file,
// less those of the files the query (?) leaves out.
const tagUsesLeftOut = `WITH lout (id) AS MATERIALIZED (` + leftOut + `)
SELECT u.tag_id, SUM(u.confirmed) AS confirmed, SUM(u.suggested) AS suggested FROM (
	SELECT a.tag_id, SUM(a.state = ?) AS confirmed, SUM(a.state <> ?) AS suggested
	FROM file_tags AS a WHERE a.state IN (?) GROUP BY a.tag_id
	UNION ALL
	SELECT a.tag_id, -SUM(a.state = ?), -SUM(a.state <> ?)
	FROM file_tags AS a WHERE a.state IN (?) AND a.file_id IN lout GROUP BY a.tag_id
	UNION ALL
	SELECT ` + unsureTag + `, 0, COUNT(*) FROM review_items AS r
	WHERE r.kind = ? AND r.file_id NOT IN lout
	AND NOT EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = r.file_id AND a.tag_id = ` + unsureTag + `)
	GROUP BY 1
) AS u GROUP BY u.tag_id HAVING SUM(u.confirmed) > 0 OR SUM(u.suggested) > 0`

// CountTagUsesIn counts, per tag, the files a query matches that have it
// confirmed, and those that have it only suggested or Not sure (board 53).
func (l *Library) CountTagUsesIn(ctx context.Context, q c.Query) (map[c.TagID]c.TagUse, error) {
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	states := bun.List([]c.TagState{c.TagConfirmed, c.TagSuggested})
	raw := l.db.NewRaw(tagUses, c.TagConfirmed, c.TagConfirmed, states, sel, c.TagSuggested, c.ReviewUnsure, sel)
	if broad(q) {
		raw = l.db.NewRaw(tagUsesLeftOut, sel, c.TagConfirmed, c.TagConfirmed, states,
			c.TagConfirmed, c.TagConfirmed, states, c.ReviewUnsure)
	}
	var rows []tagUseCount
	if err := raw.Scan(ctx, &rows); err != nil {
		return nil, err
	}
	out := make(map[c.TagID]c.TagUse, len(rows))
	for _, r := range rows {
		out[c.TagID(r.Tag)] = c.TagUse{Confirmed: r.Confirmed, Suggested: r.Suggested}
	}
	return out, nil
}

// typeCount is a count per tag type.
type typeCount struct {
	Type string `bun:"type"`
	N    int    `bun:"n"`
}

// CountAnswered counts, per tag type, the files not deleted with a tag of
// it confirmed or rejected.
func (l *Library) CountAnswered(ctx context.Context) (map[c.TagType]int, error) {
	var rows []typeCount
	if err := l.db.NewSelect().TableExpr("file_tags AS a").
		Join("JOIN tags AS t ON t.id = a.tag_id").Join("JOIN files AS f ON f.id = a.file_id").
		ColumnExpr("t.type, count(DISTINCT a.file_id) AS n").
		Where("a.state IN (?)", bun.List([]c.TagState{c.TagConfirmed, c.TagRejected})).
		Where("f.deleted_at = 0").Group("t.type").Scan(ctx, &rows); err != nil {
		return nil, err
	}
	out := make(map[c.TagType]int, len(rows))
	for _, r := range rows {
		out[c.TagType(r.Type)] = r.N
	}
	return out, nil
}

// FilesAnswered lists, by ID, the files not deleted with a tag of type t
// confirmed or rejected.
func (l *Library) FilesAnswered(ctx context.Context, t c.TagType) ([]c.FileID, error) {
	var ids []int64
	if err := l.db.NewSelect().TableExpr("file_tags AS a").
		Join("JOIN tags AS t ON t.id = a.tag_id").Join("JOIN files AS f ON f.id = a.file_id").
		ColumnExpr("DISTINCT a.file_id").
		Where("a.state IN (?)", bun.List([]c.TagState{c.TagConfirmed, c.TagRejected})).
		Where("t.type = ?", string(t)).Where("f.deleted_at = 0").
		OrderExpr("a.file_id").Scan(ctx, &ids); err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](ids), nil
}

// AnsweredBy lists the tags confirmed or rejected on files not deleted
// whose producers include the producer, by file and then tag.
func (l *Library) AnsweredBy(ctx context.Context, producer string) ([]c.TagAssignment, error) {
	var rows []assignmentRow
	if err := l.db.NewSelect().Model(&rows).
		Join("JOIN files AS f ON f.id = a.file_id").
		Where("a.state IN (?)", bun.List([]c.TagState{c.TagConfirmed, c.TagRejected})).
		Where("f.deleted_at = 0").Where(notRuleMade).
		Where("EXISTS (SELECT 1 FROM json_each(a.producers) WHERE json_each.value = ?)", producer).
		OrderExpr("a.file_id, a.tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, assignmentRow.assignment), nil
}

// Aliases lists every alias, by text.
func (l *Library) Aliases(ctx context.Context) ([]c.Alias, error) {
	var rows []aliasRow
	if err := l.db.NewSelect().Model(&rows).Order("text").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, aliasRow.alias), nil
}

// SetTagDescription stores what an image with the tag shows.
func (l *Library) SetTagDescription(ctx context.Context, step c.StepID, tag c.TagID, text string) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return setColumn[tagRow](ctx, tx, "description", text, int64(tag))
	})
}

// SetTagMedia stores which files the tag is for.
func (l *Library) SetTagMedia(ctx context.Context, step c.StepID, tag c.TagID, media c.TagMedia) error {
	if !media.Valid() {
		return c.ErrBadTagMedia
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return setColumn[tagRow](ctx, tx, "media", string(media), int64(tag))
	})
}

// TagsOf lists the confirmed tags of each file, by tag ID.
func (l *Library) TagsOf(ctx context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error) {
	return l.tagsIn(ctx, files, c.TagConfirmed)
}

// SuggestedTagsOf lists the suggested tags of each file, by tag ID.
func (l *Library) SuggestedTagsOf(ctx context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error) {
	return l.tagsIn(ctx, files, c.TagSuggested)
}

// tagsIn lists the tags of each file in one state, by tag ID.
func (l *Library) tagsIn(ctx context.Context, files []c.FileID, state c.TagState) (map[c.FileID][]c.TagID, error) {
	out := map[c.FileID][]c.TagID{}
	if len(files) == 0 {
		return out, nil
	}
	var rows []assignmentRow
	if err := l.db.NewSelect().Model(&rows).Column("file_id", "tag_id").
		Where("state = ?", state).Where("file_id IN (?)", bun.List(conv.Plain(files))).
		Order("file_id", "tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[c.FileID(r.FileID)] = append(out[c.FileID(r.FileID)], c.TagID(r.TagID))
	}
	return out, nil
}

// handProducers is the producers each file's row of tag has after the
// owner's answer by hand: the stored ones as c.Answered leaves them, or
// the owner's own for a new row.
func handProducers(ctx context.Context, tx bun.Tx, files []int64, tag c.TagID, s c.TagState) (map[int64][]string, error) {
	out := make(map[int64][]string, len(files))
	for _, f := range files {
		out[f] = []string{c.ProducerManual}
	}
	var stored []assignmentRow
	err := eachChunk(files, func(part []int64) error {
		var rows []assignmentRow
		err := tx.NewSelect().Model(&rows).Where("a.file_id IN (?)", bun.List(part)).Where("a.tag_id = ?", int64(tag)).Scan(ctx)
		stored = append(stored, rows...)
		return err
	})
	for _, r := range stored {
		out[r.FileID] = c.Answered(r.assignment().Producers, s)
	}
	return out, err
}
