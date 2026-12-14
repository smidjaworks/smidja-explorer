package job

import (
	"context"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
)

// sinceBoard is a board on a clock the test moves, with the background
// state bg says.
func sinceBoard(bg *api.BackgroundState) (*JobBoard, *time.Time) {
	b := NewJobBoard(memlib.New(), Unsettled())
	clock := time.UnixMilli(1_000_000)
	b.now = func() time.Time { return clock }
	b.UseState(func() api.BackgroundState { return *bg })
	return b, &clock
}

// sinceOf is the SinceMs of the first line of the kind.
func sinceOf(t *testing.T, b *JobBoard, kind string) int64 {
	t.Helper()
	st, ok := lineIn(boardStatus(t, b), kind)
	if !ok {
		t.Fatalf("no %s line", kind)
	}
	return st.SinceMs
}

// checkSince fails when the kind's SinceMs is not want.
func checkSince(t *testing.T, b *JobBoard, kind string, want time.Time, what string) {
	t.Helper()
	wantMs := int64(0)
	if !want.IsZero() {
		wantMs = want.UnixMilli()
	}
	if got := sinceOf(t, b, kind); got != wantMs {
		t.Errorf("%s: since %d, want %d", what, got, wantMs)
	}
}

func TestAPausedLineKeepsItsSinceWhileThePauseLasts(t *testing.T) {
	t.Parallel()
	bg := api.BackgroundState{Light: "run", Heavy: "run", PausedKinds: []string{}}
	b, clock := sinceBoard(&bg)
	l := b.Line(api.JobLookalike, "")
	checkSince(t, b, api.JobLookalike, time.Time{}, "idle and not paused")

	bg.PausedKinds = []string{api.JobLookalike}
	paused := *clock
	checkSince(t, b, api.JobLookalike, paused, "paused with nothing to do")
	*clock = clock.Add(time.Hour)
	l.Start(10)
	checkSince(t, b, api.JobLookalike, paused, "paused with work to do")
	l.End(nil)
	*clock = clock.Add(time.Minute)
	checkSince(t, b, api.JobLookalike, paused, "paused, its work ended")

	bg.PausedKinds = []string{}
	checkSince(t, b, api.JobLookalike, time.Time{}, "resumed")
	*clock = clock.Add(time.Minute)
	bg = api.BackgroundState{Light: "paused", Heavy: "paused", Reason: api.ReasonUserPause, PausedKinds: []string{}}
	again := *clock
	checkSince(t, b, api.JobLookalike, again, "paused again, with all work")
	*clock = clock.Add(time.Minute)
	bg = api.BackgroundState{Light: "run", Heavy: "run", PausedKinds: []string{api.JobLookalike, api.JobSearch}}
	checkSince(t, b, api.JobLookalike, again, "the pause of all work became one of each kind")
}

func TestAHeldLineStartsItsSinceAgainWhenTheReasonChanges(t *testing.T) {
	t.Parallel()
	bg := api.BackgroundState{Light: "run", Heavy: "paused", HeavyReason: api.ReasonGPUBusy, PausedKinds: []string{}}
	b, clock := sinceBoard(&bg)
	b.Models = func(context.Context) ([]api.JobStatus, error) {
		return []api.JobStatus{{Kind: api.JobDescribe, Model: "pixai", State: api.JobWorking, Pending: 5}}, nil
	}
	held := *clock
	checkSince(t, b, api.JobDescribe, held, "held for the card")
	*clock = clock.Add(10 * time.Minute)
	checkSince(t, b, api.JobDescribe, held, "still held for the card")

	bg.HeavyReason = api.ReasonProgram + "blender.exe"
	other := *clock
	checkSince(t, b, api.JobDescribe, other, "held for a program")
	*clock = clock.Add(time.Minute)
	bg.HeavyReason, bg.Heavy = "", "run"
	checkSince(t, b, api.JobDescribe, time.Time{}, "running again")
}

func TestAWaitingLineIsDatedByWhatItWaitsFor(t *testing.T) {
	t.Parallel()
	bg := api.BackgroundState{Light: "run", Heavy: "run", PausedKinds: []string{}}
	b, clock := sinceBoard(&bg)
	l := b.Line(api.JobCensus, "")
	l.Wait(api.JobWaitMoreTags)
	waits := *clock
	checkSince(t, b, api.JobCensus, waits, "waiting")
	*clock = clock.Add(time.Hour)
	l.Wait(api.JobWaitMoreTags)
	checkSince(t, b, api.JobCensus, waits, "told to wait again for the same")
	l.Wait(api.JobWaitQuiet)
	checkSince(t, b, api.JobCensus, *clock, "waiting for something else")
	l.Start(3)
	checkSince(t, b, api.JobCensus, time.Time{}, "working")
}
