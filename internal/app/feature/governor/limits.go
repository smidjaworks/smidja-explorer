package governor

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"

	c "reflib/internal/contracts"
)

// The governor's limits (ADR 0021, ADR 0047 §12): settable, each between
// a smallest and a largest value checked here; the defaults are the values
// it was built with.

// limits are the governor's numbers in force.
type limits api.BackgroundLimits

// DefaultLimits are the limits until the owner changes them.
var DefaultLimits = api.BackgroundLimits{
	QuietSeconds: int(Quiet / time.Second), GPUHoldPct: gpuHoldPct, GPUHoldEncPct: gpuHoldEncPct,
	GPUQuietPct: gpuQuietPct, GPUWindowSeconds: int(GPUWindow / time.Second),
	RunNowMinutes: int(RunNowAtMost / time.Minute), ModelHeadroomMB: modelHeadroomMB,
}

// LimitsMin and LimitsMax bound each limit. The window takes at least two
// looks of the governor.
var (
	LimitsMin = api.BackgroundLimits{
		QuietSeconds: 10, GPUHoldPct: 1, GPUHoldEncPct: 1, GPUQuietPct: 0,
		GPUWindowSeconds: 2 * int(Every/time.Second), RunNowMinutes: 5, ModelHeadroomMB: 0,
	}
	LimitsMax = api.BackgroundLimits{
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

// KeyLimits is the key of the limits.
const KeyLimits = "backgroundLimits"

// outOfRange is the first limit outside its bounds, or nil.
func outOfRange(l api.BackgroundLimits) *limitField {
	lo, hi := LimitsMin, LimitsMax
	for i, f := range limitFields {
		if v := *f.of(&l); v < *f.of(&lo) || v > *f.of(&hi) {
			return &limitFields[i]
		}
	}
	return nil
}

// CheckLimits refuses limits with one outside its bounds.
func CheckLimits(l api.BackgroundLimits) error {
	f := outOfRange(l)
	if f == nil {
		return nil
	}
	lo, hi := LimitsMin, LimitsMax
	return apierr.New(api.APIInvalid, api.ReasonLimitOutOfRange, "The limit "+f.name+" is out of its range", map[string]string{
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

// StoredLimits are the stored limits, or the defaults when none are stored.
func StoredLimits(ctx context.Context, store c.SettingsStore) (api.BackgroundLimits, error) {
	text, ok, err := store.Setting(ctx, KeyLimits)
	if err != nil || !ok {
		return DefaultLimits, err
	}
	return limitsFrom(text), nil
}

// quiet is how long a signal must be gone before the work resumes.
func (l limits) quiet() time.Duration { return time.Duration(l.QuietSeconds) * time.Second }

// window is how long others' use of the card is averaged over.
func (l limits) window() time.Duration { return time.Duration(l.GPUWindowSeconds) * time.Second }

// runNow is the longest "Run now" lasts.
func (l limits) runNow() time.Duration { return time.Duration(l.RunNowMinutes) * time.Minute }
