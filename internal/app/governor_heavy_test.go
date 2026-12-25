package app

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
)

// The rules of ADR 0047 §12 on the fake platform and a fake clock: each
// look is governorEvery after the last.

const (
	appPID     = 100
	webViewPID = 101 // the web view's process, started by the app
	gamePID    = 200 // another program
)

type govTest struct {
	t        *testing.T
	g        *Governor
	plat     *platformtest.Fake
	now      time.Time
	freed    atomic.Int32 // the times the card was freed, beside the looks
	told     []string     // what the listeners heard: "heavy:gpu_busy"
	lightNow string       // what the backlog's hold was told last
}

func newGovTest(t *testing.T) *govTest {
	plat := platformtest.NewFake()
	plat.GPU = &c.GPUUsage{Source: c.GPUFromNVML, WholePct: 10, MemFreeMB: 4000, MemTotalMB: 12288}
	plat.GPUProcs = map[int]platformtest.GPUProc{}
	plat.Children = map[int][]int{appPID: {webViewPID}}
	gt := &govTest{t: t, plat: plat, now: time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)}
	own := NewOwnProcesses(plat, appPID, func() int { return 0 })
	own.Clock = gt.clock
	gt.g = NewGovernor(plat, own.PIDs, func(reason string) { gt.lightNow = reason })
	gt.g.Clock = gt.clock
	gt.g.FreeCard = func(context.Context) { gt.freed.Add(1) }
	t.Cleanup(gt.g.Stop)
	gt.g.OnChange(func(class c.WorkClass, a c.Allowance, reason string) {
		if class == c.WorkHeavy {
			gt.told = append(gt.told, "heavy:"+reason)
		}
	})
	return gt
}

// wantFreed waits until the card was freed n times.
func (gt *govTest) wantFreed(n int32) {
	gt.t.Helper()
	eventually(gt.t, "the card is freed", func() bool { return gt.freed.Load() >= n })
	if got := gt.freed.Load(); got != n {
		gt.t.Errorf("the card was freed %d times, want %d", got, n)
	}
}

func (gt *govTest) clock() time.Time { return gt.now }

// use sets a process's use of the card.
func (gt *govTest) use(pid, pct, enc int) {
	gt.plat.GPUProcs[pid] = platformtest.GPUProc{Pct: pct, EncPct: enc}
}

// wait looks every governorEvery for d.
func (gt *govTest) wait(d time.Duration) {
	for end := gt.now.Add(d); gt.now.Before(end); {
		gt.now = gt.now.Add(governorEvery)
		gt.g.Look(gt.now)
	}
}

// want checks both classes' holds.
func (gt *govTest) want(what, light, heavy string) {
	gt.t.Helper()
	_, gotLight := gt.g.Allow(c.WorkLight)
	_, gotHeavy := gt.g.Allow(c.WorkHeavy)
	if gotLight != light || gotHeavy != heavy {
		gt.t.Errorf("%s: light held for %q, heavy for %q; want %q, %q", what, gotLight, gotHeavy, light, heavy)
	}
	if a, _ := gt.g.Allow(c.WorkInteractive); a != c.AllowRun {
		gt.t.Errorf("%s: what is on screen is %v", what, a)
	}
}

func TestOtherProgramsUseOfTheCardHoldsOnlyHeavyWorkAndFreesTheCard(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.wait(20 * time.Second)
	gt.want("a quiet card", "", "")
	gt.use(gamePID, 30, 0)
	gt.wait(governorEvery)
	gt.want("one busy moment", "", "")
	gt.wait(gpuWindow)
	gt.want("busy over the window", "", reasonGPU)
	gt.wantFreed(1)
	if gt.lightNow != "" {
		t.Errorf("the thumbnails held for %q; want not held", gt.lightNow)
	}
	gt.use(gamePID, 4, 0)
	gt.wait(governorQuiet - governorEvery)
	gt.want("quiet for less than two minutes", "", reasonGPU)
	gt.use(gamePID, 6, 0)
	gt.wait(governorEvery)
	gt.use(gamePID, 0, 0)
	gt.wait(governorQuiet) // the quiet starts at the first quiet look
	gt.want("a busy moment started the quiet again", "", reasonGPU)
	gt.wait(governorEvery)
	gt.want("quiet for two minutes", "", "")
	if want := []string{"heavy:" + reasonGPU, "heavy:"}; !slices.Equal(gt.told, want) {
		t.Errorf("the listeners heard %v, want %v", gt.told, want)
	}
}

func TestTheEncoderHoldsAtALowerShare(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.use(gamePID, 2, 10)
	gt.wait(gpuWindow + governorEvery)
	gt.want("a stream being encoded", "", reasonGPU)
}

func TestTheAppsOwnProcessesAreNotOtherPrograms(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.use(appPID, 40, 0)
	gt.use(webViewPID, 60, 20) // the owner scrolls
	gt.use(gamePID, 3, 0)
	gt.wait(time.Minute)
	gt.want("the app's own drawing", "", "")
	gt.plat.Children[webViewPID] = []int{webViewPID + 1} // a renderer started later
	gt.use(webViewPID+1, 50, 0)
	gt.wait(ownEvery)
	gt.want("a renderer the web view started", "", "")
	gt.use(gamePID, 20, 0)
	gt.wait(gpuWindow + governorEvery)
	gt.want("another program", "", reasonGPU)
}

func TestRunNowIgnoresTheCardUntilItEnds(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.use(gamePID, 50, 0)
	gt.wait(gpuWindow + governorEvery)
	gt.want("before", "", reasonGPU)
	runAt := gt.now
	gt.g.RunNow(5 * time.Hour) // held to two hours
	gt.want("run now", "", "")
	gt.plat.Now.FullScreenBusy = true
	gt.wait(governorEvery)
	gt.want("run now and a full-screen game", api.ReasonGame, api.ReasonGame)
	gt.plat.Now.FullScreenBusy = false
	gt.wait(governorQuiet + governorEvery)
	gt.want("run now after the game", "", "")
	gt.wait(runAt.Add(runNowAtMost).Sub(gt.now) - governorEvery)
	gt.want("just before two hours", "", "")
	gt.wait(2 * governorEvery)
	gt.want("after two hours", "", reasonGPU)
	gt.g.RunNow(time.Hour)
	gt.g.RunNow(0) // the queue is empty
	gt.want("run now ended by the scheduler", "", reasonGPU)
}

func TestPauseForAnHourHoldsEverything(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.g.PauseFor(time.Hour)
	gt.want("paused", api.ReasonUserPause, api.ReasonUserPause)
	gt.wantFreed(1)
	if gt.lightNow != api.ReasonUserPause {
		t.Errorf("the backlog held for %q", gt.lightNow)
	}
	gt.wait(time.Hour - governorEvery)
	gt.want("within the hour", api.ReasonUserPause, api.ReasonUserPause)
	gt.wait(governorEvery)
	gt.want("after the hour", "", "")
	gt.g.PauseFor(time.Hour)
	gt.g.RunNow(time.Minute)
	gt.want("run now ends a pause", "", "")
}

func TestSetHoursAcrossMidnight(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.g.SetRules(BackgroundRules{Mode: ModeScheduled, Hours: [2]int{22, 6}})
	steps := []struct {
		at   int // hour of the day
		want string
	}{{20, reasonHours}, {22, ""}, {23, ""}, {0, ""}, {5, ""}, {6, reasonHours}, {12, reasonHours}}
	for _, s := range steps {
		gt.now = time.Date(2026, 12, 1, s.at, 0, 0, 0, time.UTC).Add(-governorEvery)
		gt.wait(governorEvery)
		gt.want("at "+gt.now.Format("15:04"), "", s.want)
	}
	gt.g.SetRules(DefaultBackgroundRules)
	gt.wait(governorEvery)
	gt.want("hours turned off", "", "")
	if got := DefaultBackgroundRules.Hours; got != [2]int{1, 7} {
		t.Errorf("the default hours: %v", got)
	}
}

func TestAListedProgramAndOnlyWhenISay(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.plat.Programs = []string{"explorer.exe", "game.exe"}
	gt.g.SetRules(BackgroundRules{Mode: ModeAuto, Hours: [2]int{1, 7}, Programs: []string{"Other", "Game.EXE"}})
	gt.wait(governorEvery)
	gt.want("a listed program", "", reasonProgram+"Game.EXE")
	gt.plat.Programs = []string{"explorer.exe"}
	gt.wait(governorEvery)
	gt.want("it ended", "", "")
	gt.g.SetRules(BackgroundRules{Mode: ModeManual, Hours: [2]int{1, 7}})
	gt.wait(governorEvery)
	gt.want("only when I say", "", reasonManual)
	gt.g.RunNow(time.Hour)
	gt.want("the owner said", "", "")
}

func TestAModelLoadsOnlyWithItsMemoryAndAGigabyteFree(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	if ok, _ := gt.g.CanLoad(1000); !ok {
		t.Error("before any reading the memory is not known, and a model may load")
	}
	gt.wait(governorEvery) // 4,000 MB free
	if ok, _ := gt.g.CanLoad(2976); !ok {
		t.Error("2,976 MB and a gigabyte fit in 4,000 MB")
	}
	if ok, reason := gt.g.CanLoad(2977); ok || reason != reasonModelMemory {
		t.Errorf("2,977 MB: %v, %q", ok, reason)
	}
}

func TestACardReadAsAWholeIsReadWhileTheWorkerIdles(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.plat.GPU = &c.GPUUsage{Source: c.GPUFromWhole, WholePct: 60, OthersPct: -1, MemFreeMB: -1}
	busy := true
	gt.g.ModelBusy = func() bool { return busy }
	gt.wait(gpuCheckEvery)
	gt.want("the worker's own use is not the others'", "", "")
	gt.wait(governorEvery)
	gt.want("the check", "", reasonGPUCheck)
	gt.wantFreed(0)
	busy = false // the batch in flight ended
	gt.wait(gpuCheckFor)
	gt.want("others use the card", "", reasonGPU)
	gt.wantFreed(1)
}

func TestACardThatCannotBeReadHoldsNothing(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	gt.plat.GPU = nil
	gt.wait(time.Minute)
	gt.want("no card", "", "")
}

func TestTheRulesAreStoredMadeSoundAndLoaded(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	ctx := tctx
	core := newBareCore(t)
	if r, err := storedBackgroundRules(ctx, core.Lib); err != nil || !r.Equal(DefaultBackgroundRules) {
		t.Errorf("before any change: %+v, %v", r, err)
	}
	in := BackgroundRules{Mode: "sometimes", Hours: [2]int{25, 3}, Programs: []string{" game.exe ", "GAME", "", "obs64"}}
	if err := core.PutBackgroundRules(ctx, in); err != nil {
		t.Fatal(err)
	}
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil) // as at the next start
	if err := core.LoadPauses(ctx); err != nil {
		t.Fatal(err)
	}
	want := BackgroundRules{Mode: ModeAuto, Hours: [2]int{1, 7}, Programs: []string{"game.exe", "obs64"}}
	if got := core.Governor.Rules(); !got.Equal(want) {
		t.Errorf("loaded: %+v, want %+v", got, want)
	}
}
