package sqlitelib

import (
	"context"
	"slices"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The review screen (ADR 0045 §7): what waits, grouped across files, and
// the owner's answers, each one transaction however many files it covers.

// onLibraryDisk keeps the rows of files on disk, not deleted, in the
// library folders, those nsfw takes; the query joins files as f. CROSS JOIN keeps the rows
// first and looks each one's file up: left to choose, SQLite started from
// the folder list and read every file of the library and its tags.
func onLibraryDisk(q *bun.SelectQuery, fileColumn string, nsfw c.NsfwChoice) *bun.SelectQuery {
	return takesNsfw(q.Join("CROSS JOIN files AS f ON f.id = "+fileColumn).Where(countedFile), nsfw)
}

// kindCount is the items of one kind: how many, and how many keys.
type kindCount struct {
	Kind  string `bun:"kind"`
	Items int    `bun:"items"`
	Keys  int    `bun:"keys"`
}

// ReviewCounts reads its parts in one read transaction, so they are of one
// moment (ADR 0051 §3).
func (l *Library) ReviewCounts(ctx context.Context, nsfw c.NsfwChoice) (c.ReviewCounts, error) {
	var out c.ReviewCounts
	err := l.readTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var err error
		out, err = l.reviewCounts(ctx, tx, nsfw)
		return err
	})
	return out, err
}

func (l *Library) reviewCounts(ctx context.Context, tx bun.Tx, nsfw c.NsfwChoice) (c.ReviewCounts, error) {
	var out c.ReviewCounts
	err := onLibraryDisk(tx.NewSelect().Model((*assignmentRow)(nil)).ColumnExpr("COUNT(*)"), "a.file_id", nsfw).
		Where("a.state = ?", c.TagSuggested).Scan(ctx, &out.Suggested)
	if err != nil {
		return out, err
	}
	var kinds []kindCount
	err = onLibraryDisk(tx.NewSelect().TableExpr("review_items AS r").
		ColumnExpr("r.kind, COUNT(*) AS items, COUNT(DISTINCT r.key) AS keys"), "r.file_id", nsfw).
		Group("r.kind").Scan(ctx, &kinds)
	for _, k := range kinds {
		switch c.ReviewKind(k.Kind) {
		case c.ReviewUnsure:
			out.Unsure = k.Items
		case c.ReviewConflict:
			out.Conflicts = k.Items
		case c.ReviewUnresolved:
			out.NewNames = k.Keys
		case c.ReviewRecheck:
			out.Recheck = k.Items
		}
	}
	if err != nil {
		return out, err
	}
	err = l.itemKeys(c.ReviewUnresolved, c.ReviewFilter{FromSites: true, Nsfw: nsfw}).Conn(tx).
		ColumnExpr("COUNT(DISTINCT r.key)").Scan(ctx, &out.NewNamesFromSites)
	if err != nil {
		return out, err
	}
	out.Files, err = waitingFiles(ctx, tx, nsfw)
	return out, err
}

// itemKeys selects the review items of one kind on the library's files on
// disk, as r, kept by the filter.
func (l *Library) itemKeys(kind c.ReviewKind, f c.ReviewFilter) *bun.SelectQuery {
	q := onLibraryDisk(l.db.NewSelect().TableExpr("review_items AS r"), "r.file_id", f.Nsfw).Where("r.kind = ?", kind)
	if f.FromSites {
		q = q.Where("r.key IN (?)", l.sitedKeys(kind, f.Nsfw))
	}
	if f.Site != "" {
		q = q.Where("r.key IN (?)", l.sitedKeys(kind, f.Nsfw).Where("sr.site = ?", f.Site))
	}
	if len(f.From) > 0 {
		from := l.db.NewSelect().TableExpr("review_items AS p").ColumnExpr("p.key").Where("p.kind = ?", kind).
			Where("EXISTS (SELECT 1 FROM json_each(p.candidates) AS cd, json_each(cd.value, '$.Producers') AS pr WHERE pr.value IN (?))", bun.List(f.From))
		q = q.Where("r.key IN (?)", byModels(from, f, itemTags))
	}
	return q
}

// The tags of a review row p, as the classifier's evidence names them: a
// suggestion's tag, or the candidates of a review item.
const (
	suggestionTag = "jt.value = p.tag_id"
	itemTags      = "jt.value IN (SELECT json_extract(ct.value, '$.Tag') FROM json_each(p.candidates) AS ct)"
)

// byModels narrows a query over the review rows p to the filter's Models
// and Rules (board 60): a file with evidence of one of its producers by
// one of the models, and a file whose classifier evidence by one of the
// rules scores a tag of the row, which tags says (a constant above).
func byModels(q *bun.SelectQuery, f c.ReviewFilter, tags string) *bun.SelectQuery {
	if len(f.Models) > 0 {
		q = q.Where("EXISTS (SELECT 1 FROM evidence AS ev WHERE ev.file_id = p.file_id AND ev.producer IN (?) AND ev.model IN (?))",
			bun.List(f.From), bun.List(f.Models))
	}
	if len(f.Rules) > 0 {
		q = q.Where("EXISTS (SELECT 1 FROM evidence AS ev, json_each(ev.payload, '$.t') AS jt WHERE ev.file_id = p.file_id"+
			" AND ev.producer = ? AND ev.kind = ? AND substr(ev.model, 1, instr(ev.model, ':') - 1) IN (?) AND "+tags+")",
			c.ProducerClassifier, c.EvidenceTagScores, bun.List(f.Rules))
	}
	return q
}

// sitedKeys selects the keys of the items of one kind that have a file on
// disk in the library with a known site: the groups that get a site.
func (l *Library) sitedKeys(kind c.ReviewKind, nsfw c.NsfwChoice) *bun.SelectQuery {
	return onLibraryDisk(l.db.NewSelect().TableExpr("review_items AS s"), "s.file_id", nsfw).
		Join("JOIN source_reads AS sr ON sr.file_id = s.file_id").ColumnExpr("s.key").
		Where("s.kind = ?", kind).Where("sr.site NOT IN (?)", bun.List([]string{"", c.SiteUnknown}))
}

// waitingFiles counts the files with a suggestion or a review item, each once.
func waitingFiles(ctx context.Context, tx bun.Tx, nsfw c.NsfwChoice) (int, error) {
	suggested := onLibraryDisk(tx.NewSelect().Model((*assignmentRow)(nil)).ColumnExpr("a.file_id"), "a.file_id", nsfw).
		Where("a.state = ?", c.TagSuggested)
	items := onLibraryDisk(tx.NewSelect().TableExpr("review_items AS r").ColumnExpr("r.file_id"), "r.file_id", nsfw).
		Where("r.kind != ?", c.ReviewNewTag)
	var n int
	err := tx.NewSelect().TableExpr("(?) AS w", suggested.Union(items)).ColumnExpr("COUNT(*)").Scan(ctx, &n)
	return n, err
}

// groupRow is one group as the store counts it.
type groupRow struct {
	Key        string  `bun:"key"`
	Tag        int64   `bun:"tag"`
	Type       string  `bun:"type"`
	Proposed   string  `bun:"proposed"`
	Raw        string  `bun:"raw"`
	KindSource string  `bun:"kind_source"`
	Sample     int64   `bun:"sample"`
	Files      int     `bun:"files"`
	Score      float64 `bun:"score"`
}

func (l *Library) ReviewGroups(ctx context.Context, kind c.ReviewKind, f c.ReviewFilter, offset, limit int) ([]c.ReviewGroup, int, error) {
	var (
		rows  []groupRow
		total int
		err   error
	)
	if kind == c.ReviewSuggested {
		rows, total, err = l.suggestedGroups(ctx, f, offset, limit)
	} else {
		rows, total, err = l.itemGroups(ctx, kind, f, offset, limit)
	}
	out := conv.Map(rows, func(r groupRow) c.ReviewGroup {
		g := c.ReviewGroup{
			Kind: kind, Key: r.Key, Type: c.TagType(r.Type), Files: r.Files, Score: float32(r.Score),
			KindSource: c.KindSource(r.KindSource), Sample: c.FileID(r.Sample),
		}
		if r.Tag != 0 {
			g.Key = c.ReviewKey([]c.TagID{c.TagID(r.Tag)})
		}
		g.Name = groupName(kind, r)
		return g
	})
	if err != nil || kind == c.ReviewSuggested {
		return out, total, err
	}
	return out, total, l.groupSites(ctx, kind, f.Nsfw, out)
}

// groupName is the name a group shows: a new name as found, or the other
// name Check again is about.
func groupName(kind c.ReviewKind, r groupRow) string {
	if raw := fromJSON[[]c.RawTag](r.Raw); kind == c.ReviewRecheck && len(raw) > 0 {
		return raw[0].Text
	}
	if p := fromJSON[*c.Tag](r.Proposed); p != nil {
		return p.Name
	}
	return ""
}

// siteRow is how many files of a group came from one site.
type siteRow struct {
	Key   string `bun:"key"`
	Site  string `bun:"site"`
	Files int    `bun:"files"`
}

// groupSites gives each group of review items the known site most of its
// files came from, the first by ID on a tie.
func (l *Library) groupSites(ctx context.Context, kind c.ReviewKind, nsfw c.NsfwChoice, groups []c.ReviewGroup) error {
	if len(groups) == 0 {
		return nil
	}
	keys := conv.Map(groups, func(g c.ReviewGroup) string { return g.Key })
	var rows []siteRow
	err := onLibraryDisk(l.db.NewSelect().TableExpr("review_items AS r"), "r.file_id", nsfw).
		Join("JOIN source_reads AS sr ON sr.file_id = r.file_id").
		ColumnExpr("r.key, sr.site, COUNT(*) AS files").
		Where("r.kind = ?", kind).Where("r.key IN (?)", bun.List(keys)).
		Where("sr.site NOT IN (?)", bun.List([]string{"", c.SiteUnknown})).
		Group("r.key", "sr.site").OrderExpr("r.key, files DESC, sr.site").Scan(ctx, &rows)
	best := map[string]string{}
	for _, r := range rows {
		if _, ok := best[r.Key]; !ok {
			best[r.Key] = r.Site
		}
	}
	for i := range groups {
		groups[i].Site = best[groups[i].Key]
	}
	return err
}

// suggestions selects the suggestions on the library's files on disk, as
// a, of the tags the filter keeps.
func (l *Library) suggestions(f c.ReviewFilter) *bun.SelectQuery {
	q := onLibraryDisk(l.db.NewSelect().Model((*assignmentRow)(nil)), "a.file_id", f.Nsfw).Where("a.state = ?", c.TagSuggested)
	if len(f.From) > 0 {
		from := l.db.NewSelect().TableExpr("file_tags AS p").ColumnExpr("p.tag_id").Where("p.state = ?", c.TagSuggested).
			Where("EXISTS (SELECT 1 FROM json_each(p.producers) AS pr WHERE pr.value IN (?))", bun.List(f.From))
		q = q.Where("a.tag_id IN (?)", byModels(from, f, suggestionTag))
	}
	return q
}

// suggestedGroups counts the suggestions by tag.
func (l *Library) suggestedGroups(ctx context.Context, f c.ReviewFilter, offset, limit int) ([]groupRow, int, error) {
	base := func() *bun.SelectQuery { return l.suggestions(f) }
	var total int
	if err := base().ColumnExpr("COUNT(DISTINCT a.tag_id)").Scan(ctx, &total); err != nil {
		return nil, 0, err
	}
	var rows []groupRow
	err := base().ColumnExpr("a.tag_id AS tag, t.type, MIN(a.file_id) AS sample, COUNT(*) AS files, AVG(a.confidence) AS score").
		Join("JOIN tags AS t ON t.id = a.tag_id").Group("a.tag_id").
		OrderExpr("files DESC, a.tag_id").Offset(int64(max(offset, 0))).Apply(sqlitedb.Limit(limit)).Scan(ctx, &rows)
	return rows, total, err
}

// itemGroups counts the review items of one kind by key, kept by the filter.
func (l *Library) itemGroups(ctx context.Context, kind c.ReviewKind, f c.ReviewFilter, offset, limit int) ([]groupRow, int, error) {
	base := func() *bun.SelectQuery { return l.itemKeys(kind, f) }
	var total int
	if err := base().ColumnExpr("COUNT(DISTINCT r.key)").Scan(ctx, &total); err != nil {
		return nil, 0, err
	}
	var rows []groupRow
	err := base().ColumnExpr("r.key, MIN(r.type) AS type, MIN(r.proposed) AS proposed, MIN(r.raw) AS raw").
		ColumnExpr("MAX(r.kind_source) AS kind_source, MIN(r.file_id) AS sample, COUNT(*) AS files, AVG(r.score) AS score").
		Group("r.key").OrderExpr("files DESC, r.key").Offset(int64(max(offset, 0))).Apply(sqlitedb.Limit(limit)).Scan(ctx, &rows)
	return rows, total, err
}

// entryRow is one file of a group.
type entryRow struct {
	File  int64   `bun:"file"`
	Item  int64   `bun:"item"`
	Score float32 `bun:"score"`
	// Producers is a suggestion's producers; Candidates an item's candidates.
	Producers  string `bun:"producers"`
	Candidates string `bun:"candidates"`
}

// entry is the row as the store gives it, with the producers behind it.
func (r entryRow) entry() c.ReviewEntry {
	cands := fromJSON[[]c.TagAssignment](r.Candidates)
	if r.Producers != "" {
		cands = append(cands, c.TagAssignment{Producers: fromJSON[[]string](r.Producers)})
	}
	return c.ReviewEntry{File: c.FileID(r.File), Item: c.ReviewID(r.Item), Score: r.Score, Producers: c.ItemProducers(cands)}
}

func (l *Library) ReviewGroupFiles(ctx context.Context, kind c.ReviewKind, key string) ([]c.ReviewEntry, error) {
	var (
		rows []entryRow
		err  error
	)
	if kind == c.ReviewSuggested {
		tags := c.ReviewKeyTags(key)
		if len(tags) != 1 {
			return []c.ReviewEntry{}, nil
		}
		err = onLibraryDisk(l.db.NewSelect().Model((*assignmentRow)(nil)).
			ColumnExpr("a.file_id AS file, 0 AS item, a.confidence AS score, a.producers"), "a.file_id", c.NsfwAll).
			Where("a.state = ?", c.TagSuggested).Where("a.tag_id = ?", int64(tags[0])).
			OrderExpr("a.confidence DESC, a.file_id").Scan(ctx, &rows)
	} else {
		err = onLibraryDisk(l.db.NewSelect().TableExpr("review_items AS r").
			ColumnExpr("r.file_id AS file, r.id AS item, r.score, r.candidates"), "r.file_id", c.NsfwAll).
			Where("r.kind = ?", kind).Where("r.key = ?", key).
			OrderExpr("r.score DESC, r.file_id").Scan(ctx, &rows)
	}
	return conv.Map(rows, entryRow.entry), err
}

func (l *Library) ReviewOf(ctx context.Context, file c.FileID) ([]c.ReviewItem, error) {
	return rowsOfFile(ctx, l.db, file, "id", reviewRow.item)
}

func (l *Library) SettleTags(ctx context.Context, step c.StepID, files []c.FileID, decisions []c.TagDecision) (err error) {
	areas := c.AreaTags | c.AreaSuggestions | c.AreaReview
	defer l.changes.ToldAs(&areas, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		marks, err := nsfwArea(ctx, tx, conv.Map(decisions, func(d c.TagDecision) int64 { return int64(d.Tag) })...)
		if err != nil {
			return err
		}
		areas |= marks
		for _, d := range decisions {
			if err := mustExist(ctx, tx, "tags", int64(d.Tag)); err != nil {
				return err
			}
		}
		return eachChunk(files, func(part []int64) error {
			return l.settleChunk(ctx, tx, part, decisions)
		})
	})
}

// settleChunk answers for one chunk of the files.
func (l *Library) settleChunk(ctx context.Context, tx bun.Tx, files []int64, decisions []c.TagDecision) error {
	var known []int64
	if err := tx.NewSelect().Model((*fileRow)(nil)).Column("id").Where("id IN (?)", bun.List(files)).Scan(ctx, &known); err != nil {
		return err
	}
	if len(known) == 0 || len(decisions) == 0 {
		return nil
	}
	tags := conv.Map(decisions, func(d c.TagDecision) int64 { return int64(d.Tag) })
	candidates, items, err := settledItems(ctx, tx, known, tags)
	if err != nil {
		return err
	}
	rows, err := l.settledRows(ctx, tx, known, decisions, candidates)
	if err != nil {
		return err
	}
	if _, err := tx.NewInsert().Model(&rows).On("CONFLICT (file_id, tag_id) DO UPDATE").
		Set("state = EXCLUDED.state").Set("confidence = EXCLUDED.confidence").
		Set("producers = EXCLUDED.producers").Set("updated_at = EXCLUDED.updated_at").Exec(ctx); err != nil {
		return err
	}
	for _, d := range decisions {
		if d.State != c.TagConfirmed {
			continue
		}
		if err := dropRuledMedia(ctx, tx, known, d.Tag); err != nil {
			return err
		}
	}
	if len(items) > 0 {
		if _, err := tx.NewDelete().Model((*reviewRow)(nil)).Where("id IN (?)", bun.List(items)).Exec(ctx); err != nil {
			return err
		}
	}
	return markDue(ctx, tx, known, true)
}

// fileTag is a tag on a file.
type fileTag struct {
	file int64
	tag  int64
}

// settledItems reads the unsure and conflict items of the files that name
// one of the tags: the candidate each gives a tag on a file, and the items.
func settledItems(ctx context.Context, tx bun.Tx, files, tags []int64) (map[fileTag]c.TagAssignment, []int64, error) {
	var rows []reviewRow
	err := tx.NewSelect().Model(&rows).Where("file_id IN (?)", bun.List(files)).
		Where("kind IN (?)", bun.List([]c.ReviewKind{c.ReviewUnsure, c.ReviewConflict})).Order("id").Scan(ctx)
	candidates := map[fileTag]c.TagAssignment{}
	var items []int64
	for _, r := range rows {
		named := false
		for _, cand := range fromJSON[[]c.TagAssignment](r.Candidates) {
			candidates[fileTag{r.FileID, int64(cand.Tag)}] = cand
			named = named || slices.Contains(tags, int64(cand.Tag))
		}
		if named {
			items = append(items, r.ID)
		}
	}
	return candidates, items, err
}

// settledRows are the rows the answers leave: each file's row of each tag
// in its new state, made from the candidate where there was none.
func (l *Library) settledRows(ctx context.Context, tx bun.Tx, files []int64, decisions []c.TagDecision, candidates map[fileTag]c.TagAssignment) ([]assignmentRow, error) {
	tags := conv.Map(decisions, func(d c.TagDecision) int64 { return int64(d.Tag) })
	var stored []assignmentRow
	if err := tx.NewSelect().Model(&stored).Where("a.file_id IN (?)", bun.List(files)).
		Where("a.tag_id IN (?)", bun.List(tags)).Scan(ctx); err != nil {
		return nil, err
	}
	have := map[fileTag]c.TagAssignment{}
	for _, r := range stored {
		have[fileTag{r.FileID, r.TagID}] = r.assignment()
	}
	now := l.clock()
	rows := make([]assignmentRow, 0, len(files)*len(decisions))
	for _, f := range files {
		for _, d := range decisions {
			k := fileTag{f, int64(d.Tag)}
			a, ok := have[k]
			if !ok {
				a, ok = candidates[k]
			}
			if !ok {
				a = c.TagAssignment{Confidence: 1, Producers: []string{c.ProducerManual}}
			}
			a.File, a.Tag, a.State, a.UpdatedAt = c.FileID(f), d.Tag, d.State, now
			a.Producers = c.Answered(a.Producers, d.State)
			rows = append(rows, newAssignmentRow(a))
		}
	}
	return rows, nil
}

// ---- ignored names ----

type ignoredRow struct {
	bun.BaseModel `bun:"table:ignored_names,alias:ig"`

	Key       string `bun:"key,pk"`
	Ignored   bool   `bun:"ignored"`
	ChangedAt int64  `bun:"changed_at"`
}

func (l *Library) IgnoredNames(ctx context.Context) ([]c.IgnoredName, error) {
	var rows []ignoredRow
	if err := l.db.NewSelect().Model(&rows).Order("key").Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r ignoredRow) c.IgnoredName {
		return c.IgnoredName{Key: r.Key, Ignored: r.Ignored, At: fromNanos(r.ChangedAt)}
	}), nil
}

func (l *Library) SetIgnored(ctx context.Context, step c.StepID, key string, ignored bool) error {
	row := ignoredRow{Key: key, Ignored: ignored, ChangedAt: nanos(l.clock())}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewInsert().Model(&row).On("CONFLICT (key) DO UPDATE").
			Set("ignored = EXCLUDED.ignored").Set("changed_at = EXCLUDED.changed_at").Exec(ctx)
		return err
	})
}
