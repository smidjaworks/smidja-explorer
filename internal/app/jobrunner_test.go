package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// planJob is a job of a kind that writes down what the runner does to it.
type planJob struct {
	kind string
	did  *[]string
	jobParts
}

func (j *planJob) Kind() string { return j.kind }
func (j *planJob) Start()       { *j.did = append(*j.did, "start "+j.kind) }
func (j *planJob) Stop()        { *j.did = append(*j.did, "stop "+j.kind) }
func (j *planJob) Kick()        { *j.did = append(*j.did, "kick "+j.kind) }

// haltJob is a planJob that can be halted.
type haltJob struct{ planJob }

func (j *haltJob) Halt() { *j.did = append(*j.did, "halt "+j.kind) }

// planRunner is a runner with a job, which can be halted, for each kind
// of the plan, and what the runner did to them.
func planRunner() (*JobRunner, *[]string) {
	did := &[]string{}
	r := newJobRunner(NewJobBoard(memlib.New()), func() (*Backlog, c.Governor) { return nil, nil })
	for _, p := range jobStarts {
		r.Add(&haltJob{planJob{kind: p.kind, did: did}})
	}
	return r, did
}

// The two orders of the plan name the same kinds, each once: a job that
// starts stops, and in one stage.
func TestThePlansOrdersHoldTheSameJobs(t *testing.T) {
	var starts, stops []string
	for _, p := range jobStarts {
		starts = append(starts, p.kind)
	}
	for _, stage := range jobStops {
		stops = append(stops, stage...)
	}
	slices.Sort(starts)
	slices.Sort(stops)
	if !slices.Equal(starts, stops) {
		t.Errorf("the jobs that start are\n%v\nand those that stop\n%v", starts, stops)
	}
	if once := slices.Compact(slices.Clone(starts)); len(once) != len(starts) {
		t.Errorf("a kind is in the plan twice: %v", starts)
	}
}

// The jobs start in the plan's order, whatever order they registered in,
// those of the first screen apart.
func TestTheRunnerStartsInThePlansOrder(t *testing.T) {
	did := &[]string{}
	r := newJobRunner(NewJobBoard(memlib.New()), func() (*Backlog, c.Governor) { return nil, nil })
	for _, p := range slices.Backward(jobStarts) {
		r.Add(&planJob{kind: p.kind, did: did})
	}
	r.Start()
	var want, shown []string
	for _, p := range jobStarts {
		if p.shown {
			shown = append(shown, "start "+p.kind)
		} else {
			want = append(want, "start "+p.kind)
		}
	}
	if !slices.Equal(*did, want) {
		t.Errorf("the start did\n%v, want\n%v", *did, want)
	}
	*did = nil
	r.StartShown()
	if !slices.Equal(*did, shown) || len(shown) == 0 {
		t.Errorf("the first screen started %v, want %v", *did, shown)
	}
	if missing := r.Missing(); len(missing) != 0 {
		t.Errorf("every kind registered, and %v are missing", missing)
	}
}

// The end halts every job but those the plan keeps in turn, then stops
// each stage in its order: the order written in jobStops, not the
// reverse of the start.
func TestTheRunnerStopsStageByStage(t *testing.T) {
	r, did := planRunner()
	r.Halt()
	for _, p := range jobStarts {
		if halted := slices.Contains(*did, "halt "+p.kind); halted == p.inTurn {
			t.Errorf("%s: halted %v, kept in turn %v", p.kind, halted, p.inTurn)
		}
	}
	*did = nil
	var timed []string
	r.Stop(StopReaders, func(kind string, stop func()) {
		timed = append(timed, kind)
		stop()
	})
	want := []string{
		api.JobSources, api.JobMerge, api.JobCensus, api.JobClassify, api.JobCaptionMatch,
		api.JobLookalike, api.JobSequences, api.JobHash, api.JobPalette, api.JobSearch,
	}
	if !slices.Equal(timed, want) {
		t.Errorf("the readers stopped as %v, want %v", timed, want)
	}
	if len(*did) != len(want) || (*did)[0] != "stop "+api.JobSources {
		t.Errorf("the stage did %v", *did)
	}
}

// The whole end stops every job once, the updates first and the library
// check last, the backlog after the counts that feed it.
func TestTheRunnerStopsEveryJobOnce(t *testing.T) {
	r, did := planRunner()
	r.StopAll()
	stops := slices.DeleteFunc(slices.Clone(*did), func(s string) bool { return s[:5] != "stop " })
	if len(stops) != len(jobStarts) {
		t.Fatalf("%d stops for %d jobs: %v", len(stops), len(jobStarts), stops)
	}
	at := func(kind string) int { return slices.Index(stops, "stop "+kind) }
	if at(jobUpdateLook) != 0 || at(api.JobCheck) != len(stops)-1 {
		t.Errorf("the first and the last stop: %v", stops)
	}
	for _, pair := range [][2]string{
		{jobGovernor, api.JobSources},
		{api.JobSources, api.JobMerge},
		{api.JobMerge, api.JobSearch},
		{api.JobSearch, api.JobPrune},
		{jobPurge, jobCounts},
		{jobCounts, api.JobThumbnail},
		{api.JobDescribe, api.JobThumbnail},
		{api.JobThumbnail, jobVectorFix},
	} {
		if at(pair[0]) > at(pair[1]) {
			t.Errorf("%s stopped after %s: %v", pair[0], pair[1], stops)
		}
	}
}

// A kick reaches the job of the kind, and no one when none registered.
func TestTheRunnerKicksByKind(t *testing.T) {
	did := &[]string{}
	r := newJobRunner(NewJobBoard(memlib.New()), func() (*Backlog, c.Governor) { return nil, nil })
	r.Add(&planJob{kind: api.JobMerge, did: did})
	if !r.Kick(api.JobMerge) || r.Kick(api.JobSources) {
		t.Error("a kick of a job registered said false, or one of none true")
	}
	if !slices.Equal(*did, []string{"kick " + api.JobMerge}) {
		t.Errorf("the kicks did %v", *did)
	}
	if got := r.Kinds(); !slices.Equal(got, []string{api.JobMerge}) {
		t.Errorf("the kinds registered are %v", got)
	}
}

// A job the plan does not know, and a second of a kind, are refused the
// moment they register.
func TestTheRunnerRefusesAJobOutsideThePlan(t *testing.T) {
	r := newJobRunner(NewJobBoard(memlib.New()), func() (*Backlog, c.Governor) { return nil, nil })
	refused := func(j Job) (was bool) {
		defer func() { was = recover() != nil }()
		r.Add(j)
		return false
	}
	did := &[]string{}
	if !refused(&planJob{kind: "no such job", did: did}) {
		t.Error("a job of no kind of the plan registered")
	}
	if refused(&planJob{kind: api.JobMerge, did: did}) || !refused(&planJob{kind: api.JobMerge, did: did}) {
		t.Error("the first job of a kind was refused, or the second was not")
	}
}

// A job has its line and its hold from the runner: the backlog's hold of
// its kind, and for heavy work the governor's, whichever was made first
// or after the job registered; with no backlog, the hold it had.
func TestTheRunnerGivesTheHoldAndTheLine(t *testing.T) {
	var backlog *Backlog
	gov := &fakeGovernor{}
	var governor c.Governor
	board := NewJobBoard(memlib.New())
	r := newJobRunner(board, func() (*Backlog, c.Governor) { return backlog, governor })
	did := &[]string{}
	own := false
	light := &planJob{kind: api.JobMerge, did: did}
	light.Held = func() bool { return own }
	heavy := &planJob{kind: api.JobClassify, did: did}
	r.Add(light)
	r.Add(heavy)
	if light.Line != board.Line(api.JobMerge, "") || heavy.Line != board.Line(api.JobClassify, "") {
		t.Error("a job did not get the line of its kind")
	}
	if light.Held() || heavy.Held() {
		t.Fatal("held with no backlog, no governor and no hold of its own")
	}
	own = true
	if !light.Held() {
		t.Error("with no backlog, the hold the job had is not kept")
	}
	backlog = NewBacklog(memlib.New(), nil, func() bool { return true }, aRun()) // made after the jobs registered
	if light.Held() {
		t.Error("with a backlog, the hold the job had still holds")
	}
	backlog.PauseKind(api.JobMerge, true)
	if !light.Held() || heavy.Held() {
		t.Errorf("the pause of the merge: the merge held %v, the classifier %v", light.Held(), heavy.Held())
	}
	governor = gov
	gov.hold()
	if !heavy.Held() {
		t.Error("the governor's hold of heavy work does not hold a heavy job")
	}
	backlog.PauseKind(api.JobMerge, false)
	if light.Held() {
		t.Error("the governor's hold of heavy work holds a light job")
	}
}
