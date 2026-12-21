package sqlitelib

import (
	"context"
	"strings"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/search"
	"reflib/internal/sqlitedb"
)

// The descriptions' list (board 96): the library pictures by where their
// descriptions stand, read from the evidence of the captioner and the
// owner's own descriptions, and the jobs of the description model in use.

// The parts of the list's statements. Each takes the description model in
// use as its one parameter where it has one.
//
// A file's own evidence is read through its key (file_id first): the unary
// + keeps producer and kind from an index, else SQLite took
// evidence_described (kind, producer, created_at) for MAX(created_at) and
// an EXISTS, and read every description of the library for each file.
const (
	// describedRows are the files with any description: what the lists of
	// the described and of the earlier ones start from.
	describedRows = `f.id IN (SELECT file_id FROM evidence WHERE (kind = 'caption' AND producer = 'captioner')
		OR (kind = 'owner_caption' AND producer = 'manual'))`
	hasOwn = `EXISTS (SELECT 1 FROM evidence AS o WHERE o.file_id = f.id AND +o.producer = 'manual' AND +o.kind = 'owner_caption')`
	hasNow = `EXISTS (SELECT 1 FROM evidence AS n WHERE n.file_id = f.id AND +n.producer = 'captioner' AND +n.kind = 'caption' AND +n.model = ?)`
	hasAny = `EXISTS (SELECT 1 FROM evidence AS a WHERE a.file_id = f.id AND +a.producer = 'captioner' AND +a.kind = 'caption')`
	hasBy  = `EXISTS (SELECT 1 FROM evidence AS b WHERE b.file_id = f.id AND +b.producer = 'captioner' AND +b.kind = 'caption' AND +b.model = ?)`
	// failedRows are the files whose job of the model in use failed.
	failedRows = `f.id IN (SELECT file_id FROM jobs WHERE kind = 'describe' AND producer = 'captioner' AND model = ? AND state = 'failed')`
	hasFailed  = `EXISTS (SELECT 1 FROM jobs AS j WHERE j.file_id = f.id AND j.kind = 'describe' AND j.producer = 'captioner' AND j.model = ? AND j.state = 'failed')`
	// madeAt is when the description shown was made: the owner's, else
	// the model in use's, else the newest; 0 for none.
	madeAt = `COALESCE(
		(SELECT MAX(m.created_at) FROM evidence AS m WHERE m.file_id = f.id AND +m.producer = 'manual' AND +m.kind = 'owner_caption'),
		(SELECT MAX(m.created_at) FROM evidence AS m WHERE m.file_id = f.id AND +m.producer = 'captioner' AND +m.kind = 'caption' AND +m.model = ?),
		(SELECT MAX(m.created_at) FROM evidence AS m WHERE m.file_id = f.id AND +m.producer = 'captioner' AND +m.kind = 'caption'),
		0)`
	// captionRank joins each file's bm25 over the caption column alone.
	captionRank = `LEFT JOIN (SELECT rowid AS rid, bm25(search, 0, 0, 0, 0, 0, 0, 1) AS score FROM search WHERE search MATCH ?) AS cr ON cr.rid = f.id`
	inCaptions  = `f.id IN (SELECT rowid FROM search WHERE search MATCH ?)`
)

func (l *Library) Descriptions(ctx context.Context, s c.DescriptionScan) (c.DescriptionPage, error) {
	out := c.DescriptionPage{Files: []c.FileID{}}
	if s.Only != nil && len(s.Only) == 0 {
		return out, nil
	}
	q := l.describedQuery(s)
	if q == nil {
		return out, nil
	}
	total, err := q.Count(ctx)
	if err != nil || total == 0 {
		return out, err
	}
	out.Total = int(total)
	var ids []int64
	err = describedOrder(q, s).Column("f.id").Offset(int64(max(s.Offset, 0))).Apply(sqlitedb.Limit(s.Limit)).Scan(ctx, &ids)
	out.Files = conv.Typed[c.FileID](ids)
	return out, err
}

// describedQuery is the files of the scan, unordered; nil when no file can
// match: words with nothing to search.
func (l *Library) describedQuery(s c.DescriptionScan) *bun.SelectQuery {
	q := takesNsfw(l.db.NewSelect().Model((*fileRow)(nil)).Where(countedFile), s.Nsfw)
	q = byState(q, s)
	if s.By == c.ByOwner {
		q = q.Where(hasOwn)
	} else if s.By != "" {
		q = q.Where(hasBy, s.By)
	}
	if !s.Since.IsZero() && (s.State == c.DescribedNow || s.State == c.DescribedEarlier) {
		q = q.Where(madeAt+" >= ?", s.Model, nanos(s.Since))
	}
	if s.Dir != 0 {
		q = q.Where("f.dir_id IN "+inSubtree, bun.List([]int64{int64(s.Dir)}), true)
	}
	if s.Only != nil {
		q = q.Where("f.id IN (?)", bun.List(conv.Plain(s.Only)))
	}
	return byCaption(q, s.Words)
}

// byState keeps the files in the scan's state.
func byState(q *bun.SelectQuery, s c.DescriptionScan) *bun.SelectQuery {
	switch s.State {
	case c.DescribedNow:
		return q.Where(describedRows).Where("("+hasOwn+" OR "+hasNow+")", s.Model)
	case c.DescribedEarlier:
		return q.Where(describedRows).Where(hasAny).Where("NOT "+hasOwn).Where("NOT "+hasNow, s.Model)
	case c.DescribedFailed:
		return q.Where(failedRows, s.Model).Where("NOT "+hasOwn).Where("NOT "+hasNow, s.Model)
	default:
		return decodedImages(q, s.Exts).Where("NOT "+hasAny).Where("NOT "+hasOwn).Where("NOT "+hasFailed, s.Model)
	}
}

// decodedImages keeps the images of the extensions the worker decodes;
// none without extensions.
func decodedImages(q *bun.SelectQuery, exts []string) *bun.SelectQuery {
	if len(exts) == 0 {
		return q.Where("0")
	}
	return q.Where("f.kind = ?", c.KindImage).Where("f.ext IN (?)", bun.List(exts))
}

// byCaption keeps the files whose caption column has every word not
// negated and none of the negated ones; nil when the words name nothing
// the index can search.
func byCaption(q *bun.SelectQuery, words []c.SearchWord) *bun.SelectQuery {
	if len(words) == 0 {
		return q
	}
	has, hasNot := captionMatch(words)
	if has == "" && hasNot == "" {
		return nil
	}
	if has != "" {
		q = q.Where(inCaptions, has)
	}
	if hasNot != "" {
		q = q.Where("NOT "+inCaptions, hasNot)
	}
	return q
}

// captionMatch is the FTS5 expressions of the words held to the caption
// column: every word not negated, and any of the negated ones.
func captionMatch(words []c.SearchWord) (has, hasNot string) {
	var yes, no []string
	for _, w := range words {
		m := search.Match(w)
		switch {
		case m == "":
		case w.Negated:
			no = append(no, m)
		default:
			yes = append(yes, m)
		}
	}
	if len(yes) > 0 {
		has = "caption : (" + strings.Join(yes, " AND ") + ")"
	}
	if len(no) > 0 {
		hasNot = "caption : (" + strings.Join(no, " OR ") + ")"
	}
	return has, hasNot
}

// describedOrder orders the scan's files: by the words' rank, best first;
// by name; else by when the description was made, or for the failed and
// the not described by the file, newest first.
func describedOrder(q *bun.SelectQuery, s c.DescriptionScan) *bun.SelectQuery {
	has, _ := captionMatch(s.Words)
	switch {
	case s.Order == c.OrderBest && has != "":
		q = q.Join(captionRank, has).OrderExpr("cr.score")
	case s.Order == c.OrderName:
		q = q.OrderExpr("f.name COLLATE NOCASE")
	case s.State == c.DescribedNow || s.State == c.DescribedEarlier:
		q = q.OrderExpr(madeAt+" DESC", s.Model)
	}
	return q.OrderExpr("f.id DESC")
}

func (l *Library) CountDescriptions(ctx context.Context, model string, exts []string, nsfw c.NsfwChoice) (c.DescriptionCounts, error) {
	out := c.DescriptionCounts{Models: map[string]int{}}
	counts := []struct {
		to   *int
		scan c.DescriptionScan
	}{
		{&out.Described, c.DescriptionScan{State: c.DescribedNow, Model: model}},
		{&out.Earlier, c.DescriptionScan{State: c.DescribedEarlier, Model: model}},
		{&out.Failed, c.DescriptionScan{State: c.DescribedFailed, Model: model}},
		{&out.None, c.DescriptionScan{State: c.DescribedNone, Model: model, Exts: exts}},
		{&out.Edited, c.DescriptionScan{State: c.DescribedNow, Model: model, By: c.ByOwner}},
	}
	for _, n := range counts {
		n.scan.Nsfw = nsfw
		total, err := l.describedQuery(n.scan).Count(ctx)
		if err != nil {
			return out, err
		}
		*n.to = int(total)
	}
	images := takesNsfw(l.db.NewSelect().Model((*fileRow)(nil)).Where(countedFile), nsfw)
	err := decodedImages(images, exts).
		ColumnExpr("COUNT(*)").Scan(ctx, &out.Images)
	if err != nil {
		return out, err
	}
	return out, l.countByModel(ctx, nsfw, out.Models)
}

// countByModel counts the library files each captioner described.
func (l *Library) countByModel(ctx context.Context, nsfw c.NsfwChoice, into map[string]int) error {
	var rows []struct {
		Model string `bun:"model"`
		N     int    `bun:"n"`
	}
	q := l.db.NewSelect().TableExpr("evidence AS e").Join("JOIN files AS f ON f.id = e.file_id").
		ColumnExpr("e.model AS model, COUNT(DISTINCT e.file_id) AS n").
		Where("e.kind = ?", c.EvidenceCaption).Where("e.producer = ?", c.ProducerCaptioner).
		Where(countedFile)
	err := takesNsfw(q, nsfw).Group("e.model").Scan(ctx, &rows)
	for _, r := range rows {
		into[r.Model] = r.N
	}
	return err
}

func (l *Library) CancelJobs(ctx context.Context, kind c.JobKind, producer, model string, files []c.FileID) (int, error) {
	n := 0
	err := eachChunk(files, func(part []int64) error {
		res, err := l.db.NewDelete().Model((*jobRow)(nil)).
			Where("kind = ?", kind).Where("producer = ?", producer).Where("model = ?", model).
			Where("state = ?", c.JobPending).Where("file_id IN (?)", bun.List(part)).Exec(ctx)
		if err != nil {
			return err
		}
		got, err := res.RowsAffected()
		n += int(got)
		return err
	})
	return n, err
}

func (l *Library) CancelJobsBelow(ctx context.Context, kind c.JobKind, producer string, below c.Priority) (int, error) {
	res, err := l.db.NewDelete().Model((*jobRow)(nil)).
		Where("kind = ?", kind).Where("producer = ?", producer).
		Where("priority < ?", int(below)).Where("state = ?", c.JobPending).Exec(ctx)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}
