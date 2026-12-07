package event

import (
	"sync"
	"testing"

	"reflib/internal/api"
)

func TestTheGateDropsEventsUntilItOpens(t *testing.T) {
	ev := &recorder{}
	g := NewGate(ev.add)
	g.Emit(api.EvWorkerState, 1)
	if n := ev.count(api.EvWorkerState); n != 0 {
		t.Fatalf("%d events before the gate opened", n)
	}
	g.Open()
	g.Emit(api.EvWorkerState, 2)
	if n := ev.count(api.EvWorkerState); n != 1 || ev.last(api.EvWorkerState) != 2 {
		t.Errorf("after opening: %d events, the last %v", n, ev.last(api.EvWorkerState))
	}
}

func TestTheGateIsSafeForConcurrentUse(t *testing.T) {
	ev := &recorder{}
	g := NewGate(ev.add)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				g.Emit(api.EvThumbsReady, nil)
			}
		})
	}
	g.Open()
	wg.Wait()
	g.Emit(api.EvThumbsReady, nil)
	if n := ev.count(api.EvThumbsReady); n < 1 || n > 801 {
		t.Errorf("%d events", n)
	}
}
