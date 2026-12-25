package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// A person searched by name (board 159, ADR 0065 §7): a file is the
// person's when one of the tags is confirmed on it, or suggested with the
// match by face among the producers: the rows Review reads.

// personOn tests a file for one of the tags (?) confirmed (state ?), or
// suggested (state ?) with a producer (?) among its producers.
const personOn = `EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id IN (?)
	AND (a.state = ? OR (a.state = ? AND EXISTS (SELECT 1 FROM json_each(a.producers) AS pr WHERE pr.value = ?))))`

// faceUnsure tests a file for a review item of a kind (?) with one of the
// keys (?) that a producer (?) supports.
const faceUnsure = `EXISTS (SELECT 1 FROM review_items AS r WHERE r.file_id = f.id AND r.kind = ? AND r.key IN (?)
	AND EXISTS (SELECT 1 FROM json_each(r.candidates) AS cd, json_each(cd.value, '$.Producers') AS pr WHERE pr.value = ?))`

// personArgs are personOn's arguments for the tags.
func personArgs(tags []c.TagID) []any {
	return []any{bun.List(conv.Plain(tags)), c.TagConfirmed, c.TagSuggested, c.ProducerFaceMatch}
}

// CountFoundByFace counts, for each of the tags, the files a query matches
// that have it only suggested, by the match by face: one read of the tags'
// rows, however many tags.
func (l *Library) CountFoundByFace(ctx context.Context, q c.Query, tags []c.TagID) (map[c.TagID]int, error) {
	out := map[c.TagID]int{}
	if len(tags) == 0 {
		return out, nil
	}
	files, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	var rows []tagCount
	err = l.db.NewSelect().TableExpr("file_tags AS a").ColumnExpr("a.tag_id, count(*) AS n").
		Where("a.tag_id IN (?)", bun.List(conv.Plain(tags))).Where("a.state = ?", c.TagSuggested).
		Where("EXISTS (SELECT 1 FROM json_each(a.producers) AS pr WHERE pr.value = ?)", c.ProducerFaceMatch).
		Where("a.file_id IN (?)", files).Group("a.tag_id").Scan(ctx, &rows)
	for _, r := range rows {
		out[c.TagID(r.Tag)] = r.N
	}
	return out, err
}

// byPeople: the people a file must be, those it must not be, and the Not
// sure items by face it must have.
func byPeople(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	for _, set := range q.People {
		sel = sel.Where(personOn, personArgs(set)...)
	}
	if len(q.NoPeople) > 0 {
		sel = sel.Where("NOT "+personOn, personArgs(q.NoPeople)...)
	}
	if len(q.FaceUnsure) > 0 {
		keys := conv.Map(q.FaceUnsure, func(t c.TagID) string { return c.ReviewKey([]c.TagID{t}) })
		sel = sel.Where(faceUnsure, c.ReviewUnsure, bun.List(keys), c.ProducerFaceMatch)
	}
	return sel
}

// personConfirmed and personScore order by the first person searched: the
// files with one of its tags (?) confirmed (state ?), then by the
// confidence of its suggestion (tags ?, state ?), the surest first.
const (
	personConfirmed = `EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id IN (?) AND a.state = ?)`
	personScore     = `COALESCE((SELECT MAX(a.confidence) FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id IN (?) AND a.state = ?), 0)`
)

// byPerson sorts by how the first person searched was found (board 159):
// tagged first, then found by face by its score; Ascending turns it round.
func byPerson(sel *bun.SelectQuery, q c.Query, ascending bool) *bun.SelectQuery {
	if len(q.People) == 0 {
		return sel
	}
	tags := bun.List(conv.Plain(q.People[0]))
	return sel.OrderExpr(personConfirmed+direction(ascending), tags, c.TagConfirmed).
		OrderExpr(personScore+direction(ascending), tags, c.TagSuggested)
}
