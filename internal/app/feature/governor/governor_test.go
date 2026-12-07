package governor

import (
	"errors"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// The governor's own steps and limits, on a clock of the test's; its
// holds of the app's work are tested in internal/app.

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
		{72*time.Second + Quiet - time.Second, c.Activity{}, api.ReasonGame, false},
		{72*time.Second + Quiet, c.Activity{}, "", true},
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

func TestStoredLimitsMissingOrOutOfBoundsAreTheirDefaults(t *testing.T) {
	got := limitsFrom(`{"gpuHoldPct": 50, "quietSeconds": 1, "modelHeadroomMb": 99999}`)
	want := DefaultLimits
	want.GPUHoldPct = 50
	if got != want {
		t.Errorf("read %+v, want %+v", got, want)
	}
	if got := limitsFrom("not json"); got != DefaultLimits {
		t.Errorf("text that does not parse: %+v", got)
	}
}

func TestTheDefaultLimitsAreInTheirBounds(t *testing.T) {
	if outOfRange(DefaultLimits) != nil {
		t.Error("a default is out of its bounds")
	}
}

// Every limit below its least or above its most is refused (ADR 0021).
func TestEachLimitOutOfItsBoundsIsRefused(t *testing.T) {
	for _, f := range limitFields {
		lo, hi := LimitsMin, LimitsMax
		for _, v := range []int{*f.of(&lo) - 1, *f.of(&hi) + 1} {
			l := DefaultLimits
			*f.of(&l) = v
			var e *api.APIError
			if err := CheckLimits(l); !errors.As(err, &e) || e.Reason != api.ReasonLimitOutOfRange {
				t.Errorf("%s at %d: %v", f.name, v, err)
			}
		}
	}
}
