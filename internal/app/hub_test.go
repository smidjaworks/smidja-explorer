package app

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"
)

// idEvents are the IDsChanged events sent under one name.
func idEvents(ev *events, name string) []api.IDsChanged {
	var out []api.IDsChanged
	for _, e := range ev.All(name) {
		if got, ok := e.(api.IDsChanged); ok {
			out = append(out, got)
		}
	}
	return out
}

func TestAStoredThumbnailIsAnnounced(t *testing.T) {
	t.Parallel()
	core, _, rows := thumbCoreOf(t)
	ev := &events{}
	core.UseEvents(ev.Add)
	if w := fetch(core.Routes(http.NotFoundHandler()), thumbURL(rows[0], rows[0].ThumbV)); w.Code != 200 {
		t.Fatalf("thumbnail: %d", w.Code)
	}
	eventually(t, "thumbs.ready", func() bool { return ev.Count(api.EvThumbsReady) == 1 })
	if got := idEvents(ev, api.EvThumbsReady)[0].IDs; !reflect.DeepEqual(got, []int64{rows[0].ID}) {
		t.Errorf("thumbs.ready named %v, want %d", got, rows[0].ID)
	}
}

func TestTheBacklogAnnouncesWhatItStored(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.core.UseEvents(bt.ev.Add)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the queue is worked through", func() bool { return bt.idle(t) })
	files := bt.files(t)
	want := []int64{int64(files["a.png"].ID), int64(files["c.jpg"].ID)}
	eventually(t, "thumbs.ready names both images it drew", func() bool {
		var named []int64
		for _, e := range idEvents(bt.ev, api.EvThumbsReady) {
			named = append(named, e.IDs...)
		}
		slices.Sort(named)
		slices.Sort(want)
		return reflect.DeepEqual(named, want)
	})
}

func TestTagChangesAreAnnounced(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	ev := &events{}
	core.UseEvents(ev.Add)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a, b := o.rows[0].ID, o.rows[1].ID

	red, err := tags.AddNew([]int64{a, b}, "red")
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "tags.changed after adding", func() bool { return ev.Count(api.EvTagsChanged) == 1 })
	if got := idEvents(ev, api.EvTagsChanged)[0].IDs; !reflect.DeepEqual(got, []int64{a, b}) {
		t.Errorf("adding named %v, want %v", got, []int64{a, b})
	}
	if err := tags.TakeOff([]int64{b}, red.ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "tags.changed after taking off", func() bool { return ev.Count(api.EvTagsChanged) == 2 })
	got := idEvents(ev, api.EvTagsChanged)[1]
	if !reflect.DeepEqual(got.IDs, []int64{b}) || got.Rev.Rev != 2 {
		t.Errorf("taking off sent %+v, want file %d at revision 2", got, b)
	}
	if err := tags.Add([]int64{a}, 9999); err == nil {
		t.Fatal("an unknown tag was put on")
	}
	// The hub gathers a change as it is made: had the refused one been
	// announced, the next event would name file a too, or come after it.
	if err := tags.Add([]int64{b}, red.ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "tags.changed after putting back", func() bool { return ev.Count(api.EvTagsChanged) >= 3 })
	if n, got := ev.Count(api.EvTagsChanged), idEvents(ev, api.EvTagsChanged)[2]; n != 3 || !reflect.DeepEqual(got.IDs, []int64{b}) {
		t.Errorf("a refused change was announced: %d events, the third %+v", n, got)
	}
}
