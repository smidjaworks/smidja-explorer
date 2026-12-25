package app

import (
	"context"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/faces/facegroups"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The groups of the faces no one is named for (ADR 0070 §3, §5): the job
// that keeps them. It holds each free face's nearest in memory
// (facegroups.State), built from the stored lists at its first run and
// kept exact as faces come, go and are read again: a minute after the recogniser last
// read faces, new faces take their place and faces named, waiting or gone
// leave. The groups are then made from the lists and replaced in the
// store in one write.
//
// A Yes or a No of the owner's for a face makes nothing again on the
// caller's path: it is put into the census held (Said, facesaid.go), so
// the view read again shows the face where the answer put it, and the
// person's other suggestions stay as they were. The person's fit runs
// after it, in the classifier's pass; once its tickets are cleared the
// match says so (FaceMatch.Fitted) and the job runs soon (Soon), reads
// the census of the new fit and swaps it in whole, and faces.changed says
// whether new suggestions wait. Until then the person is among those
// whose suggestions are being made again (Changing, Awaited). The
// answers that need the groups themselves made again (a name for faces,
// Not the same person, an answer taken back, a tag's switch, an undo)
// still regroup at once (Regroup).

// faceGroupSettle is how long the job waits after the last kick.
const faceGroupSettle = time.Minute

// faceGroupSoon is how long it waits after a fit by face ended: long
// enough for the fits of one pass after another to be taken in one go.
const faceGroupSoon = 2 * time.Second

// faceListChunk is how many lists one write to vectors.db holds.
const faceListChunk = 5000

// faceAnswersReader is what the job reads of the library itself: the
// owner's answers that two faces are not the same person, and the faces
// hidden. The rest of what a face is comes with the census.
type faceAnswersReader interface {
	FacesApart(ctx context.Context) ([]c.FaceApart, error)
	ClassifierDue(ctx context.Context, limit int) ([]c.ClassifierTicket, error)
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
	// runs, so a backlog being read is taken in one go; SettleSoon how
	// long after a fit by face ended (Soon).
	Settle, SettleSoon time.Duration
	soon               atomic.Bool
	// emit sends faces.changed, numbered by revs.
	emit event.Emit
	revs event.Sequence

	// run is one update at a time, by the job or an answer; it guards the
	// state and its model.
	run   sync.Mutex
	model string // the recogniser the state is of
	state *facegroups.State

	// mu guards what the view reads and the answers put into it; it is
	// never held over a read of a store, so an answer does not wait on an
	// update.
	mu   sync.Mutex
	made *facesMade
	// updating says an update is reading; said are the answers given
	// since it began, which its census may have missed.
	updating bool
	said     []faceSaid
	// changing are the persons whose fit an answer or a switch marked due
	// and whose suggestions were not made again since, each with the
	// count of its last mark.
	changing map[c.TagID]int
	marks    int
	job.Loop
}

// NewFaceGroups keeps the groups of the faces census reads, the lists and
// groups in vecs; held holds the job (nil holds never).
func NewFaceGroups(lib faceAnswersReader, vecs c.VectorStore, census func(context.Context) (*faceCensus, error), held func() bool) *FaceGroups {
	g := &FaceGroups{
		lib: lib, vecs: vecs, census: census, held: held, Settle: faceGroupSettle, SettleSoon: faceGroupSoon,
		changing: map[c.TagID]int{},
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
		k.FaceMatch.Wrote = g.Kick // faces scored as they are read
		k.FaceMatch.Fitted = g.Soon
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
		wait := g.Settle
		if g.soon.Load() {
			wait = g.SettleSoon
		}
		switch g.Await(ctx, wait) {
		case job.WokeStop:
			return false
		case job.WokeTime:
			g.soon.Store(false)
			return true
		}
	}
	return true
}

// Soon has the job run after SettleSoon and not Settle: a fit by face
// ended, and the suggestions it made are swapped in.
func (g *FaceGroups) Soon() {
	g.soon.Store(true)
	g.Kick()
}

// Refresh brings the lists and the groups up to date with the faces now,
// and says so when it made them, with whether new suggestions wait. What
// the view reads stays as it was until the new census and its groups are
// whole, and is then replaced at once (swap).
func (g *FaceGroups) Refresh(ctx context.Context) error {
	g.run.Lock()
	defer g.run.Unlock()
	marked := g.begin()
	defer g.end()
	due, err := g.due(ctx) // before the census: a tag not due here has its fit's evidence written whole
	if err != nil {
		return err
	}
	cen, err := g.census(ctx)
	if err != nil {
		return err
	}
	if cen == nil {
		g.swap(nil, marked, due)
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
	g.send(g.swap(&facesMade{census: cen, groups: shown, hidden: hidden}, marked, due))
	return nil
}

// due are the tags the classifier's pass is still to fit.
func (g *FaceGroups) due(ctx context.Context) (map[c.TagID]bool, error) {
	tickets, err := g.lib.ClassifierDue(ctx, matchingLimit)
	out := make(map[c.TagID]bool, len(tickets))
	for _, tk := range tickets {
		out[tk.Tag] = true
	}
	return out, err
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

// Regroup is Refresh for an answer of the owner's that changes the groups
// themselves, or an undo: at once, not held.
func (g *FaceGroups) Regroup(ctx context.Context) error {
	if g == nil {
		return nil
	}
	return g.Refresh(ctx)
}

// follow brings the state to the free faces of the census: from the
// stored lists at the first run or for another recogniser, else by the
// faces that came, went and were read again; what changed is written back.
func (g *FaceGroups) follow(ctx context.Context, cen *faceCensus) error {
	free := cen.free()
	if g.state == nil || g.model != cen.m.Recogniser {
		st, err := g.restore(ctx, cen.m.Recogniser, free)
		if err != nil {
			return err
		}
		g.state, g.model = st, cen.m.Recogniser
	} else {
		var buf []float32
		// The faces gone, and those read again since, whose number names
		// another vector now: taken away in one go, and put again below.
		g.state.Remove(slices.DeleteFunc(g.state.Faces(), func(f c.FaceRef) bool {
			vec, keep := free[f]
			if keep {
				buf = widen(buf, vec)
			}
			return keep && g.state.Same(f, buf)
		})...)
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
	if made := g.kept(m); made != nil {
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

// peopleChanged has the groups made again, in the background, when a change
// of the tags took a person from those the view lists, or brought one: a
// tag deleted, merged or given another kind, or such a step undone.
func (k *Core) peopleChanged(ctx context.Context) {
	if k.FaceGroups == nil {
		return
	}
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		logError("faces: the persons after a change of the tags", err)
		return
	}
	if k.FaceGroups.listsOthers(vocab) {
		k.faceGroupsTurned()
	}
}

// listsOthers says whether the persons of the census held are not those of
// the vocabulary: every person recognised by face, and of those with the
// switch off none that is gone or no person any more.
func (g *FaceGroups) listsOthers(vocab map[c.TagID]c.Tag) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.made == nil {
		return false
	}
	on := []c.TagID{}
	for id, t := range vocab {
		if byFace(t) {
			on = append(on, id)
		}
	}
	slices.Sort(on)
	return !slices.Equal(on, slices.Sorted(slices.Values(g.made.census.tags))) ||
		slices.ContainsFunc(g.made.census.off, func(id c.TagID) bool { return vocab[id].Type != c.TagPerson })
}

// faceGroupsTurned makes the groups again in the background: after an undo
// or a redo changed the owner's answers for faces, a change of the persons,
// or answers written only in part.
func (k *Core) faceGroupsTurned() {
	if k.FaceGroups == nil {
		return
	}
	k.Life.Go(func(ctx context.Context) {
		logError("undo: the groups of faces", k.FaceGroups.Regroup(ctx))
	})
}
