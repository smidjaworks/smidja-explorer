package app

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The governor's limits (ADR 0021, ADR 0047 §12): settable, each between
// a smallest and a largest value checked here; the defaults are the values
// it was built with.

// limits are the governor's numbers in force.
type limits api.BackgroundLimits

// DefaultLimits are the limits until the owner changes them.
var DefaultLimits = api.BackgroundLimits{
	QuietSeconds: int(governorQuiet / time.Second), GPUHoldPct: gpuHoldPct, GPUHoldEncPct: gpuHoldEncPct,
	GPUQuietPct: gpuQuietPct, GPUWindowSeconds: int(gpuWindow / time.Second),
	RunNowMinutes: int(runNowAtMost / time.Minute), ModelHeadroomMB: modelHeadroomMB,
}

// limitsMin and limitsMax bound each limit. The window takes at least two
// looks of the governor.
var (
	limitsMin = api.BackgroundLimits{
		QuietSeconds: 10, GPUHoldPct: 1, GPUHoldEncPct: 1, GPUQuietPct: 0,
		GPUWindowSeconds: 2 * int(governorEvery/time.Second), RunNowMinutes: 5, ModelHeadroomMB: 0,
	}
	limitsMax = api.BackgroundLimits{
		QuietSeconds: 30 * 60, GPUHoldPct: 100, GPUHoldEncPct: 100, GPUQuietPct: 100,
		GPUWindowSeconds: 120, RunNowMinutes: 24 * 60, ModelHeadroomMB: 16384,
	}
)

// limitField is one limit by its JSON name.
type limitField struct {
	name string
	of   func(*api.BackgroundLimits) *int
}

var limitFields = []limitField{
	{"quietSeconds", func(l *api.BackgroundLimits) *int { return &l.QuietSeconds }},
	{"gpuHoldPct", func(l *api.BackgroundLimits) *int { return &l.GPUHoldPct }},
	{"gpuHoldEncPct", func(l *api.BackgroundLimits) *int { return &l.GPUHoldEncPct }},
	{"gpuQuietPct", func(l *api.BackgroundLimits) *int { return &l.GPUQuietPct }},
	{"gpuWindowSeconds", func(l *api.BackgroundLimits) *int { return &l.GPUWindowSeconds }},
	{"runNowMinutes", func(l *api.BackgroundLimits) *int { return &l.RunNowMinutes }},
	{"modelHeadroomMb", func(l *api.BackgroundLimits) *int { return &l.ModelHeadroomMB }},
}

// keyLimits is the key of the limits.
const keyLimits = "backgroundLimits"

// outOfRange is the first limit outside its bounds, or nil.
func outOfRange(l api.BackgroundLimits) *limitField {
	lo, hi := limitsMin, limitsMax
	for i, f := range limitFields {
		if v := *f.of(&l); v < *f.of(&lo) || v > *f.of(&hi) {
			return &limitFields[i]
		}
	}
	return nil
}

// checkLimits refuses limits with one outside its bounds.
func checkLimits(l api.BackgroundLimits) error {
	f := outOfRange(l)
	if f == nil {
		return nil
	}
	lo, hi := limitsMin, limitsMax
	return fail(api.APIInvalid, api.ReasonLimitOutOfRange, "The limit "+f.name+" is out of its range", map[string]string{
		"limit": f.name, "min": strconv.Itoa(*f.of(&lo)), "max": strconv.Itoa(*f.of(&hi)),
	})
}

// limitsFrom reads stored limits over the defaults; a limit missing, or
// out of its bounds, is its default, and text that does not parse is the
// defaults.
func limitsFrom(text string) api.BackgroundLimits {
	l := DefaultLimits
	if json.Unmarshal([]byte(text), &l) != nil {
		return DefaultLimits
	}
	for f := outOfRange(l); f != nil; f = outOfRange(l) {
		def := DefaultLimits
		*f.of(&l) = *f.of(&def)
	}
	return l
}

// storedLimits are the stored limits, or the defaults when none are stored.
func storedLimits(ctx context.Context, store c.SettingsStore) (api.BackgroundLimits, error) {
	text, ok, err := store.Setting(ctx, keyLimits)
	if err != nil || !ok {
		return DefaultLimits, err
	}
	return limitsFrom(text), nil
}

// loadLimits hands the stored limits to the governor.
func (k *Core) loadLimits(ctx context.Context) error {
	l, err := storedLimits(ctx, k.Lib)
	if k.Governor != nil {
		k.Governor.SetLimits(l)
	}
	return err
}

// PutLimits checks and stores the limits and hands them to the governor,
// which follows them at once.
func (k *Core) PutLimits(ctx context.Context, l api.BackgroundLimits) error {
	if err := checkLimits(l); err != nil {
		return err
	}
	if err := k.Put(ctx, keyLimits, l); err != nil {
		return err
	}
	if k.Governor != nil && k.Governor.SetLimits(l) {
		log.Printf("governor: limits %+v", l)
	}
	return nil
}

// BackgroundLimits are the limits stored, their defaults and bounds.
func (s *SettingsService) BackgroundLimits() (api.BackgroundLimitsState, error) {
	l, err := storedLimits(context.Background(), s.core.Lib)
	if err != nil {
		return api.BackgroundLimitsState{}, storeError(err, errNotBuilt())
	}
	return api.BackgroundLimitsState{Values: l, Defaults: DefaultLimits, Min: limitsMin, Max: limitsMax}, nil
}

// SetBackgroundLimits stores the limits; one out of its bounds refuses all.
func (s *SettingsService) SetBackgroundLimits(l api.BackgroundLimits) error {
	return s.core.PutLimits(context.Background(), l)
}

// ResetBackgroundLimits goes back to the defaults and returns them.
func (s *SettingsService) ResetBackgroundLimits() (api.BackgroundLimits, error) {
	if err := s.core.PutLimits(context.Background(), DefaultLimits); err != nil {
		return api.BackgroundLimits{}, err
	}
	return DefaultLimits, nil
}

// quiet is how long a signal must be gone before the work resumes.
func (l limits) quiet() time.Duration { return time.Duration(l.QuietSeconds) * time.Second }

// window is how long others' use of the card is averaged over.
func (l limits) window() time.Duration { return time.Duration(l.GPUWindowSeconds) * time.Second }

// runNow is the longest "Run now" lasts.
func (l limits) runNow() time.Duration { return time.Duration(l.RunNowMinutes) * time.Minute }
