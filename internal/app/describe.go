package app

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The backlog of model work (ADR 0047 §15, §17): every library file of a
// kind a model in a role reads gets that model's describe job, made
// lazily from a cursor per model, and the jobs run in batches of up to
// describeBatch per model: the extractor makes the views, the model
// answers, the answers are written as evidence (and an embedding to
// vectors.db with its marker). It is heavy work: held by the owner's pause,
// by the governor's hold of heavy work between two batches, and by a
// failed write.

const (
	// describeBatch is the most inputs one Tag or Embed call takes.
	describeBatch = 16
	// describeTake is how many jobs one Take hands out: two batches.
	describeTake = 2 * describeBatch
	// describeKeep is how many pending jobs per model the filler keeps,
	// and describeRead how many files it reads at once below that.
	describeKeep = 2_000
	describeRead = 1_000
	// describePoll is how often an idle scheduler looks again: a file
	// whose condition was decided meanwhile, evidence deleted.
	describePoll = time.Minute
	// settingCursor is the prefix of a model's cursor in the settings.
	settingCursor = "models.cursor."
)

var describeJobs = []c.JobKind{c.JobDescribe}

// Describe runs the describe jobs. The zero value is not usable; call
// NewDescribe.
type Describe struct {
	lib     c.Library
	vectors c.VectorStore // where embeddings go; nil runs no embedder
	files   c.Files       // the owner's files: whether a library folder can be reached
	roles   func() *models.Registry
	extract c.Extractor
	// Held says whether background work is held: the owner's pause, the
	// light hold, a failed write. nil holds never. Set it before Start.
	Held func() bool
	// Governor holds heavy work; nil never does. Set it with UseGovernor.
	Governor c.Governor
	// Emit sends describe.progress. nil sends nothing.
	Emit Emit
	// Tagged is told how many files a tagger wrote evidence for: the
	// census counts them. nil tells no one.
	Tagged func(n int)
	// embedded is told the files an embedder wrote vectors for: the
	// classifier scores them, the look-alikes group them again.
	embedded hooks[[]c.FileID]
	// Drained is told each time the jobs ran out: the census counts what
	// the taggers wrote since its last run. nil tells no one.
	Drained func()
	// SwitchDone is told a role whose pending model has described every
	// file it must cover: the switch can end (ADR 0014). nil tells no one.
	SwitchDone func(ctx context.Context, role c.ModelRole)
	// Jobs has a line for each model in a role. nil reports to no one.
	// Set it with UseModels.
	Jobs *JobBoard

	wake chan struct{}
	life group
	busy atomic.Int32 // batches with a model now
	sent throttle
	revs sequence

	mu      sync.Mutex
	caught  map[string]bool // models whose cursor reached the end since the last kick
	recheck []c.FileID      // files whose conditions changed, to look at again
	done    map[string]int  // files described per model in this run
	cancel  context.CancelFunc
}

// NewDescribe runs the models of roles over lib's files, storing
// embeddings in vectors.
func NewDescribe(lib c.Library, vectors c.VectorStore, roles func() *models.Registry, files c.Files) *Describe {
	return &Describe{
		lib: lib, vectors: vectors, files: files, roles: roles, extract: imageExtractor{files: files},
		wake: make(chan struct{}, 1), sent: throttle{every: progressEvery},
		caught: map[string]bool{}, done: map[string]int{},
	}
}

// UseGovernor has heavy work held by g: between two batches, and the turn
// in flight told to end when it holds.
func (d *Describe) UseGovernor(g c.Governor) {
	d.Governor = g
	g.OnChange(func(class c.WorkClass, a c.Allowance, _ string) {
		if class != c.WorkHeavy {
			return
		}
		if a == c.AllowPaused {
			d.endTurn()
		}
		d.Kick()
	})
}

// Start starts the loop.
func (d *Describe) Start() { d.life.Go(d.loop) }

// Stop ends the loop after the batch in flight and waits for it.
func (d *Describe) Stop() { d.life.Stop() }

// Kick says that roles, files or conditions may have changed: every
// model's filler looks again.
func (d *Describe) Kick() {
	d.mu.Lock()
	clear(d.caught)
	d.mu.Unlock()
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

// Busy says a model is answering a batch now: the governor's reading of a
// card seen only as a whole needs it.
func (d *Describe) Busy() bool { return d.busy.Load() > 0 }

// mayRun says whether heavy work may run now, and why not.
func (d *Describe) mayRun() bool {
	if d.Held != nil && d.Held() {
		return false
	}
	if d.Governor == nil {
		return true
	}
	a, _ := d.Governor.Allow(c.WorkHeavy)
	return a != c.AllowPaused
}

// endTurn cancels the turn in flight: no batch starts after the one with
// the model.
func (d *Describe) endTurn() {
	d.mu.Lock()
	cancel := d.cancel
	d.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (d *Describe) loop(ctx context.Context) {
	for ctx.Err() == nil {
		if err := d.recheckConditions(ctx, d.roles().Running(c.KindImage)); err != nil && ctx.Err() == nil {
			log.Printf("describe: the conditions that changed: %v", err)
		}
		if !d.mayRun() {
			d.stopPasses()
			d.sleep(ctx, backlogIdle)
			continue
		}
		running := d.roles().Running(c.KindImage)
		if len(running) == 0 {
			d.sleep(ctx, 0)
			continue
		}
		if err := d.fill(ctx, running); err != nil && ctx.Err() == nil {
			log.Printf("describe: making the jobs: %v", err)
		}
		n, err := d.turn(ctx, running)
		if err != nil && ctx.Err() == nil {
			log.Printf("describe: %v", err)
		}
		d.progress(n == 0)
		if n == 0 && d.Drained != nil {
			d.Drained()
		}
		if n == 0 {
			d.endSwitches(ctx, running)
			d.endPasses()
		}
		if n == 0 && d.sleep(ctx, describePoll) {
			d.Kick()
		}
	}
}

// sleep waits for a kick, for wait when it is not zero, or for Stop; it
// reports whether the time ran out.
func (d *Describe) sleep(ctx context.Context, wait time.Duration) (timedOut bool) {
	var timeout <-chan time.Time
	if wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case <-ctx.Done():
	case <-d.wake:
	case <-timeout:
		return true
	}
	return false
}

// turn takes the next jobs and runs them by model, a batch at a time; it
// returns how many it took. A hold ends it between two batches, and the
// jobs not started go back.
func (d *Describe) turn(ctx context.Context, running []models.Role) (int, error) {
	turn, cancel := context.WithCancel(ctx)
	d.mu.Lock()
	d.cancel = cancel
	d.mu.Unlock()
	defer cancel()
	jobs, err := d.lib.Take(ctx, describeJobs, describeTake)
	if err != nil || len(jobs) == 0 {
		return 0, err
	}
	batches := batchesOf(jobs, running)
	ctx = c.Acting(ctx, c.ByDescribe, api.JobDescribe) // a turn is a pass of the job
	for i, b := range batches {
		if turn.Err() != nil || !d.mayRun() {
			d.release(batches[i:])
			return len(jobs), nil
		}
		if err := d.batch(ctx, b); err != nil {
			d.release(batches[i+1:])
			return len(jobs), err
		}
	}
	return len(jobs), nil
}

// modelBatch is up to describeBatch jobs of one role's model.
type modelBatch struct {
	role models.Role // zero when no running role has the jobs' model
	jobs []c.Job
}

// batchesOf groups the jobs by the role of their model, in the order of
// the roles (the embedder first), describeBatch at most each.
func batchesOf(jobs []c.Job, running []models.Role) []modelBatch {
	var out []modelBatch
	taken := make([]bool, len(jobs))
	for _, role := range running {
		info := role.Info()
		var b []c.Job
		for i, j := range jobs {
			if !taken[i] && j.Producer == info.Producer && j.Model == info.ID {
				taken[i] = true
				b = append(b, j)
			}
		}
		for start := 0; start < len(b); start += describeBatch {
			out = append(out, modelBatch{role: role, jobs: b[start:min(start+describeBatch, len(b))]})
		}
	}
	var orphans []c.Job
	for i, j := range jobs {
		if !taken[i] {
			orphans = append(orphans, j)
		}
	}
	if len(orphans) > 0 {
		out = append(out, modelBatch{jobs: orphans})
	}
	return out
}

// release puts back the jobs of batches not started.
func (d *Describe) release(batches []modelBatch) {
	var ids []c.JobID
	for _, b := range batches {
		for _, j := range b.jobs {
			ids = append(ids, j.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	if err := d.lib.Release(context.Background(), ids); err != nil {
		log.Printf("describe: %v", err)
	}
}

// progress sends describe.progress, at most every progressEvery unless
// now is set: each running model's jobs and files done.
func (d *Describe) progress(now bool) {
	if d.Emit == nil || !d.sent.due(now) {
		return
	}
	d.revs.send(d.Emit, api.EvDescribeProgress, func(rev api.Rev) (any, bool) {
		st, err := d.Status(context.Background())
		if err != nil {
			log.Printf("describe: %v", err)
			return nil, false
		}
		st.Rev = rev
		return st, true
	})
}

// Status is how far each model in a role is.
func (d *Describe) Status(ctx context.Context) (api.DescribeProgress, error) {
	st := api.DescribeProgress{Paused: !d.mayRun(), Models: []api.ModelProgress{}}
	for _, role := range d.roles().Roles() {
		info := role.Info()
		counts, err := d.lib.CountModelJobs(ctx, info.Producer, info.ID)
		if err != nil {
			return api.DescribeProgress{}, err
		}
		d.mu.Lock()
		done := d.done[info.ID]
		d.mu.Unlock()
		st.Models = append(st.Models, api.ModelProgress{
			Model: info.ID, Role: string(role.Name), Pending: counts.Pending,
			Running: counts.Running, Failed: counts.Failed, Done: done,
		})
	}
	return st, nil
}

// counted records files described by a model.
func (d *Describe) counted(model string, n int) {
	d.mu.Lock()
	d.done[model] += n
	d.mu.Unlock()
	d.line(model).Add(n)
	d.progress(false)
}
