package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

func TestTheThumbnailSettingsAreChecked(t *testing.T) {
	now := DefaultThumbSettings
	cases := []struct {
		size, quality int
		want          ThumbSettings
		ok            bool
	}{
		{0, 0, now, true}, // a DTO that does not name them keeps them
		{512, 0, ThumbSettings{512, now.Quality}, true},        // one changed, the other kept
		{256, 90, ThumbSettings{256, 90}, true},                // both offered
		{500, 80, now, false},                                  // a size not offered
		{384, 100, now, false},                                 // a quality not offered
		{-1, -1, now, false},                                   // nonsense
		{384, 80, ThumbSettings{384, 80}, true},                // what is in use
		{0, 70, ThumbSettings{now.Size, 70}, true},             // the quality alone
		{1 << 20, 80, now, false},                              // far too large
		{512, 1, now, false},                                   // far too low
		{256, 70, ThumbSettings{Size: 256, Quality: 70}, true}, // the smallest
	}
	for _, tc := range cases {
		got, err := thumbSettingsIn(api.SettingsDTO{ThumbSize: tc.size, ThumbQuality: tc.quality}, now)
		var apiErr *api.APIError
		refused := errors.As(err, &apiErr) && apiErr.Reason == api.ReasonThumbSetting
		if got != tc.want || refused == tc.ok || (err != nil && !refused) {
			t.Errorf("%d px, quality %d: %+v, %v; want %+v, ok %v", tc.size, tc.quality, got, err, tc.want, tc.ok)
		}
	}
}

func TestAThumbnailSettingNotOfferedChangesNothing(t *testing.T) {
	core, _, _ := thumbCoreOf(t)
	svc := NewSettingsService(core)
	before, err := svc.Get()
	if err != nil {
		t.Fatal(err)
	}
	next := before
	next.ThumbSize, next.AllowDelete = 300, true
	if err := svc.Set(next); err == nil {
		t.Fatal("300 px was taken")
	}
	after, _ := svc.Get()
	if after.ThumbSize != DefaultThumbSettings.Size || after.AllowDelete {
		t.Errorf("after a refused call: %d px, deleting %v; nothing was to change", after.ThumbSize, after.AllowDelete)
	}
}

func TestTheVersionFollowsTheSettings(t *testing.T) {
	core, _, rows := thumbCoreOf(t)
	svc := NewSettingsService(core)
	got, _ := svc.Get()
	if got.ThumbSize != 384 || got.ThumbQuality != 80 || !strings.HasSuffix(rows[0].ThumbV, "-384q80") {
		t.Fatalf("defaults: %d px, quality %d, version %q", got.ThumbSize, got.ThumbQuality, rows[0].ThumbV)
	}
	got.ThumbSize, got.ThumbQuality = 512, 90
	if err := svc.Set(got); err != nil {
		t.Fatal(err)
	}
	f, err := core.Lib.Files(context.Background(), []c.FileID{c.FileID(rows[0].ID)})
	if err != nil {
		t.Fatal(err)
	}
	if v := core.Thumbs.Version(f[0]); !strings.HasSuffix(v, "-512q90") || v == rows[0].ThumbV {
		t.Errorf("version after the change: %q", v)
	}
	if again, _ := svc.Get(); again.ThumbSize != 512 || again.ThumbQuality != 90 {
		t.Errorf("read back: %d px, quality %d", again.ThumbSize, again.ThumbQuality)
	}
}

func TestStoredThumbnailSettingsAreLoadedAtStart(t *testing.T) {
	core, _, _ := thumbCoreOf(t)
	ctx := context.Background()
	if err := writeSetting(ctx, core.Lib, keyThumbSettings, ThumbSettings{Size: 256, Quality: 70}); err != nil {
		t.Fatal(err)
	}
	if err := core.LoadThumbSettings(ctx); err != nil {
		t.Fatal(err)
	}
	if got := core.Thumbs.Settings(); got != (ThumbSettings{256, 70}) {
		t.Errorf("loaded %+v", got)
	}
	if err := writeSetting(ctx, core.Lib, keyThumbSettings, ThumbSettings{Size: 999, Quality: 70}); err != nil {
		t.Fatal(err)
	}
	if err := core.LoadThumbSettings(ctx); err != nil || core.Thumbs.Settings() != DefaultThumbSettings {
		t.Errorf("a stored value not offered: %+v, %v; want the defaults", core.Thumbs.Settings(), err)
	}
}

// changeSettings sets the thumbnail settings through the service and waits
// until the refill is queued.
func (bt *backlogTest) changeSettings(t *testing.T, size, quality int) {
	t.Helper()
	svc := NewSettingsService(bt.core)
	s, err := svc.Get()
	if err != nil {
		t.Fatal(err)
	}
	s.ThumbSize, s.ThumbQuality = size, quality
	if err := svc.Set(s); err != nil {
		t.Fatal(err)
	}
	bt.core.life.Wait()
}

func TestARefillIsQueuedAtTheLowestPriority(t *testing.T) {
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the first backlog is done", func() bool { return bt.idle(t) })
	bt.b.Pause(true)
	bt.changeSettings(t, 512, 80)
	jobs, err := bt.lib.Jobs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	pending := 0
	for _, j := range jobs {
		if j.State == c.JobPending {
			pending++
			if j.Priority != c.PriorityRefill {
				t.Errorf("a refill job of file %d has priority %d", j.File, j.Priority)
			}
		}
	}
	if pending != 2 { // a.png and c.jpg; b.tif failed and stays failed
		t.Errorf("%d refill jobs, want 2", pending)
	}
	if st, _ := bt.b.Status(context.Background()); !st.Refill {
		t.Errorf("the status does not say a refill runs: %+v", st)
	}
	if on, _ := readSetting[bool](context.Background(), bt.lib, keyThumbRefill); !on {
		t.Error("the refill was not recorded for a restart")
	}
}

func TestTheRefillRemakesEverySizeAFileHad(t *testing.T) {
	ctx := context.Background()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the first backlog is done", func() bool { return bt.idle(t) })
	files := bt.files(t)
	a, cj := files["a.png"], files["c.jpg"]
	if _, err := bt.core.Thumbs.Get(ctx, a, filepath.Join(bt.root, "a.png"), c.ThumbLarge); err != nil {
		t.Fatal(err)
	}

	bt.changeSettings(t, 256, 70)
	eventually(t, "the refill is done", func() bool {
		st, _ := bt.b.Status(ctx)
		return bt.idle(t) && !st.Refill
	})
	store, version := bt.core.Thumbs.Store, bt.core.Thumbs.Version
	for _, f := range []c.File{a, cj} {
		if _, ok, _ := store.Get(ctx, f.ID, c.ThumbNormal, version(f)); !ok {
			t.Errorf("%s has no normal thumbnail of the new settings", f.Name)
		}
	}
	if _, ok, _ := store.Get(ctx, a.ID, c.ThumbLarge, version(a)); !ok {
		t.Error("a.png had a large thumbnail and has none of the new settings")
	}
	if _, ok, _ := store.StoredVersion(ctx, cj.ID, c.ThumbLarge); ok {
		t.Error("c.jpg never had a large thumbnail and was given one")
	}
	// The board's read of the queue may be the one that ended it, a moment later.
	eventually(t, "the refill is no longer recorded once it ended", func() bool {
		on, _ := readSetting[bool](ctx, bt.lib, keyThumbRefill)
		return !on
	})
}

func TestSettingsThatDidNotChangeQueueNoRefill(t *testing.T) {
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the first backlog is done", func() bool { return bt.idle(t) })
	calls := bt.maker.calls.Load()
	bt.changeSettings(t, DefaultThumbSettings.Size, DefaultThumbSettings.Quality)
	if n := bt.counts(t); n.Pending != 0 || bt.maker.calls.Load() != calls {
		t.Errorf("the same settings queued work: %+v", n)
	}
}
