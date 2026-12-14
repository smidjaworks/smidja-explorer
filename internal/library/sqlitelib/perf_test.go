package sqlitelib

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/search"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// The timings of the hot paths on a seeded library (cmd/perfseed), with
// the plan of each statement they run. They run only when REFLIB_PERF_DB
// names a library.db (ADR 0039: on the owner's request); the file is
// copied beside itself first, so the seeded one is never changed.
//
//	REFLIB_PERF_DB=J:\reflib-perf\runs\seed\library.db [REFLIB_PERF_PLANS=1] go test -run TestPerf -v ./internal/library/sqlitelib

// nl ends a line of the log.
const nl = "\n"

// perfRuns is how many times a read is timed; the median is shown.
const perfRuns = 5

// captured counts the statements a case runs and, with plans on, shows
// the plan of each select before it runs, so a slow one shows its plan
// while it is still running.
type captured struct {
	t     *testing.T
	l     *Library
	plans bool
	seen  map[string]bool
	n     int
}

func (h *captured) BeforeQuery(ctx context.Context, e *bun.QueryEvent) context.Context {
	q := strings.TrimSpace(e.Query)
	if strings.HasPrefix(q, "EXPLAIN") {
		return ctx
	}
	h.n++
	if h.plans && !h.seen[q] && (strings.HasPrefix(q, "SELECT") || strings.HasPrefix(q, "WITH")) {
		h.seen[q] = true
		h.t.Logf("    %s"+nl+"%s", oneLine(q, 400), planText(h.l, q))
	}
	return ctx
}

func (h *captured) AfterQuery(context.Context, *bun.QueryEvent) {}

// perfCase is one timed path; write ones run once.
type perfCase struct {
	name  string
	write bool
	do    func(l *Library) error
}

func TestPerfOnTheSeededLibrary(t *testing.T) {
	src := os.Getenv("REFLIB_PERF_DB")
	if src == "" {
		t.Skip("REFLIB_PERF_DB names no seeded library.db")
	}
	l := openPerfCopy(t, src)
	hook := &captured{t: t, l: l, plans: os.Getenv("REFLIB_PERF_PLANS") != "", seen: map[string]bool{}}
	plain := l.db
	l.db = l.db.WithQueryHook(hook)
	t.Cleanup(func() { l.db = plain }) // the file is closed through the database it was opened with
	only, skip := os.Getenv("REFLIB_PERF_ONLY"), os.Getenv("REFLIB_PERF_SKIP")
	for _, pc := range perfCases(t, l) {
		if (only != "" && !strings.Contains(pc.name, only)) || (skip != "" && strings.Contains(pc.name, skip)) {
			continue
		}
		hook.n = 0
		took, runs := timeCase(t, l, pc)
		t.Logf("%-40s %9.1f ms  (%d statements a run)", pc.name, float64(took.Microseconds())/1000, hook.n/runs)
	}
}

// openPerfCopy copies the seeded library beside itself and opens the copy.
func openPerfCopy(t *testing.T, src string) *Library {
	dir, err := os.MkdirTemp(filepath.Dir(src), "perfcopy-")
	testkit.Must(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	dst := filepath.Join(dir, FileName)
	in, err := os.Open(src)
	testkit.Must(t, err)
	defer in.Close()
	out, err := os.Create(dst)
	testkit.Must(t, err)
	_, err = io.Copy(out, in)
	testkit.Must(t, err)
	testkit.Must(t, out.Close())
	l, err := Open(ctx, dst)
	testkit.Must(t, err)
	t.Cleanup(func() { _ = l.Close() })
	if os.Getenv("REFLIB_PERF_ANALYZE") != "" {
		_, err := l.db.ExecContext(ctx, "ANALYZE")
		testkit.Must(t, err)
	}
	if file := os.Getenv("REFLIB_PERF_SQL"); file != "" { // statements to try on the copy, such as an index
		script, err := os.ReadFile(file)
		testkit.Must(t, err)
		_, err = l.db.ExecContext(ctx, string(script))
		testkit.Must(t, err)
	}
	return l
}

// timeCase runs a case: a read perfRuns times for the median, a write
// once. It returns the time and how many runs it took.
func timeCase(t *testing.T, l *Library, pc perfCase) (time.Duration, int) {
	runs := perfRuns
	if n, err := strconv.Atoi(os.Getenv("REFLIB_PERF_RUNS")); err == nil && n > 0 {
		runs = n
	}
	if pc.write {
		runs = 1
	}
	var took []time.Duration
	for range runs {
		start := time.Now()
		if err := pc.do(l); err != nil {
			t.Fatalf("%s: %v", pc.name, err)
		}
		took = append(took, time.Since(start))
	}
	sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
	return took[len(took)/2], runs
}

// planText is the plan of a statement, one step a line.
func planText(l *Library, q string) string {
	rows, err := l.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+q)
	if err != nil {
		return "      plan: " + err.Error()
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			return "      plan: " + err.Error()
		}
		out = append(out, fmt.Sprintf("      %d/%d %s", id, parent, detail))
	}
	return strings.Join(out, nl)
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// perfCases are the hot paths: the grid, a site, the sidebar's counts and
// batches, search, and an answer in the review screen.
func perfCases(t *testing.T, l *Library) []perfCase {
	sites := []string{"pixiv", "civitai", c.SiteUnknown}
	cases := []perfCase{
		{"grid: whole library, newest first", false, func(l *Library) error {
			_, err := l.QueryDated(ctx, c.Query{WholeLibrary: true})
			return err
		}},
	}
	for _, site := range sites {
		cases = append(cases, perfCase{"by site " + site + ": list", false, func(l *Library) error {
			_, err := l.QueryDated(ctx, c.Query{Site: site})
			return err
		}}, perfCase{"by site " + site + ": tags in view", false, func(l *Library) error {
			_, err := l.CountTagUsesIn(ctx, c.Query{Site: site})
			return err
		}})
	}
	cases = append(cases, sidebarCases()...)
	cases = append(cases, searchCases()...)
	cases = append(cases, reviewCases(t, l)...)
	cases = append(cases, scanCases()...)
	return append(cases, writeCases()...)
}

// writeCases are single writes the owner makes, or the background reads.
func writeCases() []perfCase {
	files := make([]c.FileID, 50)
	for i := range files {
		files[i] = c.FileID(2000 + i*11)
	}
	return []perfCase{
		{"tags: confirm a tag on 50 files", true, func(l *Library) error {
			return l.SetState(ctx, 0, files, 7, c.TagConfirmed)
		}},
		{"tags: make a tag", true, func(l *Library) error {
			_, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "made in the perf test"})
			return err
		}},
		{"sources: read one file", true, func(l *Library) error {
			return l.SaveSourceRead(ctx, c.SourceRead{File: 3001, Version: "perf", Site: "pixiv", Sources: []c.Source{{
				Site: "pixiv", PostURL: "https://pixiv.example/post/perf", MediaURL: "https://pixiv.example/media/perf",
			}}})
		}},
	}
}

func sidebarCases() []perfCase {
	return []perfCase{
		{"grid: 200 rows with their tags", false, func(l *Library) error {
			ids := make([]c.FileID, 200)
			for i := range ids {
				ids[i] = c.FileID(1000 + i*7)
			}
			if _, err := l.Files(ctx, ids); err != nil {
				return err
			}
			_, err := l.TagsOf(ctx, ids)
			return err
		}},
		{"sidebar: site counts", false, func(l *Library) error { _, err := l.SiteCounts(ctx, c.NsfwAll); return err }},
		{"sidebar: newest 6 batches", false, func(l *Library) error { _, _, err := l.BatchPage(ctx, 0, 6, c.NsfwAll); return err }},
		{"sidebar: 500 batches", false, func(l *Library) error { _, _, err := l.BatchPage(ctx, 0, 500, c.NsfwAll); return err }},
		{"sidebar: tag uses (tag list)", false, func(l *Library) error {
			_, err := l.CountTagsIn(ctx, c.Query{})
			return err
		}},
		{"sidebar: tags in view, suggested too (whole library)", false, func(l *Library) error {
			_, err := l.CountTagUsesIn(ctx, c.Query{WholeLibrary: true})
			return err
		}},
		{"sidebar: review counts", false, func(l *Library) error { _, err := l.ReviewCounts(ctx, c.NsfwAll); return err }},
		{"tag manager: suggested uses", false, func(l *Library) error { _, err := l.SuggestedCounts(ctx, c.NsfwAll); return err }},
		{"counts: a round of a merge (review, tags in view, suggested)", false, countRound},
	}
}

// scanCases are the background reads of the scanner and the hasher: a
// folder's names to find the files gone, the new files with a missing
// file's size, and a page of the hasher's sweep from its start and from
// the middle.
func scanCases() []perfCase {
	page := func(after c.HashCursor) func(l *Library) error {
		return func(l *Library) error {
			_, err := l.Unhashed(ctx, []string{"png", "jpg", "webp"}, 1<<30, after, 1000)
			return err
		}
	}
	return []perfCase{
		{"scan: the names of a folder", false, func(l *Library) error { _, err := l.FileNames(ctx, 2); return err }},
		{"hash: the new files with a missing twin", false, func(l *Library) error {
			_, err := l.UnhashedTwins(ctx, []string{"png", "jpg", "webp"})
			return err
		}},
		{"hash: the first page", false, page(c.HashCursor{})},
		{"hash: a page from the middle", false, page(c.HashCursor{Size: 1 << 20, ID: 75000})},
	}
}

// The plans of the scanner's and the hasher's reads on the seeded library,
// with its statistics: each reads its own index, not every file, and the
// hasher's page is not sorted. A check of the plans only, no timing.
func TestScanPlansOnTheSeededLibrary(t *testing.T) {
	src := os.Getenv("REFLIB_PERF_DB")
	if src == "" {
		t.Skip("REFLIB_PERF_DB names no seeded library.db")
	}
	l := openPerfCopy(t, src)
	skip := []string{"png", "jpg", "webp"}
	names := planOf(t, l, fileNamesQuery(l.db.NewSelect().Model((*fileNameRow)(nil)), 2))
	if strings.Contains(names, "SCAN f") {
		t.Errorf("a folder's names are read by a scan:\n%s", names)
	}
	twins := planOf(t, l, twinsQuery(l.db.NewSelect().Model((*fileRow)(nil)), skip))
	wantPlan(t, twins, "files_missing", "files_unhashed")
	page := planOf(t, l, unhashedQuery(l.db.NewSelect().Model((*fileRow)(nil)), skip, 1<<30, c.HashCursor{Size: 1 << 20, ID: 75000}, 1000))
	wantPlan(t, page, "files_unhashed")
	if strings.Contains(page, "TEMP B-TREE") {
		t.Errorf("the hasher's page is sorted:\n%s", page)
	}
}

// The plan of a page's small pictures on the Batches tab (board 57) on
// the seeded library, with its statistics: each batch's members by its
// index and each file by its key. A check of the plan only, no timing.
func TestBatchPicturesPlanOnTheSeededLibrary(t *testing.T) {
	src := os.Getenv("REFLIB_PERF_DB")
	if src == "" {
		t.Skip("REFLIB_PERF_DB names no seeded library.db")
	}
	l := openPerfCopy(t, src)
	page := make([]int64, 200)
	for i := range page {
		page[i] = int64(1 + i*13)
	}
	plan := planOf(t, l, batchPicturesQuery(l.db, page, 4, c.NsfwAll))
	wantPlan(t, plan, "INDEX batch_files_batch (batch_id=?)", "SEARCH f USING INTEGER PRIMARY KEY")
	if strings.Contains(plan, "SCAN f") {
		t.Errorf("the pictures read every file:\n%s", plan)
	}
}

func searchCases() []perfCase {
	return []perfCase{
		{"search: one word", false, func(l *Library) error {
			_, err := l.QueryDated(ctx, c.Query{WholeLibrary: true, Words: []c.SearchWord{{Text: "general"}}})
			return err
		}},
		{"search: tag across the library", false, func(l *Library) error {
			_, err := l.QueryDated(ctx, c.Query{WholeLibrary: true, AllTags: []c.TagID{5}})
			return err
		}},
	}
}

// reviewCases list the groups and answer the largest suggestion group,
// as the review screen does, then read what the screen reads again.
func reviewCases(t *testing.T, l *Library) []perfCase {
	var cases []perfCase
	for _, kind := range []c.ReviewKind{c.ReviewSuggested, c.ReviewUnsure, c.ReviewConflict, c.ReviewUnresolved} {
		cases = append(cases, perfCase{"review: groups " + string(kind), false, func(l *Library) error {
			_, _, err := l.ReviewGroups(ctx, kind, c.ReviewFilter{}, 0, 100)
			return err
		}})
	}
	groups, _, err := l.ReviewGroups(ctx, c.ReviewSuggested, c.ReviewFilter{}, 5, 1)
	testkit.Must(t, err)
	entries, err := l.ReviewGroupFiles(ctx, c.ReviewSuggested, groups[0].Key)
	testkit.Must(t, err)
	files := conv.Map(entries, func(e c.ReviewEntry) c.FileID { return e.File })
	tag := c.ReviewKeyTags(groups[0].Key)[0]
	return append(cases,
		perfCase{fmt.Sprintf("review: group files (%d)", len(files)), false, func(l *Library) error {
			_, err := l.ReviewGroupFiles(ctx, c.ReviewSuggested, groups[0].Key)
			return err
		}},
		perfCase{fmt.Sprintf("review: confirm %d files", len(files)), true, func(l *Library) error {
			step, err := l.NewStep(ctx, c.StepInfo{Action: "review.confirm", Files: len(files)})
			if err != nil {
				return err
			}
			return l.SettleTags(ctx, step, files, []c.TagDecision{{Tag: tag, State: c.TagConfirmed}})
		}},
		perfCase{"review: merge inputs of those files", true, func(l *Library) error {
			due, err := l.MergeDue(ctx, 500)
			if err != nil {
				return err
			}
			_, err = l.MergeInputs(ctx, conv.Map(due, func(m c.MergeTicket) c.FileID { return m.File }))
			return err
		}},
		perfCase{"review: index those files again", true, func(l *Library) error {
			_, err := search.IndexChunk(ctx, l, 500)
			return err
		}},
	)
}

// countRound is what the count service counts again once a second while
// the merge runs (ADR 0051 §5): the merge marks suggestions and review, so
// the review counts, the tags in the view read last and the suggested uses.
func countRound(l *Library) error {
	if _, err := l.ReviewCounts(ctx, c.NsfwAll); err != nil {
		return err
	}
	if _, err := l.CountTagUsesIn(ctx, c.Query{WholeLibrary: true}); err != nil {
		return err
	}
	_, err := l.SuggestedCounts(ctx, c.NsfwAll)
	return err
}
