package app

// Job is a piece of background work the app runs from its start to its
// end: the runner (JobRunner) starts it, kicks it and stops it by its
// kind. A job that loops on kicks embeds jobLoop and one that runs on a
// schedule embeds periodic, and has all of it from them.
type Job interface {
	// Kind names the job: its line of the Queue (api.Job...) when it has
	// one, else a name of its own. No two jobs share one.
	Kind() string
	// Start begins the work in the background and returns at once. Only
	// the first does anything, and none after Stop.
	Start()
	// Stop ends the work and waits for it. It may be called before Start
	// and more than once.
	Stop()
	// Kick has the job look for work now. It never blocks, before Start
	// and after Stop too; a job with nothing to look for does nothing.
	Kick()
}

// halter is a job whose work can be told to end without waiting for it:
// the app's end halts them all at once, then waits for each in order.
type halter interface{ Halt() }

// The kinds of the jobs that have no line of the Queue.
const (
	jobCounts     = "counts"             // the held counts (ADR 0051)
	jobGovernor   = "governor"           // the looks at the machine
	jobPurge      = "purge"              // the deleted files' records
	jobOwnerRuns  = "runs"               // what the owner starts on the core: an export, an import, a refill
	jobVectorFix  = "repair.vectors"     // the repair of vectors.db
	jobTextFix    = "repair.textvectors" // the repair of textvectors.db
	jobUpdateLook = "updates"            // the daily look for a newer release
	jobAnimSweep  = "sweep.animations"   // the headers of the animations read before the probe told their length (ADR 0068)
)

// ownerRuns is the Job of work the owner starts, one run at a time, on a
// life of its own: an export or import and the refills on the core's,
// the comparison of the taggers on its own. Nothing starts with the app
// and a kick finds nothing to do; the app's end stops the run under way.
type ownerRuns struct {
	kind string
	life *group
	// parts are the job's hold and line, when the runner gives them.
	parts *jobParts
}

func (o ownerRuns) Kind() string { return o.kind }

// Start does nothing: the owner starts each run.
func (ownerRuns) Start() {}

// Kick does nothing: a run looks for no work.
func (ownerRuns) Kick() {}

// Stop ends the run under way and waits for it; nothing runs after.
func (o ownerRuns) Stop() { o.life.Stop() }

// Halt ends the run under way without waiting; Stop waits.
func (o ownerRuns) Halt() { o.life.Halt() }

func (o ownerRuns) wiring() *jobParts { return o.parts }
