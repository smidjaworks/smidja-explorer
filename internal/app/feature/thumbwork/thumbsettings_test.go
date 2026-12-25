package thumbwork

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/setting"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

func TestTheThumbnailSettingsAreChecked(t *testing.T) {
	t.Parallel()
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
		got, err := thumbSettingsIn(api.Settings{ThumbSize: tc.size, ThumbQuality: tc.quality}, now)
		refused := apptest.Reason(err) == api.ReasonThumbSetting
		if got != tc.want || refused == tc.ok || (err != nil && !refused) {
			t.Errorf("%d px, quality %d: %+v, %v; want %+v, ok %v", tc.size, tc.quality, got, err, tc.want, tc.ok)
		}
	}
}

func TestStoredThumbnailSettingsAreLoadedAtStart(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core := newThumbwork(t)
	if err := setting.Write(ctx, core.Lib, keyThumbSettings, ThumbSettings{Size: 256, Quality: 70}); err != nil {
		t.Fatal(err)
	}
	if err := core.LoadThumbSettings(ctx); err != nil {
		t.Fatal(err)
	}
	if got := core.Thumbs.Settings(); got != (ThumbSettings{256, 70}) {
		t.Errorf("loaded %+v", got)
	}
	if err := setting.Write(ctx, core.Lib, keyThumbSettings, ThumbSettings{Size: 999, Quality: 70}); err != nil {
		t.Fatal(err)
	}
	if err := core.LoadThumbSettings(ctx); err != nil || core.Thumbs.Settings() != DefaultThumbSettings {
		t.Errorf("a stored value not offered: %+v, %v; want the defaults", core.Thumbs.Settings(), err)
	}
}

// newThumbwork is the thumbnails' work over a base on the in-memory
// library and the fake platform, as the assembly makes it, with the
// thumbnails of a fake worker.
func newThumbwork(t *testing.T) *Thumbwork {
	t.Helper()
	lib, plat := memlib.New(), platformtest.NewFake()
	k := NewThumbwork(apptest.NewBase(lib, plat, plat))
	k.Thumbs = NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, plat)
	return k
}

// cutLib is a library whose listing of files fails while cut is set.
type cutLib struct {
	*memlib.Library
	cut bool
}

func (l *cutLib) QueryIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	if l.cut {
		return nil, errors.New("cut off")
	}
	return l.Library.QueryIDs(ctx, q)
}

// started is the thumbnails' work as a start of the app makes it over lib,
// with its settings loaded.
func (l *cutLib) started(t *testing.T) *Thumbwork {
	t.Helper()
	plat := platformtest.NewFake()
	k := NewThumbwork(apptest.NewBase(l, plat, plat))
	k.Thumbs = NewThumbs(thumbs.NewMemory(), &fakeMaker{}, l, plat)
	k.Backlog = NewBacklog(l, k.Thumbs, func() bool { return true }, aRun())
	k.Backlog.RefillDone = k.RefillDone
	must(t, k.LoadThumbSettings(tctx))
	return k
}

// jobs is how many thumbnails are queued.
func (l *cutLib) jobs(t *testing.T) int {
	t.Helper()
	n, err := l.CountJobs(tctx, c.JobThumbnail)
	must(t, err)
	return n.Pending
}

func newCutLib(t *testing.T) *cutLib {
	t.Helper()
	l := &cutLib{Library: memlib.New()}
	dir := filepath.Join(t.TempDir(), "lib")
	must(t, l.UpsertScan(tctx, dir, []c.ScanEntry{{Name: "a.png", Kind: c.KindImage, Size: 1}, {Name: "b.png", Kind: c.KindImage, Size: 2}}))
	d, err := l.DirByPath(tctx, dir)
	must(t, err)
	must(t, l.SetLibrary(tctx, d.ID, true))
	return l
}

// A refill cut off while its files were listed is listed again at the next
// start; an empty queue before that does not end it.
func TestARefillCutOffWhileListedIsListedAgain(t *testing.T) {
	t.Parallel()
	lib := newCutLib(t)
	first := lib.started(t)
	lib.cut = true
	must(t, first.PutThumbSettings(tctx, api.Settings{ThumbSize: 256}))
	first.Life.Wait()
	first.RefillDone() // the queue was found empty
	lib.cut = false

	next := lib.started(t)
	if n := lib.jobs(t); n != 0 {
		t.Fatalf("%d jobs before the listing went on", n)
	}
	next.GoOnWithRefill(tctx)
	if st, err := next.Backlog.Status(tctx); err != nil || !st.Refill || lib.jobs(t) != 2 {
		t.Errorf("after the next start: %+v, %v, %d jobs; want a refill of both files", st, err, lib.jobs(t))
	}

	third := lib.started(t)
	lib.cut = true // listed whole before: nothing is listed again
	third.GoOnWithRefill(tctx)
	if st, err := third.Backlog.Status(tctx); err != nil || !st.Refill {
		t.Errorf("a refill listed whole is not gone on with: %+v, %v", st, err)
	}
	third.RefillDone()
	if on, _ := setting.Read[bool](tctx, lib, keyThumbRefill); on {
		t.Error("a refill made whole is still recorded")
	}
}

// A refill an earlier version of the app recorded does not say whether it
// was listed whole: it is listed again. One that ended stays ended.
func TestARefillAnEarlierVersionStoredIsListedAgain(t *testing.T) {
	t.Parallel()
	for _, on := range []bool{true, false} {
		lib := newCutLib(t)
		must(t, setting.Write(tctx, lib, keyThumbRefill, on))
		k := lib.started(t)
		k.GoOnWithRefill(tctx)
		if got := lib.jobs(t) == 2; got != on {
			t.Errorf("a stored refill %v: listed again %v", on, got)
		}
	}
}
