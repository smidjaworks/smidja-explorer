package sequencing

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/conv"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// Sequences (ADR 0061 §2): the job that finds the steps of one drawing in
// each folder of the library, from what library.db and vectors.db hold:
// the post and its page, the names' step tokens, the batch or the time
// saved, the image vectors, the perceptual hashes, the palettes and the
// sizes. No picture is read. The finders are given in
// one place, the shell's wiring; what they find is joined. A folder is
// looked at at start when the finders that last looked at it were others
// or of another version, and again when a listing finds it changed or
// its pictures get vectors. Found sequences are only suggested; one the
// owner made or confirmed is never changed by a finding, and a picture
// that fits it is offered as a step. It is light work: it waits while the
// backlog is held or the owner paused it. The logic is internal/sequences'.

// sequenceStores are the stores the job reads and writes: the sequences,
// with the pictures and pairs they are found from, and the files' folders.
type sequenceStores interface {
	c.FileLookup
	c.SequenceStore
}

// Sequences finds the sequences. Make it with NewSequences.
type Sequences struct {
	lib sequenceStores
	// dataDir holds the fitted table's record; "" keeps none.
	dataDir string
	// pictures are a folder's pictures as the finders read them, with their
	// vectors and palettes.
	pictures func(ctx context.Context, in []c.SequenceInput) ([]sequences.Picture, error)
	// changed is told of the files whose sequences a finding changed.
	changed func(files []c.FileID)

	// work holds one folder's finding at a time: the background's or a
	// look the owner asked for.
	work sync.Mutex

	mu      sync.Mutex
	finders []c.SequenceFinder
	with    []c.FinderRef     // the finders' names and versions
	table   tableRecord       // the fitted table's record (sequencetable.go)
	refit   bool              // labelled pairs were recorded since the last fitting
	all     bool              // every folder is due
	stale   bool              // the folders the finders did not look at last are due
	dirs    map[c.DirID]bool  // the folders due
	files   map[c.FileID]bool // files whose folder is due, from the vectors written
	// prints are what each folder's pictures were when last looked at
	// with the finders of today, to the end (picturesPrint): a listing that
	// changed none of them, as a metadata file written beside them, is no
	// reason to look again.
	prints map[c.DirID]uint64
	// failed are the folders whose last look failed: a pass looks at them
	// last, so one that fails each time does not keep the others waiting.
	failed map[c.DirID]bool

	job.Parts
	job.Loop
}

// NewSequences is the job over the finders, in the order their results
// are joined in (sequences.Join).
func NewSequences(core *Sequencing, finders ...c.SequenceFinder) *Sequences {
	s := &Sequences{
		lib: core.Lib, dataDir: core.DataDir, pictures: core.sequencePictures,
		changed: func(files []c.FileID) { core.SequencesChanged.Add(conv.Plain(files)...) },
		finders: finders, with: sequences.Refs(finders), stale: true, refit: true,
		dirs: map[c.DirID]bool{}, files: map[c.FileID]bool{}, prints: map[c.DirID]uint64{},
		failed: map[c.DirID]bool{},
	}
	s.Loop = job.NewLoop(api.JobSequences, s.loop)
	return s
}

// UseSequences has the folders a listing found looked at again, and those
// whose pictures got vectors; held with the backlog, on its line of the
// Queue.
func (k *Sequencing) UseSequences(s *Sequences) {
	k.Sequences = s
	k.Runner.Add(s)
	if k.Scans != nil {
		k.Scans.OnFound(func(_ context.Context, _ string, dirs []c.DirID) { s.Due(dirs) })
	}
	k.Embedded.Add(s.embedded)
}

// FolderDue has a folder looked at again, as when a file there took back
// the row it had before it was renamed or moved outside the app (the
// origins' Reclaimed): what was found with the new row's ID is found again
// with the row's own, so no sequence is left with steps of rows gone.
// Nothing happens before the job is set (UseSequences).
func (k *Sequencing) FolderDue(dir c.DirID) {
	if k.Sequences != nil {
		k.Sequences.Due([]c.DirID{dir})
	}
}

// Start looks at the folders the finders did not look at last, then at
// those due after each kick.
func (s *Sequences) Start() {
	s.loadTable()
	s.Kick()
	s.Loop.Start()
}

func (s *Sequences) loop(ctx context.Context) {
	s.Passes(ctx, "sequences", s.Line, s.Held, s.pass, s.Kick)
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

// again has the folders a pass did not look at to the end due again,
// changed or not: their prints are forgotten.
func (s *Sequences) again(dirs []c.DirID) {
	s.mu.Lock()
	for _, d := range dirs {
		delete(s.prints, d)
	}
	s.mu.Unlock()
	s.Due(dirs)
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

// take is the folders due, those that failed last, and forgets them; when
// a read fails, they are due again.
func (s *Sequences) take(ctx context.Context) ([]c.DirID, error) {
	s.mu.Lock()
	all, stale, dirs, files := s.all, s.stale, s.dirs, s.files
	s.all, s.stale, s.dirs, s.files = false, false, map[c.DirID]bool{}, map[c.FileID]bool{}
	s.mu.Unlock()
	out, err := s.due(ctx, all, stale, dirs, files)
	if err != nil {
		s.mu.Lock()
		s.all, s.stale = s.all || all, s.stale || stale
		maps.Copy(s.dirs, dirs)
		maps.Copy(s.files, files)
		s.mu.Unlock()
		return nil, err
	}
	return s.failedLast(out), nil
}

// failedLast is dirs with the folders whose last look failed at the end.
func (s *Sequences) failedLast(dirs []c.DirID) []c.DirID {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out, failed []c.DirID
	for _, d := range dirs {
		if s.failed[d] {
			failed = append(failed, d)
		} else {
			out = append(out, d)
		}
	}
	return append(out, failed...)
}

// current are the finders and their names and versions.
func (s *Sequences) current() ([]c.SequenceFinder, []c.FinderRef) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finders, s.with
}

// due reads the folders due: every one, those the finders of today did
// not look at last, those given and those of the files given.
func (s *Sequences) due(ctx context.Context, all, stale bool, dirs map[c.DirID]bool, files map[c.FileID]bool) ([]c.DirID, error) {
	if all {
		return s.lib.SequenceDirs(ctx)
	}
	out, err := s.changedOf(ctx, dirs)
	if err != nil {
		return nil, err
	}
	if stale {
		_, with := s.current()
		due, err := s.lib.SequenceDirsDue(ctx, with)
		if err != nil {
			return nil, err
		}
		for _, d := range due {
			out[d] = true
		}
	}
	if len(files) > 0 {
		rows, err := s.lib.Files(ctx, slices.Collect(maps.Keys(files)))
		if err != nil {
			return nil, err
		}
		for _, f := range rows {
			out[f.Dir] = true
		}
	}
	return slices.Sorted(maps.Keys(out)), nil
}

// changedOf keeps the folders whose pictures changed since they were last
// looked at, or that were not looked at to the end since the app started.
func (s *Sequences) changedOf(ctx context.Context, dirs map[c.DirID]bool) (map[c.DirID]bool, error) {
	out := map[c.DirID]bool{}
	for d := range dirs {
		s.mu.Lock()
		was, ok := s.prints[d]
		s.mu.Unlock()
		if !ok {
			out[d] = true
			continue
		}
		in, err := s.lib.SequenceInputs(ctx, d)
		if err != nil {
			return nil, err
		}
		if _, with := s.current(); picturesPrint(in, with) != was {
			out[d] = true
		}
	}
	return out, nil
}

// picturesPrint is a number for what the finders read of a folder's
// pictures from library.db, and the finders; the vectors and palettes come
// later and make a folder due by themselves.
func picturesPrint(in []c.SequenceInput, with []c.FinderRef) uint64 {
	h := fnv.New64a()
	fmt.Fprint(h, c.FindersKey(with), ";")
	for _, p := range in {
		fmt.Fprintf(h, "%d|%s|%d|%s|%d|%d|%d|%d|%d;", p.ID, p.Name, p.CreatedAt.UnixNano(), p.MD5, p.Batch, p.Width, p.Height, p.Bytes, p.PHash)
	}
	return h.Sum64()
}

// pass looks at each folder due. A folder left when the pass stops, and the
// one that stopped it, are due again; after a failure the loop waits before
// the next pass (Passes).
func (s *Sequences) pass(ctx context.Context) error {
	s.fitIfDue(ctx)
	dirs, err := s.take(ctx)
	if err != nil {
		return err
	}
	s.Line.Begin(len(dirs))
	for i, d := range dirs {
		if !job.Turn(ctx, s.Held) {
			s.again(dirs[i:])
			return ctx.Err()
		}
		if err := s.folder(ctx, d); err != nil {
			s.again(dirs[i:])
			return err
		}
		s.Line.Add(1)
	}
	return nil
}

// folder finds the sequences of one folder and writes what changed; only
// those the finders are almost sure of are suggested, and the maybes a
// look of the owner's found stay while no sure one takes their pictures.
// A folder dropped from the library meanwhile is done with.
func (s *Sequences) folder(ctx context.Context, dir c.DirID) error {
	s.work.Lock()
	defer s.work.Unlock()
	seen, there, err := s.lookedAt(ctx, dir)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.failed[dir] = true
		return err
	}
	delete(s.failed, dir)
	if there {
		s.prints[dir] = seen // only now: all that was found is written
	}
	return nil
}

// lookedAt is folder's work: it finds, writes and marks the folder looked
// at. It returns the print of the pictures it looked at, and false for a
// folder dropped from the library meanwhile.
func (s *Sequences) lookedAt(ctx context.Context, dir c.DirID) (seen uint64, there bool, err error) {
	finders, with := s.current()
	in, err := s.lib.SequenceInputs(ctx, dir)
	if err != nil {
		return 0, false, err
	}
	if _, err := s.findIn(ctx, dir, in, finders, s.sure(), false); err != nil {
		return 0, false, err
	}
	err = s.lib.LookedAtSequences(ctx, dir, with)
	if errors.Is(err, c.ErrNoRow) {
		return 0, false, nil
	}
	return picturesPrint(in, with), err == nil, err
}

// findIn finds the sequences of a folder, whose pictures are in, with the
// finders, keeps those at least as sure as least, marks those below the
// table's Sure as maybes, and writes what changed; look is a look the owner
// asked for, which drops the maybes it does not find again. It returns the
// folder's suggestions after.
func (s *Sequences) findIn(ctx context.Context, dir c.DirID, in []c.SequenceInput, finders []c.SequenceFinder, least float64, look bool) ([]c.Sequence, error) {
	lib := s.lib
	have, err := lib.SequencesIn(ctx, dir)
	if err != nil {
		return nil, err
	}
	found, err := s.find(ctx, in, finders, least)
	if err != nil {
		return nil, err
	}
	drop, add := foundPlan(have, found, s.sure(), !look)
	if len(drop) == 0 && len(add) == 0 {
		return have, nil
	}
	if err := lib.SaveFoundSequences(ctx, drop, add); err != nil {
		return nil, err
	}
	s.changed(planFiles(have, add))
	return lib.SequencesIn(ctx, dir)
}

// find runs the finders over a folder's pictures, keeping apart those
// the owner answered are, and keeps what they are at least as sure of as
// least.
func (s *Sequences) find(ctx context.Context, in []c.SequenceInput, finders []c.SequenceFinder, least float64) ([]sequences.Joined, error) {
	pics, err := s.pictures(ctx, in)
	if err != nil {
		return nil, err
	}
	nots, err := s.lib.SequenceNots(ctx, conv.Map(in, func(p c.SequenceInput) c.FileID { return p.ID }))
	if err != nil {
		return nil, err
	}
	apart := map[c.DuplicatePair]bool{}
	for _, p := range nots {
		apart[p] = true
	}
	found, err := sequences.FindAll(ctx, finders, pics, func(a, b c.FileID) bool { return apart[c.PairOf(a, b)] })
	return slices.DeleteFunc(found, func(j sequences.Joined) bool { return j.Confidence < least }), err
}

// Look looks at a folder again at the table's Candidate, as the owner
// asked ("Look for sequences here", board 126): what it finds below Sure
// is suggested as a maybe. It says how many are suggested there after,
// and how many of them are maybes.
func (s *Sequences) Look(ctx context.Context, dir c.DirID) (suggested, maybe int, err error) {
	s.work.Lock()
	defer s.work.Unlock()
	finders, _ := s.current()
	rules := s.rules()
	looser := rules.Looser()
	finders = slices.Clone(finders)
	for i, f := range finders {
		if _, ok := f.(sequences.Rules); ok {
			finders[i] = looser
		}
	}
	in, err := s.lib.SequenceInputs(ctx, dir)
	if err != nil {
		return 0, 0, err
	}
	after, err := s.findIn(ctx, dir, in, finders, rules.InUse().Candidate, true)
	for _, q := range after {
		if q.State == c.SequenceSuggested {
			suggested++
			if q.Maybe {
				maybe++
			}
		}
	}
	return suggested, maybe, err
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
// that meets two is left. A confirmed sequence whose offered steps are
// no longer those found is in drop, which takes them off, and offered
// those found again.
//
// A chain below sure is a maybe. With keepMaybes (the background's
// passes) a maybe not found again stays while no chain takes one of its
// pictures.
func foundPlan(have []c.Sequence, found []sequences.Joined, sure float64, keepMaybes bool) (drop []c.SequenceID, add []c.Sequence) {
	confirmed := map[c.FileID]c.SequenceID{}
	offered := map[c.SequenceID][]c.SequenceStep{}
	suggested := map[string]c.Sequence{}
	for _, s := range have {
		if s.State != c.SequenceConfirmed {
			suggested[sequences.SetKey(s.Steps)] = s
			continue
		}
		offered[s.ID] = nil
		for _, st := range s.Steps {
			if st.Offered {
				offered[s.ID] = append(offered[s.ID], st)
			} else {
				confirmed[st.File] = s.ID
			}
		}
	}
	kept := map[c.SequenceID]bool{}
	offers := map[c.SequenceID][]c.SequenceStep{}
	for _, f := range found {
		s, offer, ok := chainPlan(f, confirmed, suggested, kept, sure)
		switch {
		case offer:
			offers[s.ID] = append(offers[s.ID], s.Steps...)
		case ok:
			add = append(add, s)
		}
	}
	drop, add = offerPlan(offered, offers, add)
	taken := foundFiles(found)
	for _, s := range have {
		keepMaybe := keepMaybes && s.Maybe && !takes(taken, s.Steps)
		if s.State == c.SequenceSuggested && !kept[s.ID] && !keepMaybe {
			drop = append(drop, s.ID)
		}
	}
	return drop, add
}

// foundFiles are the pictures of the chains found.
func foundFiles(found []sequences.Joined) map[c.FileID]bool {
	out := map[c.FileID]bool{}
	for _, f := range found {
		for _, st := range f.Steps {
			out[st.File] = true
		}
	}
	return out
}

// takes says whether one of the steps is among the files.
func takes(files map[c.FileID]bool, steps []c.SequenceStep) bool {
	return slices.ContainsFunc(steps, func(st c.SequenceStep) bool { return files[st.File] })
}

// offerPlan adds to the plan the confirmed sequences whose offered steps
// change: their old ones go (drop), the ones found now are offered (add).
func offerPlan(offered, offers map[c.SequenceID][]c.SequenceStep, add []c.Sequence) (drop []c.SequenceID, _ []c.Sequence) {
	for _, id := range slices.Sorted(maps.Keys(offered)) {
		now := offers[id]
		if sequences.SetKey(now) == sequences.SetKey(offered[id]) {
			continue
		}
		if len(offered[id]) > 0 {
			drop = append(drop, id)
		}
		if len(now) > 0 {
			add = append(add, c.Sequence{ID: id, Steps: now})
		}
	}
	return drop, add
}

// chainPlan is what one chain adds: a suggested sequence, new or kept,
// or steps offered to a confirmed one (offer); ok is false for nothing. A
// suggested one kept takes the chain's signals, finders and confidence.
func chainPlan(f sequences.Joined, confirmed map[c.FileID]c.SequenceID, suggested map[string]c.Sequence, kept map[c.SequenceID]bool, sure float64) (_ c.Sequence, offer, ok bool) {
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
		return c.Sequence{}, false, false
	case len(met) == 1:
		for id := range met {
			return c.Sequence{ID: id, Steps: free}, true, true
		}
	}
	maybe := f.Confidence < sure
	if had, ok := suggested[sequences.SetKey(f.Steps)]; ok {
		kept[had.ID] = true
		same := had.FoundBy == f.FoundBy && c.FindersKey(had.FoundWith) == c.FindersKey(f.With) &&
			had.Confidence == f.Confidence && had.Maybe == maybe
		return c.Sequence{ID: had.ID, FoundBy: f.FoundBy, FoundWith: f.With, Confidence: f.Confidence, Maybe: maybe}, false, !same
	}
	return c.Sequence{
		Name: f.Name, FoundBy: f.FoundBy, FoundWith: f.With, Confidence: f.Confidence, Maybe: maybe,
		State: c.SequenceSuggested, Steps: f.Steps,
	}, false, true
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
