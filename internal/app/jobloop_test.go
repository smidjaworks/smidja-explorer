package app

import (
	"context"
	"testing"
	"time"
)

// Kicks while the loop works are one: the wait after takes one, and the
// one after that waits for the time.
func TestALoopsKicksCoalesce(t *testing.T) {
	l := newLoop("", nil)
	l.Kick()
	l.Kick()
	l.Kick()
	ctx := context.Background()
	if got := l.await(ctx, time.Hour); got != wokeKick {
		t.Fatalf("the first wait woke by %v, want a kick", got)
	}
	if got := l.await(ctx, time.Millisecond); got != wokeTime {
		t.Errorf("the second wait woke by %v, want the time", got)
	}
}

// A wait returns on a kick, on the time, and false once ctx ends; a wait
// without a time waits for a kick alone.
func TestALoopsWaitEnds(t *testing.T) {
	l := newLoop("", nil)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		l.Kick()
	}()
	if !l.wait(ctx, 0) {
		t.Fatal("a wait for a kick ended as stopped")
	}
	if l.kicked() {
		t.Error("a kick waits after the wait took it")
	}
	l.Kick()
	for range 2 {
		if !l.kicked() {
			t.Error("kicked took the kick it saw")
		}
	}
	cancel()
	<-l.wake
	if l.wait(ctx, time.Hour) {
		t.Error("a wait after the end said true")
	}
}

// Stop ends the loop's context and waits for it; nothing starts after.
func TestALoopsStopEndsIt(t *testing.T) {
	l := newLoop("", nil)
	ended := make(chan struct{})
	l.start(func(ctx context.Context) {
		for l.wait(ctx, 0) {
		}
		close(ended)
	})
	l.Stop()
	select {
	case <-ended:
	default:
		t.Fatal("Stop returned before the loop ended")
	}
	ran := false
	l.start(func(context.Context) { ran = true })
	l.Stop()
	if ran {
		t.Error("a loop started after Stop")
	}
}

// Halt ends the loop's context and returns at once; Stop then waits for
// the loop. Loops halted together wind down together: the app's end takes
// the slowest of them, not the sum (the quit that took long while a batch
// ran).
func TestHaltedLoopsWindDownTogether(t *testing.T) {
	const loops, unwind = 5, 200 * time.Millisecond
	all := make([]jobLoop, loops)
	for i := range all {
		all[i] = newLoop("", nil)
		all[i].start(func(ctx context.Context) {
			<-ctx.Done()
			time.Sleep(unwind) // the batch it was on, put back
		})
	}
	began := time.Now()
	for i := range all {
		all[i].Halt()
	}
	if took := time.Since(began); took > unwind/2 {
		t.Errorf("Halt waited: %s", took)
	}
	for i := range all {
		all[i].Stop()
	}
	if took := time.Since(began); took < unwind || took > 3*unwind {
		t.Errorf("the loops ended after %s, want about %s, not %s", took, unwind, loops*unwind)
	}
	ran := false
	all[0].start(func(context.Context) { ran = true })
	all[0].Stop()
	if ran {
		t.Error("a loop started after Halt")
	}
}
