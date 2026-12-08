package app

import (
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/conv"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The whole-library switch at a start (board 97): the description model's
// jobs an earlier run made for the whole library, before the switch or
// while it was on, are not worked through while it is off; what is asked
// still is.

// backlogCaptions are the description model's jobs of the files at the
// backlog's priority, as the filler of an earlier run made them.
func (r *modelRig) backlogCaptions(t *testing.T, files []c.FileID) {
	t.Helper()
	jobs := conv.Map(files, func(f c.FileID) c.Job {
		return c.Job{File: f, Kind: c.JobDescribe, Producer: c.ProducerCaptioner, Model: captionerID, Priority: c.PriorityBacklog}
	})
	must(t, r.lib.Ensure(tctx, jobs, false))
}

// captionJobsLeft are the description model's jobs pending or running.
func (r *modelRig) captionJobsLeft(t *testing.T) int {
	t.Helper()
	counts, err := r.lib.CountModelJobs(tctx, c.ProducerCaptioner, captionerID)
	must(t, err)
	return counts.Pending + counts.Running
}

func TestAStartWithTheSwitchOffDescribesOnlyWhatIsAsked(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 5)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.backlogCaptions(t, r.files)
	r.describe.loadDescribeAll(tctx) // as at a start: no switch stored, off
	r.describe.Start()
	t.Cleanup(r.describe.Stop)
	_, err := r.describe.Now(tctx, r.files[2:3])
	must(t, err)
	eventually(t, "the asked picture is described", func() bool { return len(r.described()) > 0 })
	eventually(t, "the line is empty", func() bool { return r.captionJobsLeft(t) == 0 })
	if got := r.described(); len(got) != 1 || got[0] != r.files[2] {
		t.Errorf("described %v; want only the asked %v", got, r.files[2])
	}
}

func TestATurnEndsTheJobsNobodyAskedFor(t *testing.T) {
	t.Parallel()
	r := offRig(t, 3)
	r.backlogCaptions(t, r.files) // made after the start, as by a path that missed the switch
	r.drainAsks(t)
	if got := r.described(); len(got) != 0 {
		t.Errorf("described %v unasked", got)
	}
	if n := r.captionJobsLeft(t); n != 0 {
		t.Errorf("%d jobs nobody asked for left", n)
	}
}

func TestSwitchingOffDropsTheWholeLibrarysJobs(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.backlogCaptions(t, r.files)
	must(t, r.describe.SetDescribeAll(tctx, false))
	if n := r.captionJobsLeft(t); n != 0 {
		t.Errorf("%d of the whole library's jobs left with the switch off", n)
	}
}

// The walk over the whole library, which Suggest tags' estimate
// (PlanLibrary) and the matcher's filler read, runs on SQLite. It once
// named a model with a NUL in it, which bun cannot put in SQL: the query
// failed with `unrecognized token: "!"` and the estimate with an internal
// error.
func TestTheLibraryWalkRunsOnSQLite(t *testing.T) {
	t.Parallel()
	lib, err := sqlitelib.Open(tctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	must(t, err)
	t.Cleanup(func() { _ = lib.Close() })
	_, files := settledImages(t, lib, 3)
	d := NewDescribe(lib, vectors.NewMemory(), nil, platformtest.NewFake(), aRun())
	var walked []c.FileID
	for after := c.FileID(0); ; {
		chunk, next, err := d.libraryChunk(tctx, after)
		must(t, err)
		walked = append(walked, chunk...)
		if next == 0 {
			break
		}
		after = next
	}
	if !slices.Equal(walked, files) {
		t.Errorf("walked %d files; want all %d", len(walked), len(files))
	}
}
