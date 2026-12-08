package app

import (
	"errors"
	"slices"
	"testing"

	"reflib/internal/api"
)

// The order of the rows of a list (board 123): none until saved, kept by
// list, each key once, left alone by Set, and back to the default when
// saved empty.
func TestItemOrdersAreKeptByList(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || got.ItemOrders == nil || len(got.ItemOrders) != 0 {
		t.Fatalf("before any change: %v, %v", got.ItemOrders, err)
	}
	must(t, set.SaveItemOrder("sites", api.ItemOrder{Sort: api.SortOwn, Keys: []string{"pixiv", "x", "pixiv"}}))
	must(t, set.SaveItemOrder("kinds", api.ItemOrder{Keys: []string{"artist", "character"}}))
	must(t, set.SaveItemOrder("pictures", api.ItemOrder{Sort: api.SortOwn, Keys: []string{"descriptions", "people"}}))
	must(t, set.Set(got)) // carries no orders, which Set leaves
	back, err := NewSettingsService(core).get()
	must(t, err)
	if o := back.ItemOrders["sites"]; o.Sort != api.SortOwn || !slices.Equal(o.Keys, []string{"pixiv", "x"}) {
		t.Errorf("sites: %+v", o)
	}
	if o := back.ItemOrders["kinds"]; o.Sort != "" || !slices.Equal(o.Keys, []string{"artist", "character"}) {
		t.Errorf("kinds, saved beside sites: %+v", o)
	}
	if o := back.ItemOrders["pictures"]; o.Sort != api.SortOwn || !slices.Equal(o.Keys, []string{"descriptions", "people"}) {
		t.Errorf("In the pictures (board 153): %+v", o)
	}
	must(t, set.SaveItemOrder("sites", api.ItemOrder{}))
	if back, _ = set.get(); len(back.ItemOrders) != 2 {
		t.Errorf("sites back to the default, kinds and pictures kept: %v", back.ItemOrders)
	}
}

// A list the settings do not keep, or a sort the list does not offer, is
// refused and stores nothing.
func TestItemOrdersAreChecked(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	for _, c := range []struct {
		list string
		sort string
	}{{"batches", api.SortOwn}, {"tags", api.SortOwn}, {"work", api.SortByName}, {"pictures", api.SortByName}, {"sites", "size"}} {
		var apiErr *api.APIError
		err := set.SaveItemOrder(c.list, api.ItemOrder{Sort: c.sort, Keys: []string{"a"}})
		if !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonItemOrder || apiErr.Values["list"] != c.list {
			t.Errorf("%s by %q: %v", c.list, c.sort, err)
		}
	}
	if got, _ := set.get(); len(got.ItemOrders) != 0 {
		t.Errorf("nothing stored: %v", got.ItemOrders)
	}
}

// A stored order no longer offered is read as the default; at most
// maxOrderKeys keys are kept.
func TestStoredItemOrdersAreReadSafely(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	many := make([]string, maxOrderKeys+5)
	for i := range many {
		many[i] = string(rune('a'+i%26)) + string(rune('a'+i/26%26)) + string(rune('a'+i/676))
	}
	must(t, writeSetting(t.Context(), core.Lib, keyItemOrders, map[string]api.ItemOrder{
		"gone":    {Sort: api.SortOwn, Keys: []string{"x"}},
		"library": {Sort: api.SortByCount},
		"pc":      {Keys: many},
	}))
	got, err := NewSettingsService(core).get()
	must(t, err)
	if _, ok := got.ItemOrders["gone"]; ok || len(got.ItemOrders) != 1 {
		t.Errorf("only pc is kept: %v", got.ItemOrders)
	}
	if n := len(got.ItemOrders["pc"].Keys); n != maxOrderKeys {
		t.Errorf("pc keeps %d keys", n)
	}
}
