package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
)

// Each source can be switched off on its own (ADR 0076): it is asked
// nothing, what was read of it is left out of Discover, and the others are
// read as before; switched on again it is read when Discover next asks.
func TestASourceSwitchedOffIsLeftAlone(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "test", market.KindStatic)
	other, otherAt := servedSource(t, "other", market.KindStatic)
	for _, s := range []*markettest.Source{src, other} {
		s.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	}
	r := newMarketRig(t, marketNow.Add(time.Minute), at, otherAt)
	_, err := r.m.Refresh(tctx, "")
	must(t, err)
	wantSources(t, r, "test", "other")

	told := r.events.Count(api.EvExtensionsChanged)
	must(t, r.m.SwitchSource(tctx, "test", false))
	must(t, r.m.SwitchSource(tctx, "test", false)) // off twice is off once
	if r.events.Count(api.EvExtensionsChanged) == told {
		t.Error("the switch was not told")
	}
	wantSources(t, r, "other")
	asked := len(src.Requests())
	_, err = r.m.Refresh(tctx, "test")
	wantReason(t, "reading it", err, api.ReasonMarketSourceOff)
	_, err = r.m.Review(tctx, "test", markettest.Item, "")
	wantReason(t, "reviewing an item of it", err, api.ReasonMarketSourceOff)
	_, err = r.m.Refresh(tctx, "")
	must(t, err)
	if got := src.Requests(); len(got) != asked {
		t.Errorf("asked %v while off", got[asked:])
	}

	must(t, r.m.SwitchSource(tctx, "test", true))
	if got := src.Requests(); len(got) != asked {
		t.Errorf("asked %v by the switch alone", got[asked:])
	}
	_, err = r.m.Refresh(tctx, "test")
	must(t, err)
	wantSources(t, r, "test", "other")
	wantReason(t, "a source that is not there", r.m.SwitchSource(tctx, "gone", false), api.ReasonMarketSourceUnknown)
}

// wantSources checks that the sources on, and those Discover's items come
// from, are the given ones.
func wantSources(t *testing.T, r *marketRig, ids ...string) {
	t.Helper()
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	st, err := r.m.State(tctx)
	must(t, err)
	for _, s := range st.Sources {
		if s.On != want[s.ID] {
			t.Errorf("the source %s is on: %v", s.ID, s.On)
		}
	}
	items, err := r.m.Browse(tctx)
	must(t, err)
	if len(items) != len(ids) {
		t.Errorf("%d items, want those of %v", len(items), ids)
	}
	for _, i := range items {
		if !want[i.Source] {
			t.Errorf("an item of %s is offered", i.Source)
		}
	}
}
