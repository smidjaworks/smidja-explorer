package sqlitelib

import (
	"context"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The medium filter (board 58): a file's medium is its medium tag
// confirmed or, while it has none confirmed, suggested or Not sure, as
// "Tags in this view" counts a tag (board 53). A tag of another kind is no
// file's medium.

// mediumNotConfirmed tests that the file (?) has no tag of the medium kind
// (?) confirmed (?).
const mediumNotConfirmed = `NOT EXISTS (SELECT 1 FROM file_tags AS b JOIN tags AS t ON t.id = b.tag_id
	WHERE b.file_id = ? AND b.state = ? AND t.type = ?)`

// mediumOf tests a file for one of the tags (?) of the medium kind (?) as
// its medium: confirmed (?), or suggested (?) while it has none confirmed.
const mediumOf = `EXISTS (SELECT 1 FROM file_tags AS a JOIN tags AS m ON m.id = a.tag_id
	WHERE a.file_id = f.id AND a.tag_id IN (?) AND m.type = ?
	AND (a.state = ? OR (a.state = ? AND ` + mediumNotConfirmed + `)))`

// unsureMedium is the part of a Not sure item (kind ?) of one of the
// tags (keys ?) of the medium kind (?) on a file (file_id below) that has
// no row of the tag and no medium confirmed (file ?, state ?, kind ?).
const unsureMedium = `FROM review_items AS r JOIN tags AS m ON m.id = ` + unsureTag + `
	WHERE r.kind = ? AND r.key IN (?) AND m.type = ?
	AND NOT EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = r.file_id AND a.tag_id = m.id)
	AND ` + mediumNotConfirmed

// unsureMediumOf tests the file f for a Not sure medium among the tags.
const unsureMediumOf = `EXISTS (SELECT 1 ` + unsureMedium + ` AND r.file_id = f.id)`

// asMedium tests the file f for one of the tags as its medium: confirmed,
// suggested or Not sure.
// Never for a file whose kind (?) is its medium.
const asMedium = `(f.kind NOT IN (?) AND (` + mediumOf + ` OR ` + unsureMediumOf + `))`

// mediumArgs are the arguments of asMedium for these tags, the file being f.
func mediumArgs(tags []c.TagID) []any {
	return append([]any{
		bun.List(c.OwnMediumKinds), bun.List(conv.Plain(tags)), string(c.TagMedium), c.TagConfirmed, c.TagSuggested,
		bun.Ident("f.id"), c.TagConfirmed, string(c.TagMedium),
	}, unsureArgs(tags, bun.Ident("r.file_id"))...)
}

// unsureArgs are the arguments of unsureMedium for these tags.
func unsureArgs(tags []c.TagID, file any) []any {
	keys := conv.Map(tags, func(t c.TagID) string { return c.ReviewKey([]c.TagID{t}) })
	return []any{c.ReviewUnsure, bun.List(keys), string(c.TagMedium), file, c.TagConfirmed, string(c.TagMedium)}
}

// byMedia: the media the file must have one of, and those it must have none of.
func byMedia(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if len(q.Media)+len(q.MediaKinds) > 0 {
		sel = sel.WhereGroup(" AND ", func(either *bun.SelectQuery) *bun.SelectQuery {
			if len(q.Media) > 0 {
				either = either.WhereOr(asMedium, mediumArgs(q.Media)...)
			}
			if len(q.MediaKinds) > 0 {
				either = either.WhereOr("f.kind IN (?)", bun.List(q.MediaKinds))
			}
			return either
		})
	}
	if len(q.NoMediaKinds) > 0 {
		sel = sel.Where("f.kind NOT IN (?)", bun.List(q.NoMediaKinds))
	}
	if len(q.NoMedia) > 0 {
		sel = sel.Where("NOT "+asMedium, mediumArgs(q.NoMedia)...)
	}
	return sel
}

// mediaOfFiles lists the media (file, tag) of the tags (?) of the medium
// kind (?) on the files a query (?) matches, then their Not sure media
// among the files the query (?) matches.
const mediaOfFiles = `SELECT a.file_id, a.tag_id FROM file_tags AS a JOIN tags AS m ON m.id = a.tag_id
	WHERE a.tag_id IN (?) AND m.type = ? AND a.file_id IN (?)
	AND (a.state = ? OR (a.state = ? AND ` + mediumNotConfirmed + `))
	UNION ALL
	SELECT r.file_id, m.id AS tag_id ` + unsureMedium + ` AND r.file_id IN (?)`

// fileMedium is one medium of a file.
type fileMedium struct {
	File int64 `bun:"file_id"`
	Tag  int64 `bun:"tag_id"`
}

// CountMediaIn counts, for each set of medium tags, the files a query
// matches whose medium is one of them.
func (l *Library) CountMediaIn(ctx context.Context, q c.Query, sets [][]c.TagID) ([]int, error) {
	out := make([]int, len(sets))
	var all []c.TagID
	for _, set := range sets {
		all = append(all, set...)
	}
	if len(all) == 0 {
		return out, nil
	}
	q.NoMediaKinds = append(slices.Clone(q.NoMediaKinds), c.OwnMediumKinds...)
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	args := append([]any{
		bun.List(conv.Plain(all)), string(c.TagMedium), sel, c.TagConfirmed, c.TagSuggested,
		bun.Ident("a.file_id"), c.TagConfirmed, string(c.TagMedium),
	}, unsureArgs(all, bun.Ident("r.file_id"))...)
	var rows []fileMedium
	if err := l.db.NewRaw(mediaOfFiles, append(args, sel)...).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	return countSets(rows, sets, out), nil
}

// countSets counts, into out, the files with a medium in each set: once
// each, however many of its tags a file has.
func countSets(rows []fileMedium, sets [][]c.TagID, out []int) []int {
	for i, set := range sets {
		in := map[int64]bool{}
		for _, t := range set {
			in[int64(t)] = true
		}
		files := map[int64]bool{}
		for _, r := range rows {
			if in[r.Tag] {
				files[r.File] = true
			}
		}
		out[i] = len(files)
	}
	return out
}
