package app

import (
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The owner's overrides and the card's reading through the job service
// (board 6, board 7), on the governor's fake clock and platform.

func jobsOn(gt *govTest) *JobService {
	core := NewCore(memlib.New(), gt.plat, gt.plat, aRun())
	core.Governor = gt.g
	return NewJobService(core)
}

// state is the background state the service reports.
func state(t *testing.T, s *JobService) api.BackgroundState {
	t.Helper()
	st, err := s.Background()
	must(t, err)
	return st
}

func TestRunNowAndPauseForThroughTheService(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	told := 0
	gt.g.OnOverride(func() { told++ })
	must(t, s.RunNow(500))
	st := state(t, s)
	if st.Override != api.OverrideRunNow || st.UntilMs != gt.now.Add(runNowAtMost).UnixMilli() || st.Heavy != "run" {
		t.Errorf("run now, held to two hours: %+v", st)
	}
	must(t, s.PauseFor(60))
	st = state(t, s)
	if st.Override != api.OverridePause || st.Heavy != "paused" || st.HeavyReason != api.ReasonUserPause ||
		st.UntilMs != gt.now.Add(time.Hour).UnixMilli() {
		t.Errorf("paused for an hour: %+v", st)
	}
	must(t, s.RunNow(0)) // the end of run now leaves the pause
	if st := state(t, s); st.Override != api.OverridePause {
		t.Errorf("ending run now ended the pause: %+v", st)
	}
	must(t, s.PauseFor(0))
	if st := state(t, s); st.Override != "" || st.Heavy != "run" || st.UntilMs != 0 {
		t.Errorf("resumed: %+v", st)
	}
	if told != 3 {
		t.Errorf("the override listeners were told %d times, want 3", told)
	}
}

func TestRunNowRunsOutAndEndsWithTheQueue(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	gt.g.SetRules(BackgroundRules{Mode: ModeManual, Hours: [2]int{1, 7}})
	gt.wait(governorEvery)
	if st := state(t, s); st.HeavyReason != api.ReasonManual || st.Heavy != "paused" {
		t.Fatalf("only when I say: %+v", st)
	}
	must(t, s.RunNow(1))
	told := 0
	gt.g.OnOverride(func() { told++ })
	gt.wait(time.Minute + governorEvery)
	if st := state(t, s); st.Override != "" || st.HeavyReason != api.ReasonManual || told != 1 {
		t.Errorf("after its minute: %+v, told %d", st, told)
	}
	must(t, s.RunNow(30))
	gt.g.EndRunNow() // the scheduler, the queue empty
	if st := state(t, s); st.Override != "" || st.HeavyReason != api.ReasonManual {
		t.Errorf("after the queue ran out: %+v", st)
	}
}

func TestTheCardsReadingAndItsSwitch(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	if r, _ := s.GPU(); r.Readable || r.OthersPct != -1 {
		t.Errorf("before any look: %+v", r)
	}
	gt.use(gamePID, 40, 3)
	gt.wait(gpuWindow + governorEvery)
	r, err := s.GPU()
	must(t, err)
	if !r.Readable || r.Source != c.GPUFromNVML || r.OthersPct != 40 || r.OthersEncPct != 3 || r.MemTotalMB != 12288 {
		t.Errorf("reading %+v", r)
	}
	gt.want("another program", "", reasonGPU)
	gt.g.SetPauses(Pauses{FullScreen: true, Battery: true})
	gt.wait(governorEvery)
	gt.want("the card's switch off", "", "")
}

func TestRunningProgramsAreEachOnceSorted(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	gt.plat.Programs = []string{"steam.exe", "Blender.exe", " ", "[System Process]", "Registry", "blender.exe", "audiodg.exe"}
	got, err := s.RunningPrograms()
	must(t, err)
	if !slices.Equal(got, []string{"audiodg.exe", "Blender.exe", "steam.exe"}) {
		t.Errorf("programs %v", got)
	}
}

func TestOverridesWithoutAGovernor(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewJobService(core)
	if err := s.RunNow(10); reason(err) != api.ReasonNotBuilt {
		t.Errorf("run now: %v", err)
	}
	if err := s.PauseFor(10); apptest.APIError(err) == nil {
		t.Errorf("pause: %v", err)
	}
	if err := s.RunNowPastHolds(); apptest.APIError(err) == nil {
		t.Errorf("run now past the holds: %v", err)
	}
	if d, err := s.Describe(); err != nil || d.Models == nil {
		t.Errorf("describe without a scheduler: %+v, %v", d, err)
	}
}

func TestTheBacklogsStateCarriesTheHeavyHold(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	b := thumbwork.NewBacklog(memlib.New(), nil, func() bool { return true }, aRun())
	b.Heavy = gt.g.Fill
	gt.use(gamePID, 50, 0)
	gt.wait(gpuWindow + governorEvery)
	st := b.Background()
	if st.Light != "run" || st.Heavy != "paused" || st.HeavyReason != reasonGPU {
		t.Errorf("held by the card: %+v", st)
	}
	b.Pause(true)
	st = b.Background()
	if st.Reason != api.ReasonUserPause || st.HeavyReason != reasonGPU {
		t.Errorf("the owner's pause beside the card: %+v", st)
	}
}

func TestTheOverrideSaysTheHoldItRunsPast(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	told := 0
	gt.g.OnOverride(func() { told++ })
	past := func(what, want string) {
		t.Helper()
		if got := state(t, s).OverriddenReason; got != want {
			t.Errorf("%s: the override runs past %q, want %q", what, got, want)
		}
	}
	gt.plat.Now.OnBattery = true
	gt.wait(governorEvery)
	past("no override", "")
	must(t, s.RunNowPastHolds())
	past("run now on battery", api.ReasonBattery)
	gt.plat.Now.OnBattery, gt.plat.Now.FullScreenBusy = false, true
	before := told
	gt.wait(governorEvery)
	past("run now before a full-screen program", api.ReasonGame)
	if told == before {
		t.Error("the listeners were not told the override runs past another hold")
	}
	gt.plat.Now.FullScreenBusy = false
	gt.wait(governorQuiet + governorEvery)
	past("run now with nothing in the way", "")
	gt.use(gamePID, 50, 0)
	gt.wait(gpuWindow + governorEvery)
	past("run now past a busy card", api.ReasonGPUBusy)
	gt.use(gamePID, 0, 0)
	gt.plat.Programs = []string{"game.exe"}
	gt.g.SetRules(BackgroundRules{Mode: ModeAuto, Hours: [2]int{1, 7}, Programs: []string{"Game.EXE"}})
	gt.wait(governorEvery)
	past("run now past a listed program", api.ReasonProgram+"Game.EXE")
	gt.plat.Programs = nil
	gt.g.SetRules(BackgroundRules{Mode: ModeScheduled, Hours: [2]int{1, 7}})
	gt.wait(governorQuiet + gpuWindow + governorEvery) // the card quiet again
	past("run now outside the hours", api.ReasonSchedule)
	gt.g.SetRules(BackgroundRules{Mode: ModeManual, Hours: [2]int{1, 7}})
	past("run now when only you say", api.ReasonManual)
	must(t, s.RunNow(0)) // Stop
	past("stopped", "")
	gt.plat.Now.OnBattery = true
	gt.wait(governorEvery)
	must(t, s.ResumeNow(api.JobThumbnail, true))
	past("resumed past the battery", api.ReasonBattery)
	must(t, s.PauseFor(60))
	past("paused for an hour", "")
}
