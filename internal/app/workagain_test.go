package app

import (
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// failOnce makes the job and has it fail for good.
func (r *modelRig) failOnce(t *testing.T, job c.Job) {
	t.Helper()
	must(t, r.lib.Ensure(tctx, []c.Job{job}, false))
	taken, err := r.lib.Take(tctx, []c.JobKind{job.Kind}, 1)
	must(t, err)
	if len(taken) != 1 {
		t.Fatalf("took %d jobs of %s", len(taken), job.Kind)
	}
	must(t, r.lib.Fail(tctx, taken[0].ID, c.ErrDecodeFailed))
}

// oneJob is the file's only job of the kind.
func (r *modelRig) oneJob(t *testing.T, kind c.JobKind, file c.FileID) c.Job {
	t.Helper()
	got, err := r.lib.JobsFor(tctx, kind, []c.FileID{file})
	must(t, err)
	if len(got) != 1 {
		t.Fatalf("%d jobs of %s, want one: %+v", len(got), kind, got)
	}
	return got[0]
}

// Try again on a row of Processed files puts the work that failed back in
// its own line, first in it, whichever kind of work the row is.
func TestFailedWorkTriedAgainGoesFirstInItsLine(t *testing.T) {
	t.Parallel()
	for name, row := range map[string]struct {
		lane string // the row's kind
		job  c.Job
	}{
		"a thumbnail by its lane": {api.LaneThumbnail, c.Job{Kind: c.JobThumbnail}},
		"a thumbnail by its job":  {string(c.JobThumbnail), c.Job{Kind: c.JobThumbnail}},
		"a tagger's":              {string(c.JobDescribe), c.Job{Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: pixaiID}},
		"a match":                 {string(c.JobMatch), c.Job{Kind: c.JobMatch, Producer: c.ProducerMatcher, Model: captionerID}},
		"new names":               {string(c.JobResolve), c.Job{Kind: c.JobResolve, Producer: c.ProducerResolver, Model: captionerID}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newModelRig(t, 1)
			r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
			r.install(t, captionerInfo(), c.RoleCaptionerImage)
			file := r.files[0]
			row.job.File, row.job.Priority = file, c.PriorityBacklog
			r.failOnce(t, row.job)
			must(t, NewWorkService(r.core).TryAgain(int64(file), row.lane, row.job.Model))
			got := r.oneJob(t, row.job.Kind, file)
			if got.State != c.JobPending || got.Priority != c.PrioritySelection || got.Producer != row.job.Producer || got.Model != row.job.Model {
				t.Errorf("tried again: %+v", got)
			}
		})
	}
}

// A description tried again is asked for as Describe now asks: one written
// already is written again.
func TestADescriptionTriedAgainIsWrittenAgain(t *testing.T) {
	t.Parallel()
	r := offRig(t, 2)
	again := func() {
		must(t, NewWorkService(r.core).TryAgain(int64(r.files[0]), string(c.JobDescribe), captionerID))
	}
	for want := 1; want <= 2; want++ {
		again()
		r.drainAsks(t)
		if got := r.described(); len(got) != want || got[want-1] != r.files[0] {
			t.Fatalf("described %v after %d times", got, want)
		}
	}
}

// A row that cannot be tried again, its model in no role now, is said, and
// the rows picked with it go back all the same.
func TestRowsPickedWithOneThatCannotBeTriedStillGo(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	kind := string(c.JobDescribe)
	err := NewWorkService(r.core).Retry([]api.WorkAgain{
		{File: int64(r.files[0]), Kind: kind, Model: "gone"},
		{File: int64(r.files[1]), Kind: kind, Model: pixaiID},
	})
	if err == nil {
		t.Error("the row whose model is gone is not said")
	}
	left := jobs(t, r.lib)
	if len(left) != 1 || left[0].File != r.files[1] || left[0].Model != pixaiID {
		t.Errorf("the jobs made: %+v", left)
	}
}

// Without the models only a thumbnail can be made again.
func TestWithoutTheModelsOnlyAThumbnailIsTriedAgain(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	id := bt.files(t)["a.png"].ID
	svc := NewWorkService(bt.core)
	must(t, svc.TryAgain(int64(id), api.LaneThumbnail, ""))
	if svc.TryAgain(int64(id), string(c.JobDescribe), pixaiID) == nil {
		t.Error("a model's work was taken with no models")
	}
}
