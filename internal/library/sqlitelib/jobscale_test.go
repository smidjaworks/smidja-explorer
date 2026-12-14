package sqlitelib

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"
)

// The thumbnail backlog of a whole library: a job for each of 150,000
// files, what the backlog asks of the queue, and how long each takes. It
// prints timings and fails only on a wrong count.
func TestABacklogOfAWholeLibrary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	const n = 150_000
	lib := open(t)
	entries := manyImages(n)
	dir := filepath.Join(t.TempDir(), "big")
	testkit.Must(t, lib.UpsertScan(ctx, dir, entries))
	d, err := lib.EnsureDir(ctx, dir)
	testkit.Must(t, err)

	timed := func(what string, fn func()) { dbtest.Timed(t, what, 0, fn) }
	var ids []c.FileID
	q := c.Query{Dirs: []c.DirID{d.ID}, Recursive: true, Kinds: []c.MediaKind{c.KindImage}, Unprobed: true}
	timed("unprobed images", func() {
		ids, err = lib.QueryIDs(ctx, q)
		testkit.Must(t, err)
	})
	if len(ids) != n {
		t.Fatalf("unprobed: %d, want %d", len(ids), n)
	}
	jobs := make([]c.Job, n)
	for i, id := range ids {
		jobs[i] = c.Job{File: id, Kind: c.JobThumbnail}
	}
	timed("ensure, first time", func() { testkit.Must(t, lib.Ensure(ctx, jobs, false)) })
	timed("ensure again, at every start", func() { testkit.Must(t, lib.Ensure(ctx, jobs, false)) })
	var counts c.JobCounts
	timed("count", func() {
		counts, err = lib.CountJobs(ctx, c.JobThumbnail)
		testkit.Must(t, err)
	})
	if counts.Pending != n {
		t.Fatalf("pending: %d, want %d", counts.Pending, n)
	}
	thumb := []c.JobKind{c.JobThumbnail}
	timed("take 16, ten times", func() {
		for range 10 {
			got, err := lib.Take(ctx, thumb, 16)
			testkit.Must(t, err)
			for _, j := range got {
				testkit.Must(t, lib.Complete(ctx, j.ID))
			}
		}
	})
}
