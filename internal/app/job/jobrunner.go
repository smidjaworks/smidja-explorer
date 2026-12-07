package job

import (
	"fmt"
	"sync"

	c "reflib/internal/contracts"
)

// JobRunner is the one handler of the background jobs: each registers
// with it under its kind (Add), and it gives the job its hold and its
// line of the Queue, starts the jobs in the plan's order (Start, and
// StartShown once the first screen is ready), kicks one by its kind, and
// at the app's end halts them and stops them stage by stage (jobplan.go).
// The order is the plan's, never the order of the Adds. The zero value is
// not usable; call newJobRunner.
type JobRunner struct {
	board *JobBoard
	// holds are the backlog's hold of a kind and the governor as they are
	// when a job asks whether it is held: either may be set after the job
	// registered.
	holds Holds

	mu   sync.Mutex
	jobs map[string]Job
}

// NewJobRunner makes the runner of the jobs whose lines are on board;
// holds gives the backlog's hold of a kind and the governor that hold
// them, nil for none.
func NewJobRunner(board *JobBoard, holds Holds) *JobRunner {
	return &JobRunner{board: board, holds: holds, jobs: map[string]Job{}}
}

// Holds gives what holds the jobs now: heldFor, the backlog's hold of a
// kind (nil when there is no backlog), and the governor (nil for none).
type Holds func() (heldFor func(kind string) func() bool, governor c.Governor)

// wired is a job that takes its hold and its line from the runner.
type wired interface{ wiring() *Parts }

// Add registers a job under its kind and gives it its hold and its line,
// if it takes them. It panics on a kind the plan does not know and on a
// second job of a kind: either is a mistake in the code that builds the
// app, found the first time it runs.
func (r *JobRunner) Add(j Job) {
	kind := j.Kind()
	place, ok := planOf(kind)
	if !ok {
		panic(fmt.Sprintf("the job %q is not in the plan of the jobs (jobplan.go)", kind))
	}
	r.mu.Lock()
	_, twice := r.jobs[kind]
	if !twice {
		r.jobs[kind] = j
	}
	r.mu.Unlock()
	if twice {
		panic(fmt.Sprintf("the job %q is registered twice", kind))
	}
	if w, ok := j.(wired); ok {
		if p := w.wiring(); p != nil {
			p.Line = r.board.Line(kind, "")
			p.Held = r.Hold(kind, place.heavy, p.Held)
		}
	}
}

// Hold is the hold of a kind of work: the backlog's hold of the kind,
// when there is a backlog, else before (nil holds never); heavy work is
// held by the governor too. The backlog and the governor are asked for at
// each call, so it does not matter which was made first.
func (r *JobRunner) Hold(kind string, heavy bool, before func() bool) func() bool {
	return func() bool {
		held := before
		heldFor, governor := r.holds()
		if heldFor != nil {
			held = heldFor(kind)
		}
		if heavy {
			return HeavyHeld(held, governor) != ""
		}
		return held != nil && held()
	}
}

// Job is the job registered under a kind.
func (r *JobRunner) Job(kind string) (Job, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[kind]
	return j, ok
}

// Kick has the job of a kind look for work now; false, and nothing
// happens, when none is registered. It never blocks.
func (r *JobRunner) Kick(kind string) bool {
	j, ok := r.Job(kind)
	if ok {
		j.Kick()
	}
	return ok
}

// Start starts the jobs that run from the app's start, in the plan's
// order.
func (r *JobRunner) Start() { r.start(false) }

// StartShown starts the jobs that wait for the first screen.
func (r *JobRunner) StartShown() { r.start(true) }

func (r *JobRunner) start(shown bool) {
	for _, place := range jobStarts {
		if j, ok := r.Job(place.kind); ok && place.shown == shown {
			j.Start()
		}
	}
}

// Halt tells every job that can be halted to end its work, waiting for
// none, so their work winds down together and the stops in order find
// them ended. The jobs the plan keeps in turn work on until their stop.
func (r *JobRunner) Halt() {
	for _, place := range jobStarts {
		j, ok := r.Job(place.kind)
		if h, halts := j.(halter); ok && halts && !place.inTurn {
			h.Halt()
		}
	}
}

// Stop stops the jobs of a stage in the stage's order, waiting for each.
// around, if not nil, is handed each job's kind and its stop to run: the
// shell times them.
func (r *JobRunner) Stop(stage StopStage, around func(kind string, stop func())) {
	for _, kind := range jobStops[stage] {
		j, ok := r.Job(kind)
		switch {
		case !ok:
		case around != nil:
			around(kind, j.Stop)
		default:
			j.Stop()
		}
	}
}

// StopAll halts the jobs and stops every stage in order: the whole end,
// where nothing that is not a job stands between the stages.
func (r *JobRunner) StopAll() {
	r.Halt()
	for stage := range stopStages {
		r.Stop(stage, nil)
	}
}

// Kinds are the kinds registered, in the order they start.
func (r *JobRunner) Kinds() []string {
	var out []string
	for _, place := range jobStarts {
		if _, ok := r.Job(place.kind); ok {
			out = append(out, place.kind)
		}
	}
	return out
}

// Missing are the kinds of the plan no job registered for: none in the
// app, where every job is made.
func (r *JobRunner) Missing() []string {
	var out []string
	for _, place := range jobStarts {
		if _, ok := r.Job(place.kind); !ok {
			out = append(out, place.kind)
		}
	}
	return out
}
