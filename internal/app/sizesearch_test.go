package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// A size search finds the sizes as shown, names a bad value back with its
// code, and says what it left out (board 114).
func TestSizeSearchSaysWhatItLeftOut(t *testing.T) {
	t.Parallel()
	r := newSearchRig(t, memlib.New())
	ids := r.put(t, "lib", "a.png", "b.png", "c.png", "d.png")
	must(t, r.lib.SetLibrary(ctx, r.dirs["lib"], true))
	must(t, r.lib.SetProbe(ctx, ids[0], c.ProbeInfo{Width: 3000, Height: 2000}))
	must(t, r.lib.SetProbe(ctx, ids[1], c.ProbeInfo{Width: 800, Height: 600}))
	must(t, r.lib.SetProbe(ctx, ids[2], c.ProbeInfo{Format: "png"})) // read, no size
	in := func(text string) api.Filter { return api.Filter{Text: text, Dirs: []int64{int64(r.dirs["lib"])}} }

	got, state := r.find(t, in("long:>=2000"))
	sameIDs(t, "the longer side", got, []c.FileID{ids[0]})
	want := api.SizeState{Asked: true, Unknown: 2, Unread: 1}
	if state.Size != want || !state.Active {
		t.Errorf("size state %+v, want %+v", state.Size, want)
	}
	got, state = r.find(t, in("width:>=9000"))
	sameIDs(t, "no picture so wide", got, nil)
	if state.Size.Others != 4 {
		t.Errorf("with nothing found, the files the other terms allow: %+v", state.Size)
	}
	got, state = r.find(t, in("width:big ratio:wide orientation:tall"))
	sameIDs(t, "a bad size finds nothing", got, nil)
	bad := []api.BadSize{{Code: api.BadSizePixels, Value: "big"}, {Code: api.BadSizeRatio, Value: "wide"}, {Code: api.BadSizeOrientation, Value: "tall"}}
	if !slices.Equal(state.UnknownSizes, bad) {
		t.Errorf("bad sizes %+v", state.UnknownSizes)
	}
	_, state = r.find(t, in("a"))
	if state.Size != (api.SizeState{}) {
		t.Errorf("no size term, no size state: %+v", state.Size)
	}
}
