package thumbwork

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/library/memlib"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/thumbs"
	"reflib/internal/thumbs/sqlitethumbs"

	c "reflib/internal/contracts"
)

func newSweeper(lib c.FileLookup, store c.ThumbStore) sweeper {
	return thumbSweeper(lib, store, func(ctx context.Context) error { return job.WaitWhile(ctx, nil) })
}

func TestTheSweepDeletesOrphansAndKeepsMissingFiles(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib, ids := sweepLib(t)
	store := thumbs.NewMemory()
	putThumbs(t, store, 100, ids...)
	putThumbs(t, store, 100, 9001, 9002)
	if err := store.PutPreview(ctx, 9003, "v", make([]byte, 50)); err != nil {
		t.Fatal(err)
	}
	if err := store.PutPreview(ctx, ids[1], "v", make([]byte, 50)); err != nil {
		t.Fatal(err)
	}
	run, err := newSweeper(lib, store).run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if run.Files != 3 || run.Bytes != 250 || run.At.IsZero() {
		t.Errorf("run: %+v; want 3 files, 250 bytes", run)
	}
	if got := storedIDs(t, store); !slices.Equal(got, ids) {
		t.Errorf("left: %v; want the three files of the library, the missing one too: %v", got, ids)
	}
	if _, ok, _ := store.GetPreview(ctx, ids[1], "v"); !ok {
		t.Error("the missing file lost its preview")
	}
}

func TestTheSweepPagesThroughMoreThanOneChunk(t *testing.T) {
	t.Parallel()
	lib, ids := sweepLib(t)
	store := thumbs.NewMemory()
	orphans := make([]c.FileID, 2*sweepChunk+10)
	for i := range orphans {
		orphans[i] = c.FileID(100 + i)
	}
	putThumbs(t, store, 1, orphans...)
	putThumbs(t, store, 1, ids[0])
	run, err := newSweeper(lib, store).run(tctx)
	if err != nil || run.Files != len(orphans) {
		t.Fatalf("run: %+v, %v; want %d files", run, err, len(orphans))
	}
	if got := storedIDs(t, store); !slices.Equal(got, ids[:1]) {
		t.Errorf("left: %v", got)
	}
}

func TestTheSweepWaitsWhileBackgroundWorkIsHeld(t *testing.T) {
	t.Parallel()
	lib, _ := sweepLib(t)
	store := thumbs.NewMemory()
	putThumbs(t, store, 1, 9001)
	var held atomic.Bool
	held.Store(true)
	s := newSweeper(lib, store)
	s.turn = func(ctx context.Context) error { return job.WaitWhile(ctx, held.Load) }

	ctx, cancel := context.WithTimeout(tctx, 300*time.Millisecond)
	defer cancel()
	if _, err := s.run(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("held: %v; want the deadline", err)
	}
	if got := storedIDs(t, store); len(got) != 1 {
		t.Fatalf("a held sweep deleted: %v", got)
	}
	held.Store(false)
	if run, err := s.run(tctx); err != nil || run.Files != 1 {
		t.Errorf("let go: %+v, %v", run, err)
	}
}

func TestTheSweepCompactsThumbsDB(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib, ids := sweepLib(t)
	store := dbtest.Opened(t, sqlitethumbs.Open, dbtest.Template(t, sqlitethumbs.Open, sqlitethumbs.FileName))
	putThumbs(t, store, 20_000, ids...)
	n := 60
	if testing.Short() {
		n = 15
	}
	orphans := make([]c.FileID, n)
	for i := range orphans {
		orphans[i] = c.FileID(1000 + i)
	}
	putThumbs(t, store, 20_000, orphans...)
	full, _ := store.Space(ctx)

	run, err := newSweeper(lib, store).run(ctx)
	if err != nil || run.Files != n || run.Bytes < int64(n)*20_000 {
		t.Fatalf("run: %+v, %v; want %d files and at least %d bytes", run, err, n, n*20_000)
	}
	got, _ := store.Space(ctx)
	if got.Free != 0 || got.Bytes > full.Bytes-int64(n)*20_000 {
		t.Errorf("thumbs.db after: %d bytes, %d free; was %d", got.Bytes, got.Free, full.Bytes)
	}
}

func TestCompactionIsWorthItForMuchRoomOrAFifth(t *testing.T) {
	t.Parallel()
	const mb = 1 << 20
	for _, tc := range []struct {
		bytes, free int64
		want        bool
	}{
		{0, 0, false},
		{10 * mb, 0, false},
		{10 * mb, 2 * mb, false}, // exactly a fifth
		{10 * mb, 2*mb + 1, true},
		{2000 * mb, 64 * mb, false},
		{2000 * mb, 64*mb + 1, true},
		{2000 * mb, 300 * mb, true},
	} {
		if got := worthCompacting(c.StoreSpace{Bytes: tc.bytes, Free: tc.free}); got != tc.want {
			t.Errorf("%d of %d free: %v; want %v", tc.free, tc.bytes, got, tc.want)
		}
	}
}

func TestACleanupIsDueOnceTheIntervalHasPassed(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	week := cleanupEvery[api.CleanupWeek]
	for _, tc := range []struct {
		what string
		last time.Time
		want bool
	}{
		{"never ran", time.Time{}, true},
		{"ran an hour ago", now.Add(-time.Hour), false},
		{"ran six days ago", now.Add(-6 * 24 * time.Hour), false},
		{"ran a week ago", now.Add(-week), true},
		{"the machine was off for a month", now.Add(-30 * 24 * time.Hour), true},
		{"the clock went back", now.Add(time.Hour), true},
	} {
		if got := job.Due(tc.last, now, week); got != tc.want {
			t.Errorf("%s: %v; want %v", tc.what, got, tc.want)
		}
	}
	if !job.Due(now.Add(-25*time.Hour), now, cleanupEvery[api.CleanupDay]) {
		t.Error("every day: not due after 25 hours")
	}
	if job.Due(now.Add(-29*24*time.Hour), now, cleanupEvery[api.CleanupMonth]) {
		t.Error("every month: due after 29 days")
	}
}

// stuckStore has room to give back that Compact never gives.
type stuckStore struct {
	*thumbs.Memory
	steps int
}

func (s *stuckStore) Space(context.Context) (c.StoreSpace, error) {
	return c.StoreSpace{Bytes: 1 << 30, Free: 512 << 20}, nil
}

func (s *stuckStore) Compact(context.Context, int64) (int64, error) {
	s.steps++
	return 512 << 20, nil
}

func TestACompactionThatGivesNothingBackEnds(t *testing.T) {
	t.Parallel()
	store := &stuckStore{Memory: thumbs.NewMemory()}
	s := newSweeper(memlib.New(), store)
	s.turn = func(context.Context) error { return nil }
	done := make(chan error, 1)
	go func() { done <- s.compact(tctx) }()
	select {
	case err := <-done:
		if err != nil || store.steps != 1 {
			t.Errorf("compaction: %v after %d steps; want it to end after the first", err, store.steps)
		}
	case <-time.After(testkit.Patience):
		t.Fatal("the compaction still runs")
	}
}
