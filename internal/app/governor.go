package app

import (
	"log"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// The governor's timing: how often it looks, and how long a full-screen
// program must be gone before the work resumes, so a game's loading screens
// do not start it again.
const (
	governorEvery = 2 * time.Second
	governorQuiet = 2 * time.Minute
)

// Governor holds the background work while a full-screen program is in
// front or the machine runs on battery: the part of ADR 0021 in phase 1a.
// What is on screen is made all the same. The zero value is not usable;
// call NewGovernor.
type Governor struct {
	plat c.Platform
	own  func() []int        // the app's processes, left out of what is measured
	hold func(reason string) // Backlog.Hold

	reason string    // the hold now, or empty
	clear  time.Time // when its signal ended, while waiting to resume

	quit chan struct{}
	done chan struct{}
}

func NewGovernor(plat c.Platform, own func() []int, hold func(reason string)) *Governor {
	return &Governor{plat: plat, own: own, hold: hold, quit: make(chan struct{}), done: make(chan struct{})}
}

// Start looks at the machine every governorEvery until Stop.
func (g *Governor) Start() {
	go func() {
		defer close(g.done)
		tick := time.NewTicker(governorEvery)
		defer tick.Stop()
		for {
			g.look(time.Now())
			select {
			case <-g.quit:
				return
			case <-tick.C:
			}
		}
	}()
}

// Stop ends the looking.
func (g *Governor) Stop() {
	close(g.quit)
	<-g.done
}

// look reads the machine once and holds or releases the work.
func (g *Governor) look(now time.Time) {
	a, err := g.plat.Activity(g.own())
	if err != nil {
		log.Printf("governor: %v", err)
		return
	}
	if reason, changed := g.step(a, now); changed {
		log.Printf("governor: background work %s", describe(reason))
		g.hold(reason)
	}
}

// step decides the hold from what the machine does now. A battery hold ends
// as soon as the power is back; a full-screen one governorQuiet after the
// program left.
func (g *Governor) step(a c.Activity, now time.Time) (string, bool) {
	next := ""
	switch {
	case a.OnBattery:
		next = api.ReasonBattery
	case a.FullScreenBusy:
		next = api.ReasonGame
	case g.reason == api.ReasonGame:
		if g.clear.IsZero() {
			g.clear = now
		}
		if now.Sub(g.clear) < governorQuiet {
			next = api.ReasonGame
		}
	}
	if next != api.ReasonGame || a.FullScreenBusy {
		g.clear = time.Time{}
	}
	changed := next != g.reason
	g.reason = next
	return next, changed
}

func describe(reason string) string {
	if reason == "" {
		return "resumed"
	}
	return "held: " + reason
}
