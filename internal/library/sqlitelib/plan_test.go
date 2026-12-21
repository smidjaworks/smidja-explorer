package sqlitelib

import (
	"strings"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/testkit"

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
	t.Parallel()
	l := open(t)
	q := l.db.NewSelect().Model((*sourceRow)(nil)).Column("id").
		Apply(samePost(sourceRow{PostURL: "https://example.test/1", MediaURL: "https://example.test/1.png"}))
	wantPlan(t, planOf(t, l, q), "INDEX sources_post (post_url=? AND media_url=?)")
}

// A site's files are read once for the query, not once for each file:
// as a test of each file SQLite read every post of the site for each.
func TestTheFilesOfASiteAreReadOnceForTheQuery(t *testing.T) {
	t.Parallel()
	l := open(t)
	sel, err := l.matching(c.Query{Site: "pixiv"})
	testkit.Must(t, err)
	plan := planOf(t, l, sel)
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the site's files are read for each file:\n%s", plan)
	}
	wantPlan(t, plan, "sources_site (site_key=?)", "file_sources_source (source_id=?)")
}

func TestTheFilesWithNoSiteKnownAreReadOnceForTheQuery(t *testing.T) {
	t.Parallel()
	l := open(t)
	sel, err := l.matching(c.Query{Site: c.SiteUnknown})
	testkit.Must(t, err)
	plan := planOf(t, l, sel)
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the files with no site are read for each file:\n%s", plan)
	}
	wantPlan(t, plan, "source_reads_site (site=?)")
}

// The count of what waits reads the suggestions and the review items by
// their indexes, each file once, not every file and every tag.
func TestTheReviewCountsReadTheirOwnIndexes(t *testing.T) {
	t.Parallel()
	l := open(t)
	suggested := onLibraryDisk(l.db.NewSelect().Model((*assignmentRow)(nil)).ColumnExpr("COUNT(*)"), "a.file_id", c.NsfwAll).
		Where("a.state = ?", c.TagSuggested)
	wantPlan(t, planOf(t, l, suggested), "SCAN a USING COVERING INDEX file_tags_suggested", "SEARCH f USING INTEGER PRIMARY KEY")
	items := onLibraryDisk(l.db.NewSelect().TableExpr("review_items AS r").
		ColumnExpr("r.kind, COUNT(*) AS items, COUNT(DISTINCT r.key) AS keys"), "r.file_id", c.NsfwAll).Group("r.kind")
	wantPlan(t, planOf(t, l, items), "SCAN r USING COVERING INDEX review_items_keyed", "SEARCH f USING INTEGER PRIMARY KEY")
}

// A page of batches, newest first, reads the batches it lists and stops,
// counting each one's files on its own.
func TestAPageOfBatchesReadsOnlyTheBatchesItLists(t *testing.T) {
	t.Parallel()
	l := open(t)
	plan := planOf(t, l, l.libraryBatches(c.NsfwAll).OrderExpr("b.started_at DESC, b.id DESC").Limit(6))
	wantPlan(t, plan, "SCAN b USING INDEX batches_started", "batch_files_batch (batch_id=?)")
	if strings.Contains(plan, "GROUP BY") || strings.Contains(plan, "FOR ORDER BY") {
		t.Errorf("the page groups or sorts every batch:\n%s", plan)
	}
}

// The small pictures of a page of batches (board 57) read each batch's
// members by its index and each file by its key, never every file.
func TestBatchPicturesReadTheBatchesByTheirIndex(t *testing.T) {
	t.Parallel()
	l := open(t)
	plan := planOf(t, l, batchPicturesQuery(l.db, []int64{1, 2, 3}, 4, c.NsfwAll))
	wantPlan(t, plan, "INDEX batch_files_batch (batch_id=?)", "SEARCH f USING INTEGER PRIMARY KEY")
	if strings.Contains(plan, "SCAN f") {
		t.Errorf("the pictures read every file:\n%s", plan)
	}
}

// The evidence Found from reads by a model or a rule (board 60) is looked
// up by its file, never read whole.
func TestReviewByModelReadsTheEvidenceByFile(t *testing.T) {
	t.Parallel()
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

// wantNoPlan fails if the plan holds any of the parts.
func wantNoPlan(t *testing.T, plan string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(plan, p) {
			t.Errorf("the plan holds %q:\n%s", p, plan)
		}
	}
}

// Every walk of the library folders starts from the folders marked as a
// library, found through their partial index, and steps down through
// dirs_parent alone, never reading every folder or a folder's row.
func TestTheLibraryFoldersAreWalkedThroughTheirIndexes(t *testing.T) {
	t.Parallel()
	l := open(t)
	plan := planText(l, "SELECT id FROM dirs WHERE id IN "+inLibraries)
	wantPlan(t, plan, "SEARCH dirs USING COVERING INDEX dirs_library (own_library=?)",
		"SEARCH d USING COVERING INDEX dirs_parent (parent_id=?)")
	wantNoPlan(t, plan, "SCAN dirs")
}

// Deleting a tag finds what points at it through an index: its aliases
// and the tags below it were read whole for each tag deleted.
func TestDeletingATagReadsWhatPointsAtItByIndex(t *testing.T) {
	t.Parallel()
	l := open(t)
	plan := planText(l, "DELETE FROM tags WHERE id = 1")
	wantPlan(t, plan, "aliases USING COVERING INDEX aliases_tag (tag_id=?)", "tags USING COVERING INDEX tags_parent (parent_id=?)")
	wantNoPlan(t, plan, "SCAN aliases", "SCAN tags")
}

// The list of descriptions reads each file's own evidence through its key,
// never every description of the library for each file (board 96).
func TestDescriptionsReadEachFilesEvidenceByItsKey(t *testing.T) {
	t.Parallel()
	l := open(t)
	since := time.Unix(1, 0)
	for _, s := range []c.DescriptionScan{
		{State: c.DescribedNow, Model: "m", Since: since},
		{State: c.DescribedEarlier, Model: "m", Since: since},
		{State: c.DescribedEarlier, Model: "m", By: "old"},
	} {
		plan := planOf(t, l, describedOrder(l.describedQuery(s), s).Column("f.id").Limit(100))
		wantNoPlan(t, plan, "SEARCH m USING INDEX evidence_described", "EXISTS USING INDEX evidence_described",
			"SEARCH o USING INDEX evidence_described", "SEARCH n USING INDEX evidence_described")
	}
}

// A page of the files due for a model reads the files from its cursor on
// in the order of their key and stops at the page's end: no sort of every
// library file at each page, and a file's review items by the file.
func TestAPageOfDueFilesReadsFromTheCursorOn(t *testing.T) {
	t.Parallel()
	l := open(t)
	s := c.DescribeScan{
		Producer: "tagger", Model: "m", Kinds: []c.MediaKind{c.KindImage},
		Exts: []string{"png"}, After: 5, Limit: 10, NewNames: true,
	}
	plan := planOf(t, l, l.describeDue(s))
	wantPlan(t, plan, "SEARCH f USING INTEGER PRIMARY KEY (rowid>?)", "review_items_file (file_id=?)")
	wantNoPlan(t, plan, "TEMP B-TREE", "review_items_keyed")
	plan = planOf(t, l, unpalettedPage(l.db.NewSelect().Model((*fileRow)(nil)), 1, []string{"png"}, 9, 10))
	wantPlan(t, plan, "SEARCH f USING INTEGER PRIMARY KEY (rowid<?)")
	wantNoPlan(t, plan, "TEMP B-TREE")
}

// A count of one kind's jobs reads that kind's jobs alone.
func TestAJobCountReadsItsKindAlone(t *testing.T) {
	t.Parallel()
	l := open(t)
	wantPlan(t, planOf(t, l, l.jobCounts(c.JobThumbnail)), "SEARCH j USING COVERING INDEX jobs_order (state=? AND kind=?)")
}

// A collection is listed from its own rows, never by reading every file,
// in the library and outside it.
func TestACollectionIsListedFromItsRows(t *testing.T) {
	t.Parallel()
	l := open(t)
	for _, q := range []c.Query{{Collection: 2}, {Collection: 2, WholeLibrary: true}} {
		sel, err := l.matching(q)
		testkit.Must(t, err)
		plan := planOf(t, l, sel)
		wantPlan(t, plan, "SEARCH f USING INTEGER PRIMARY KEY (rowid=?)", "SEARCH cf USING COVERING INDEX collection_files_order (collection_id=?)")
		wantNoPlan(t, plan, "SCAN f")
	}
}

// The parts folded into their leads are read from the groups, never by
// reading every file to look for its group.
func TestTheFoldedPartsAreReadFromTheGroups(t *testing.T) {
	t.Parallel()
	l := open(t)
	sel, err := l.matching(c.Query{Dirs: []c.DirID{1}, FoldGroups: true, Words: []c.SearchWord{{Text: "film"}}})
	testkit.Must(t, err)
	plan := planOf(t, l, sel)
	if strings.Contains(plan, "SCAN pf") || strings.Contains(plan, "SCAN lf") {
		t.Errorf("every file is read for the groups:\n%s", plan)
	}
	wantPlan(t, plan, "SEARCH pf USING INTEGER PRIMARY KEY", "SEARCH lf USING INTEGER PRIMARY KEY")
}

// A file's tag pictures are found by their index, in the export's test of
// every file and in a move to another file: each read all of them.
func TestTheTagPicturesOfAFileAreFoundByTheirIndex(t *testing.T) {
	t.Parallel()
	l := open(t)
	const byFile = "tag_pictures_file (file_id=?)"
	export := planOf(t, l, l.exported(0))
	wantPlan(t, export, byFile)
	wantNoPlan(t, export, "SCAN tp")
	move := planText(l, rowsMoved(l.db, "tag_pictures", 1, 2).String())
	wantPlan(t, move, byFile)
	wantNoPlan(t, move, "SCAN tag_pictures")
}

// A tag is found by its name through the key of its type, and among the few
// that come with the app through theirs, never by reading every tag.
func TestATagIsFoundByItsNameThroughItsIndexes(t *testing.T) {
	t.Parallel()
	l := open(t)
	wantPlan(t, planOf(t, l, typedNamed(l.db, "general", "cat")), "(type=? AND name_key=?)")
	wantPlan(t, planOf(t, l, builtinNamed(l.db, "cat")), "USING INDEX tags_builtin")
}
