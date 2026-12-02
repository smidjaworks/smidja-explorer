package app

import (
	"context"
	"log"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/dupes"
	"reflib/internal/lookalike"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// Look-alike groups (ADR 0047 §7): the job that keeps them. Refresh is the
// background job, for the scheduler to run at below-normal priority: a
// full build (cells, neighbours) when there are no cells, the model
// changed or the library grew by a fifth since; else the files embedded
// since find their neighbours and the files gone leave the lists. The
// groups are then made again from the lists it holds in memory.
//
// Tighter, Looser and the owner's answers never wait on that job: they
// take another lock, and start from the grouping the groups stored were
// made of (lookalike.Grouping), so Tighter parts only the sets it had and
// an answer settles again only its own group's set. The groups stored
// stay readable all along and are swapped for the new ones in one write.
// The math is internal/lookalike's.

// The settings of the look-alike groups.
const (
	keyLookalikeTau   = "lookalike.tau"   // τ as the owner made it, a number
	keyLookalikeBuilt = "lookalike.built" // the last full build, lookalikeBuilt
)

// lookalikeSeed seeds the cells, so the same vectors give the same groups.
const lookalikeSeed uint64 = 0x0047

// neighbourChunk is how many lists one write to vectors.db holds.
const neighbourChunk = 5000

// madeGroups is the grouping the groups stored were made of, and of which
// model.
type madeGroups struct {
	model    string
	grouping *lookalike.Grouping
}

// lookalikeBuilt is what the last full build was made from.
type lookalikeBuilt struct {
	Model string `json:"model"`
	Files int    `json:"files"`
}

// Lookalikes builds and keeps the groups of the active embedding model.
type Lookalikes struct {
	// Held says whether the job must wait: the owner's pause and the
	// governor's hold of heavy work, as for the classifier; nil holds never.
	Held func() bool
	// Settle is how long the job waits after the last batch of new vectors
	// before it runs, so a backlog being embedded is taken in one go.
	Settle time.Duration

	core  *Core
	build sync.Mutex // one build or update of the lists at a time
	// mu is one regroup at a time; it guards made. A regroup never takes
	// build, so the owner does not wait on a build.
	mu      sync.Mutex
	made    *madeGroups
	changed changeEvent
	wake    chan struct{}
	life    group
}

// lookalikeSettle is Settle as the app runs it.
const lookalikeSettle = time.Minute

// NewLookalikes keeps the groups of the core's vectors; emit says when
// they changed (lookalike.changed), nil says nothing.
func NewLookalikes(core *Core, emit Emit) *Lookalikes {
	return &Lookalikes{
		core: core, Settle: lookalikeSettle, wake: make(chan struct{}, 1),
		changed: changeEvent{name: api.EvLookalikesChanged, emit: emit},
	}
}

// UseLookalikes hands the core the job and has it run after the embedder
// wrote vectors (beside the classifier) and when the models in their
// roles change. Call it after UseModels.
func (k *Core) UseLookalikes(l *Lookalikes) {
	k.Lookalikes = l
	if k.Describe != nil {
		before := k.Describe.Embedded
		k.Describe.Embedded = func(files []c.FileID) {
			if before != nil {
				before(files)
			}
			l.Kick()
		}
	}
	if k.Models != nil {
		k.Models.OnChange(func(*models.Registry) { l.Kick() })
	}
}

// line is the look-alike groups' line of the Queue.
func (l *Lookalikes) line() *JobLine { return l.core.Jobs.Line(api.JobLookalike, "") }

// Start brings the groups up to date once, then again after each kick
// once the vectors have settled.
func (l *Lookalikes) Start() { l.life.Go(l.loop) }

// Stop ends the job between two steps and waits for it.
func (l *Lookalikes) Stop() { l.life.Stop() }

// Kick says vectors were written or the model changed.
func (l *Lookalikes) Kick() {
	select {
	case l.wake <- struct{}{}:
	default:
	}
}

func (l *Lookalikes) loop(ctx context.Context) {
	for {
		if turn(ctx, l.Held) {
			err := l.Refresh(ctx)
			l.line().End(err)
			if err != nil && ctx.Err() == nil {
				log.Printf("look-alike groups: %v", err)
			}
		}
		if !l.waitSettled(ctx) {
			return
		}
	}
}

// waitSettled waits for a kick, then until Settle passes without another;
// false once ctx ends.
func (l *Lookalikes) waitSettled(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-l.wake:
	}
	l.line().Wait(api.JobWaitQuiet)
	for {
		timer := time.NewTimer(l.Settle)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-l.wake:
			timer.Stop()
		case <-timer.C:
			return true
		}
	}
}

// embedder is the active model of the image embedder's role; "" for none.
func (k *Core) embedder(ctx context.Context) (string, error) {
	roles, err := k.Lib.Roles(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range roles {
		if r.Role == c.RoleEmbedderImage {
			return r.Active, nil
		}
	}
	return "", nil
}

// Refresh brings the cells, the neighbour lists and the groups up to date
// with the vectors. Nothing happens without an embedder or vectors.db.
func (l *Lookalikes) Refresh(ctx context.Context) error {
	l.build.Lock()
	defer l.build.Unlock()
	model, p, ok, err := l.points(ctx)
	if err != nil || !ok {
		return err
	}
	l.line().Start(0)
	lists, err := l.refreshLists(ctx, model, p)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.regroupFrom(ctx, model, lists, p.Similarity)
}

// refreshLists builds the cells and lists anew when there are no cells,
// the model changed or the library grew by a fifth since, else updates
// them; the lists of every point either way.
func (l *Lookalikes) refreshLists(ctx context.Context, model string, p *lookalike.Points) ([]c.Neighbours, error) {
	built, err := readSettingOr(ctx, l.core.Lib, keyLookalikeBuilt, lookalikeBuilt{})
	if err != nil {
		return nil, err
	}
	centres, err := l.core.Vectors.Cells(ctx, model)
	if err != nil {
		return nil, err
	}
	if len(centres) == 0 || built.Model != model || 5*p.Len() > 6*built.Files {
		return l.buildLists(ctx, model, p)
	}
	return l.update(ctx, model, p, centres)
}

// Regroup makes the groups again after the owner's answers changed, by an
// answer or by an undo among them: only the sets the change touched.
func (l *Lookalikes) Regroup(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	tau, err := l.Tau(ctx)
	if err != nil {
		return err
	}
	return l.regroupAt(ctx, tau)
}

// Tau is τ as the owner made it.
func (l *Lookalikes) Tau(ctx context.Context) (float32, error) {
	return readSettingOr(ctx, l.core.Lib, keyLookalikeTau, lookalike.DefaultTau)
}

// MoveTau changes τ by move (lookalike.Tighter or Looser), makes the
// groups again at it, and keeps it once they are stored.
func (l *Lookalikes) MoveTau(ctx context.Context, move func(float32) float32) (float32, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	tau, err := l.Tau(ctx)
	if err != nil {
		return 0, err
	}
	tau = move(tau)
	if err := l.regroupAt(ctx, tau); err != nil {
		return 0, err
	}
	return tau, writeSetting(ctx, l.core.Lib, keyLookalikeTau, tau)
}

// regroupAt makes the groups at tau with the owner's answers from the
// grouping made last, or from the stored lists when there is none of the
// model in use. The caller holds mu.
func (l *Lookalikes) regroupAt(ctx context.Context, tau float32) error {
	k := l.core
	if k.Vectors == nil || k.Held == nil {
		return nil
	}
	model, err := k.embedder(ctx)
	if err != nil || model == "" {
		return err
	}
	if l.made == nil || l.made.model != model {
		return l.regroupStored(ctx, tau)
	}
	held, err := k.Held.Get(ctx, model)
	if err != nil {
		return err
	}
	o, err := l.options(ctx, tau, lookalike.PointsOf(held, nil).Similarity)
	if err != nil {
		return err
	}
	return l.keep(ctx, model, l.made.grouping.With(o))
}

// regroupStored makes the groups from the stored lists of the files among
// the points: before the job has made any since the app started. The
// caller holds mu.
func (l *Lookalikes) regroupStored(ctx context.Context, tau float32) error {
	model, p, ok, err := l.points(ctx)
	if err != nil || !ok {
		return err
	}
	st, err := l.state(ctx, model, nil, p)
	if err != nil {
		return err
	}
	o, err := l.options(ctx, tau, p.Similarity)
	if err != nil {
		return err
	}
	return l.keep(ctx, model, lookalike.NewGrouping(st.Lists(), o))
}

// regroupFrom makes the groups of lists anew, at τ as the owner made it.
// The caller holds mu.
func (l *Lookalikes) regroupFrom(ctx context.Context, model string, lists []c.Neighbours, sim func(a, b c.FileID) (float32, bool)) error {
	tau, err := l.Tau(ctx)
	if err != nil {
		return err
	}
	o, err := l.options(ctx, tau, sim)
	if err != nil {
		return err
	}
	return l.keep(ctx, model, lookalike.NewGrouping(lists, o))
}

// options are what shapes the groups: tau, the owner's answers, the
// cosine of two files.
func (l *Lookalikes) options(ctx context.Context, tau float32, sim func(a, b c.FileID) (float32, bool)) (lookalike.Options, error) {
	dismissed, err := l.core.Lib.LookalikeDismissed(ctx, nil)
	return lookalike.Options{Tau: tau, Dismissed: dismissed, Similarity: sim}, err
}

// keep stores the grouping's groups, each with the other copies of its
// files (withCopies), in place of the old ones, in one write, and
// remembers it for the next change. The caller holds mu.
func (l *Lookalikes) keep(ctx context.Context, model string, gr *lookalike.Grouping) error {
	groups, err := l.core.withCopies(ctx, gr.Groups())
	if err != nil {
		return err
	}
	if err := l.core.Vectors.ReplaceGroups(ctx, model, groups); err != nil {
		return err
	}
	l.made = &madeGroups{model: model, grouping: gr}
	l.line().Made(len(groups))
	l.changed.send()
	return nil
}

// points are the active model's vectors, one a file, the copies of a
// duplicates group but the one kept left out, with the files embedded
// since the vectors were loaded. ok is false without a model or vectors.
func (l *Lookalikes) points(ctx context.Context) (string, *lookalike.Points, bool, error) {
	k := l.core
	if k.Vectors == nil || k.Held == nil {
		return "", nil, false, nil
	}
	model, err := k.embedder(ctx)
	if err != nil || model == "" {
		return "", nil, false, err
	}
	held, err := k.Held.Get(ctx, model)
	if err != nil {
		return "", nil, false, err
	}
	skip, err := k.duplicateCopies(ctx)
	if err != nil {
		return "", nil, false, err
	}
	p := lookalike.PointsOf(held, skip)
	if err := k.addFresh(ctx, model, p, held.Files, skip); err != nil {
		return "", nil, false, err
	}
	return model, p, true, nil
}

// groupFilesChunk is how many files of the duplicates groups one read takes.
const groupFilesChunk = 5000

// filesOfGroups reads the files of every duplicates group, a chunk of
// groups at a time rather than one read a group.
func (k *Core) filesOfGroups(ctx context.Context, groups []dupes.Group) (map[c.FileID]c.File, error) {
	out := map[c.FileID]c.File{}
	var ids []c.FileID
	flush := func() error {
		files, err := k.Lib.Files(ctx, ids)
		for _, f := range files {
			out[f.ID] = f
		}
		ids = ids[:0]
		return err
	}
	for _, g := range groups {
		ids = append(ids, g.Files...)
		if len(ids) >= groupFilesChunk {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	return out, flush()
}

// addFresh puts into p the vectors stored after the held ones were read.
func (k *Core) addFresh(ctx context.Context, model string, p *lookalike.Points, held []c.FileID, skip func(c.FileID) bool) error {
	have := make(map[c.FileID]bool, len(held))
	for _, f := range held {
		have[f] = true
	}
	var fresh []c.FileID
	for after := c.FileID(0); ; {
		page, err := k.Vectors.FilesOf(ctx, model, after, neighbourChunk)
		if err != nil || len(page) == 0 {
			return k.putFresh(ctx, model, p, fresh, err)
		}
		for _, f := range page {
			if !have[f] && !skip(f) {
				fresh = append(fresh, f)
			}
		}
		after = page[len(page)-1]
	}
}

// putFresh reads the fresh files' vectors into p: each one's whole-file
// view, else its first.
func (k *Core) putFresh(ctx context.Context, model string, p *lookalike.Points, fresh []c.FileID, err error) error {
	if err != nil || len(fresh) == 0 {
		return err
	}
	got, err := k.Vectors.GetVectors(ctx, model, fresh)
	if err != nil {
		return err
	}
	for f, views := range got {
		p.Put(f, wholeView(views).Vec)
	}
	return nil
}

// duplicateCopies names the copies of each duplicates group but the one
// suggested to keep: a duplicates group counts as one file in a
// look-alike group. Whether a copy has tags is not asked here, only its
// note, size and age.
func (k *Core) duplicateCopies(ctx context.Context) (func(c.FileID) bool, error) {
	groups, err := k.duplicateGroups(ctx)
	if err != nil {
		return nil, err
	}
	byID, err := k.filesOfGroups(ctx, groups)
	if err != nil {
		return nil, err
	}
	copies := map[c.FileID]bool{}
	for _, g := range groups {
		choices := make([]dupes.Choice, 0, len(g.Files))
		for _, id := range g.Files {
			if f, ok := byID[id]; ok {
				choices = append(choices, dupes.Choice{ID: f.ID, Size: f.Size, Created: f.CreatedAt, Owned: f.Note != ""})
			}
		}
		keep, _ := dupes.SuggestKeep(choices)
		for _, f := range g.Files {
			copies[f] = f != keep
		}
	}
	return func(f c.FileID) bool { return copies[f] }, nil
}

// buildLists makes the cells and every list anew.
func (l *Lookalikes) buildLists(ctx context.Context, model string, p *lookalike.Points) ([]c.Neighbours, error) {
	b, err := lookalike.Build(ctx, p, lookalikeSeed)
	if err != nil {
		return nil, err
	}
	if err := l.core.Vectors.PutCells(ctx, model, b.Centres); err != nil {
		return nil, err
	}
	if err := l.putLists(ctx, model, b.Lists); err != nil {
		return nil, err
	}
	return b.Lists, writeSetting(ctx, l.core.Lib, keyLookalikeBuilt, lookalikeBuilt{Model: model, Files: p.Len()})
}

// update gives each file without a list its neighbours, and takes the
// files gone out of the lists that name them.
func (l *Lookalikes) update(ctx context.Context, model string, p *lookalike.Points, centres [][]float32) ([]c.Neighbours, error) {
	st, err := l.state(ctx, model, centres, p)
	if err != nil {
		return nil, err
	}
	for _, f := range p.Files() {
		if !st.Has(f) {
			st.Add(p, f)
		}
	}
	return st.Lists(), l.putLists(ctx, model, st.Changed())
}

// state is the stored lists of the files among the points.
func (l *Lookalikes) state(ctx context.Context, model string, centres [][]float32, p *lookalike.Points) (*lookalike.State, error) {
	var lists []c.Neighbours
	err := l.core.Vectors.EachNeighbours(ctx, model, func(n c.Neighbours) error {
		lists = append(lists, n)
		return nil
	})
	if err != nil {
		return nil, err
	}
	st := lookalike.Restore(centres, lists)
	st.Prune(p.Has)
	return st, nil
}

// putLists writes lists a chunk at a time.
func (l *Lookalikes) putLists(ctx context.Context, model string, lists []c.Neighbours) error {
	for start := 0; start < len(lists); start += neighbourChunk {
		if err := l.core.Vectors.PutNeighbours(ctx, model, lists[start:min(start+neighbourChunk, len(lists))]); err != nil {
			return err
		}
	}
	return nil
}

// lookalikeAnswersTurned makes the groups again after an undo or a redo
// changed the owner's answers, in the background.
func (k *Core) lookalikeAnswersTurned() {
	if k.Lookalikes == nil {
		return
	}
	k.life.Go(func(ctx context.Context) {
		logError("undo: the look-alike groups", k.Lookalikes.Regroup(ctx))
	})
}
