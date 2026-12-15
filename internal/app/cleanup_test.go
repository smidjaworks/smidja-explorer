package app

import (
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

func TestRemovingMissingFilesDropsTheirThumbnails(t *testing.T) {
	t.Parallel()
	ctx := tctx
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
	t.Parallel()
	core := newBareCore(t)
	svc := NewSettingsService(core)
	got, err := svc.get()
	if err != nil || got.ThumbCleanup != api.CleanupWeek {
		t.Fatalf("default: %q, %v; want week", got.ThumbCleanup, err)
	}
	got.ThumbCleanup, got.Theme = "fortnight", "graphite"
	if err := svc.Set(got); reason(err) != api.ReasonCleanupSetting {
		t.Fatalf("an interval not offered: %v", err)
	}
	if now, _ := svc.get(); now.Theme != "system" {
		t.Errorf("a refused call stored the theme %q", now.Theme)
	}
	got.ThumbCleanup = api.CleanupMonth
	if err := svc.Set(got); err != nil {
		t.Fatal(err)
	}
	if now, _ := svc.get(); now.ThumbCleanup != api.CleanupMonth {
		t.Errorf("stored %q; want month", now.ThumbCleanup)
	}
	got.ThumbCleanup = "" // keeps it
	if err := svc.Set(got); err != nil {
		t.Fatal(err)
	}
	if now, _ := svc.get(); now.ThumbCleanup != api.CleanupMonth {
		t.Errorf("an empty interval changed it to %q", now.ThumbCleanup)
	}
}

func TestCleanUpNowRunsAndRecordsTheRun(t *testing.T) {
	t.Parallel()
	lib, ids := sweepLib(t)
	store := thumbs.NewMemory()
	putThumbs(t, store, 1000, ids...)
	putThumbs(t, store, 1000, 9001, 9002)
	u := thumbwork.NewCleanup(lib, store, nil)
	ended := make(chan api.ThumbCleanup, 4)
	u.Emit = func(name string, data any) {
		if st, ok := data.(api.ThumbCleanup); ok && name == api.EvThumbsCleanup && !st.Running {
			ended <- st
		}
	}
	b := &base.Base{Lib: lib}
	core := &Core{Base: b, Thumbwork: &thumbwork.Thumbwork{Base: b, Cleanup: u}}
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
	case <-time.After(testkit.Patience):
		t.Fatal("the run did not end")
	}
	if st, err := svc.ThumbCleanup(); err != nil || st.Running || st.Files != 2 {
		t.Errorf("status: %+v, %v", st, err)
	}
}

func TestDroppedFilesLoseTheirVectors(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib, ids := sweepLib(t)
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	core.Vectors = vectors.NewMemory()
	putVectors(t, core.Vectors, "m", ids...)
	if _, err := NewLibraryService(core).RemoveMissing([]int64{int64(ids[1])}); err != nil {
		t.Fatal(err)
	}
	if got, _ := core.Vectors.FileIDs(ctx, 0, -1); !slices.Equal(got, []c.FileID{ids[0], ids[2]}) {
		t.Errorf("vectors left: %v; want %v", got, []c.FileID{ids[0], ids[2]})
	}
}
