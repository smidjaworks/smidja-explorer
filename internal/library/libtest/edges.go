package libtest

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The cases where the two stores could part ways: case folding beyond
// ASCII, a statement that fails halfway, a repeated ID, a limit of zero.

func testWordsMatchNamesInAnyCase(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	dir, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveFile(ctx, a, dir.ID, "Ärger im Atelier.png", c.KindImage))
	testkit.Must(t, l.MoveFile(ctx, b, dir.ID, "ÉTUDE.png", c.KindImage))
	testkit.Same(t, "lower-case word, upper-case name", query(t, l, c.Query{Words: words("ärger")}), []c.FileID{a})
	testkit.Same(t, "upper-case word, upper-case name", query(t, l, c.Query{Words: words("ÉTUDE")}), []c.FileID{b})
	testkit.Same(t, "lower-case word, upper-case name", query(t, l, c.Query{Words: words("étude")}), []c.FileID{b})
}

func testEvidenceIsAllOrNothing(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	err := l.PutEvidence(ctx, []c.Evidence{
		{File: a, Producer: c.ProducerTagger, Kind: c.EvidenceRawTags},
		{File: 9999, Producer: c.ProducerTagger, Kind: c.EvidenceRawTags},
	})
	if !errors.Is(err, c.ErrNoRow) {
		t.Fatalf("evidence for an unknown file: got %v, want ErrNoRow", err)
	}
	got, err := l.EvidenceFor(ctx, a)
	testkit.Must(t, err)
	if len(got) != 0 {
		t.Errorf("a failed PutEvidence wrote %d rows; want none", len(got))
	}
}

func testBatchCountsEachFileOnce(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	id, err := l.CreateBatch(ctx, c.Batch{Site: "x"}, []c.FileID{a, a, b, 9999})
	testkit.Must(t, err)
	batches, err := l.Batches(ctx)
	testkit.Must(t, err)
	if len(batches) != 1 || batches[0].ID != id || batches[0].FileCount != 2 {
		t.Errorf("got %+v, want one batch of 2 files", batches)
	}
}

func testFailedJobsWithLimitZero(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	testkit.Must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	testkit.Must(t, l.Fail(ctx, jobFor(t, l, a).ID, "broken"))
	got, err := l.FailedJobs(ctx, c.JobThumbnail, 0)
	testkit.Must(t, err)
	if len(got) != 0 {
		t.Errorf("limit 0: got %d jobs, want none", len(got))
	}
	got, err = l.FailedJobs(ctx, c.JobThumbnail, -1)
	testkit.Must(t, err)
	if len(got) != 1 {
		t.Errorf("limit -1: got %d jobs, want every one", len(got))
	}
}

// A source, a tag the owner confirmed or rejected keep a folder from the
// prune; a tag that was only suggested does not.
func testPruneKeepsSourcesAndTheOwnersTags(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	names := []string{"sourced", "confirmed", "rejected", "suggested"}
	for _, n := range names {
		testkit.Must(t, l.UpsertScan(ctx, p("/p/"+n), []c.ScanEntry{entry(n+".png", 1, t0)}))
	}
	ids := query(t, l, c.Query{Order: oldestFirst})
	byName := map[string]c.FileID{}
	files, err := l.Files(ctx, ids)
	testkit.Must(t, err)
	for _, f := range files {
		byName[strings.TrimSuffix(f.Name, ".png")] = f.ID
	}
	src, err := l.PutSource(ctx, c.Source{Site: "x", PostURL: "https://x/1"})
	testkit.Must(t, err)
	testkit.Must(t, l.LinkSource(ctx, byName["sourced"], src))
	tag, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "t"})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{byName["confirmed"]}, tag, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{byName["rejected"]}, tag, c.TagRejected))
	testkit.Must(t, saveMerge(l, byName["suggested"], c.MergeResult{Assignments: []c.TagAssignment{
		{Tag: tag, Confidence: 0.5, Producers: []string{c.ProducerTagger}},
	}}))

	removed, err := l.PruneVisited(ctx, t0.Add(time.Hour), nil)
	testkit.Must(t, err)
	testkit.Same(t, "removed", removed, []c.FileID{byName["suggested"]})
	for _, n := range names[:3] {
		if !hasDir(t, l, "p", n) {
			t.Errorf("the folder %s was pruned", n)
		}
	}
}

// A source stored under an ID of its own is not overwritten by the next new
// one.
func testSourceWithAGivenID(t *testing.T, l Store) {
	given, err := l.PutSource(ctx, c.Source{ID: 5, Site: "given"})
	testkit.Must(t, err)
	if given != 5 {
		t.Fatalf("ID %d; want 5", given)
	}
	for range 6 {
		next, err := l.PutSource(ctx, c.Source{Site: "next"})
		testkit.Must(t, err)
		if next == given {
			t.Fatalf("a new source took the ID %d", given)
		}
	}
	a, _, _ := fill(t, l)
	testkit.Must(t, l.LinkSource(ctx, a, given))
	got, err := l.SourcesOf(ctx, a)
	testkit.Must(t, err)
	if len(got) != 1 || got[0].Site != "given" {
		t.Errorf("source 5 is %+v; want the one stored under it", got)
	}
}

// EnsureDirs gives each folder what EnsureDir would: its row, created with
// its parents when new, back from missing, and its library mark worked out
// through the folders above.
func testEnsureDirsIsEnsureDirForEach(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	lib, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetLibrary(ctx, lib.ID, true))
	out, err := l.EnsureDir(ctx, p("/lib/out"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetExcluded(ctx, out.ID, c.ExcludedBySetting))
	gone, err := l.EnsureDir(ctx, p("/lib/gone"))
	testkit.Must(t, err)
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{gone.ID}))

	now = t0.Add(time.Hour)
	paths := []string{p("/lib/gone"), p("/lib/new/deep"), p("/lib/out/below"), p("/other/x"), p("/LIB/Gone")}
	got, err := l.EnsureDirs(ctx, paths)
	testkit.Must(t, err)
	if len(got) != len(paths) {
		t.Fatalf("got %d folders for %d paths", len(got), len(paths))
	}
	wantLibrary := []bool{true, true, false, false, true}
	for i, d := range got {
		one, err := l.Dir(ctx, d.ID)
		testkit.Must(t, err)
		if !reflect.DeepEqual(d, one) {
			t.Errorf("%s: EnsureDirs gave %+v, Dir gives %+v", paths[i], d, one)
		}
		if d.Library != wantLibrary[i] || d.Missing {
			t.Errorf("%s: library %v, missing %v; want library %v, not missing", paths[i], d.Library, d.Missing, wantLibrary[i])
		}
	}
	if got[0].ID != gone.ID || got[4].ID != gone.ID {
		t.Errorf("the folder that was missing got a new row: %d, %d, want %d", got[0].ID, got[4].ID, gone.ID)
	}
	if !got[0].VisitedAt.Equal(t0) || !got[1].VisitedAt.Equal(now) {
		t.Errorf("visits %v and %v; a known row keeps its visit, a new one is visited now", got[0].VisitedAt, got[1].VisitedAt)
	}
	if !hasDir(t, l, "lib", "new") {
		t.Errorf("the parent of a new folder was not made")
	}
	if none, err := l.EnsureDirs(ctx, nil); err != nil || len(none) != 0 {
		t.Errorf("no paths: %v, %v", none, err)
	}
}
