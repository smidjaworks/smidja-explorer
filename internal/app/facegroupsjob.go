package app

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/facegroups"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The groups of the faces no one is named for (ADR 0070 §3, §5): the job
// that keeps them. It holds each free face's nearest in memory
// (facegroups.State), built from the stored lists at its first run and
// kept exact as faces come and go: a minute after the recogniser last
// read faces, new faces take their place and faces named, waiting or gone
// leave. The groups are then made from the lists and replaced in the
// store in one write. An answer of the owner's regroups at once
// (Regroup), without waiting on the minute. The match by face kicks the
// job too when it wrote evidence (FaceMatch.Wrote): a person's refit
// lands after the answer's regroup, and the suggestions it made wait
// only once the census is read again; faces.changed then says so.

// faceGroupSettle is how long the job waits after the last kick.
const faceGroupSettle = time.Minute

// faceListChunk is how many lists one write to vectors.db holds.
const faceListChunk = 5000

// faceAnswersReader is what the job reads of the library itself: the
// owner's answers that two faces are not the same person, and the faces
// hidden. The rest of what a face is comes with the census.
type faceAnswersReader interface {
	FacesApart(ctx context.Context) ([]c.FaceApart, error)
	faceHiddenReader
}

// facesMade is the census the groups were last made of, the groups shown,
// and those hidden.
type facesMade struct {
	census *faceCensus
	groups []c.FaceGroup
	hidden []hiddenGroup
}

// FaceGroups keeps the groups. The zero value is not usable; call
// NewFaceGroups.
type FaceGroups struct {
	lib  faceAnswersReader
	vecs c.VectorStore
	// census reads what every face is now; nil while a face model is
	// missing.
	census func(ctx context.Context) (*faceCensus, error)
	held   func() bool
	// Settle is how long the job waits after the last kick before it
	// runs, so a backlog being read is taken in one go.
	Settle time.Duration
	// emit sends faces.changed, numbered by revs.
	emit event.Emit
	revs event.Sequence

	// mu is one update at a time, by the job or an answer; it guards the
	// rest.
	mu    sync.Mutex
	model string // the recogniser the state is of
	state *facegroups.State
	made  *facesMade
	job.Loop
}

// NewFaceGroups keeps the groups of the faces census reads, the lists and
// groups in vecs; held holds the job (nil holds never).
func NewFaceGroups(lib faceAnswersReader, vecs c.VectorStore, census func(context.Context) (*faceCensus, error), held func() bool) *FaceGroups {
	g := &FaceGroups{
		lib: lib, vecs: vecs, census: census, held: held, Settle: faceGroupSettle,
	}
	g.Loop = job.NewLoop(job.KindFaceGroups, g.loop)
	return g
}

// UseFaceGroups has the core keep the groups, held as heavy work, run
// after the recogniser read faces and when the models in their roles
// change. Call it after UseClassifier, which makes the match by face.
func (k *Core) UseFaceGroups() {
	if k.Vectors == nil {
		return
	}
	g := NewFaceGroups(k.Lib, k.Vectors, k.faceCensus, k.Runner.Hold(job.KindFaceGroups, true, nil))
	g.emit = k.Send
	k.FaceGroups = g
	if k.FaceMatch != nil {
		k.FaceMatch.Wrote = g.Kick // a refit's suggestions can land after the minute the answer's kick waits
	}
	k.Runner.Add(g)
	k.facesRead.Add(func([]c.FileID) { g.Kick() })
	k.RolesChanged.Add(func(*models.Registry) { g.Kick() })
}

// Start brings the groups up to date at once, then after each kick.
func (g *FaceGroups) Start() {
	g.Kick()
	g.Loop.Start()
}

// loop makes the groups once per kick, after Settle passes without
// another.
func (g *FaceGroups) loop(ctx context.Context) {
	first := true
	for {
		if !g.settled(ctx, first) {
			return
		}
		first = false
		if !job.Turn(ctx, g.held) {
			return
		}
		if err := g.Refresh(ctx); err != nil && ctx.Err() == nil {
			facesLog.Error("the groups of faces", "err", err)
		}
	}
}

// settled waits for a kick and, but for the first, until Settle passes
// without another; false once ctx ends.
func (g *FaceGroups) settled(ctx context.Context, first bool) bool {
	if !g.Wait(ctx, 0) {
		return false
	}
	for !first {
		switch g.Await(ctx, g.Settle) {
		case job.WokeStop:
			return false
		case job.WokeTime:
			return true
		}
	}
	return true
}

// Refresh brings the lists and the groups up to date with the faces now,
// and says so when it made them, with whether new suggestions wait.
func (g *FaceGroups) Refresh(ctx context.Context) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	cen, err := g.census(ctx)
	if err != nil {
		return err
	}
	if cen == nil {
		g.made = nil
		return nil
	}
	if err := g.follow(ctx, cen); err != nil {
		return err
	}
	groups, err := g.group(ctx, cen)
	if err != nil {
		return err
	}
	if err := g.vecs.ReplaceFaceGroups(ctx, cen.m.Recogniser, groups); err != nil {
		return err
	}
	shown, hidden, err := splitHidden(ctx, g.lib, cen, groups)
	if err != nil {
		return err
	}
	suggested := g.made != nil && newlyWaiting(g.made.census.waiting, cen.waiting)
	g.made = &facesMade{census: cen, groups: shown, hidden: hidden}
	g.send(suggested)
	return nil
}

// send says the sets were made again, and whether faces wait for an
// answer that did not before.
func (g *FaceGroups) send(suggested bool) {
	g.revs.Send(g.emit, api.EvFacesChanged, func(rev api.Rev) (any, bool) {
		return api.FacesChange{Rev: rev, Suggested: suggested}, true
	})
}

// newlyWaiting says whether a face waits now that did not, or under
// another person: a suggestion the owner has not seen. A face that left
// is not one.
func newlyWaiting(was, now map[c.FaceRef]waitingFace) bool {
	for ref, w := range now {
		if old, ok := was[ref]; !ok || old.Tag != w.Tag {
			return true
		}
	}
	return false
}

// Regroup is Refresh for an answer of the owner's or its undo: at once,
// not held.
func (g *FaceGroups) Regroup(ctx context.Context) error {
	if g == nil {
		return nil
	}
	return g.Refresh(ctx)
}

// follow brings the state to the free faces of the census: from the
// stored lists at the first run or for another recogniser, else by the
// faces that came and went; what changed is written back.
func (g *FaceGroups) follow(ctx context.Context, cen *faceCensus) error {
	free := cen.free()
	if g.state == nil || g.model != cen.m.Recogniser {
		st, err := g.restore(ctx, cen.m.Recogniser, free)
		if err != nil {
			return err
		}
		g.state, g.model = st, cen.m.Recogniser
	} else {
		g.state.Remove(slices.DeleteFunc(g.state.Faces(), func(f c.FaceRef) bool { _, keep := free[f]; return keep })...)
		var buf []float32
		for _, ref := range slices.SortedFunc(maps.Keys(free), c.FaceRef.Compare) {
			if !g.state.Has(ref) {
				buf = widen(buf, free[ref])
				g.state.Put(ref, buf)
			}
		}
	}
	return g.save(ctx)
}

// restore is the state of the free faces from the lists stored, or built
// from nothing when none is: a scan of the others for each face.
func (g *FaceGroups) restore(ctx context.Context, model string, free map[c.FaceRef][]uint16) (*facegroups.State, error) {
	p := &facegroups.Points{}
	var buf []float32 // Points keeps a copy of its own
	for _, ref := range slices.SortedFunc(maps.Keys(free), c.FaceRef.Compare) {
		buf = widen(buf, free[ref])
		p.Put(ref, buf)
	}
	var lists []c.FaceNeighbours
	err := g.vecs.EachFaceNeighbours(ctx, model, func(n c.FaceNeighbours) error {
		lists = append(lists, n)
		return ctx.Err()
	})
	if err != nil {
		return nil, err
	}
	if len(lists) == 0 {
		return facegroups.Build(ctx, p)
	}
	return facegroups.Restore(p, lists), nil
}

// save writes the lists made or changed since the last save, a chunk at a
// time, with the faces gone.
func (g *FaceGroups) save(ctx context.Context) error {
	changed, gone := g.state.Changed(), g.state.Gone()
	for start := 0; start == 0 || start < len(changed); start += faceListChunk {
		part := changed[min(start, len(changed)):min(start+faceListChunk, len(changed))]
		if err := g.vecs.PutFaceNeighbours(ctx, g.model, part, gone); err != nil {
			return err
		}
		gone = nil
	}
	g.state.Saved()
	return nil
}

// group makes the groups at the recogniser's cut, heeding the owner's
// answers that two faces are apart.
func (g *FaceGroups) group(ctx context.Context, cen *faceCensus) ([]c.FaceGroup, error) {
	apart, err := g.lib.FacesApart(ctx)
	if err != nil {
		return nil, err
	}
	var pairs []c.FacePair
	for _, a := range apart {
		x, okA := cen.refAt(a.A.File, a.A.Box)
		y, okB := cen.refAt(a.B.File, a.B.Box)
		if okA && okB {
			pairs = append(pairs, c.FacePair{A: x, B: y})
		}
	}
	return g.state.Groups(facegroups.Options{Cut: cen.cut, Apart: pairs}), nil
}

// View is what the Faces view shows: the census and groups last made for
// the face models in their roles, or, before the job made them, the
// census now with the groups stored, the faces in them that are no
// longer free left out; the groups hidden apart. Nil while a face model
// is missing.
func (g *FaceGroups) View(ctx context.Context, m FaceModels) (*facesMade, error) {
	g.mu.Lock()
	made := g.made
	g.mu.Unlock()
	if made != nil && made.census.m == m {
		return made, nil
	}
	cen, err := g.census(ctx)
	if err != nil || cen == nil {
		return nil, err
	}
	stored, err := g.vecs.FaceGroups(ctx, cen.m.Recogniser)
	if err != nil {
		return nil, err
	}
	free := cen.free()
	groups := []c.FaceGroup{}
	for _, gr := range stored {
		gr.Members = slices.DeleteFunc(gr.Members, func(f c.FaceRef) bool { _, ok := free[f]; return !ok })
		if _, ok := free[gr.Face]; ok && len(gr.Members) >= facegroups.MinSize {
			gr.Size = len(gr.Members)
			groups = append(groups, gr)
		}
	}
	shown, hidden, err := splitHidden(ctx, g.lib, cen, groups)
	if err != nil {
		return nil, err
	}
	return &facesMade{census: cen, groups: shown, hidden: hidden}, nil
}

// faceGroupsTurned makes the groups again after an undo or a redo changed
// the owner's answers for faces, in the background.
func (k *Core) faceGroupsTurned() {
	if k.FaceGroups == nil {
		return
	}
	k.Life.Go(func(ctx context.Context) {
		logError("undo: the groups of faces", k.FaceGroups.Regroup(ctx))
	})
}
