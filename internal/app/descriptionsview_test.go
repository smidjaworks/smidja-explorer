package app

import (
	"errors"
	"testing"

	"reflib/internal/api"
)

// The Descriptions tab's view (board 239): Cards until changed, kept
// between starts, left alone by Set, refused when not offered, and the
// default when what is stored is not offered.
func TestTheDescriptionsViewIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || got.DescriptionsView != api.DescriptionsCards {
		t.Fatalf("before any change: %q, %v", got.DescriptionsView, err)
	}
	must(t, set.SaveDescriptionsView(api.DescriptionsLines))
	must(t, set.Set(got)) // carries the old view, which Set leaves
	if back, err := NewSettingsService(core).get(); err != nil || back.DescriptionsView != api.DescriptionsLines {
		t.Errorf("read back: %q, %v", back.DescriptionsView, err)
	}
	var apiErr *api.APIError
	if err := set.SaveDescriptionsView("reading"); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonDescriptionsView {
		t.Errorf("a view not offered: %v", err)
	}
	must(t, core.Lib.PutSetting(tctx, keyDescriptionsView, "\"rows\""))
	if got, err := NewSettingsService(core).get(); err != nil || got.DescriptionsView != api.DescriptionsCards {
		t.Errorf("a stored view not offered: %q, %v", got.DescriptionsView, err)
	}
}
