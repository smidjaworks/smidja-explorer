package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// The medium filter (board 58): a file's medium is its medium tag
// confirmed, or suggested while it has none confirmed. A tag of another
// kind is no file's medium.

// mediumNotConfirmed tests that the file (?) has no tag of the medium kind
// (?) confirmed (?).
const mediumNotConfirmed = `NOT EXISTS (SELECT 1 FROM file_tags AS b JOIN tags AS t ON t.id = b.tag_id
	WHERE b.file_id = ? AND b.state = ? AND t.type = ?)`

// mediumOf tests a file for one of the tags (?) of the medium kind (?) as
// its medium: confirmed (?), or suggested (?) while it has none confirmed.
const mediumOf = `EXISTS (SELECT 1 FROM file_tags AS a JOIN tags AS m ON m.id = a.tag_id
	WHERE a.file_id = f.id AND a.tag_id IN (?) AND m.type = ?
	AND (a.state = ? OR (a.state = ? AND ` + mediumNotConfirmed + `)))`

// mediumArgs are the arguments of mediumOf for these tags, the file being f.
func mediumArgs(tags []c.TagID) []any {
	return []any{
		bun.List(sqlitedb.IDs(tags)), string(c.TagMedium), c.TagConfirmed, c.TagSuggested,
		bun.Ident("f.id"), c.TagConfirmed, string(c.TagMedium),
	}
}

// byMedia: the media the file must have one of, and those it must have none of.
func byMedia(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if len(q.Media) > 0 {
		sel = sel.Where(mediumOf, mediumArgs(q.Media)...)
	}
	if len(q.NoMedia) > 0 {
		sel = sel.Where("NOT "+mediumOf, mediumArgs(q.NoMedia)...)
	}
	return sel
}

// mediaOfFiles lists the media (file, tag) of the tags (?) of the medium
// kind (?) on the files a query (?) matches.
const mediaOfFiles = `SELECT a.file_id, a.tag_id FROM file_tags AS a JOIN tags AS m ON m.id = a.tag_id
	WHERE a.tag_id IN (?) AND m.type = ? AND a.file_id IN (?)
	AND (a.state = ? OR (a.state = ? AND ` + mediumNotConfirmed + `))`

// fileMedium is one medium of a file.
type fileMedium struct {
	File int64 `bun:"file_id"`
	Tag  int64 `bun:"tag_id"`
}

// CountMediaIn counts, for each set of medium tags, the files a query
// matches whose medium is one of them.
func (l *Library) CountMediaIn(ctx context.Context, q c.Query, sets [][]c.TagID) ([]int, error) {
	q.Order = nil
	out := make([]int, len(sets))
	var all []c.TagID
	for _, set := range sets {
		all = append(all, set...)
	}
	if len(all) == 0 {
		return out, nil
	}
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	var rows []fileMedium
	if err := l.db.NewRaw(mediaOfFiles, bun.List(sqlitedb.IDs(all)), string(c.TagMedium), sel, c.TagConfirmed, c.TagSuggested,
		bun.Ident("a.file_id"), c.TagConfirmed, string(c.TagMedium)).Scan(ctx, &rows); err != nil {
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
