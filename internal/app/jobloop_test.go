package app

import (
	"context"
	"testing"
	"time"
)

// Kicks while the loop works are one: the wait after takes one, and the
// one after that waits for the time.
func TestALoopsKicksCoalesce(t *testing.T) {
	l := newLoop()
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
	l := newLoop()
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
	l := newLoop()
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
