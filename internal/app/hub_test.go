package app

import (
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
)

// idEvents are the IDsChanged events sent under one name.
func idEvents(ev *events, name string) []api.IDsChanged {
	ev.mu.Lock()
	defer ev.mu.Unlock()
	var out []api.IDsChanged
	for _, e := range ev.got[name] {
		if got, ok := e.(api.IDsChanged); ok {
			out = append(out, got)
		}
	}
	return out
}

func TestTheHubSendsIDsTogetherWithTheNextRevision(t *testing.T) {
	ev := &events{}
	h := NewIDHub(api.EvThumbsReady, ev.add)
	h.Add(3, 1)
	h.Add(1, 2)
	eventually(t, "one event", func() bool { return ev.count(api.EvThumbsReady) == 1 })
	h.Add(5)
	eventually(t, "a second event", func() bool { return ev.count(api.EvThumbsReady) == 2 })

	got := idEvents(ev, api.EvThumbsReady)
	if want := (api.IDsChanged{Rev: api.Rev{Rev: 1}, IDs: []int64{3, 1, 2}}); !reflect.DeepEqual(got[0], want) {
		t.Errorf("first event: got %+v, want %+v", got[0], want)
	}
	if want := (api.IDsChanged{Rev: api.Rev{Rev: 2}, IDs: []int64{5}}); !reflect.DeepEqual(got[1], want) {
		t.Errorf("second event: got %+v, want %+v", got[1], want)
	}
}

func TestTheHubSendsAtMostTenTimesASecond(t *testing.T) {
	ev := &events{}
	h := NewIDHub(api.EvThumbsReady, ev.add)
	start := time.Now()
	for i := range int64(300) {
		h.Add(i)
		time.Sleep(time.Millisecond)
	}
	eventually(t, "the last IDs are sent", func() bool {
		got := idEvents(ev, api.EvThumbsReady)
		return len(got) > 0 && slices.Contains(got[len(got)-1].IDs, 299)
	})
	limit := int(time.Since(start)/hubEvery) + 1
	if n := ev.count(api.EvThumbsReady); n > limit {
		t.Errorf("%d events in %v, want at most %d", n, time.Since(start), limit)
	}
}

func TestTooManyIDsMakeAReset(t *testing.T) {
	ev := &events{}
	h := NewIDHub(api.EvTagsChanged, ev.add)
	many := make([]int64, hubCap+1)
	for i := range many {
		many[i] = int64(i + 1)
	}
	h.Add(many...)
	h.Add(7)
	eventually(t, "one event", func() bool { return ev.count(api.EvTagsChanged) == 1 })
	if got := idEvents(ev, api.EvTagsChanged)[0]; !got.Reset || len(got.IDs) != 0 {
		t.Errorf("got %d IDs, reset %v; want a reset with none", len(got.IDs), got.Reset)
	}
}

func TestANilHubSendsNothing(t *testing.T) {
	var h *IDHub
	h.Add(1) // does not panic
	if NewIDHub(api.EvTagsChanged, nil) != nil {
		t.Error("a hub without an emitter was made")
	}
}

func TestAStoredThumbnailIsAnnounced(t *testing.T) {
	core, _, rows := thumbCoreOf(t)
	ev := &events{}
	core.UseEvents(ev.add)
	if w := fetch(core.Routes(http.NotFoundHandler()), thumbURL(rows[0], rows[0].ThumbV)); w.Code != 200 {
		t.Fatalf("thumbnail: %d", w.Code)
	}
	eventually(t, "thumbs.ready", func() bool { return ev.count(api.EvThumbsReady) == 1 })
	if got := idEvents(ev, api.EvThumbsReady)[0].IDs; !reflect.DeepEqual(got, []int64{rows[0].ID}) {
		t.Errorf("thumbs.ready named %v, want %d", got, rows[0].ID)
	}
}

func TestTheBacklogAnnouncesWhatItStored(t *testing.T) {
	bt := newBacklogTest(t)
	bt.core.UseEvents(bt.ev.add)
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
	core, _, root := newCore(t)
	ev := &events{}
	core.UseEvents(ev.add)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a, b := o.rows[0].ID, o.rows[1].ID

	red, err := tags.AddNew([]int64{a, b}, "red")
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "tags.changed after adding", func() bool { return ev.count(api.EvTagsChanged) == 1 })
	if got := idEvents(ev, api.EvTagsChanged)[0].IDs; !reflect.DeepEqual(got, []int64{a, b}) {
		t.Errorf("adding named %v, want %v", got, []int64{a, b})
	}
	if err := tags.TakeOff([]int64{b}, red.ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "tags.changed after taking off", func() bool { return ev.count(api.EvTagsChanged) == 2 })
	got := idEvents(ev, api.EvTagsChanged)[1]
	if !reflect.DeepEqual(got.IDs, []int64{b}) || got.Rev.Rev != 2 {
		t.Errorf("taking off sent %+v, want file %d at revision 2", got, b)
	}
	if err := tags.Add([]int64{a}, 9999); err == nil {
		t.Fatal("an unknown tag was put on")
	}
	time.Sleep(2 * hubEvery)
	if n := ev.count(api.EvTagsChanged); n != 2 {
		t.Errorf("a refused change was announced: %d events", n)
	}
}
