package app

import (
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/app/feature/thumbwork"

	c "reflib/internal/contracts"
)

func TestAThumbnailSettingNotOfferedChangesNothing(t *testing.T) {
	t.Parallel()
	core, _, _ := thumbCoreOf(t)
	svc := NewSettingsService(core)
	before, err := svc.get()
	if err != nil {
		t.Fatal(err)
	}
	next := before
	next.ThumbSize, next.AllowDelete = 300, true
	if err := svc.Set(next); err == nil {
		t.Fatal("300 px was taken")
	}
	after, _ := svc.get()
	if after.ThumbSize != thumbwork.DefaultThumbSettings.Size || after.AllowDelete {
		t.Errorf("after a refused call: %d px, deleting %v; nothing was to change", after.ThumbSize, after.AllowDelete)
	}
}

func TestTheVersionFollowsTheSettings(t *testing.T) {
	t.Parallel()
	core, _, rows := thumbCoreOf(t)
	svc := NewSettingsService(core)
	got, _ := svc.get()
	if got.ThumbSize != 384 || got.ThumbQuality != 80 || !strings.HasSuffix(rows[0].ThumbV, "-384q80") {
		t.Fatalf("defaults: %d px, quality %d, version %q", got.ThumbSize, got.ThumbQuality, rows[0].ThumbV)
	}
	got.ThumbSize, got.ThumbQuality = 512, 90
	if err := svc.Set(got); err != nil {
		t.Fatal(err)
	}
	f, err := core.Lib.Files(tctx, []c.FileID{c.FileID(rows[0].ID)})
	if err != nil {
		t.Fatal(err)
	}
	if v := core.Thumbs.Version(f[0]); !strings.HasSuffix(v, "-512q90") || v == rows[0].ThumbV {
		t.Errorf("version after the change: %q", v)
	}
	if again, _ := svc.get(); again.ThumbSize != 512 || again.ThumbQuality != 90 {
		t.Errorf("read back: %d px, quality %d", again.ThumbSize, again.ThumbQuality)
	}
}

// changeSettings sets the thumbnail settings through the service and waits
// until the refill is queued.
func (bt *backlogTest) changeSettings(t *testing.T, size, quality int) {
	t.Helper()
	svc := NewSettingsService(bt.core)
	s, err := svc.get()
	if err != nil {
		t.Fatal(err)
	}
	s.ThumbSize, s.ThumbQuality = size, quality
	if err := svc.Set(s); err != nil {
		t.Fatal(err)
	}
	bt.core.Life.Wait()
}

func TestARefillIsQueuedAtTheLowestPriority(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the first backlog is done", func() bool { return bt.idle(t) })
	bt.b.Pause(true)
	bt.changeSettings(t, 512, 80)
	jobs, err := bt.lib.Jobs(tctx)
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
	if st, _ := bt.b.Status(tctx); !st.Refill {
		t.Errorf("the status does not say a refill runs: %+v", st)
	}
	if on, _ := readSetting[bool](tctx, bt.lib, "thumbRefill"); !on {
		t.Error("the refill was not recorded for a restart")
	}
}

func TestTheRefillRemakesEverySizeAFileHad(t *testing.T) {
	t.Parallel()
	ctx := tctx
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
		on, _ := readSetting[bool](ctx, bt.lib, "thumbRefill")
		return !on
	})
}

func TestSettingsThatDidNotChangeQueueNoRefill(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the first backlog is done", func() bool { return bt.idle(t) })
	calls := bt.maker.Calls.Load()
	bt.changeSettings(t, thumbwork.DefaultThumbSettings.Size, thumbwork.DefaultThumbSettings.Quality)
	if n := bt.counts(t); n.Pending != 0 || bt.maker.Calls.Load() != calls {
		t.Errorf("the same settings queued work: %+v", n)
	}
}
