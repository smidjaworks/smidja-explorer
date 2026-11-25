package libtest

import (
	"errors"
	"testing"

	c "reflib/internal/contracts"
)

// The cases where the two stores could part ways: case folding beyond
// ASCII, a statement that fails halfway, a repeated ID, a limit of zero.

func testTextMatchesNotesInAnyCase(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	must(t, l.SetNote(ctx, a, "Ärger im Atelier"))
	must(t, l.SetNote(ctx, b, "ÉTUDE"))
	same(t, "lower-case text, upper-case note", query(t, l, c.Query{Text: "ärger"}), []c.FileID{a})
	same(t, "upper-case text, upper-case note", query(t, l, c.Query{Text: "ÉTUDE"}), []c.FileID{b})
	same(t, "lower-case text, upper-case note", query(t, l, c.Query{Text: "étude"}), []c.FileID{b})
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
	must(t, err)
	if len(got) != 0 {
		t.Errorf("a failed PutEvidence wrote %d rows; want none", len(got))
	}
}

func testBatchCountsEachFileOnce(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	id, err := l.CreateBatch(ctx, c.Batch{Site: "x"}, []c.FileID{a, a, b, 9999})
	must(t, err)
	batches, err := l.Batches(ctx)
	must(t, err)
	if len(batches) != 1 || batches[0].ID != id || batches[0].FileCount != 2 {
		t.Errorf("got %+v, want one batch of 2 files", batches)
	}
}

func testFailedJobsWithLimitZero(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	must(t, l.Fail(ctx, jobFor(t, l, a).ID, "broken"))
	got, err := l.FailedJobs(ctx, c.JobThumbnail, 0)
	must(t, err)
	if len(got) != 0 {
		t.Errorf("limit 0: got %d jobs, want none", len(got))
	}
	got, err = l.FailedJobs(ctx, c.JobThumbnail, -1)
	must(t, err)
	if len(got) != 1 {
		t.Errorf("limit -1: got %d jobs, want every one", len(got))
	}
}
