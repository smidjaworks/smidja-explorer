package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/search"
	"reflib/internal/tags/tagkey"
)

// QueryIDs returns every matching ID in order: the grid holds the whole list
// and asks for rows only as they come on screen.
//
// Words are matched in the file's name, as any part of it, and in the
// full-text index (ADR 0045). Semantic and SimilarTo come with phase 4 and
// give ErrNotSupported until then.
func (l *Library) QueryIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	sel, err := l.sortable(q)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	if err := inOrder(sel, q).Scan(ctx, &ids); err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](ids), nil
}

// CountQuery counts the files QueryIDs lists, in SQLite: the IDs never
// leave it.
func (l *Library) CountQuery(ctx context.Context, q c.Query) (int, error) {
	sel, err := l.matching(q)
	if err != nil {
		return 0, err
	}
	return l.countOf(ctx, sel)
}

// countOf counts the rows of sel.
func (l *Library) countOf(ctx context.Context, sel *bun.SelectQuery) (int, error) {
	var n int
	err := l.db.NewSelect().TableExpr("(?) AS counted", sel).ColumnExpr("COUNT(*)").Scan(ctx, &n)
	return n, err
}

// datedRow is one file of QueryDated as it is read.
type datedRow struct {
	ID int64 `bun:"id"`
	At int64 `bun:"at"`
}

// QueryDated is QueryIDs with the date of the order's first key beside
// each file; zero when that key is not a date.
func (l *Library) QueryDated(ctx context.Context, q c.Query) ([]c.DatedFile, error) {
	sel, err := l.sortable(q)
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

// sortable is matching for a query that is put in its order: the order of
// similarity is not one SQL can give.
func (l *Library) sortable(q c.Query) (*bun.SelectQuery, error) {
	if q.Sorts(c.SortSimilarity) {
		return nil, c.ErrNotSupported
	}
	return l.matching(q)
}

// matching selects the IDs of the files a query matches, in no order: the
// query's order is not read, so a count or a scope takes any order.
func (l *Library) matching(q c.Query) (*bun.SelectQuery, error) {
	if q.Semantic || q.SimilarTo != 0 {
		return nil, c.ErrNotSupported
	}
	sel := l.db.NewSelect().Model((*fileRow)(nil)).Column("f.id").Where("f.deleted_at = 0")
	if q.Collection == 0 {
		sel = sel.Where("f.missing = ?", q.Missing) // a collection keeps its missing files in their place
	}
	for _, filter := range []func(*bun.SelectQuery, c.Query) *bun.SelectQuery{byPlace, byNsfw, byCollection, byTags, bySuggestedTags, byPeople, byMedia, bySource, byWords, byColours, bySizes, bySequences, byGroups} {
		sel = filter(sel, q)
	}
	return sel, nil
}

// byPlace: which folders, and which kinds of file.
func byPlace(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	switch {
	case q.Collection != 0: // its files come from every folder
	case q.WholeLibrary:
		sel = sel.Where("f.dir_id IN " + inLibraries)
	case len(q.Dirs) == 0:
	case q.Recursive && q.InLibrary:
		sel = sel.Where("f.dir_id IN "+inLibrarySubtree, bun.List(conv.Plain(q.Dirs)), q.ShowHidden)
	case q.Recursive:
		sel = sel.Where("f.dir_id IN "+inSubtree, bun.List(conv.Plain(q.Dirs)), q.ShowHidden)
	default:
		sel = sel.Where("f.dir_id IN (?)", bun.List(conv.Plain(q.Dirs)))
	}
	if len(q.NotUnder) > 0 {
		sel = sel.Where("f.dir_id NOT IN "+inSubtree, bun.List(conv.Plain(q.NotUnder)), true)
	}
	if len(q.Kinds) > 0 {
		sel = sel.Where("f.kind IN (?)", bun.List(q.Kinds))
	}
	if len(q.Exts) > 0 {
		sel = sel.Where("f.ext IN (?)", bun.List(q.Exts))
	}
	if len(q.Only) > 0 {
		sel = sel.Where("f.id IN (?)", bun.List(conv.Plain(q.Only)))
	}
	if q.Unprobed {
		sel = sel.Where("NOT f.probed")
	}
	if !q.ShowHidden {
		sel = sel.Where("NOT f.hidden")
	}
	if !q.AppFiles {
		sel = sel.Where("NOT (f.ext = 'json' AND f.name_key LIKE ?)", "%"+c.AppMetaSuffix)
	}
	return sel
}

// inCollection is the position of the file in the collection listed.
const inCollection = `(SELECT cf.position FROM collection_files AS cf WHERE cf.file_id = f.id AND cf.collection_id = ?)`

// byCollection: the files of one collection, found from the collection's
// rows by their key: as a test of each file (EXISTS) SQLite read every file
// to list a collection.
func byCollection(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if q.Collection == 0 {
		return sel
	}
	return sel.Where(`f.id IN (SELECT cf.file_id FROM collection_files AS cf WHERE cf.collection_id = ?)`, int64(q.Collection))
}

// tagged is an EXISTS test for a tag on the file in one of the wanted states.
const tagged = `EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id IN (?) AND a.state IN (?))`

// answered is tagged, passing over the tags a rule put on (Query.OwnersOnly).
const answered = `EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id IN (?) AND a.state IN (?) AND ` + notRuleMade + `)`

// byTags: tags the file must have, may have one of, and must not have.
func byTags(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	states := q.TagStates
	if len(states) == 0 {
		states = []c.TagState{c.TagConfirmed}
	}
	carries := tagged
	if q.OwnersOnly {
		carries = answered
	}
	for _, tag := range q.AllTags {
		sel = sel.Where(carries, bun.List([]int64{int64(tag)}), bun.List(states))
	}
	if len(q.AnyTags) > 0 {
		sel = sel.Where(carries, bun.List(conv.Plain(q.AnyTags)), bun.List(states))
	}
	for _, set := range q.TagSets {
		sel = sel.Where(carries, bun.List(conv.Plain(set)), bun.List(states))
	}
	if len(q.NoTags) > 0 {
		sel = sel.Where("NOT "+carries, bun.List(conv.Plain(q.NoTags)), bun.List(states))
	}
	if q.NeedsReview {
		sel = sel.Where(`(EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.state = ?)
			OR EXISTS (SELECT 1 FROM review_items AS r WHERE r.file_id = f.id))`, c.TagSuggested)
	}
	return sel
}

// suggestedOrConfirmed tests a file for a tag (?) confirmed or suggested
// (states ?), or as a Not sure item (kind ?, key ?) the owner did not
// reject (tag ?, state ?).
const suggestedOrConfirmed = `(EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id = ? AND a.state IN (?))
	OR (EXISTS (SELECT 1 FROM review_items AS r WHERE r.kind = ? AND r.key = ? AND r.file_id = f.id)
	AND NOT EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.tag_id = ? AND a.state = ?)))`

// bySuggestedTags: tags the file must have confirmed, suggested or Not
// sure (board 53).
func bySuggestedTags(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	states := bun.List([]c.TagState{c.TagConfirmed, c.TagSuggested})
	for _, tag := range q.SuggestedTags {
		sel = sel.Where(suggestedOrConfirmed, int64(tag), states,
			c.ReviewUnsure, c.ReviewKey([]c.TagID{tag}), int64(tag), c.TagRejected)
	}
	return sel
}

// inSequence tests a file for a step, not only offered, of a sequence
// that is not a maybe, in the states given (?), of any name (? empty) or
// of the name (?), folded.
const inSequence = `EXISTS (SELECT 1 FROM sequence_steps AS qs JOIN sequences AS q ON q.id = qs.sequence_id
	WHERE qs.file_id = f.id AND NOT qs.offered AND NOT q.maybe AND q.state IN (?) AND (? = '' OR tag_fold(q.name) = ?))`

// laterStep tests a file for a step of a confirmed sequence after another
// of its steps on disk; neither offered. Its end is open, for a condition
// on the earlier step.
const laterStep = `EXISTS (SELECT 1 FROM sequence_steps AS me JOIN sequences AS q ON q.id = me.sequence_id
	JOIN sequence_steps AS fs ON fs.sequence_id = me.sequence_id AND NOT fs.offered AND fs.position < me.position
	JOIN files AS ff ON ff.id = fs.file_id AND ff.deleted_at = 0 AND NOT ff.missing
	WHERE me.file_id = f.id AND NOT me.offered AND q.state = ?`

// bySequences: the sequence: terms of a search, and a confirmed sequence
// folded into its first step (ADR 0061 §4).
func bySequences(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if q.FoldSequences {
		if q.Folds() { // a step folded into a group's lead has no tile for the later ones to be under
			sel = sel.Where("NOT "+laterStep+" AND fs.file_id NOT IN "+foldedParts+")", c.SequenceConfirmed, q.ShowHidden)
		} else {
			sel = sel.Where("NOT "+laterStep+")", c.SequenceConfirmed)
		}
	}
	for _, term := range q.Sequences {
		states := []c.SequenceState{c.SequenceConfirmed, c.SequenceSuggested}
		if term.State != "" {
			states = []c.SequenceState{term.State}
		}
		cond := inSequence
		if term.Negated {
			cond = "NOT " + cond
		}
		name := tagkey.Fold(term.Name)
		sel = sel.Where(cond, bun.List(states), name, name)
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
		return sel.Where(`f.id IN (SELECT sr.file_id FROM source_reads AS sr WHERE sr.site = '')`)
	}
	if q.Site != "" {
		sel = sel.Where("f.id IN "+fromSite, c.NameKey(q.Site))
	}
	return sel
}

// fromSite is the IDs of the files linked to a post of one site, its one
// argument the site's key. It is read once for the query, as the files
// with no site known are: as a test for each file, SQLite read every post
// of the site for every file of the library, minutes for a large site.
const fromSite = `(SELECT fs.file_id FROM sources AS s JOIN file_sources AS fs ON fs.source_id = s.id WHERE s.site_key = ?)`

// inName tests a word as any part of the file's name; inNameOrIndex also
// in the file's row of the index. The MATCH value is one bound FTS5 string
// (search.Match): no input is joined into the SQL.
const (
	inName        = `instr(f.name_key, ?) > 0`
	inNameOrIndex = `(instr(f.name_key, ?) > 0 OR f.id IN (SELECT rowid FROM search WHERE search MATCH ?))`
	// inPartName tests the names of a lead's parts (ADR 0083).
	inPartName = `f.id IN (SELECT gp.lead_id FROM ` + standing + ` WHERE instr(pf.name_key, ?) > 0)`
)

// byWords: every word not negated in the name or the index, no negated
// one in either.
func byWords(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	for _, w := range q.Words {
		cond, args := inNameOrIndex, []any{w.Text, search.Match(w)}
		if search.Match(w) == "" {
			cond, args = inName, []any{w.Text}
		}
		if q.Folds() {
			cond, args = "("+cond+" OR "+inPartName+")", append(args, w.Text)
		}
		if w.Negated {
			cond = "NOT " + cond
		}
		sel = sel.Where(cond, args...)
	}
	return sel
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
		switch by.Key {
		case c.SortMatch:
			sel = byMatch(sel, q, by.Ascending)
		case c.SortPosition:
			sel = sel.OrderExpr(inCollection+direction(by.Ascending), int64(q.Collection))
		case c.SortPixels:
			sel = byPixels(sel, by.Ascending)
		default:
			sel = sel.OrderExpr(sortColumns[by.Key] + direction(by.Ascending))
		}
	}
	return sel.OrderExpr("f.id" + direction(order[len(order)-1].Ascending))
}

// byMatch sorts by the best match: by the words' rank, else by how much
// of each image the colours cover, else by how a person was found.
func byMatch(sel *bun.SelectQuery, q c.Query, ascending bool) *bun.SelectQuery {
	switch {
	case q.Ranked():
		return byRank(sel, q, ascending)
	case q.Coloured():
		return byCover(sel, q, ascending)
	}
	return byPerson(sel, q, ascending)
}

// rankJoin gives each file its bm25 score for the words searched, the
// lower the better; a file matched by its name alone has none.
const rankJoin = `LEFT JOIN (SELECT rowid AS rid, bm25(search) AS score FROM search WHERE search MATCH ?) AS m ON m.rid = f.id`

// byRank sorts by the best match (ADR 0045): best first, the files without
// a score last; Ascending turns it round.
func byRank(sel *bun.SelectQuery, q c.Query, ascending bool) *bun.SelectQuery {
	sel = sel.Join(rankJoin, search.RankMatch(q.Words))
	if ascending {
		return sel.OrderExpr("m.score IS NULL DESC, m.score DESC")
	}
	return sel.OrderExpr("m.score IS NULL ASC, m.score ASC")
}
