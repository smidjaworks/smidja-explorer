package app

import (
	"context"
	"maps"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// Sequences (ADR 0061 §2): the job that finds the steps of one drawing in
// each folder of the library, from what library.db and vectors.db hold:
// the post and its page, the names' step tokens, the batch or the time
// saved, the image vectors. No picture is read. The finders are given in
// one place, the shell's wiring; what they find is joined. A folder is
// looked at at start when the finders that last looked at it were others
// or of another version, and again when a listing finds it changed or
// its pictures get vectors. Found sequences are only suggested; one the
// owner made or confirmed is never changed by a finding, and a picture
// that fits it is offered as a step. It is light work: it waits while the
// backlog is held or the owner paused it. The logic is internal/sequences'.

// Sequences finds the sequences. Make it with NewSequences.
type Sequences struct {
	core    *Core
	finders []c.SequenceFinder
	with    []c.FinderRef // the finders' names and versions

	mu    sync.Mutex
	all   bool              // every folder is due
	stale bool              // the folders the finders did not look at last are due
	dirs  map[c.DirID]bool  // the folders due
	files map[c.FileID]bool // files whose folder is due, from the vectors written

	jobParts
	jobLoop
}

// NewSequences is the job over the finders, in the order their results
// are joined in (sequences.Join).
func NewSequences(core *Core, finders ...c.SequenceFinder) *Sequences {
	return &Sequences{
		core: core, finders: finders, with: sequences.Refs(finders), stale: true,
		dirs: map[c.DirID]bool{}, files: map[c.FileID]bool{}, jobLoop: newLoop(),
	}
}

// UseSequences has the folders a listing found looked at again, and those
// whose pictures got vectors; held with the backlog, on its line of the
// Queue. Call it after UseBacklog and UseModels.
func (k *Core) UseSequences(s *Sequences) {
	k.Sequences = s
	k.useJob(api.JobSequences, &s.jobParts, false)
	if k.Scans != nil {
		k.Scans.OnFound(func(_ context.Context, _ string, dirs []c.DirID) { s.Due(dirs) })
	}
	if k.Describe != nil {
		k.Describe.embedded.add(s.embedded)
	}
}

// Start looks at the folders the finders did not look at last, then at
// those due after each kick.
func (s *Sequences) Start() {
	s.Kick()
	s.start(func(ctx context.Context) { s.passes(ctx, "sequences", s.Line, s.Held, s.pass, s.Kick) })
}

// Due has the folders looked at again; nil, as a walk of a whole library
// folder reports it, has every folder looked at.
func (s *Sequences) Due(dirs []c.DirID) {
	s.mu.Lock()
	if dirs == nil {
		s.all = true
	}
	for _, d := range dirs {
		s.dirs[d] = true
	}
	s.mu.Unlock()
	s.Kick()
}

// embedded has the folders of the files that got vectors looked at again.
func (s *Sequences) embedded(files []c.FileID) {
	s.mu.Lock()
	for _, f := range files {
		s.files[f] = true
	}
	s.mu.Unlock()
	s.Kick()
}

// take is the folders due, and forgets them.
func (s *Sequences) take(ctx context.Context) ([]c.DirID, error) {
	s.mu.Lock()
	all, stale, dirs, files := s.all, s.stale, s.dirs, s.files
	s.all, s.stale, s.dirs, s.files = false, false, map[c.DirID]bool{}, map[c.FileID]bool{}
	s.mu.Unlock()
	switch {
	case all:
		return s.core.Lib.SequenceDirs(ctx)
	case stale:
		due, err := s.core.Lib.SequenceDirsDue(ctx, s.with)
		if err != nil {
			s.mu.Lock()
			s.stale = true
			s.mu.Unlock()
			return nil, err
		}
		for _, d := range due {
			dirs[d] = true
		}
	}
	if len(files) > 0 {
		rows, err := s.core.Lib.Files(ctx, slices.Collect(maps.Keys(files)))
		if err != nil {
			return nil, err
		}
		for _, f := range rows {
			dirs[f.Dir] = true
		}
	}
	return slices.Sorted(maps.Keys(dirs)), nil
}

// pass looks at each folder due. A folder left when the pass stops is due
// again.
func (s *Sequences) pass(ctx context.Context) error {
	dirs, err := s.take(ctx)
	if err != nil {
		return err
	}
	s.Line.Begin(len(dirs))
	for i, d := range dirs {
		if !turn(ctx, s.Held) {
			s.Due(dirs[i:])
			return ctx.Err()
		}
		if err := s.folder(ctx, d); err != nil {
			s.Due(dirs[i:])
			return err
		}
		s.Line.Add(1)
	}
	return nil
}

// folder finds the sequences of one folder and writes what changed.
func (s *Sequences) folder(ctx context.Context, dir c.DirID) error {
	lib := s.core.Lib
	in, err := lib.SequenceInputs(ctx, dir)
	if err != nil {
		return err
	}
	have, err := lib.SequencesIn(ctx, dir)
	if err != nil {
		return err
	}
	pics, err := s.pictures(ctx, in)
	if err != nil {
		return err
	}
	nots, err := lib.SequenceNots(ctx, conv.Map(in, func(p c.SequenceInput) c.FileID { return p.ID }))
	if err != nil {
		return err
	}
	apart := map[c.DuplicatePair]bool{}
	for _, p := range nots {
		apart[p] = true
	}
	found, err := sequences.FindAll(ctx, s.finders, pics, func(a, b c.FileID) bool { return apart[c.PairOf(a, b)] })
	if err != nil {
		return err
	}
	if drop, add := foundPlan(have, found); len(drop) > 0 || len(add) > 0 {
		if err := lib.SaveFoundSequences(ctx, drop, add); err != nil {
			return err
		}
		s.core.SequencesChanged.Add(conv.Plain(planFiles(have, add))...)
	}
	return lib.LookedAtSequences(ctx, dir, s.with)
}

// pictures are the folder's pictures with their image vectors, when the
// embedder in its role wrote any.
func (s *Sequences) pictures(ctx context.Context, in []c.SequenceInput) ([]sequences.Picture, error) {
	pics := conv.Map(in, func(p c.SequenceInput) sequences.Picture { return sequences.Picture{SequenceInput: p} })
	if s.core.Vectors == nil || len(in) < 2 {
		return pics, nil
	}
	model, err := s.core.embedder(ctx)
	if err != nil || model == "" {
		return pics, err
	}
	vecs, err := s.core.Vectors.GetVectors(ctx, model, conv.Map(in, func(p c.SequenceInput) c.FileID { return p.ID }))
	if err != nil {
		return nil, err
	}
	for i := range pics {
		pics[i].Vec = wholeVector(vecs[pics[i].ID])
	}
	return pics, nil
}

// wholeVector is the vector of the whole picture, else the first.
func wholeVector(views []c.ViewVector) []float32 {
	for _, v := range views {
		if v.View.Index == 0 {
			return v.Vec
		}
	}
	if len(views) > 0 {
		return views[0].Vec
	}
	return nil
}

// foundPlan is what a finding changes of a folder's sequences: the
// suggested ones no chain found again go, and each chain is made
// suggested unless one with the same pictures is there, which is kept,
// with the chain's signals and finders when they changed. A chain that
// meets one confirmed sequence offers it the chain's other pictures; one
// that meets two is left.
func foundPlan(have []c.Sequence, found []sequences.Joined) (drop []c.SequenceID, add []c.Sequence) {
	confirmed := map[c.FileID]c.SequenceID{}
	suggested := map[string]c.Sequence{}
	for _, s := range have {
		if s.State == c.SequenceConfirmed {
			for _, st := range s.Steps {
				confirmed[st.File] = s.ID
			}
		} else {
			suggested[sequences.SetKey(s.Steps)] = s
		}
	}
	kept := map[c.SequenceID]bool{}
	for _, f := range found {
		if s, ok := chainPlan(f, confirmed, suggested, kept); ok {
			add = append(add, s)
		}
	}
	for _, s := range have {
		if s.State == c.SequenceSuggested && !kept[s.ID] {
			drop = append(drop, s.ID)
		}
	}
	return drop, add
}

// chainPlan is what one chain adds; ok is false for nothing.
func chainPlan(f sequences.Joined, confirmed map[c.FileID]c.SequenceID, suggested map[string]c.Sequence, kept map[c.SequenceID]bool) (c.Sequence, bool) {
	var free []c.SequenceStep
	met := map[c.SequenceID]bool{}
	for _, st := range f.Steps {
		if id, ok := confirmed[st.File]; ok {
			met[id] = true
		} else {
			free = append(free, st)
		}
	}
	switch {
	case len(met) > 1 || len(free) == 0:
		return c.Sequence{}, false
	case len(met) == 1:
		for id := range met {
			return c.Sequence{ID: id, Steps: free}, true
		}
	}
	if had, ok := suggested[sequences.SetKey(f.Steps)]; ok {
		kept[had.ID] = true
		same := had.FoundBy == f.FoundBy && c.FindersKey(had.FoundWith) == c.FindersKey(f.With)
		return c.Sequence{ID: had.ID, FoundBy: f.FoundBy, FoundWith: f.With}, !same
	}
	return c.Sequence{Name: f.Name, FoundBy: f.FoundBy, FoundWith: f.With, State: c.SequenceSuggested, Steps: f.Steps}, true
}

// planFiles are the files whose step a plan may change: those of the
// folder's sequences before, and of those added.
func planFiles(have, add []c.Sequence) []c.FileID {
	var out []c.FileID
	for _, s := range slices.Concat(have, add) {
		for _, st := range s.Steps {
			out = append(out, st.File)
		}
	}
	return out
}
