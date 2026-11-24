package sqlitelib

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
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
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	entries := make([]c.ScanEntry, n)
	for i := range entries {
		at := base.Add(time.Duration(i) * time.Second)
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("pic-%06d.png", i), Kind: c.KindImage, Size: int64(i), CreatedAt: at, ModifiedAt: at}
	}
	dir := filepath.Join(t.TempDir(), "big")
	must(t, lib.UpsertScan(ctx, dir, entries))
	d, err := lib.EnsureDir(ctx, dir)
	must(t, err)

	timed := func(what string, fn func()) {
		start := time.Now()
		fn()
		t.Logf("%-32s %v", what, time.Since(start).Round(time.Millisecond))
	}
	var ids []c.FileID
	q := c.Query{Dirs: []c.DirID{d.ID}, Recursive: true, Kinds: []c.MediaKind{c.KindImage}, Unprobed: true}
	timed("unprobed images", func() {
		ids, err = lib.QueryIDs(ctx, q)
		must(t, err)
	})
	if len(ids) != n {
		t.Fatalf("unprobed: %d, want %d", len(ids), n)
	}
	jobs := make([]c.Job, n)
	for i, id := range ids {
		jobs[i] = c.Job{File: id, Kind: c.JobThumbnail}
	}
	timed("ensure, first time", func() { must(t, lib.Ensure(ctx, jobs, false)) })
	timed("ensure again, at every start", func() { must(t, lib.Ensure(ctx, jobs, false)) })
	var counts c.JobCounts
	timed("count", func() {
		counts, err = lib.CountJobs(ctx, c.JobThumbnail)
		must(t, err)
	})
	if counts.Pending != n {
		t.Fatalf("pending: %d, want %d", counts.Pending, n)
	}
	thumb := []c.JobKind{c.JobThumbnail}
	timed("take 16, ten times", func() {
		for range 10 {
			got, err := lib.Take(ctx, thumb, 16)
			must(t, err)
			for _, j := range got {
				must(t, lib.Complete(ctx, j.ID))
			}
		}
	})
}
