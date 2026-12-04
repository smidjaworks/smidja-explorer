package app

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// Sequences (ADR 0061 §2): the job that finds the steps of one drawing in
// each folder of the library, from what library.db and vectors.db hold:
// the post and its page, the names' step tokens, the batch or the time
// saved, the image vectors. No picture is read. A folder is looked at
// again when a listing finds it changed, or its pictures get vectors.
// Found sequences are only suggested; one the owner made or confirmed is
// never changed by a finding, and a picture that fits it is offered as a
// step. It is light work: it waits while the backlog is held or the
// owner paused it. The logic is internal/sequences'.

// Sequences finds the sequences. Make it with NewSequences.
type Sequences struct {
	core *Core

	mu    sync.Mutex
	all   bool              // every folder is due
	dirs  map[c.DirID]bool  // the folders due
	files map[c.FileID]bool // files whose folder is due, from the vectors written

	jobParts
	jobLoop
}

func NewSequences(core *Core) *Sequences {
	return &Sequences{core: core, all: true, dirs: map[c.DirID]bool{}, files: map[c.FileID]bool{}, jobLoop: newLoop()}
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

// Start looks at every folder once, then at those due after each kick.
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
	all, dirs, files := s.all, s.dirs, s.files
	s.all, s.dirs, s.files = false, map[c.DirID]bool{}, map[c.FileID]bool{}
	s.mu.Unlock()
	if all {
		return s.core.Lib.SequenceDirs(ctx)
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
	found := sequences.Find(pics, func(a, b c.FileID) bool { return apart[c.PairOf(a, b)] })
	drop, add := foundPlan(have, found)
	if len(drop) == 0 && len(add) == 0 {
		return nil
	}
	if err := lib.SaveFoundSequences(ctx, drop, add); err != nil {
		return err
	}
	s.core.SequencesChanged.Add(conv.Plain(planFiles(have, add))...)
	return nil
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
// suggested unless one with the same pictures is there. A chain that
// meets one confirmed sequence offers it the chain's other pictures; one
// that meets two is left.
func foundPlan(have []c.Sequence, found []sequences.Found) (drop []c.SequenceID, add []c.Sequence) {
	confirmed := map[c.FileID]c.SequenceID{}
	suggested := map[string]c.SequenceID{}
	for _, s := range have {
		if s.State == c.SequenceConfirmed {
			for _, st := range s.Steps {
				confirmed[st.File] = s.ID
			}
		} else {
			suggested[setKey(s.Steps)] = s.ID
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
func chainPlan(f sequences.Found, confirmed map[c.FileID]c.SequenceID, suggested map[string]c.SequenceID, kept map[c.SequenceID]bool) (c.Sequence, bool) {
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
	if id, ok := suggested[setKey(f.Steps)]; ok {
		kept[id] = true
		return c.Sequence{}, false
	}
	return c.Sequence{Name: f.Name, FoundBy: f.FoundBy, State: c.SequenceSuggested, Steps: f.Steps}, true
}

// setKey names a set of steps' files, whatever their order.
func setKey(steps []c.SequenceStep) string {
	ids := conv.Map(steps, func(s c.SequenceStep) c.FileID { return s.File })
	slices.Sort(ids)
	var b strings.Builder
	for _, id := range ids {
		b.WriteString(strconv.FormatInt(int64(id), 10))
		b.WriteByte(',')
	}
	return b.String()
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
