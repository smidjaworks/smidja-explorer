package app

import (
	"context"
	"log"
	"sync"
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
// Each of the two holds only while its switch in the settings is on. What
// is on screen is made all the same. The zero value is not usable;
// call NewGovernor.
type Governor struct {
	plat c.Platform
	own  func() []int        // the app's processes, left out of what is measured
	hold func(reason string) // Backlog.Hold

	reason string    // the hold now, or empty
	clear  time.Time // when its signal ended, while waiting to resume

	mu     sync.Mutex
	pauses Pauses // the switches of the settings

	looks periodic
}

func NewGovernor(plat c.Platform, own func() []int, hold func(reason string)) *Governor {
	return &Governor{plat: plat, own: own, hold: hold, pauses: DefaultPauses}
}

// SetPauses changes which signals hold the work; the next look follows
// them. It reports whether they changed.
func (g *Governor) SetPauses(p Pauses) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	changed := g.pauses != p
	g.pauses = p
	return changed
}

// switches are the switches now.
func (g *Governor) switches() Pauses {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.pauses
}

// Start looks at the machine at once and then every governorEvery until
// Stop.
func (g *Governor) Start() {
	g.looks.Start(0, governorEvery, nil, func(context.Context) { g.look(time.Now()) })
}

// Stop ends the looking. It may be called before Start and more than once.
func (g *Governor) Stop() { g.looks.Stop() }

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
// program left. A signal whose switch is off holds nothing, and turning the
// switch off ends its hold at once.
func (g *Governor) step(a c.Activity, now time.Time) (string, bool) {
	p := g.switches()
	a.OnBattery = a.OnBattery && p.Battery
	a.FullScreenBusy = a.FullScreenBusy && p.FullScreen
	next := ""
	switch {
	case a.OnBattery:
		next = api.ReasonBattery
	case a.FullScreenBusy:
		next = api.ReasonGame
	case g.reason == api.ReasonGame && p.FullScreen:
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
