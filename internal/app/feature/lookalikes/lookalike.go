package lookalikes

import (
	"context"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
	"reflib/internal/dupes"
	"reflib/internal/lookalike"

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

// Lookalikes builds and keeps the groups of one space (space.go): the
// pictures' by the active embedding model, or the descriptions' by the
// text model.
type Lookalikes struct {
	// Held (in job.Parts) is the owner's pause and the governor's hold of
	// heavy work, as for the classifier.
	job.Parts
	// Settle is how long the job waits after the last batch of new vectors
	// before it runs, so a backlog being embedded is taken in one go.
	Settle time.Duration

	// DuplicateGroups are the duplicates groups, whose other copies a
	// group is stored with; DuplicateCopies names the copies of each but
	// the one suggested to keep, which count as that one. The assembly
	// sets them (the duplicates'); nil is none.
	DuplicateGroups func(ctx context.Context) ([]dupes.Group, error)
	DuplicateCopies func(ctx context.Context) (func(c.FileID) bool, error)
	// ModelName is a model's name in the catalogue (the roles'); nil, or
	// "", names it by its ID.
	ModelName func(model string) string
	// SimilarFace finds the pictures with a face like one (the match by
	// face's, ADR 0065); nil means the face models are not in use.
	SimilarFace func(ctx context.Context, q api.FaceQuery) (api.FaceMatches, error)

	base  *base.Base
	space Space
	build sync.Mutex // one build or update of the lists at a time
	// mu is one regroup at a time; it guards made. A regroup never takes
	// build, so the owner does not wait on a build.
	mu      sync.Mutex
	made    *madeGroups
	changed event.Change
	job.Loop
}

// lookalikeSettle is Settle as the app runs it.
const lookalikeSettle = time.Minute

// NewLookalikes keeps the groups of the base's vectors, and says when
// they changed (lookalike.changed) through the base's emitter.
func NewLookalikes(b *base.Base) *Lookalikes { return newIn(b, pictures(b)) }

// newIn keeps the groups of a space, and says when they changed through
// the base's emitter.
func newIn(b *base.Base, s Space) *Lookalikes {
	l := &Lookalikes{base: b, space: s, Settle: lookalikeSettle, changed: event.Change{Name: s.Event, Emit: b.Send}}
	l.Loop = job.NewLoop(s.Job, l.loop)
	return l
}

// loop brings the groups up to date once, then again after each kick
// once the vectors have settled. It is the job's own, not passes or
// polls: the first pass needs no kick, a held pass is skipped, not waited
// for and retried, and after a kick it waits until Settle passes without
// another.
func (l *Lookalikes) loop(ctx context.Context) {
	for {
		if job.Turn(ctx, l.Held) {
			err := l.Refresh(ctx)
			l.Line.End(err)
			if err != nil && ctx.Err() == nil {
				logger.Error("look-alike groups", "job", l.space.Job, "err", err)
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
	if !l.Wait(ctx, 0) {
		return false
	}
	l.Line.Wait(api.JobWaitQuiet)
	for {
		switch l.Await(ctx, l.Settle) {
		case job.WokeStop:
			return false
		case job.WokeTime:
			return true
		}
	}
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
	l.Line.Start(0)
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
	built, err := setting.ReadOr(ctx, l.base.Lib, l.space.KeyBuilt, lookalikeBuilt{})
	if err != nil {
		return nil, err
	}
	centres, err := l.vectors().Cells(ctx, model)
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
	return setting.ReadOr(ctx, l.base.Lib, l.space.KeyTau, l.space.DefaultTau)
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
	return tau, setting.Write(ctx, l.base.Lib, l.space.KeyTau, tau)
}

// regroupAt makes the groups at tau with the owner's answers from the
// grouping made last, or from the stored lists when there is none of the
// model in use. The caller holds mu.
func (l *Lookalikes) regroupAt(ctx context.Context, tau float32) error {
	heldAll, ok := l.held()
	if !ok {
		return nil
	}
	model, err := l.space.Model(ctx)
	if err != nil || model == "" {
		return err
	}
	if l.made == nil || l.made.model != model {
		return l.regroupStored(ctx, tau)
	}
	held, err := heldAll.Get(ctx, model)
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
	o := lookalike.Options{Tau: tau, Similarity: sim}
	if !l.space.Answers {
		return o, nil
	}
	var err error
	o.Dismissed, err = l.base.Lib.LookalikeDismissed(ctx, nil)
	return o, err
}

// keep stores the grouping's groups, each with the other copies of its
// files (withCopies), in place of the old ones, in one write, and
// remembers it for the next change. The caller holds mu.
func (l *Lookalikes) keep(ctx context.Context, model string, gr *lookalike.Grouping) error {
	groups, err := l.withCopies(ctx, gr.Groups())
	if err != nil {
		return err
	}
	if err := l.vectors().ReplaceGroups(ctx, model, groups); err != nil {
		return err
	}
	l.made = &madeGroups{model: model, grouping: gr}
	l.Line.Made(len(groups))
	l.changed.Send()
	return nil
}

// points are the active model's vectors, one a file, the copies of a
// duplicates group but the one kept left out, with the files embedded
// since the vectors were loaded. ok is false without a model or vectors.
func (l *Lookalikes) points(ctx context.Context) (string, *lookalike.Points, bool, error) {
	heldAll, ok := l.held()
	if !ok {
		return "", nil, false, nil
	}
	model, err := l.space.Model(ctx)
	if err != nil || model == "" {
		return "", nil, false, err
	}
	held, err := heldAll.Get(ctx, model)
	if err != nil {
		return "", nil, false, err
	}
	skip, err := l.duplicateCopies(ctx)
	if err != nil {
		return "", nil, false, err
	}
	p := lookalike.PointsOf(held, skip)
	if err := l.addFresh(ctx, model, p, held.Files, skip); err != nil {
		return "", nil, false, err
	}
	return model, p, true, nil
}

// addFresh puts into p the vectors stored after the held ones were read.
func (l *Lookalikes) addFresh(ctx context.Context, model string, p *lookalike.Points, held []c.FileID, skip func(c.FileID) bool) error {
	have := make(map[c.FileID]bool, len(held))
	for _, f := range held {
		have[f] = true
	}
	var fresh []c.FileID
	for after := c.FileID(0); ; {
		page, err := l.vectors().FilesOf(ctx, model, after, neighbourChunk)
		if err != nil || len(page) == 0 {
			return l.putFresh(ctx, model, p, fresh, err)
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
func (l *Lookalikes) putFresh(ctx context.Context, model string, p *lookalike.Points, fresh []c.FileID, err error) error {
	if err != nil || len(fresh) == 0 {
		return err
	}
	got, err := l.vectors().GetVectors(ctx, model, fresh)
	if err != nil {
		return err
	}
	for f, views := range got {
		p.Put(f, wholeView(views).Vec)
	}
	return nil
}

// duplicateCopies names the copies of the duplicates groups that count
// as another (DuplicateCopies); none when there is no one to say.
func (l *Lookalikes) duplicateCopies(ctx context.Context) (func(c.FileID) bool, error) {
	if l.DuplicateCopies == nil {
		return func(c.FileID) bool { return false }, nil
	}
	return l.DuplicateCopies(ctx)
}

// duplicateGroups are the duplicates groups (DuplicateGroups); none when
// there is no one to say.
func (l *Lookalikes) duplicateGroups(ctx context.Context) ([]dupes.Group, error) {
	if l.DuplicateGroups == nil {
		return nil, nil
	}
	return l.DuplicateGroups(ctx)
}

// modelName is a model's name in the catalogue, else its ID.
func (l *Lookalikes) modelName(model string) string {
	if l.ModelName == nil {
		return model
	}
	if name := l.ModelName(model); name != "" {
		return name
	}
	return model
}

// buildLists makes the cells and every list anew.
func (l *Lookalikes) buildLists(ctx context.Context, model string, p *lookalike.Points) ([]c.Neighbours, error) {
	b, err := lookalike.Build(ctx, p, lookalikeSeed)
	if err != nil {
		return nil, err
	}
	if err := l.vectors().PutCells(ctx, model, b.Centres); err != nil {
		return nil, err
	}
	if err := l.putLists(ctx, model, p, b.Lists); err != nil {
		return nil, err
	}
	return b.Lists, setting.Write(ctx, l.base.Lib, l.space.KeyBuilt, lookalikeBuilt{Model: model, Files: p.Len()})
}

// update gives each file without a list its neighbours, and takes the
// files gone out of the lists that name them.
func (l *Lookalikes) update(ctx context.Context, model string, p *lookalike.Points, centres [][]float32) ([]c.Neighbours, error) {
	st, err := l.state(ctx, model, centres, p)
	if err != nil {
		return nil, err
	}
	for _, f := range p.Files() {
		if err := ctx.Err(); err != nil {
			return nil, err // the app's end: nothing stored, done again next time
		}
		if !st.Has(f) {
			st.Add(p, f)
		}
	}
	return st.Lists(), l.putLists(ctx, model, p, st.Changed())
}

// state is the stored lists of the files among the points.
func (l *Lookalikes) state(ctx context.Context, model string, centres [][]float32, p *lookalike.Points) (*lookalike.State, error) {
	var lists []c.Neighbours
	err := l.vectors().EachNeighbours(ctx, model, func(n c.Neighbours) error {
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

// putLists writes lists made of the points p a chunk at a time.
func (l *Lookalikes) putLists(ctx context.Context, model string, p *lookalike.Points, lists []c.Neighbours) error {
	for start := 0; start < len(lists); start += neighbourChunk {
		part, err := l.current(ctx, model, p, lists[start:min(start+neighbourChunk, len(lists))])
		if err != nil {
			return err
		}
		if err := l.vectors().PutNeighbours(ctx, model, part); err != nil {
			return err
		}
	}
	return nil
}

// current are the lists but those of files embedded again since p was
// read: their list is of the vector before. Such a file stays without one
// (PutVector took it), so the next Refresh places it, and takes it out of
// the lists that name it.
func (l *Lookalikes) current(ctx context.Context, model string, p *lookalike.Points, lists []c.Neighbours) ([]c.Neighbours, error) {
	heldAll, ok := l.held()
	if !ok {
		return lists, nil
	}
	held, err := heldAll.Get(ctx, model)
	if err != nil {
		return nil, err
	}
	now := lookalike.PointsOf(held, nil)
	return slices.DeleteFunc(slices.Clone(lists), func(n c.Neighbours) bool { return p.Differs(now, n.File) }), nil
}
