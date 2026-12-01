package sqlitelib

import (
	"strings"
	"testing"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// wantPlan fails unless the plan holds each of the parts.
func wantPlan(t *testing.T, plan string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(plan, p) {
			t.Errorf("the plan lacks %q:\n%s", p, plan)
		}
	}
}

func TestAPostIsFoundByItsIndexNotByReadingEverySource(t *testing.T) {
	l := open(t)
	q := l.db.NewSelect().Model((*sourceRow)(nil)).Column("id").
		Apply(samePost(sourceRow{PostURL: "https://example.test/1", MediaURL: "https://example.test/1.png"}))
	wantPlan(t, planOf(t, l, q), "INDEX sources_post (post_url=? AND media_url=?)")
}

// A site's files are read once for the query, not once for each file:
// as a test of each file SQLite read every post of the site for each.
func TestTheFilesOfASiteAreReadOnceForTheQuery(t *testing.T) {
	l := open(t)
	sel, err := l.matching(c.Query{Site: "pixiv"})
	must(t, err)
	plan := planOf(t, l, sel)
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the site's files are read for each file:\n%s", plan)
	}
	wantPlan(t, plan, "sources_site (site_key=?)", "file_sources_source (source_id=?)")
}

func TestTheFilesWithNoSiteKnownAreReadOnceForTheQuery(t *testing.T) {
	l := open(t)
	sel, err := l.matching(c.Query{Site: c.SiteUnknown})
	must(t, err)
	plan := planOf(t, l, sel)
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the files with no site are read for each file:\n%s", plan)
	}
	wantPlan(t, plan, "source_reads_site (site=?)")
}

// The count of what waits reads the suggestions and the review items by
// their indexes, each file once, not every file and every tag.
func TestTheReviewCountsReadTheirOwnIndexes(t *testing.T) {
	l := open(t)
	suggested := onLibraryDisk(l.db.NewSelect().Model((*assignmentRow)(nil)).ColumnExpr("COUNT(*)"), "a.file_id").
		Where("a.state = ?", c.TagSuggested)
	wantPlan(t, planOf(t, l, suggested), "SCAN a USING COVERING INDEX file_tags_suggested", "SEARCH f USING INTEGER PRIMARY KEY")
	items := onLibraryDisk(l.db.NewSelect().TableExpr("review_items AS r").
		ColumnExpr("r.kind, COUNT(*) AS items, COUNT(DISTINCT r.key) AS keys"), "r.file_id").Group("r.kind")
	wantPlan(t, planOf(t, l, items), "SCAN r USING COVERING INDEX review_items_keyed", "SEARCH f USING INTEGER PRIMARY KEY")
}

// A page of batches, newest first, reads the batches it lists and stops,
// counting each one's files on its own.
func TestAPageOfBatchesReadsOnlyTheBatchesItLists(t *testing.T) {
	l := open(t)
	plan := planOf(t, l, l.libraryBatches().OrderExpr("b.started_at DESC, b.id DESC").Limit(6))
	wantPlan(t, plan, "SCAN b USING INDEX batches_started", "batch_files_batch (batch_id=?)")
	if strings.Contains(plan, "GROUP BY") || strings.Contains(plan, "FOR ORDER BY") {
		t.Errorf("the page groups or sorts every batch:\n%s", plan)
	}
}

// The small pictures of a page of batches (board 57) read each batch's
// members by its index and each file by its key, never every file.
func TestBatchPicturesReadTheBatchesByTheirIndex(t *testing.T) {
	l := open(t)
	plan := planOf(t, l, batchPicturesQuery(l.db, []int64{1, 2, 3}, 4))
	wantPlan(t, plan, "INDEX batch_files_batch (batch_id=?)", "SEARCH f USING INTEGER PRIMARY KEY")
	if strings.Contains(plan, "SCAN f") {
		t.Errorf("the pictures read every file:\n%s", plan)
	}
}

// The evidence Found from reads by a model or a rule (board 60) is looked
// up by its file, never read whole.
func TestReviewByModelReadsTheEvidenceByFile(t *testing.T) {
	l := open(t)
	for _, f := range []c.ReviewFilter{
		{From: []string{c.ProducerTagger}, Models: []string{"tagger-a"}},
		{From: []string{c.ProducerClassifier}, Rules: []c.RuleKind{c.RulePhrase}},
	} {
		for _, q := range []*bun.SelectQuery{l.suggestions(f), l.itemKeys(c.ReviewUnsure, f)} {
			plan := planOf(t, l, q)
			wantPlan(t, plan, "SEARCH ev ")
			if strings.Contains(plan, "SCAN ev") {
				t.Errorf("the evidence is read whole:\n%s", plan)
			}
		}
	}
}
