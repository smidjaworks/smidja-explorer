package testkit

import (
	"testing"
	"time"
)

func TestSameTakesEmptyForNil(t *testing.T) {
	t.Parallel()
	for _, v := range []any{nil, []int{}, map[string]int{}} {
		if !empty(v) {
			t.Errorf("%#v is not empty", v)
		}
	}
	if empty([]int{1}) || empty(0) {
		t.Error("a value with something in it is empty")
	}
	Same(t, "nil and empty", []int(nil), []int{})
}

func TestWaitForReturnsTheValueOnceReady(t *testing.T) {
	t.Parallel()
	n := 0
	got := WaitFor(t, time.Second, "three asks", func() (int, bool) {
		n++
		return n, n == 3
	})
	if got != 3 {
		t.Errorf("got %d, want 3", got)
	}
}

func TestEventsKeepWhatTheyAreSent(t *testing.T) {
	t.Parallel()
	var ev Events
	if ev.Last("a") != nil || ev.Count("a") != 0 {
		t.Error("the zero value holds events")
	}
	ev.Add("a", 1)
	ev.Add("a", 2)
	ev.Add("b", 3)
	if ev.Count("a") != 2 || ev.Last("a") != 2 || len(ev.All("a")) != 2 || ev.Names()["b"] != 1 {
		t.Errorf("events %+v", ev.Names())
	}
}
