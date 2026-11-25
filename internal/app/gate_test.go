package app

import (
	"sync"
	"testing"

	"reflib/internal/api"
)

func TestTheGateDropsEventsUntilItOpens(t *testing.T) {
	ev := &events{}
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
	ev := &events{}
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

func TestBootOpensTheGate(t *testing.T) {
	core, _, _ := newCore(t)
	ev := &events{}
	core.Gate = NewGate(ev.add)
	core.Gate.Emit(api.EvBackgroundState, nil)
	if _, err := NewAppService("t", NewWorkerHost(nil, nil), core).Boot(); err != nil {
		t.Fatal(err)
	}
	core.Gate.Emit(api.EvBackgroundState, nil)
	if n := ev.count(api.EvBackgroundState); n != 1 {
		t.Errorf("%d events; want only the one after Boot", n)
	}
}
