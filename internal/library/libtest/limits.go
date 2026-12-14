package libtest

import (
	"fmt"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/palette"
	"reflib/internal/testkit"
)

// The rule of every limit (contracts.Library, review GS-2): at most that
// many, none for 0, all of them for a negative limit, the same in both
// stores and never a panic.

var limitTests = map[string]func(*testing.T, Store){
	"ALimitOfZeroListsNoneAndANegativeOneAll": testALimitOfZeroListsNoneAndANegativeOneAll,
	"AnOffsetWithAnyLimitReads":               testAnOffsetWithAnyLimitReads,
}

// limited is one paged method, called with a limit; it returns how many
// it listed.
type limited struct {
	name string
	list func(l Store, limit int) (int, error)
}

func lengthOf[T any](rows []T, err error) (int, error) { return len(rows), err }

var limitedMethods = []limited{
	{"Unhashed", func(l Store, n int) (int, error) { return lengthOf(l.Unhashed(ctx, nil, 0, c.HashCursor{}, n)) }},
	{"FailedJobs", func(l Store, n int) (int, error) { return lengthOf(l.FailedJobs(ctx, c.JobThumbnail, n)) }},
	{"MergeDue", func(l Store, n int) (int, error) { return lengthOf(l.MergeDue(ctx, n)) }},
	{"ClassifierDue", func(l Store, n int) (int, error) { return lengthOf(l.ClassifierDue(ctx, n)) }},
	{"EvidenceAfter", func(l Store, n int) (int, error) { return lengthOf(l.EvidenceAfter(ctx, c.ProducerTagger, 0, n)) }},
	{"Unpaletted", func(l Store, n int) (int, error) {
		return lengthOf(l.Unpaletted(ctx, palette.Version, []string{"png"}, 0, n))
	}},
	{"ReviewItems", func(l Store, n int) (int, error) { return lengthOf(l.ReviewItems(ctx, c.ReviewUnresolved, n)) }},
	{"ReviewGroups", func(l Store, n int) (int, error) {
		groups, _, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{}, 0, n)
		return len(groups), err
	}},
	{"BatchPage", func(l Store, n int) (int, error) {
		page, _, err := l.BatchPage(ctx, 0, n, c.NsfwAll)
		return len(page), err
	}},
	{"Steps", func(l Store, n int) (int, error) { return lengthOf(l.Steps(ctx, n)) }},
}

// seedLimits makes three of each thing a paged method lists.
func seedLimits(t *testing.T, l Store) {
	t.Helper()
	files := libFiles(t, l, 3)
	tags := makeTags(t, l, "a", "b", "c")
	var rows []c.Evidence
	for i, f := range files {
		hashed(t, l, "/lib", fmt.Sprintf("h%d.png", i), 10, "", 0)
		testkit.Must(t, l.Ensure(ctx, []c.Job{{File: f, Kind: c.JobThumbnail}}, false))
		testkit.Must(t, l.Fail(ctx, jobFor(t, l, f).ID, "broken"))
		rows = append(rows, rawRow(f, c.ProducerTagger))
		item := c.ReviewItem{Kind: c.ReviewUnresolved, Type: c.TagArtist, Key: fmt.Sprintf("name%d", i), Score: 0.8}
		testkit.Must(t, saveMerge(l, f, c.MergeResult{Review: []c.ReviewItem{item}}))
		_, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv", StartedAt: t0}, []c.FileID{f})
		testkit.Must(t, err)
		step := newStep(t, l, "file.note")
		testkit.Must(t, l.SetNote(ctx, step, f, fmt.Sprintf("note %d", i)))
	}
	testkit.Must(t, l.PutEvidence(ctx, rows))
	testkit.Must(t, l.MarkMergeDue(ctx, files, false))
	testkit.Must(t, l.MarkClassifierDue(ctx, tags))
}

func testALimitOfZeroListsNoneAndANegativeOneAll(t *testing.T, l Store) {
	seedLimits(t, l)
	for _, m := range limitedMethods {
		counts := map[int]int{}
		for _, limit := range []int{0, 1, -1, -5, 1000} {
			n, err := m.list(l, limit)
			testkit.Must(t, err)
			counts[limit] = n
		}
		if counts[0] != 0 || counts[1] != 1 || counts[-1] < 2 || counts[-1] != counts[1000] || counts[-5] != counts[-1] {
			t.Errorf("%s: listed %v by limit; want none for 0, one for 1, all for a negative limit", m.name, counts)
		}
	}
}

// A page from an offset with no limit, or a limit of 0, is still SQL
// SQLite reads: Bun writes no LIMIT for either.
func testAnOffsetWithAnyLimitReads(t *testing.T, l Store) {
	seedLimits(t, l)
	for limit, want := range map[int]int{0: 0, -1: 2} { // three of each, from the second
		groups, _, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{}, 1, limit)
		testkit.Must(t, err)
		page, _, err := l.BatchPage(ctx, 1, limit, c.NsfwAll)
		testkit.Must(t, err)
		if len(groups) != want || len(page) != want {
			t.Errorf("from 1, limit %d: %d groups and %d batches, want %d", limit, len(groups), len(page), want)
		}
	}
}
