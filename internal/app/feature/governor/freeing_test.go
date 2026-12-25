package governor

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// slowCard is a card whose freeing waits for the batch in flight: until the
// test lets it go, or its context ends.
type slowCard struct {
	begun  chan struct{} // one for each freeing begun
	batch  chan struct{} // one lets a freeing end
	freed  atomic.Int32  // the freeings that got through
	ended  atomic.Int32  // those a resume or the stop ended
	inside atomic.Int32
	twice  atomic.Bool // two ran at once
}

func newSlowCard() *slowCard {
	return &slowCard{begun: make(chan struct{}, 8), batch: make(chan struct{})}
}

func (s *slowCard) free(ctx context.Context) {
	if s.inside.Add(1) > 1 {
		s.twice.Store(true)
	}
	defer s.inside.Add(-1)
	s.begun <- struct{}{}
	select {
	case <-s.batch:
		s.freed.Add(1)
	case <-ctx.Done():
		s.ended.Add(1)
	}
}

// slowGovernor is a governor over a slow card, and the heavy work's
// reasons its listeners were told.
func slowGovernor(t *testing.T) (*Governor, *slowCard, *testkit.Events) {
	t.Helper()
	card, told := newSlowCard(), &testkit.Events{}
	g := NewGovernor(platformtest.NewFake(), func() []int { return nil }, nil)
	g.FreeCard = card.free
	g.OnChange(func(class c.WorkClass, _ c.Allowance, reason string) {
		if class == c.WorkHeavy {
			told.Add("heavy", reason)
		}
	})
	t.Cleanup(g.Stop)
	return g, card, told
}

// A pause is told and its call returns while the batch in flight still
// runs; a resume ends the freeing that waits, so the models stay loaded.
func TestAPauseIsToldBeforeTheCardIsFreed(t *testing.T) {
	t.Parallel()
	g, card, told := slowGovernor(t)
	g.PauseFor(time.Hour)
	if got := told.Last("heavy"); got != api.ReasonUserPause {
		t.Fatalf("told %v once the pause returned, want the pause", got)
	}
	<-card.begun
	g.EndPause()
	if got := told.Last("heavy"); got != "" {
		t.Errorf("told %v after the resume", got)
	}
	testkit.Eventually(t, "the freeing ended by the resume", func() bool { return card.ended.Load() == 1 })
	if a, why := g.Allow(c.WorkHeavy); a != c.AllowRun || card.freed.Load() != 0 {
		t.Errorf("after the resume: %v for %q, the card freed %d times; want running, not freed", a, why, card.freed.Load())
	}
}

// Pauses and resumes while a freeing runs start no second one beside it,
// and the last of them counts: held, the card is freed.
func TestAHoldDuringAFreeingFreesTheCardOnceMoreAfter(t *testing.T) {
	t.Parallel()
	g, card, _ := slowGovernor(t)
	for range 5 {
		g.PauseFor(time.Hour)
		g.EndPause()
	}
	g.PauseFor(time.Hour)
	card.batch <- struct{}{} // taken only by a freeing no resume ended
	testkit.Eventually(t, "the card freed", func() bool { return card.freed.Load() == 1 })
	if card.twice.Load() {
		t.Error("two freeings ran at once")
	}
}

// The stop ends a freeing that waits for its batch and returns only once it
// ended; a pause after it frees nothing.
func TestTheStopEndsTheFreeing(t *testing.T) {
	t.Parallel()
	g, card, _ := slowGovernor(t)
	g.PauseFor(time.Hour)
	<-card.begun
	g.Stop()
	if card.ended.Load() != 1 || card.inside.Load() != 0 {
		t.Errorf("after the stop %d freeings ended, %d still run", card.ended.Load(), card.inside.Load())
	}
	g.EndPause()
	g.PauseFor(time.Hour)
	select {
	case <-card.begun:
		t.Error("a freeing began after the stop")
	default:
	}
}

// A card read only as a whole is judged by each check of ten seconds,
// whatever others' use is averaged over.
func TestEachCheckOfTheWholeCardIsJudgedByItself(t *testing.T) {
	t.Parallel()
	for _, window := range []int{4, 10, 14, 60, 119, 120} {
		l := limits(DefaultLimits)
		l.GPUWindowSeconds = window
		busyCard := c.GPUUsage{Source: c.GPUFromWhole, WholePct: 60, OthersPct: -1}
		var w gpuWatch
		now, checked := time.Unix(0, 0), 0
		held, checking := false, false
		for end := now.Add(GPUCheckEvery + GPUCheckFor + Every); !held && now.Before(end); now = now.Add(Every) {
			// The models work whenever no check holds them.
			held, checking = w.step(busyCard, nil, !checking, now, l)
			if checking {
				checked++
			}
		}
		if !held || checked == 0 {
			t.Errorf("averaged over %d s: held %v after %d looks of a check, want held by the first check", window, held, checked)
		}
	}
}
