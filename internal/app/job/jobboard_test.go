package job

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// lineIn is the first line of a kind among the lines.
func lineIn(lines []api.JobStatus, kind string) (api.JobStatus, bool) {
	for _, st := range lines {
		if st.Kind == kind {
			return st, true
		}
	}
	return api.JobStatus{}, false
}

// boardStatus is every line of the board, or the test fails.
func boardStatus(t *testing.T, b *JobBoard) []api.JobStatus {
	t.Helper()
	lines, err := b.Status(testkit.Ctx)
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestTheBoardHasALineForEveryKindInTheOrderOfTheQueue(t *testing.T) {
	t.Parallel()
	b := NewJobBoard(memlib.New(), Unsettled())
	b.Models = func(context.Context) ([]api.JobStatus, error) {
		return []api.JobStatus{{Kind: api.JobDescribe, Model: "siglip", State: api.JobIdle}}, nil
	}
	kinds := func() []string {
		return conv.Map(boardStatus(t, b), func(st api.JobStatus) string { return st.Kind })
	}
	want := []string{
		api.JobScan, api.JobThumbnail, api.JobSources, api.JobHash, api.JobPalette, api.JobLayout, api.JobDescribe, api.JobClassify, api.JobCaptionMatch,
		api.JobMerge, api.JobCensus, api.JobLookalike, api.JobDescriptionGroups, api.JobSequences, api.JobSearch, api.JobCleanup, api.JobCopy, api.JobCheck, api.JobPrune,
	}
	if got := kinds(); !slices.Equal(got, want) {
		t.Fatalf("lines: %v, want %v", got, want)
	}
	for _, kind := range []string{api.JobExport, api.JobExtension, api.JobExtensionFind, api.JobPull} {
		l := b.Line(kind, "x")
		l.Start(0)
		l.Progress(10, 40)
		if got := kinds(); !slices.Contains(got, kind) {
			t.Errorf("a running %s has no line: %v", kind, got)
		}
		l.End(nil)
		if got := kinds(); slices.Contains(got, kind) {
			t.Errorf("a %s that ended keeps its line: %v", kind, got)
		}
	}
}

func TestALineSaysItsState(t *testing.T) {
	t.Parallel()
	b := NewJobBoard(memlib.New(), Unsettled())
	bg := api.BackgroundState{Light: "run", Heavy: "paused", HeavyReason: api.ReasonGPUBusy}
	b.UseState(func() api.BackgroundState { return bg })
	embedding := 5
	b.Models = func(context.Context) ([]api.JobStatus, error) {
		return []api.JobStatus{{
			Kind: api.JobDescribe, Model: "siglip", Role: string(c.RoleEmbedderImage),
			State: api.JobWorking, Pending: embedding,
		}}, nil
	}
	b.Line(api.JobMerge, "").Start(10)
	b.Line(api.JobCensus, "").Wait(api.JobWaitMoreTags)

	lines := boardStatus(t, b)
	checkLine(t, lines, api.JobDescribe, api.JobHeld, api.ReasonGPUBusy)
	checkLine(t, lines, api.JobMerge, api.JobWorking, "") // light work runs
	checkLine(t, lines, api.JobCensus, api.JobWaiting, api.JobWaitMoreTags)
	checkLine(t, lines, api.JobClassify, api.JobWaiting, api.JobWaitsFor+api.JobDescribe)
	checkLine(t, lines, api.JobLookalike, api.JobWaiting, api.JobWaitsFor+api.JobDescribe)
	checkLine(t, lines, api.JobHash, api.JobIdle, "")

	bg = api.BackgroundState{Light: "paused", Heavy: "paused", Reason: api.ReasonUserPause}
	embedding = 0
	lines = boardStatus(t, b)
	checkLine(t, lines, api.JobMerge, api.JobPaused, api.ReasonUserPause)
	checkLine(t, lines, api.JobClassify, api.JobIdle, "")
	if st, _ := lineIn(lines, api.JobHash); !st.Paused {
		t.Errorf("an idle line does not say the work is paused: %+v", st)
	}
}

func checkLine(t *testing.T, lines []api.JobStatus, kind, state, reason string) {
	t.Helper()
	st, ok := lineIn(lines, kind)
	if !ok || st.State != state || st.Reason != reason {
		t.Errorf("%s: %+v, want %s %q", kind, st, state, reason)
	}
}

// On the clock of a bubble (testing/synctest): the board's timer and the
// wait for the last count take no wall time.
func TestJobsProgressIsSentAtMostOnceASecondAndEndsWithTheLast(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		b := NewJobBoard(memlib.New(), Unsettled())
		ev := &testkit.Events{}
		b.Every = 200 * time.Millisecond
		b.UseEmit(ev.Add)
		l := b.Line(api.JobSearch, "")
		l.Start(100)
		start := time.Now()
		for range 50 {
			l.Add(1)
		}
		testkit.Eventually(t, "the last count is sent", func() bool {
			last, _ := ev.Last(api.EvJobsProgress).(api.JobsProgress)
			st, _ := lineIn(last.Jobs, api.JobSearch)
			return st.Done == 50
		})
		if n, most := ev.Count(api.EvJobsProgress), int(time.Since(start)/b.Every)+1; n > most {
			t.Errorf("%d events in %s, at most %d", n, time.Since(start), most)
		}
	})
}

func TestRecentActivityKeepsTheLastTwentyPassesNewestFirst(t *testing.T) {
	t.Parallel()
	b := NewJobBoard(memlib.New(), Unsettled())
	b.Join = 0 // every pass a row of its own
	ev := &testkit.Events{}
	b.UseEmit(ev.Add)
	l := b.Line(api.JobHash, "")
	for i := range 25 {
		l.Begin(i + 1)
		l.Add(i + 1)
		l.Later(1)
		l.End(nil)
	}
	l.Start(0)
	l.Stop(api.ReasonGame)
	got := b.Activity(0)
	if len(got) != api.ActivityKept {
		t.Fatalf("%d passes kept, want %d", len(got), api.ActivityKept)
	}
	if got[0].Result != api.ActivityStopped || got[0].Reason != api.ReasonGame {
		t.Errorf("the newest: %+v, want the stopped one", got[0])
	}
	if got[1].Files != 25 || got[1].Later != 1 || got[1].Result != api.ActivityDone || got[19].Files != 7 {
		t.Errorf("the passes: %+v ... %+v", got[1], got[19])
	}
	if n := len(b.Activity(3)); n != 3 {
		t.Errorf("Activity(3) gave %d", n)
	}
	if n := ev.Count(api.EvJobsActivity); n != 26 {
		t.Errorf("%d jobs.activity events, want one per pass", n)
	}
}

func TestAFailedPassSaysSo(t *testing.T) {
	t.Parallel()
	b := NewJobBoard(memlib.New(), Unsettled())
	l := b.Line(api.JobCheck, "")
	l.Start(0)
	Checked(l, errors.New("damaged"))
	if a := b.Activity(1); len(a) != 1 || a[0].Result != api.ActivityFailed {
		t.Errorf("activity: %+v", a)
	}
	l.Start(0)
	Checked(l, nil)
	if st, _ := lineIn(boardStatus(t, b), api.JobCheck); st.State != api.JobIdle || st.Reason != api.JobCheckPassed {
		t.Errorf("the check that passed: %+v", st)
	}
	l.End(context.Canceled) // no pass under way: nothing kept
	if a := b.Activity(0); len(a) != 2 {
		t.Errorf("%d passes, want 2", len(a))
	}
}

func TestTheLastFinishOutlivesARestart(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	b := NewJobBoard(lib, Unsettled())
	l := b.Line(api.JobDescribe, "pixai")
	l.Start(0)
	l.End(nil)
	b.Line(api.JobPrune, "").Start(0)
	b.Line(api.JobPrune, "").End(nil)

	again := NewJobBoard(lib, Unsettled())
	if err := again.Load(testkit.Ctx); err != nil {
		t.Fatal(err)
	}
	again.Models = func(context.Context) ([]api.JobStatus, error) {
		return []api.JobStatus{{Kind: api.JobDescribe, Model: "pixai"}}, nil
	}
	lines := boardStatus(t, again)
	want := b.Activity(1)[0].EndMs
	if st, _ := lineIn(lines, api.JobPrune); st.LastMs != want {
		t.Errorf("prune's last finish: %d, want %d", st.LastMs, want)
	}
	if st, _ := lineIn(lines, api.JobDescribe); st.LastMs == 0 {
		t.Errorf("the model's last finish was not kept: %+v", st)
	}
	if st, _ := lineIn(lines, api.JobHash); st.LastMs != 0 {
		t.Errorf("a line that never finished: %+v", st)
	}
	if len(again.Activity(0)) != 0 {
		t.Error("Recent activity outlived the restart")
	}
}

func TestTheJobsWithoutABoardReportToNoOne(t *testing.T) {
	t.Parallel()
	var l *JobLine
	l.Start(3)
	l.Add(1)
	l.Wait(api.JobWaitQuiet)
	l.End(nil)
	var b *JobBoard
	if st, err := b.Status(testkit.Ctx); err != nil || len(st) != 0 || b.Line(api.JobScan, "") != nil {
		t.Errorf("a nil board: %v %v", st, err)
	}
}
