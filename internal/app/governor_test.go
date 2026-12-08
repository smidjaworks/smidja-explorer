package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"
)

func TestAHoldPausesTheBacklogAndSaysWhy(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	jobs := NewJobService(bt.core)
	plat := platformtest.NewFake()
	plat.Now.FullScreenBusy = true
	g := NewGovernor(plat, func() []int { return nil }, bt.b.Hold)
	g.Look(time.Now())
	bt.start(t)
	time.Sleep(50 * time.Millisecond)
	if bt.maker.Calls.Load() != 0 {
		t.Fatalf("%d thumbnails were made while held", bt.maker.Calls.Load())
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
