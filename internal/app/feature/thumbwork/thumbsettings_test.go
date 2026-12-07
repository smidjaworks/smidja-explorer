package thumbwork

import (
	"errors"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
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
		got, err := thumbSettingsIn(api.Settings{ThumbSize: tc.size, ThumbQuality: tc.quality}, now)
		var apiErr *api.APIError
		refused := errors.As(err, &apiErr) && apiErr.Reason == api.ReasonThumbSetting
		if got != tc.want || refused == tc.ok || (err != nil && !refused) {
			t.Errorf("%d px, quality %d: %+v, %v; want %+v, ok %v", tc.size, tc.quality, got, err, tc.want, tc.ok)
		}
	}
}

func TestStoredThumbnailSettingsAreLoadedAtStart(t *testing.T) {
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
	k := NewThumbwork(&base.Base{Lib: lib, Plat: plat, Files: plat, Run: aRun()})
	k.Thumbs = NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, plat)
	return k
}
