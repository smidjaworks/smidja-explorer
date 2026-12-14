package event

import (
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/api"
	"reflib/internal/testkit"
)

// idEvents are the IDsChanged events sent under one name.
func idEvents(ev *testkit.Events, name string) []api.IDsChanged {
	var out []api.IDsChanged
	for _, e := range ev.All(name) {
		if got, ok := e.(api.IDsChanged); ok {
			out = append(out, got)
		}
	}
	return out
}

func TestTheHubSendsIDsTogetherWithTheNextRevision(t *testing.T) {
	t.Parallel()
	ev := &testkit.Events{}
	h := NewIDHub(api.EvThumbsReady, ev.Add)
	h.Add(3, 1)
	h.Add(1, 2)
	testkit.Eventually(t, "one event", func() bool { return ev.Count(api.EvThumbsReady) == 1 })
	h.Add(5)
	testkit.Eventually(t, "a second event", func() bool { return ev.Count(api.EvThumbsReady) == 2 })

	got := idEvents(ev, api.EvThumbsReady)
	if want := (api.IDsChanged{Rev: api.Rev{Rev: 1}, IDs: []int64{3, 1, 2}}); !reflect.DeepEqual(got[0], want) {
		t.Errorf("first event: got %+v, want %+v", got[0], want)
	}
	if want := (api.IDsChanged{Rev: api.Rev{Rev: 2}, IDs: []int64{5}}); !reflect.DeepEqual(got[1], want) {
		t.Errorf("second event: got %+v, want %+v", got[1], want)
	}
}

// In a bubble of its own (testing/synctest) the hub's timer and the
// sleeps run on its clock, not the wall's.
func TestTheHubSendsAtMostTenTimesASecond(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ev := &testkit.Events{}
		h := NewIDHub(api.EvThumbsReady, ev.Add)
		start := time.Now()
		for i := range int64(300) {
			h.Add(i)
			time.Sleep(time.Millisecond)
		}
		testkit.Eventually(t, "the last IDs are sent", func() bool {
			got := idEvents(ev, api.EvThumbsReady)
			return len(got) > 0 && slices.Contains(got[len(got)-1].IDs, 299)
		})
		limit := int(time.Since(start)/HubEvery) + 1
		if n := ev.Count(api.EvThumbsReady); n > limit {
			t.Errorf("%d events in %v, want at most %d", n, time.Since(start), limit)
		}
	})
}

func TestTooManyIDsMakeAReset(t *testing.T) {
	t.Parallel()
	ev := &testkit.Events{}
	h := NewIDHub(api.EvTagsChanged, ev.Add)
	many := make([]int64, hubCap+1)
	for i := range many {
		many[i] = int64(i + 1)
	}
	h.Add(many...)
	h.Add(7)
	testkit.Eventually(t, "one event", func() bool { return ev.Count(api.EvTagsChanged) == 1 })
	if got := idEvents(ev, api.EvTagsChanged)[0]; !got.Reset || len(got.IDs) != 0 {
		t.Errorf("got %d IDs, reset %v; want a reset with none", len(got.IDs), got.Reset)
	}
}

func TestANilHubSendsNothing(t *testing.T) {
	t.Parallel()
	var h *IDHub
	h.Add(1) // does not panic
	if NewIDHub(api.EvTagsChanged, nil) != nil {
		t.Error("a hub without an emitter was made")
	}
}

func TestAClosedHubSendsNothingMore(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ev := &testkit.Events{}
		h := NewIDHub(api.EvThumbsReady, ev.Add)
		h.Add(1, 2)
		h.Close()
		h.Add(3)
		time.Sleep(3 * HubEvery)
		if n := ev.Count(api.EvThumbsReady); n != 0 {
			t.Errorf("%d events after Close", n)
		}
		var none *IDHub
		none.Close()
	})
}

// Flushes of a hub leave in the order of their revisions.
func TestHubEventsLeaveInTheOrderOfTheirRevisions(t *testing.T) {
	t.Parallel()
	ev := &testkit.Events{}
	h := NewIDHub(api.EvTagsChanged, ev.Add)
	h.every = time.Millisecond
	for i := range 20 {
		h.Add(int64(i + 1))
		time.Sleep(3 * time.Millisecond)
	}
	h.Close()
	for i, e := range idEvents(ev, api.EvTagsChanged) {
		if e.Rev.Rev != int64(i+1) {
			t.Fatalf("event %d left with revision %d", i, e.Rev.Rev)
		}
	}
}
