package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
)

func TestTheGovernorHoldsForAGameAndForTheBattery(t *testing.T) {
	g := NewGovernor(platformtest.NewFake(), nil, nil)
	t0 := time.Date(2026, 11, 24, 20, 0, 0, 0, time.UTC)
	steps := []struct {
		at      time.Duration
		a       c.Activity
		want    string
		changed bool
	}{
		{0, c.Activity{}, "", false},
		{2 * time.Second, c.Activity{FullScreenBusy: true}, api.ReasonGame, true},
		{4 * time.Second, c.Activity{}, api.ReasonGame, false}, // the game left; the quiet starts
		{70 * time.Second, c.Activity{FullScreenBusy: true}, api.ReasonGame, false},
		{72 * time.Second, c.Activity{}, api.ReasonGame, false}, // it came back: the quiet starts again
		{72*time.Second + governorQuiet - time.Second, c.Activity{}, api.ReasonGame, false},
		{72*time.Second + governorQuiet, c.Activity{}, "", true},
		{300 * time.Second, c.Activity{OnBattery: true, FullScreenBusy: true}, api.ReasonBattery, true},
		{302 * time.Second, c.Activity{}, "", true}, // power back: at once
	}
	for i, s := range steps {
		got, changed := g.step(s.a, t0.Add(s.at))
		if got != s.want || changed != s.changed {
			t.Errorf("step %d at %s: %q, changed %v; want %q, %v", i, s.at, got, changed, s.want, s.changed)
		}
	}
}

func TestAHoldPausesTheBacklogAndSaysWhy(t *testing.T) {
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	jobs := NewJobService(bt.core)
	plat := platformtest.NewFake()
	plat.Now.FullScreenBusy = true
	g := NewGovernor(plat, func() []int { return nil }, bt.b.Hold)
	g.look(time.Now())
	bt.start(t)
	time.Sleep(50 * time.Millisecond)
	if bt.maker.calls.Load() != 0 {
		t.Fatalf("%d thumbnails were made while held", bt.maker.calls.Load())
	}
	if bg, _ := jobs.Background(); bg.Light != "paused" || bg.Reason != api.ReasonGame {
		t.Errorf("background while held: %+v", bg)
	}
	// The owner's pause comes first: it is the one they can undo.
	if err := jobs.Pause(""); err != nil {
		t.Fatal(err)
	}
	if bg, _ := jobs.Background(); bg.Reason != api.ReasonUserPause {
		t.Errorf("background with both: %+v", bg)
	}
	if err := jobs.Resume(""); err != nil {
		t.Fatal(err)
	}
	if bg, _ := jobs.Background(); bg.Reason != api.ReasonGame {
		t.Errorf("after the owner's resume, still held for the game: %+v", bg)
	}
	bt.b.Hold("")
	eventually(t, "the queue is worked through once released", func() bool { return bt.idle(t) })
}

func TestASwitchTurnedOffHoldsNothingAndEndsItsHoldAtOnce(t *testing.T) {
	g := NewGovernor(platformtest.NewFake(), nil, nil)
	t0 := time.Date(2026, 11, 25, 20, 0, 0, 0, time.UTC)
	game, battery := c.Activity{FullScreenBusy: true}, c.Activity{OnBattery: true}
	if got, _ := g.step(game, t0); got != api.ReasonGame {
		t.Fatalf("a game with the switch on: %q", got)
	}
	if !g.SetPauses(Pauses{FullScreen: false, Battery: true}) {
		t.Error("a changed switch was not reported")
	}
	if got, changed := g.step(game, t0.Add(2*time.Second)); got != "" || !changed {
		t.Errorf("the switch turned off during a game: %q, changed %v", got, changed)
	}
	if got, _ := g.step(c.Activity{OnBattery: true, FullScreenBusy: true}, t0.Add(4*time.Second)); got != api.ReasonBattery {
		t.Errorf("on battery with its switch on: %q", got)
	}
	g.SetPauses(Pauses{})
	if got, _ := g.step(battery, t0.Add(6*time.Second)); got != "" {
		t.Errorf("on battery with both switches off: %q", got)
	}
	if g.SetPauses(Pauses{}) {
		t.Error("the same switches were reported as a change")
	}
}
