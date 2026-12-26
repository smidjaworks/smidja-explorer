package app

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/formats"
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
	// describeBatch is the most inputs one Tag or Embed call takes;
	// captionBatch one Describe call: a description takes about a second,
	// and a hold cancels the batch in flight.
	describeBatch = 16
	captionBatch  = 4
	// serverRetry is how long the jobs of a server that does not answer
	// wait before they are tried again, counting no attempt.
	serverRetry = 15 * time.Second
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

// describeJobs are the kinds the describe lane takes: the models' jobs,
// and the description model's other tasks on its server, the leftover
// resolver's and the matcher's (ADR 0012 step 3, 0036).
var describeJobs = []c.JobKind{c.JobDescribe, c.JobResolve, c.JobMatch}

// Describe runs the describe jobs. The zero value is not usable; call
// NewDescribe.
type Describe struct {
	lib     c.Library
	vectors c.VectorStore // where embeddings go; nil runs no embedder
	texts   c.VectorStore // where the descriptions' vectors go; nil runs no text model
	files   c.Files       // the owner's files: whether a library folder can be reached
	appRun  *c.Run        // names the action of each turn in the file log
	roles   func() *models.Registry
	extract c.Extractor
	// exts are the extensions the worker decodes (formats.Registry.Drawn): a file of
	// another gets no describe job.
	exts func() []string
	// HasPicture says whether the worker has something to read of a file of
	// one of exts now: false while an extension has yet to make its picture
	// (file.preview). nil says it has. Set it before Start.
	HasPicture func(c.File) bool
	// Held says whether background work is held: the owner's pause, the
	// light hold, a failed write. nil holds never. Set it before Start.
	Held func() bool
	// Hides says a path is of something hidden in the window now, so an ask
	// for it is listed without its name (ADR 0079). nil hides none.
	Hides func(path string) bool
	// Work is told of each file handed to a model and what came of it
	// (board 95). nil tells no one.
	Work *WorkLog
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
	// textsRead is told the files the text model wrote description vectors
	// for: their tags are matched (board 111).
	textsRead hooks[[]c.FileID]
	// facesRead is told the files whose faces were found or read: the
	// match by face scores them (ADR 0065 §7).
	facesRead hooks[[]c.FileID]
	// Drained is told each time the jobs ran out: the census counts what
	// the taggers wrote since its last run. nil tells no one.
	Drained func()
	// SwitchDone is told a role whose pending model has described every
	// file it must cover: the switch can end (ADR 0014). nil tells no one.
	SwitchDone func(ctx context.Context, role c.ModelRole)
	// Described is told the files a captioner wrote a description of:
	// descriptions.changed. nil tells no one.
	Described func(files []c.FileID)
	// Jobs has a line for each model in a role. nil reports to no one.
	// Set it with UseModels.
	Jobs *JobBoard
	// Checks are the described tags each matcher job asks about (ADR 0036
	// step 1's shortlist), by job; nil checks nothing. Set by UseSuggest.
	Checks func(ctx context.Context, jobs []c.Job) (map[c.JobID][]c.TagCheck, error)
	// Planned are the files among these with a described tag to check:
	// what the whole-library switch checks. nil checks none. Set by
	// UseSuggest.
	Planned func(ctx context.Context, files []c.FileID) ([]c.FileID, error)

	jobLoop
	busy    atomic.Int32 // batches with a model now
	library atomic.Bool  // the whole-library switch of the checks (settingLibrary)
	// describeAll is the whole-library switch of the descriptions
	// (settingDescribeAll): off, the description model describes only
	// what is asked (board 97).
	describeAll atomic.Bool
	asks        askList // what the owner asked to have described
	sent        throttle
	revs        sequence

	mu        sync.Mutex
	caught    map[string]bool   // models whose cursor reached the end since the last kick
	recheck   []c.FileID        // files whose conditions changed, to look at again
	recheckAt time.Time         // after a failure, when recheck is looked at again
	done      map[string]int    // files described per model in this run
	waits     map[string]string // per model on a server, why its jobs wait for it (api.ReasonServerDown, ...)
	// downUntil is, per model whose server failed a batch, when it is asked
	// again: its jobs wait until then without a request each.
	downUntil map[string]time.Time
	picked    picked     // the files of "Describe now"
	checked   checkRun   // the matcher's checks since they last ran out
	checkNow  api.JobNow // what asked for the checks under way, for their line
	walked    time.Time  // when the library's walk of the checks last reached the end
	// passed is when a model's filler last read on to the end through pages
	// that gave no job (walkPages).
	passed  map[string]time.Time
	pace    pace // seconds per input of the server tasks, as seen
	cancel  context.CancelFunc
	sugRevs sequence
}

// NewDescribe runs the models of roles over lib's files, storing
// embeddings in vectors.
func NewDescribe(lib c.Library, vectors c.VectorStore, roles func() *models.Registry, files c.Files, run *c.Run) *Describe {
	d := &Describe{
		lib: lib, vectors: vectors, files: files, appRun: run, roles: roles, extract: imageExtractor{files: files},
		exts: formats.App().Drawn, sent: throttle{Every: progressEvery},
		caught: map[string]bool{}, done: map[string]int{}, waits: map[string]string{}, downUntil: map[string]time.Time{}, passed: map[string]time.Time{},
	}
	d.jobLoop = newLoop(api.JobDescribe, d.loop)
	return d
}

// running are the roles whose models the job runs over images: every role
// but the text model's while there is no store of the descriptions'
// vectors (textvectors.db, ADR 0059 §4).
func (d *Describe) running() []models.Role {
	return append(d.withStores(d.roles().Running(c.KindImage)), d.faceRoles()...)
}

// shown are the roles with a line: every filled role with a store, then
// the face models', asked for or not.
func (d *Describe) shown() []models.Role {
	return append(d.withStores(d.roles().Roles()), d.roles().FaceRoles()...)
}

// filled are every filled role, the face models' last.
func (d *Describe) filled() []models.Role {
	return append(d.roles().Roles(), d.roles().FaceRoles()...)
}

// withStores are the roles whose output has a store: the text model's
// only with the descriptions' vectors.
func (d *Describe) withStores(roles []models.Role) []models.Role {
	if d.texts != nil {
		return roles
	}
	out := roles[:0:0]
	for _, r := range roles {
		if !r.ReadsDescriptions() {
			out = append(out, r)
		}
	}
	return out
}

// UseTexts has the text model write the descriptions' vectors to store,
// textvectors.db (ADR 0027, 0059 §4); before, it does not run.
func (d *Describe) UseTexts(store c.VectorStore) { d.texts = store }

// vectorsOf is where a role's vectors go: the descriptions' store for the
// text model, vectors.db for an image embedder.
func (d *Describe) vectorsOf(info c.ModelInfo) c.VectorStore {
	if info.Producer == c.ProducerEmbedder && !info.Reads(c.ViewImage) {
		return d.texts
	}
	return d.vectors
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

// Kick says that roles, files or conditions may have changed: every
// model's filler looks again.
func (d *Describe) Kick() {
	d.mu.Lock()
	clear(d.caught)
	d.mu.Unlock()
	d.jobLoop.Kick()
}

// Busy says a model is answering a batch now: the governor's reading of a
// card seen only as a whole needs it.
func (d *Describe) Busy() bool { return d.busy.Load() > 0 }

// mayRun says whether heavy work may run now, and why not.
func (d *Describe) mayRun() bool { return heavyHeld(d.Held, d.Governor) == "" }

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

// loop is the scheduler's own, not passes or polls: the vectors of changed
// content go first, also while the work is held; a turn takes the next
// jobs of every model in a role and runs them by model, a hold ends it
// between two batches with its own wait, and a turn that found none
// drains (the hook, the switches, the asks) before it waits for a kick or
// describePoll.
func (d *Describe) loop(ctx context.Context) {
	for ctx.Err() == nil {
		if err := d.dropStaleVectors(ctx); err != nil && ctx.Err() == nil {
			describeLog.Error("the vectors of changed pictures", "err", err)
		}
		if err := d.recheckConditions(ctx, d.running()); err != nil && ctx.Err() == nil {
			describeLog.Error("the conditions that changed", "err", err)
		}
		d.endIdleSwitch(ctx)
		if !d.mayRun() {
			d.stopPasses()
			d.Wait(ctx, backlogIdle)
			continue
		}
		running := d.running()
		if len(running) == 0 {
			d.Wait(ctx, 0)
			continue
		}
		d.feedAsks(ctx)
		if err := d.fill(ctx, running); err != nil && ctx.Err() == nil {
			describeLog.Error("making the jobs", "err", err)
		}
		n, err := d.turn(ctx, running)
		if err != nil && ctx.Err() == nil {
			describeLog.Error("describe failed", "err", err)
		}
		d.progress(n == 0)
		if n == 0 {
			d.drained(ctx, running)
		}
	}
}

// drained is the end of a turn that found no job: the drained hook, the
// switches and passes done, the picked work asked for ended, then a wait for
// a kick or describePoll, after which the loop looks again.
func (d *Describe) drained(ctx context.Context, running []models.Role) {
	if d.Drained != nil {
		d.Drained()
	}
	d.endSwitches(ctx, running)
	d.endPasses()
	d.settleAsks(ctx)
	d.asked(api.JobNow{})
	if d.Await(ctx, describePoll) == job.WokeTime {
		d.Kick()
	}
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
	batches := batchesOf(d.unasked(ctx, jobs), running)
	ctx = d.appRun.Acting(ctx, c.ByDescribe, api.JobDescribe) // a turn is a pass of the job
	for i, b := range batches {
		if turn.Err() != nil || !d.mayRun() {
			d.release(ctx, batches[i:])
			return len(jobs), nil
		}
		if d.stillDown(ctx, b) {
			continue
		}
		if err := d.batch(ctx, b); err != nil {
			// batch settled its own jobs; one it left running goes back too
			d.release(ctx, batches[i:])
			return len(jobs), err
		}
	}
	return len(jobs), nil
}

// modelBatch is up to describeBatch jobs of one role's model, of one
// kind: JobDescribe, or a task of the description model's (JobResolve,
// JobMatch), whose role is the description model's.
type modelBatch struct {
	role models.Role // zero when no running role has the jobs' model
	kind c.JobKind
	jobs []c.Job
}

// batchesOf groups the jobs by the role of their model, in the order of
// the roles (the embedder first), describeBatch at most each.
func batchesOf(jobs []c.Job, running []models.Role) []modelBatch {
	var out []modelBatch
	taken := make([]bool, len(jobs))
	for _, role := range running {
		info, size := role.Info(), batchSize(role)
		var b []c.Job
		for i, j := range jobs {
			if !taken[i] && j.Kind == c.JobDescribe && j.Producer == info.Producer && j.Model == info.ID {
				taken[i] = true
				b = append(b, j)
			}
		}
		for start := 0; start < len(b); start += size {
			out = append(out, modelBatch{role: role, kind: c.JobDescribe, jobs: b[start:min(start+size, len(b))]})
		}
	}
	out = append(out, taskBatches(jobs, taken, running)...)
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

// batchSize is the most jobs of one batch of a role's model.
func batchSize(role models.Role) int {
	if role.Captioner != nil {
		return captionBatch
	}
	return describeBatch
}

// release puts back the jobs of batches not started, also once ctx ended.
func (d *Describe) release(ctx context.Context, batches []modelBatch) {
	var ids []c.JobID
	for _, b := range batches {
		for _, j := range b.jobs {
			ids = append(ids, j.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	if err := d.lib.Release(outcome(ctx), ids); err != nil {
		describeLog.Error("describe failed", "err", err)
	}
}

// progress sends describe.progress, at most every progressEvery unless
// now is set: each running model's jobs and files done.
func (d *Describe) progress(now bool) {
	if d.Emit == nil || !d.sent.Due(now) {
		return
	}
	d.revs.Send(d.Emit, api.EvDescribeProgress, func(rev api.Rev) (any, bool) {
		st, err := d.Status(context.Background())
		if err != nil {
			describeLog.Error("describe failed", "err", err)
			return nil, false
		}
		st.Rev = rev
		return st, true
	})
}

// Status is how far each model in a role is.
func (d *Describe) Status(ctx context.Context) (api.DescribeProgress, error) {
	st := api.DescribeProgress{Paused: !d.mayRun(), Models: []api.ModelProgress{}}
	for _, role := range append(d.withStores(d.roles().Roles()), d.faceRoles()...) {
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
