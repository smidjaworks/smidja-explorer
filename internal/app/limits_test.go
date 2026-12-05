package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"
)

// The governor's limits (ADR 0021): defaults, bounds, storing, reset, and
// the governor following them without a restart.

func TestTheLimitsDefaultToTheValuesTheGovernorWasBuiltWith(t *testing.T) {
	want := api.BackgroundLimits{
		QuietSeconds: 120, GPUHoldPct: 15, GPUHoldEncPct: 10, GPUQuietPct: 5,
		GPUWindowSeconds: 10, RunNowMinutes: 120, ModelHeadroomMB: 1024,
	}
	if DefaultLimits != want {
		t.Errorf("defaults %+v, want %+v", DefaultLimits, want)
	}
	if outOfRange(DefaultLimits) != nil {
		t.Error("a default is out of its bounds")
	}
	core, _, _ := newCore(t)
	got, err := NewSettingsService(core).BackgroundLimits()
	must(t, err)
	if got.Values != want || got.Defaults != want || got.Min != limitsMin || got.Max != limitsMax {
		t.Errorf("before any change: %+v", got)
	}
}

func TestALimitOutOfItsBoundsIsRefusedAndNothingStored(t *testing.T) {
	core, _, _ := newCore(t)
	s := NewSettingsService(core)
	for _, f := range limitFields {
		lo, hi := limitsMin, limitsMax
		for _, v := range []int{*f.of(&lo) - 1, *f.of(&hi) + 1} {
			l := DefaultLimits
			l.GPUHoldPct = 40 // a change that would be stored
			*f.of(&l) = v
			wantReason(t, f.name, s.SetBackgroundLimits(l), api.ReasonLimitOutOfRange)
		}
	}
	got, err := s.BackgroundLimits()
	must(t, err)
	if got.Values != DefaultLimits {
		t.Errorf("stored after refusals: %+v", got.Values)
	}
}

func TestTheLimitsAreStoredLoadedAndReset(t *testing.T) {
	core, _, _ := newCore(t)
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil)
	s := NewSettingsService(core)
	l := api.BackgroundLimits{
		QuietSeconds: 30, GPUHoldPct: 40, GPUHoldEncPct: 20, GPUQuietPct: 3,
		GPUWindowSeconds: 20, RunNowMinutes: 30, ModelHeadroomMB: 512,
	}
	must(t, s.SetBackgroundLimits(l))
	if got := core.Governor.limitsNow(); got != limits(l) {
		t.Errorf("the governor follows %+v, want %+v", got, l)
	}
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil) // as at the next start
	must(t, core.LoadPauses(tctx))
	if got := core.Governor.limitsNow(); got != limits(l) {
		t.Errorf("loaded %+v, want %+v", got, l)
	}
	back, err := s.ResetBackgroundLimits()
	must(t, err)
	if back != DefaultLimits || core.Governor.limitsNow() != limits(DefaultLimits) {
		t.Errorf("after reset: %+v, the governor %+v", back, core.Governor.limitsNow())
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

func TestTheGovernorFollowsTheLimitsAtOnce(t *testing.T) {
	gt := newGovTest(t)
	l := DefaultLimits
	l.QuietSeconds, l.GPUHoldPct, l.ModelHeadroomMB = 20, 50, 2000
	gt.g.SetLimits(l)
	gt.use(gamePID, 30, 0) // under the raised share
	gt.wait(gpuWindow + governorEvery)
	gt.want("30% of the card under a 50% limit", "", "")
	gt.use(gamePID, 60, 0)
	gt.wait(gpuWindow + governorEvery)
	gt.want("60% of the card", "", reasonGPU)
	gt.use(gamePID, 0, 0)
	gt.wait(20 * time.Second) // the quiet starts at the first quiet look
	gt.want("quiet for less than the shorter limit", "", reasonGPU)
	gt.wait(governorEvery)
	gt.want("quiet for the shorter limit", "", "")
	if ok, _ := gt.g.CanLoad(2500); ok {
		t.Error("a model loaded with less than the raised headroom free") // 4000 free
	}
	if ok, _ := gt.g.CanLoad(2000); !ok {
		t.Error("a model did not load with the raised headroom free")
	}
}

func TestRunNowIsHeldToTheLimitAndALowerLimitShortensIt(t *testing.T) {
	gt := newGovTest(t)
	s := jobsOn(gt)
	l := DefaultLimits
	l.RunNowMinutes = 30
	gt.g.SetLimits(l)
	must(t, s.RunNow(90))
	if st := state(t, s); st.UntilMs != gt.now.Add(30*time.Minute).UnixMilli() {
		t.Errorf("run now under a 30 minute limit: %+v", st)
	}
	l.RunNowMinutes = 10
	gt.g.SetLimits(l)
	if st := state(t, s); st.UntilMs != gt.now.Add(10*time.Minute).UnixMilli() {
		t.Errorf("run now after the limit was lowered: %+v", st)
	}
}
