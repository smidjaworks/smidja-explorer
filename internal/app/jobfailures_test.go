package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// failEvery makes the jobs and has every one fail for good.
func failEvery(t *testing.T, bt *backlogTest, jobs []c.Job) {
	t.Helper()
	ctx := tctx
	if err := bt.lib.Ensure(ctx, jobs, false); err != nil {
		t.Fatal(err)
	}
	taken, err := bt.lib.Take(ctx, []c.JobKind{c.JobThumbnail, c.JobDescribe}, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range taken {
		if err := bt.lib.Fail(ctx, j.ID, c.ErrDecodeFailed); err != nil {
			t.Fatal(err)
		}
	}
}

// settled has the file read with an MD5 of its own and claimed: its
// describe jobs may be made.
func settled(t *testing.T, bt *backlogTest, f c.File) {
	t.Helper()
	ctx := tctx
	if err := bt.lib.SetProbe(ctx, f.ID, c.ProbeInfo{Width: 4, Height: 3, MD5: "md5-" + f.Name}); err != nil {
		t.Fatal(err)
	}
	if _, err := bt.lib.ClaimNew(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
}

func TestFailuresAreListedByKindByModelAndAll(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	files := bt.files(t)
	a, b := files["a.png"], files["c.jpg"]
	settled(t, bt, a)
	settled(t, bt, b)
	failEvery(t, bt, []c.Job{
		{File: a.ID, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "pixai"},
		{File: b.ID, Kind: c.JobDescribe, Producer: c.ProducerEmbedder, Model: "siglip"},
	}) // and the 3 thumbnails queued by the walk
	jobs := NewJobService(bt.core)
	kinds := func(kind string) []string {
		t.Helper()
		got, err := jobs.Failures(kind, 50)
		if err != nil {
			t.Fatal(err)
		}
		out := conv.Map(got, func(f api.JobFailure) string { return f.Kind })
		slices.Sort(out)
		return out
	}
	if got := kinds(""); len(got) != 3 || got[0] != "thumbnail" {
		t.Errorf("the thumbnails: %v", got)
	}
	if got := kinds("describe:pixai"); !slices.Equal(got, []string{"describe:pixai"}) {
		t.Errorf("one model's: %v", got)
	}
	if got := kinds("all"); len(got) != 5 || got[0] != "describe:pixai" || got[1] != "describe:siglip" {
		t.Errorf("every kind: %v", got)
	}
	if got, _ := jobs.Failures("all", 2); len(got) != 2 {
		t.Errorf("at most 2: %d", len(got))
	}

	if err := jobs.RetryFailed("describe:pixai"); err != nil {
		t.Fatal(err)
	}
	if got := kinds("all"); len(got) != 4 || slices.Contains(got, "describe:pixai") {
		t.Errorf("after retrying one model's: %v", got)
	}
	if err := jobs.RetryFailed("all"); err != nil {
		t.Fatal(err)
	}
	if got := kinds("all"); len(got) != 0 {
		t.Errorf("after Retry all: %v", got)
	}
}

func TestRetryFilesPutsBackOnlyThePickedFailuresFirst(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	files := bt.files(t)
	a, b := files["a.png"], files["c.jpg"]
	settled(t, bt, a)
	settled(t, bt, b)
	failEvery(t, bt, []c.Job{
		{File: a.ID, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "pixai"},
		{File: b.ID, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "pixai"},
	}) // and the 3 thumbnails queued by the walk
	jobs := NewJobService(bt.core)
	err := jobs.RetryFiles([]api.RetryFile{
		{File: int64(a.ID), Kind: "describe:pixai"},
		{File: int64(b.ID), Kind: "thumbnail"},
		{File: int64(b.ID), Kind: "describe:other"}, // no such failure: left alone
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := jobs.Failures("all", 50)
	if err != nil {
		t.Fatal(err)
	}
	left := conv.Map(got, func(f api.JobFailure) string { return f.Kind + ":" + f.Name })
	slices.Sort(left)
	if len(left) != 3 || slices.Contains(left, "describe:pixai:a.png") || slices.Contains(left, "thumbnail:c.jpg") {
		t.Errorf("left failed: %v", left)
	}
	pending, err := bt.lib.Take(tctx, []c.JobKind{c.JobThumbnail, c.JobDescribe}, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range pending {
		if j.Attempts != 0 || j.Priority < c.PrioritySelection {
			t.Errorf("put back %v with %d tries at priority %d", j.Kind, j.Attempts, j.Priority)
		}
	}
	if len(pending) != 2 {
		t.Errorf("put back %d jobs, want 2", len(pending))
	}
}

func TestPermanentFailuresAreSetAsideAndPutBack(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	files := bt.files(t)
	a := files["a.png"]
	settled(t, bt, a)
	failEvery(t, bt, []c.Job{{File: a.ID, Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: "pixai"}})
	jobs := NewJobService(bt.core)
	n, err := jobs.SetAside("")
	if err != nil || n != 3 {
		t.Fatalf("set aside %d, %v; want the 3 thumbnails, failed to decode", n, err)
	}
	if got, _ := jobs.Failures("all", 50); len(got) != 1 || got[0].Kind != "describe:pixai" {
		t.Errorf("listed after the thumbnails were set aside: %+v", got)
	}
	if aside, _ := jobs.SetAsideCount(); aside != 3 {
		t.Errorf("set aside count %d, want 3", aside)
	}
	if n, _ := jobs.SetAside("describe:siglip"); n != 0 {
		t.Errorf("another model's set aside %d", n)
	}
	if n, err := jobs.RetrySetAside(); err != nil || n != 3 {
		t.Errorf("put back %d, %v", n, err)
	}
	if aside, _ := jobs.SetAsideCount(); aside != 0 {
		t.Errorf("set aside after putting back: %d", aside)
	}
}
