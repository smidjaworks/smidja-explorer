package app

import (
	"testing"

	"reflib/internal/api"
)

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
