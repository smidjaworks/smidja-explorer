package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/thumbs"
	"reflib/internal/thumbs/sqlitethumbs"

	c "reflib/internal/contracts"
)

// sweepLib is a library with three files, the second of them missing.
func sweepLib(t *testing.T) (*memlib.Library, []c.FileID) {
	t.Helper()
	ctx := context.Background()
	lib := memlib.New()
	dir := filepath.Join(t.TempDir(), "lib")
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	entries := []c.ScanEntry{
		{Name: "a.png", Size: 1, ModifiedAt: at}, {Name: "b.png", Size: 2, ModifiedAt: at}, {Name: "c.png", Size: 3, ModifiedAt: at},
	}
	if err := lib.UpsertScan(ctx, dir, entries); err != nil {
		t.Fatal(err)
	}
	d, err := lib.EnsureDir(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	if err != nil || len(ids) != 3 {
		t.Fatalf("files: %v, %v", ids, err)
	}
	if err := lib.MarkMissing(ctx, ids[1:2]); err != nil {
		t.Fatal(err)
	}
	return lib, ids
}

// putThumbs gives each file a normal thumbnail of size bytes.
func putThumbs(t *testing.T, store c.ThumbStore, size int, ids ...c.FileID) {
	t.Helper()
	for _, id := range ids {
		if err := store.Put(context.Background(), id, c.ThumbNormal, "v", make([]byte, size)); err != nil {
			t.Fatal(err)
		}
	}
}

func storedIDs(t *testing.T, store c.ThumbStore) []c.FileID {
	t.Helper()
	ids, err := store.FileIDs(context.Background(), 0, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func newSweeper(lib c.FileStore, store c.ThumbStore) sweeper {
	return sweeper{
		lib: lib, store: store, now: time.Now,
		turn: func(ctx context.Context) error { return waitWhile(ctx, nil) },
	}
}

func TestTheSweepDeletesOrphansAndKeepsMissingFiles(t *testing.T) {
	ctx := context.Background()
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
	lib, ids := sweepLib(t)
	store := thumbs.NewMemory()
	orphans := make([]c.FileID, 2*sweepChunk+10)
	for i := range orphans {
		orphans[i] = c.FileID(100 + i)
	}
	putThumbs(t, store, 1, orphans...)
	putThumbs(t, store, 1, ids[0])
	run, err := newSweeper(lib, store).run(context.Background())
	if err != nil || run.Files != len(orphans) {
		t.Fatalf("run: %+v, %v; want %d files", run, err, len(orphans))
	}
	if got := storedIDs(t, store); !slices.Equal(got, ids[:1]) {
		t.Errorf("left: %v", got)
	}
}

func TestTheSweepWaitsWhileBackgroundWorkIsHeld(t *testing.T) {
	lib, _ := sweepLib(t)
	store := thumbs.NewMemory()
	putThumbs(t, store, 1, 9001)
	var held atomic.Bool
	held.Store(true)
	s := newSweeper(lib, store)
	s.turn = func(ctx context.Context) error { return waitWhile(ctx, held.Load) }

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := s.run(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("held: %v; want the deadline", err)
	}
	if got := storedIDs(t, store); len(got) != 1 {
		t.Fatalf("a held sweep deleted: %v", got)
	}
	held.Store(false)
	if run, err := s.run(context.Background()); err != nil || run.Files != 1 {
		t.Errorf("let go: %+v, %v", run, err)
	}
}

func TestTheSweepCompactsThumbsDB(t *testing.T) {
	ctx := context.Background()
	lib, ids := sweepLib(t)
	store, err := sqlitethumbs.Open(ctx, filepath.Join(t.TempDir(), sqlitethumbs.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	putThumbs(t, store, 20_000, ids...)
	orphans := make([]c.FileID, 60)
	for i := range orphans {
		orphans[i] = c.FileID(1000 + i)
	}
	putThumbs(t, store, 20_000, orphans...)
	full, _ := store.Space(ctx)

	run, err := newSweeper(lib, store).run(ctx)
	if err != nil || run.Files != 60 || run.Bytes < 60*20_000 {
		t.Fatalf("run: %+v, %v; want 60 files and at least 1,200,000 bytes", run, err)
	}
	got, _ := store.Space(ctx)
	if got.Free != 0 || got.Bytes > full.Bytes-60*20_000 {
		t.Errorf("thumbs.db after: %d bytes, %d free; was %d", got.Bytes, got.Free, full.Bytes)
	}
}

func TestCompactionIsWorthItForMuchRoomOrAFifth(t *testing.T) {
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
		if got := cleanupDue(tc.last, now, week); got != tc.want {
			t.Errorf("%s: %v; want %v", tc.what, got, tc.want)
		}
	}
	if !cleanupDue(now.Add(-25*time.Hour), now, cleanupEvery[api.CleanupDay]) {
		t.Error("every day: not due after 25 hours")
	}
	if cleanupDue(now.Add(-29*24*time.Hour), now, cleanupEvery[api.CleanupMonth]) {
		t.Error("every month: due after 29 days")
	}
}

func TestRemovingMissingFilesDropsTheirThumbnails(t *testing.T) {
	ctx := context.Background()
	core, _, _ := thumbCoreOf(t)
	lib, ids := sweepLib(t)
	core.Lib = lib
	putThumbs(t, core.Thumbs.Store, 10, ids...)
	if _, err := NewLibraryService(core).RemoveMissing([]int64{int64(ids[1])}); err != nil {
		t.Fatal(err)
	}
	// The path of the missing file holds nothing, so its row goes.
	if got := storedIDs(t, core.Thumbs.Store); !slices.Equal(got, []c.FileID{ids[0], ids[2]}) {
		t.Errorf("thumbnails left: %v; want %v", got, []c.FileID{ids[0], ids[2]})
	}
	if left, _ := lib.ExistingFiles(ctx, ids); len(left) != 2 {
		t.Errorf("rows left: %v", left)
	}
}

func TestTheCleanupIntervalIsASettingCheckedInGo(t *testing.T) {
	core, _, _ := newCore(t)
	svc := NewSettingsService(core)
	got, err := svc.Get()
	if err != nil || got.ThumbCleanup != api.CleanupWeek {
		t.Fatalf("default: %q, %v; want week", got.ThumbCleanup, err)
	}
	got.ThumbCleanup, got.Theme = "fortnight", "graphite"
	if err := svc.Set(got); reason(err) != api.ReasonCleanupSetting {
		t.Fatalf("an interval not offered: %v", err)
	}
	if now, _ := svc.Get(); now.Theme != "system" {
		t.Errorf("a refused call stored the theme %q", now.Theme)
	}
	got.ThumbCleanup = api.CleanupMonth
	if err := svc.Set(got); err != nil {
		t.Fatal(err)
	}
	if now, _ := svc.Get(); now.ThumbCleanup != api.CleanupMonth {
		t.Errorf("stored %q; want month", now.ThumbCleanup)
	}
	got.ThumbCleanup = "" // keeps it
	if err := svc.Set(got); err != nil {
		t.Fatal(err)
	}
	if now, _ := svc.Get(); now.ThumbCleanup != api.CleanupMonth {
		t.Errorf("an empty interval changed it to %q", now.ThumbCleanup)
	}
}

func TestCleanUpNowRunsAndRecordsTheRun(t *testing.T) {
	lib, ids := sweepLib(t)
	store := thumbs.NewMemory()
	putThumbs(t, store, 1000, ids...)
	putThumbs(t, store, 1000, 9001, 9002)
	u := NewCleanup(lib, store, nil)
	ended := make(chan api.ThumbCleanup, 4)
	u.Emit = func(name string, data any) {
		if st, ok := data.(api.ThumbCleanup); ok && name == api.EvThumbsCleanup && !st.Running {
			ended <- st
		}
	}
	core := &Core{Lib: lib, Cleanup: u}
	svc := NewSettingsService(core)
	if err := svc.CleanUpThumbs(); err != nil {
		t.Fatal(err)
	}
	u.Start()
	t.Cleanup(u.Stop)
	select {
	case st := <-ended:
		if st.LastMs == 0 || st.Files != 2 || st.Bytes != 2000 {
			t.Errorf("after the run: %+v; want 2 files, 2000 bytes", st)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the run did not end")
	}
	if st, err := svc.ThumbCleanup(); err != nil || st.Running || st.Files != 2 {
		t.Errorf("status: %+v, %v", st, err)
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
	store := &stuckStore{Memory: thumbs.NewMemory()}
	s := newSweeper(memlib.New(), store)
	s.turn = func(context.Context) error { return nil }
	done := make(chan error, 1)
	go func() { done <- s.compact(context.Background()) }()
	select {
	case err := <-done:
		if err != nil || store.steps != 1 {
			t.Errorf("compaction: %v after %d steps; want it to end after the first", err, store.steps)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the compaction still runs")
	}
}
