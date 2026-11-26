package sqlitelib

import (
	"context"
	"strings"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// QueryIDs returns every matching ID in order: the grid holds the whole list
// and asks for rows only as they come on screen.
//
// Text is matched as a plain substring of the file name, the note and the
// names of the file's tags. The full-text index over captions and source
// text comes with search (phase 3); so do Semantic and SimilarTo, which give
// ErrNotSupported until then.
func (l *Library) QueryIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	if err := inOrder(sel, q).Scan(ctx, &ids); err != nil {
		return nil, err
	}
	return sqlitedb.Typed[c.FileID](ids), nil
}

// datedRow is one file of QueryDated as it is read.
type datedRow struct {
	ID int64 `bun:"id"`
	At int64 `bun:"at"`
}

// QueryDated is QueryIDs with the date of the order's first key beside
// each file; zero when that key is not a date.
func (l *Library) QueryDated(ctx context.Context, q c.Query) ([]c.DatedFile, error) {
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	at := "0"
	if key := q.DateKey(); key != "" {
		at = sortColumns[key]
	}
	rows := []datedRow{}
	if err := inOrder(sel.ColumnExpr(at+" AS at"), q).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	out := make([]c.DatedFile, len(rows))
	for i, r := range rows {
		out[i] = c.DatedFile{ID: c.FileID(r.ID), At: fromNanos(r.At)}
	}
	return out, nil
}

// matching selects the IDs of the files a query matches, in no order.
func (l *Library) matching(q c.Query) (*bun.SelectQuery, error) {
	if q.Semantic || q.SimilarTo != 0 || q.Sorts(c.SortSimilarity) {
		return nil, c.ErrNotSupported
	}
	sel := l.db.NewSelect().Model((*fileRow)(nil)).Column("f.id").Where("f.missing = ?", q.Missing).Where("f.deleted_at = 0")
	for _, filter := range []func(*bun.SelectQuery, c.Query) *bun.SelectQuery{byPlace, byTags, bySource, byText} {
		sel = filter(sel, q)
	}
	return sel, nil
}

// byPlace: which folders, and which kinds of file.
func byPlace(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	switch {
	case len(q.Dirs) == 0:
	case q.Recursive && q.InLibrary:
		sel = sel.Where("f.dir_id IN "+inLibrarySubtree, bun.List(sqlitedb.IDs(q.Dirs)), q.ShowHidden)
	case q.Recursive:
		sel = sel.Where("f.dir_id IN "+inSubtree, bun.List(sqlitedb.IDs(q.Dirs)), q.ShowHidden)
	default:
		sel = sel.Where("f.dir_id IN (?)", bun.List(sqlitedb.IDs(q.Dirs)))
	}
	if len(q.Kinds) > 0 {
		sel = sel.Where("f.kind IN (?)", bun.List(q.Kinds))
	}
	if q.Unprobed {
		sel = sel.Where("NOT f.probed")
	}
	if !q.ShowHidden {
		sel = sel.Where("NOT f.hidden")
	}
	return sel
}

// tagged is an EXISTS test for a tag on the file in one of the wanted states.
const tagged = `EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id IN (?) AND a.state IN (?))`

// byTags: tags the file must have, may have one of, and must not have.
func byTags(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	states := q.TagStates
	if len(states) == 0 {
		states = []c.TagState{c.TagConfirmed}
	}
	for _, tag := range q.AllTags {
		sel = sel.Where(tagged, bun.List([]int64{int64(tag)}), bun.List(states))
	}
	if len(q.AnyTags) > 0 {
		sel = sel.Where(tagged, bun.List(sqlitedb.IDs(q.AnyTags)), bun.List(states))
	}
	if len(q.NoTags) > 0 {
		sel = sel.Where("NOT "+tagged, bun.List(sqlitedb.IDs(q.NoTags)), bun.List(states))
	}
	if q.NeedsReview {
		sel = sel.Where(`(EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.state = ?)
			OR EXISTS (SELECT 1 FROM review_items AS r WHERE r.file_id = f.id))`, c.TagSuggested)
	}
	return sel
}

// bySource: the batch the file was saved in, and the site it came from.
func bySource(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if q.Batch != 0 || q.Site != "" {
		sel = sel.Where("f.dir_id IN " + inLibraries) // sites and batches cover the library folders only (ADR 0043)
	}
	if q.Batch != 0 {
		sel = sel.Where(`EXISTS (SELECT 1 FROM batch_files AS b WHERE b.file_id = f.id AND b.batch_id = ?)`, int64(q.Batch))
	}
	if q.Site == c.SiteUnknown {
		return sel.Where(`EXISTS (SELECT 1 FROM source_reads AS sr WHERE sr.file_id = f.id AND sr.site = '')`)
	}
	if q.Site != "" {
		sel = sel.Where(`EXISTS (SELECT 1 FROM file_sources AS fs JOIN sources AS s ON s.id = fs.source_id
			WHERE fs.file_id = f.id AND s.site_key = ?)`, key(q.Site))
	}
	return sel
}

func byText(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	text := key(strings.TrimSpace(q.Text))
	if text == "" {
		return sel
	}
	return sel.Where(`(instr(f.name_key, ?0) > 0
		OR instr(fold(f.note), ?0) > 0
		OR EXISTS (SELECT 1 FROM file_tags AS a JOIN tags AS t ON t.id = a.tag_id
			WHERE a.file_id = f.id AND a.state <> ?1 AND instr(t.name_key, ?0) > 0))`, text, c.TagRejected)
}

// sortColumns maps a sort key to its column. They are constants: no input
// reaches the ORDER BY.
var sortColumns = map[c.SortKey]string{
	c.SortCreated:  "f.created_at",
	c.SortModified: "f.modified_at",
	c.SortName:     "f.name_key",
	c.SortSize:     "f.size",
	c.SortKind:     "f.kind",
	c.SortExt:      "f.ext",
}

func direction(ascending bool) string {
	if ascending {
		return " ASC"
	}
	return " DESC"
}

// inOrder sorts by each key in turn, then by the ID in the direction of the
// last key, so the order is always the same (ADR 0035).
func inOrder(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	order := q.Ordered()
	for _, by := range order {
		sel = sel.OrderExpr(sortColumns[by.Key] + direction(by.Ascending))
	}
	return sel.OrderExpr("f.id" + direction(order[len(order)-1].Ascending))
}
