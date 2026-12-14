package job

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
	Parts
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
	r := NewJobRunner(NewJobBoard(memlib.New(), Unsettled()), func() (func(string) func() bool, c.Governor) { return nil, nil })
	for _, p := range jobStarts {
		r.Add(&haltJob{planJob{kind: p.kind, did: did}})
	}
	return r, did
}

// The two orders of the plan name the same kinds, each once: a job that
// starts stops, and in one stage.
func TestThePlansOrdersHoldTheSameJobs(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	did := &[]string{}
	r := NewJobRunner(NewJobBoard(memlib.New(), Unsettled()), func() (func(string) func() bool, c.Governor) { return nil, nil })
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

// The end halts every job but those the plan keeps in Turn, then stops
// each stage in its order: the order written in jobStops, not the
// reverse of the start.
func TestTheRunnerStopsStageByStage(t *testing.T) {
	t.Parallel()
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
		api.JobLookalike, api.JobDescriptionGroups, KindFaceGroups, api.JobSequences, api.JobHash, api.JobPalette, api.JobLayout, api.JobSearch,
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
	t.Parallel()
	r, did := planRunner()
	r.StopAll()
	stops := slices.DeleteFunc(slices.Clone(*did), func(s string) bool { return s[:5] != "stop " })
	if len(stops) != len(jobStarts) {
		t.Fatalf("%d stops for %d jobs: %v", len(stops), len(jobStarts), stops)
	}
	at := func(kind string) int { return slices.Index(stops, "stop "+kind) }
	if at(KindUpdateLook) != 0 || at(api.JobCheck) != len(stops)-1 {
		t.Errorf("the first and the last stop: %v", stops)
	}
	for _, pair := range [][2]string{
		{KindGovernor, api.JobSources},
		{api.JobSources, api.JobMerge},
		{api.JobMerge, api.JobSearch},
		{api.JobSearch, api.JobPrune},
		{KindPurge, KindCounts},
		{KindCounts, api.JobThumbnail},
		{api.JobDescribe, api.JobThumbnail},
		{api.JobThumbnail, KindVectorFix},
	} {
		if at(pair[0]) > at(pair[1]) {
			t.Errorf("%s stopped after %s: %v", pair[0], pair[1], stops)
		}
	}
}

// A kick reaches the job of the kind, and no one when none registered.
func TestTheRunnerKicksByKind(t *testing.T) {
	t.Parallel()
	did := &[]string{}
	r := NewJobRunner(NewJobBoard(memlib.New(), Unsettled()), func() (func(string) func() bool, c.Governor) { return nil, nil })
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
	t.Parallel()
	r := NewJobRunner(NewJobBoard(memlib.New(), Unsettled()), func() (func(string) func() bool, c.Governor) { return nil, nil })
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
