package app

import (
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
)

// The owner's pause of one kind, and "Resume now" (ADR 0021).

func TestPausingOneKindHoldsItAlone(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	jobs := NewJobService(bt.core)
	must(t, jobs.Pause(api.JobThumbnail))
	bt.start(t)
	time.Sleep(50 * time.Millisecond)
	if n := bt.maker.Calls.Load(); n != 0 {
		t.Fatalf("%d thumbnails were made with their kind paused", n)
	}
	bg, err := jobs.Background()
	must(t, err)
	if bg.Light != "run" || bg.Reason != "" || !slices.Equal(bg.PausedKinds, []string{api.JobThumbnail}) {
		t.Errorf("background with the thumbnails paused: %+v", bg)
	}
	if bt.b.Held() || bt.b.HeldFor(api.JobHash)() || !bt.b.HeldFor(api.JobThumbnail)() {
		t.Error("the pause of the thumbnails held other kinds, or not them")
	}
	if st := bt.line(t, api.JobThumbnail); !st.Paused {
		t.Errorf("the thumbnails' line: %+v", st)
	}
	if st := bt.line(t, api.JobHash); st.Paused {
		t.Errorf("the fingerprints' line: %+v", st)
	}
	must(t, jobs.Resume(api.JobThumbnail))
	eventually(t, "the thumbnails are made once resumed", func() bool { return bt.idle(t) })
	if bg, _ := jobs.Background(); len(bg.PausedKinds) != 0 || bg.PausedKinds == nil {
		t.Errorf("paused kinds after the resume: %#v", bg.PausedKinds)
	}
}

// line is the Queue's line of a kind.
func (bt *backlogTest) line(t *testing.T, kind string) api.JobStatus {
	t.Helper()
	lines, err := NewJobService(bt.core).Status()
	must(t, err)
	for _, st := range lines {
		if st.Kind == kind {
			return st
		}
	}
	t.Fatalf("no line of %s", kind)
	return api.JobStatus{}
}

func TestAKindWithoutAPauseOfItsOwnIsRefused(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	jobs := NewJobService(bt.core)
	for _, kind := range []string{api.JobScan, api.JobExport, "nonsense"} {
		wantReason(t, "pause "+kind, jobs.Pause(kind), api.ReasonKindNotPausable)
		wantReason(t, "resume "+kind, jobs.Resume(kind), api.ReasonKindNotPausable)
	}
}

func TestResumingOneKindWhileAllArePausedLeavesTheOthersPaused(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	jobs := NewJobService(bt.core)
	must(t, jobs.Pause(api.JobMerge))
	must(t, jobs.Pause("")) // the status pill's Pause
	if bg, _ := jobs.Background(); bg.Reason != api.ReasonUserPause || !bt.b.HeldFor(api.JobHash)() {
		t.Fatalf("all paused: %+v", bg)
	}
	must(t, jobs.Resume(api.JobHash))
	if bt.b.Held() || bt.b.HeldFor(api.JobHash)() {
		t.Error("the fingerprints are still held")
	}
	for _, kind := range pausableKinds {
		if kind != api.JobHash && !bt.b.HeldFor(kind)() {
			t.Errorf("%s went on with the fingerprints", kind)
		}
	}
	must(t, jobs.Resume("")) // the status pill's Resume: everything
	bg, _ := jobs.Background()
	if bg.Reason != "" || len(bg.PausedKinds) != 0 || bt.b.HeldFor(api.JobMerge)() {
		t.Errorf("after resuming all: %+v", bg)
	}
}

func TestResumeNowEndsThePausesAndNothingMore(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	must(t, s.PauseFor(60))
	must(t, s.ResumeNow(api.JobDescribe, false))
	if st := state(t, s); st.Override != "" || st.OverrideHolds || st.UntilMs != 0 {
		t.Errorf("resume now: %+v", st)
	}
	gt.plat.Now.OnBattery = true
	gt.wait(governorEvery)
	gt.want("resume now without the override, on battery", api.ReasonBattery, api.ReasonBattery)
	wantReason(t, "resume now of a scan", s.ResumeNow(api.JobScan, true), api.ReasonKindNotPausable)
}

func TestResumeNowPastTheHoldsEndsAtTheRunNowLimit(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	l := DefaultLimits
	l.RunNowMinutes = 30
	gt.g.SetLimits(l)
	gt.plat.Now.OnBattery = true
	gt.wait(governorEvery)
	gt.want("on battery", api.ReasonBattery, api.ReasonBattery)
	start := gt.now
	must(t, s.ResumeNow(api.JobThumbnail, true))
	gt.want("resumed past the battery", "", "")
	if gt.lightNow != "" {
		t.Errorf("the backlog is still held for %q", gt.lightNow)
	}
	st := state(t, s)
	if !st.OverrideHolds || st.Override != "" || st.UntilMs != start.Add(30*time.Minute).UnixMilli() {
		t.Errorf("resume now past the holds: %+v", st)
	}
	gt.g.ModelsDrained() // the models' work running out does not end it
	gt.plat.Now.FullScreenBusy = true
	gt.wait(30*time.Minute - governorEvery)
	gt.want("just before the limit, on battery and under a game", "", "")
	gt.wait(governorEvery)
	gt.want("at the limit", api.ReasonBattery, api.ReasonBattery)
	if st := state(t, s); st.Override != "" || st.OverrideHolds || gt.lightNow != api.ReasonBattery {
		t.Errorf("after the limit: %+v, the backlog held for %q", st, gt.lightNow)
	}
}

func TestResumeNowOfOneKindLeavesTheModelsToTheirOwnHolds(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	gt.use(gamePID, 50, 0)
	gt.wait(gpuWindow + governorEvery)
	gt.want("the card busy", "", reasonGPU)
	must(t, s.ResumeNow(api.JobThumbnail, false))
	gt.want("the thumbnails resumed", "", reasonGPU)
	gt.plat.Now.OnBattery = true
	gt.wait(governorEvery)
	must(t, s.ResumeNow(api.JobThumbnail, true))
	gt.want("the thumbnails resumed past the battery", "", reasonGPU)
	gt.g.SetRules(BackgroundRules{Mode: ModeManual, Hours: [2]int{1, 7}})
	gt.use(gamePID, 0, 0)
	gt.wait(governorQuiet + governorEvery)
	gt.want("only when I say, past the battery", "", reasonManual)
	if st := state(t, s); st.Override == api.OverrideRunNow || !st.OverrideHolds {
		t.Errorf("resume now of the thumbnails ran the models now: %+v", st)
	}
}

func TestRunNowPastTheHoldsOutlivesTheModelsWork(t *testing.T) {
	t.Parallel()
	gt := newGovTest(t)
	s := jobsOn(gt)
	gt.plat.Now.OnBattery = true
	gt.use(gamePID, 50, 0)
	gt.wait(gpuWindow + governorEvery)
	gt.want("on battery, the card busy", api.ReasonBattery, api.ReasonBattery)
	must(t, s.RunNowPastHolds())
	gt.want("run now past the battery", "", "")
	st := state(t, s)
	if st.Override != api.OverrideRunNow || !st.OverrideHolds || st.UntilMs != gt.now.Add(runNowAtMost).UnixMilli() {
		t.Errorf("run now past the holds: %+v", st)
	}
	gt.g.ModelsDrained()
	gt.want("the models' work ran out", "", reasonGPU)
	if st := state(t, s); st.Override != "" || !st.OverrideHolds {
		t.Errorf("after the models' work ran out: %+v", st)
	}
	must(t, s.RunNow(0)) // Stop
	gt.want("stopped", api.ReasonBattery, api.ReasonBattery)
	if st := state(t, s); st.Override != "" || st.OverrideHolds || st.UntilMs != 0 {
		t.Errorf("after Stop: %+v", st)
	}
}

// Resume now of the models fails when their pause cannot be lifted: the
// rules cannot be read, and the models would stay paused unsaid.
func TestResumeNowOfTheModelsSaysWhenThePauseStays(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.core.Governor = newGovTest(t).g
	jobs := NewJobService(bt.core)
	bt.core.Lib = unreadSettings{bt.core.Lib}
	if err := jobs.ResumeNow(api.JobDescribe, false); err == nil {
		t.Error("resume now of the models reported success with the rules unread")
	}
}
