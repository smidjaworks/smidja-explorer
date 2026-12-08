package app

import (
	"testing"

	"reflib/internal/api"
)

func TestBootOpensTheGate(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	ev := &events{}
	core.Gate = NewGate(ev.Add)
	core.Gate.Emit(api.EvBackgroundState, nil)
	if _, err := NewAppService("t", NewWorkerHost(nil, nil), core).Boot(); err != nil {
		t.Fatal(err)
	}
	core.Gate.Emit(api.EvBackgroundState, nil)
	if n := ev.Count(api.EvBackgroundState); n != 1 {
		t.Errorf("%d events; want only the one after Boot", n)
	}
}
