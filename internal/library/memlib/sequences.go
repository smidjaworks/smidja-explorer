package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// Sequences (ADR 0061), as sqlitelib keeps them: a row per sequence, a
// row per step keyed by its file, and the owner's pairs.

// memSequence is a sequence's row, without its steps.
type memSequence struct {
	UID        string
	Name       string
	State      c.SequenceState
	FoundBy    string
	FoundWith  string // as sqlitelib stores it, contracts.FindersKey
	Confidence float64
	Maybe      bool
	CreatedAt  int64 // Unix nanoseconds, as sqlitelib keeps them
	ChangedAt  int64
}

// memSeqStep is a step's row.
type memSeqStep struct {
	Seq      c.SequenceID
	Position int
	Role     c.StepRole
	Offered  bool
}

// seqTables are the five tables.
type seqTables struct {
	sequences map[c.SequenceID]memSequence
	seqSteps  map[c.FileID]memSeqStep
	seqNot    map[c.DuplicatePair]bool
	seqDirs   map[c.DirID]string // the finders that last looked at a folder
	seqLabels map[labelKey]c.SequenceLabel
	nextSeq   c.SequenceID
	nextLabel int64
}

func newSeqTables() seqTables {
	return seqTables{
		sequences: map[c.SequenceID]memSequence{}, seqSteps: map[c.FileID]memSeqStep{}, seqNot: map[c.DuplicatePair]bool{},
		seqDirs: map[c.DirID]string{}, seqLabels: map[labelKey]c.SequenceLabel{},
	}
}

// dropSeqFile drops the rows of a file gone, as SQLite's cascades do.
func (l *Library) dropSeqFile(id c.FileID) {
	delete(l.seqSteps, id)
	maps.DeleteFunc(l.seqNot, func(p c.DuplicatePair, _ bool) bool { return p.A == id || p.B == id })
	maps.DeleteFunc(l.seqLabels, func(k labelKey, _ c.SequenceLabel) bool { return k.a == id || k.b == id })
}

// ---- reads ----

// readSeq is a sequence with its steps of files not deleted, by position;
// ok is false for none, or fewer than two such steps. mu is held.
func (l *Library) readSeq(id c.SequenceID) (c.Sequence, bool) {
	row, ok := l.sequences[id]
	if !ok {
		return c.Sequence{}, false
	}
	type placed struct {
		file c.FileID
		step memSeqStep
	}
	var steps []placed
	for f, st := range l.seqSteps {
		if file := l.files[f]; st.Seq == id && file != nil && file.DeletedAt.IsZero() {
			steps = append(steps, placed{f, st})
		}
	}
	if len(steps) < 2 {
		return c.Sequence{}, false
	}
	slices.SortFunc(steps, func(a, b placed) int {
		return cmp.Or(cmp.Compare(a.step.Position, b.step.Position), cmp.Compare(a.file, b.file))
	})
	s := c.Sequence{
		ID: id, UID: row.UID, Name: row.Name, State: row.State, FoundBy: row.FoundBy, FoundWith: c.ParseFinders(row.FoundWith),
		Confidence: row.Confidence, Maybe: row.Maybe, CreatedAt: fromNanos(row.CreatedAt), ChangedAt: fromNanos(row.ChangedAt),
	}
	for _, p := range steps {
		s.Steps = append(s.Steps, c.SequenceStep{File: p.file, Role: p.step.Role, Offered: p.step.Offered})
	}
	return s, true
}

// readSeqs reads the sequences with a step that pick says yes to, by ID.
func (l *Library) readSeqs(pick func(f c.FileID) bool) []c.Sequence {
	ids := map[c.SequenceID]bool{}
	for f, st := range l.seqSteps {
		if pick(f) {
			ids[st.Seq] = true
		}
	}
	out := []c.Sequence{}
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		if s, ok := l.readSeq(id); ok {
			out = append(out, s)
		}
	}
	return out
}

func (l *Library) Sequence(_ context.Context, id c.SequenceID) (c.Sequence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	s, ok := l.readSeq(id)
	if !ok {
		return c.Sequence{}, c.ErrNoRow
	}
	return s, nil
}

func (l *Library) SequenceOf(_ context.Context, file c.FileID) (c.Sequence, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	st, ok := l.seqSteps[file]
	if !ok {
		return c.Sequence{}, false, nil
	}
	s, ok := l.readSeq(st.Seq)
	if !ok || !slices.ContainsFunc(s.Steps, func(x c.SequenceStep) bool { return x.File == file }) {
		return c.Sequence{}, false, nil
	}
	return s, true, nil
}

func (l *Library) SequenceMarks(_ context.Context, files []c.FileID) (map[c.FileID]c.SequenceMark, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return c.MarksOf(l.readSeqs(func(f c.FileID) bool { return slices.Contains(files, f) }), files), nil
}

func (l *Library) SequencesIn(_ context.Context, dir c.DirID) ([]c.Sequence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.readSeqs(func(f c.FileID) bool { return l.files[f] != nil && l.files[f].Dir == dir }), nil
}

func (l *Library) SequenceNots(_ context.Context, files []c.FileID) ([]c.DuplicatePair, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.DuplicatePair{}
	for p := range l.seqNot {
		if slices.Contains(files, p.A) && slices.Contains(files, p.B) {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b c.DuplicatePair) int { return cmp.Or(cmp.Compare(a.A, b.A), cmp.Compare(a.B, b.B)) })
	return out, nil
}

func (l *Library) SequenceNotPairs(_ context.Context) ([]c.DuplicatePair, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := slices.Collect(maps.Keys(l.seqNot))
	slices.SortFunc(out, func(a, b c.DuplicatePair) int { return cmp.Or(cmp.Compare(a.A, b.A), cmp.Compare(a.B, b.B)) })
	if out == nil {
		out = []c.DuplicatePair{}
	}
	return out, nil
}

// seqImage says whether a file is an image the finding reads. mu is held.
func seqImage(f *c.File) bool {
	return f.Kind == c.KindImage && !f.Missing && f.DeletedAt.IsZero()
}

func (l *Library) SequenceInputs(_ context.Context, dir c.DirID) ([]c.SequenceInput, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.SequenceInput{}
	for _, f := range l.files {
		if f.Dir == dir && seqImage(f) {
			out = append(out, c.SequenceInput{
				ID: f.ID, Name: f.Name, CreatedAt: fromNanos(nanos(f.CreatedAt)), MD5: f.MD5, Batch: l.inBatch[f.ID],
				Width: f.Width, Height: f.Height, Bytes: f.Size, PHash: f.PHash,
			})
		}
	}
	slices.SortFunc(out, func(a, b c.SequenceInput) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (l *Library) SequenceDirs(_ context.Context) ([]c.DirID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := map[c.DirID]int{}
	for _, f := range l.files {
		if seqImage(f) && l.isLibrary(f.Dir) {
			n[f.Dir]++
		}
	}
	out := []c.DirID{}
	for d, k := range n {
		if k >= 2 {
			out = append(out, d)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (l *Library) SequenceDirsDue(ctx context.Context, with []c.FinderRef) ([]c.DirID, error) {
	all, err := l.SequenceDirs(ctx)
	l.mu.Lock()
	defer l.mu.Unlock()
	key := c.FindersKey(with)
	return slices.DeleteFunc(all, func(d c.DirID) bool {
		last, ok := l.seqDirs[d]
		return ok && last == key
	}), err
}

func (l *Library) LookedAtSequences(_ context.Context, dir c.DirID, with []c.FinderRef) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.dirs[dir] == nil {
		return c.ErrNoRow
	}
	l.seqDirs[dir] = c.FindersKey(with)
	return nil
}

// onDisk counts each sequence's steps of files on disk, those nsfw takes.
// mu is held.
func (l *Library) onDisk(nsfw c.NsfwChoice) map[c.SequenceID]int {
	n := map[c.SequenceID]int{}
	for f, st := range l.seqSteps {
		if file := l.files[f]; file != nil && !file.Missing && file.DeletedAt.IsZero() && l.takes(nsfw, file) {
			n[st.Seq]++
		}
	}
	return n
}

func (l *Library) ConfirmedSequences(_ context.Context) ([]c.Sequence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := l.onDisk(c.NsfwAll)
	out := []c.Sequence{}
	for _, id := range slices.Sorted(maps.Keys(l.sequences)) {
		if s, ok := l.readSeq(id); ok && n[id] >= 2 && s.State == c.SequenceConfirmed {
			out = append(out, s)
		}
	}
	return out, nil
}

func (l *Library) SuggestedSequences(_ context.Context) ([]c.Sequence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := l.onDisk(c.NsfwAll)
	out := []c.Sequence{}
	for _, id := range slices.Sorted(maps.Keys(l.sequences)) {
		if s, ok := l.readSeq(id); ok && n[id] >= 2 && s.State == c.SequenceSuggested {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b c.Sequence) int { return cmp.Compare(b.Confidence, a.Confidence) })
	return out, nil
}

func (l *Library) CountSequences(_ context.Context, nsfw c.NsfwChoice) (c.SequenceCounts, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := l.onDisk(nsfw)
	var out c.SequenceCounts
	for id, k := range n {
		if k < 2 {
			continue
		}
		if l.sequences[id].State == c.SequenceConfirmed {
			out.Confirmed++
		} else {
			out.Suggested++
		}
	}
	return out, nil
}

// ---- writes ----

// seqWrite runs a write of the sequences in a step, under mu, and tells it.
func (l *Library) seqWrite(step c.StepID, fn func() error) (err error) {
	defer l.changes.Told(c.AreaSequences, &err)
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		return fn()
	})
}

func (l *Library) MakeSequence(_ context.Context, step c.StepID, s c.Sequence) (c.SequenceID, error) {
	if err := c.CheckSequence(s.Name, s.Steps); err != nil {
		return 0, err
	}
	var id c.SequenceID
	err := l.seqWrite(step, func() error {
		if !l.allKnown(s.Steps) {
			return c.ErrNoRow
		}
		now := nanos(l.Clock())
		row := memSequence{
			UID: s.UID, Name: s.Name, State: s.State, FoundBy: s.FoundBy, FoundWith: c.FindersKey(s.FoundWith),
			Confidence: s.Confidence, CreatedAt: now, ChangedAt: now,
		}
		if row.UID == "" {
			row.UID = c.NewSequenceUID()
		}
		if row.State == "" {
			row.State = c.SequenceConfirmed
		}
		l.nextSeq++
		id = l.nextSeq
		l.sequences[id] = row
		l.placeSteps(id, s.Steps)
		return nil
	})
	return id, err
}

// allKnown says whether every step's file has a row. mu is held.
func (l *Library) allKnown(steps []c.SequenceStep) bool {
	return !slices.ContainsFunc(steps, func(s c.SequenceStep) bool { return l.files[s.File] == nil })
}

// placeSteps makes the steps those of id, in order: a file in another
// sequence leaves it, and a sequence left with one step goes. mu is held.
func (l *Library) placeSteps(id c.SequenceID, steps []c.SequenceStep) {
	others := []c.SequenceID{}
	for i, s := range steps {
		if was, ok := l.seqSteps[s.File]; ok && was.Seq != id {
			others = append(others, was.Seq)
		}
		l.seqSteps[s.File] = memSeqStep{Seq: id, Position: i, Role: s.Role, Offered: s.Offered}
	}
	l.dropShort(others...)
}

// dropShort deletes those of the sequences with fewer than two step rows.
func (l *Library) dropShort(ids ...c.SequenceID) {
	for _, id := range ids {
		n := 0
		for _, st := range l.seqSteps {
			if st.Seq == id {
				n++
			}
		}
		if n < 2 {
			l.dropSequence(id)
		}
	}
}

// touch records when a sequence last changed, always later than before.
func (l *Library) touch(id c.SequenceID) {
	row := l.sequences[id]
	row.ChangedAt = max(row.ChangedAt+1, nanos(l.Clock()))
	l.sequences[id] = row
}

func (l *Library) SetSequenceSteps(_ context.Context, step c.StepID, id c.SequenceID, steps []c.SequenceStep) error {
	return l.seqWrite(step, func() error {
		row, ok := l.sequences[id]
		if !ok {
			return c.ErrNoRow
		}
		if err := c.CheckSequence(row.Name, steps); err != nil {
			return err
		}
		if !l.allKnown(steps) {
			return c.ErrNoRow
		}
		keep := map[c.FileID]bool{}
		for _, s := range steps {
			keep[s.File] = true
		}
		maps.DeleteFunc(l.seqSteps, func(f c.FileID, st memSeqStep) bool { return st.Seq == id && !keep[f] })
		l.placeSteps(id, steps)
		l.touch(id)
		return nil
	})
}

func (l *Library) RenameSequence(_ context.Context, step c.StepID, id c.SequenceID, name string) error {
	if name == "" {
		return c.ErrBadSequence
	}
	return l.seqWrite(step, func() error {
		row, ok := l.sequences[id]
		if !ok {
			return c.ErrNoRow
		}
		row.Name = name
		l.sequences[id] = row
		l.touch(id)
		return nil
	})
}

func (l *Library) ConfirmSequence(_ context.Context, step c.StepID, id c.SequenceID) error {
	return l.seqWrite(step, func() error {
		row, ok := l.sequences[id]
		if !ok {
			return c.ErrNoRow
		}
		row.State = c.SequenceConfirmed
		l.sequences[id] = row
		l.touch(id)
		for f, st := range l.seqSteps {
			if st.Seq == id && st.Offered {
				st.Offered = false
				l.seqSteps[f] = st
			}
		}
		return nil
	})
}

// stepFiles lists the files of a sequence's step rows. mu is held.
func (l *Library) stepFiles(id c.SequenceID) []c.FileID {
	out := []c.FileID{}
	for f, st := range l.seqSteps {
		if st.Seq == id {
			out = append(out, f)
		}
	}
	return out
}

// notTogether keeps every pair of a file of some with another of all.
func (l *Library) notTogether(some, all []c.FileID) {
	for _, a := range some {
		for _, b := range all {
			if a != b {
				l.seqNot[c.PairOf(a, b)] = true
			}
		}
	}
}

func (l *Library) RejectSequence(_ context.Context, step c.StepID, id c.SequenceID) error {
	return l.seqWrite(step, func() error {
		if _, ok := l.sequences[id]; !ok {
			return c.ErrNoRow
		}
		files := l.stepFiles(id)
		l.notTogether(files, files)
		delete(l.sequences, id)
		maps.DeleteFunc(l.seqSteps, func(_ c.FileID, st memSeqStep) bool { return st.Seq == id })
		return nil
	})
}

func (l *Library) AddSequenceNots(_ context.Context, step c.StepID, pairs []c.DuplicatePair) error {
	if !slices.ContainsFunc(pairs, func(p c.DuplicatePair) bool { return p.A != p.B }) {
		return nil
	}
	return l.seqWrite(step, func() error {
		for _, p := range pairs {
			if p.A != p.B && (l.files[p.A] == nil || l.files[p.B] == nil) {
				return c.ErrNoRow
			}
		}
		for _, p := range pairs {
			if p.A != p.B {
				l.seqNot[c.PairOf(p.A, p.B)] = true
			}
		}
		return nil
	})
}

func (l *Library) NotStep(_ context.Context, step c.StepID, id c.SequenceID, file c.FileID) error {
	return l.seqWrite(step, func() error {
		if _, ok := l.sequences[id]; !ok {
			return c.ErrNoRow
		}
		if st, ok := l.seqSteps[file]; !ok || st.Seq != id {
			return c.ErrNoRow
		}
		l.notTogether([]c.FileID{file}, l.stepFiles(id))
		delete(l.seqSteps, file)
		l.touch(id)
		l.dropShort(id)
		return nil
	})
}

func (l *Library) SaveFoundSequences(_ context.Context, drop []c.SequenceID, add []c.Sequence) error {
	return l.seqWrite(0, func() error {
		for _, id := range drop {
			row, ok := l.sequences[id]
			suggested := ok && row.State == c.SequenceSuggested
			if suggested {
				delete(l.sequences, id)
			}
			maps.DeleteFunc(l.seqSteps, func(_ c.FileID, st memSeqStep) bool { return st.Seq == id && (suggested || st.Offered) })
		}
		l.dropAllShort() // a sequence left with one step frees its file first
		for _, s := range add {
			l.saveFound(s)
		}
		l.dropAllShort()
		return nil
	})
}

// dropAllShort deletes every sequence with fewer than two steps, and every
// suggested one with fewer than two of files not deleted. mu is held.
func (l *Library) dropAllShort() {
	live := map[c.SequenceID]int{}
	for id, st := range l.seqSteps {
		if f := l.files[id]; f != nil && f.DeletedAt.IsZero() {
			live[st.Seq]++
		}
	}
	for id, row := range l.sequences {
		if row.State == c.SequenceSuggested && live[id] < 2 {
			l.dropSequence(id)
		}
	}
	l.dropShort(slices.Collect(maps.Keys(l.sequences))...)
}

// dropSequence deletes a sequence with its steps. mu is held.
func (l *Library) dropSequence(id c.SequenceID) {
	delete(l.sequences, id)
	maps.DeleteFunc(l.seqSteps, func(_ c.FileID, st memSeqStep) bool { return st.Seq == id })
}

// saveFound writes one sequence found, as sqlitelib's saveFound. mu is held.
func (l *Library) saveFound(s c.Sequence) {
	free := slices.DeleteFunc(slices.Clone(s.Steps), func(st c.SequenceStep) bool {
		f := l.files[st.File]
		_, taken := l.seqSteps[st.File]
		return f == nil || !f.DeletedAt.IsZero() || taken
	})
	if s.ID != 0 {
		if row, ok := l.sequences[s.ID]; ok && row.State == c.SequenceSuggested {
			row.FoundBy, row.FoundWith, row.Confidence, row.Maybe = s.FoundBy, c.FindersKey(s.FoundWith), s.Confidence, s.Maybe
			l.sequences[s.ID] = row
		}
		l.offerSteps(s.ID, free)
		return
	}
	if len(free) < 2 || s.Name == "" {
		return
	}
	now := nanos(l.Clock())
	l.nextSeq++
	l.sequences[l.nextSeq] = memSequence{
		UID: c.NewSequenceUID(), Name: s.Name, State: c.SequenceSuggested, FoundBy: s.FoundBy,
		FoundWith: c.FindersKey(s.FoundWith), Confidence: s.Confidence, Maybe: s.Maybe, CreatedAt: now, ChangedAt: now,
	}
	for i, st := range free {
		l.seqSteps[st.File] = memSeqStep{Seq: l.nextSeq, Position: i, Role: st.Role}
	}
}

// offerSteps adds the steps to a confirmed sequence, after its own.
func (l *Library) offerSteps(id c.SequenceID, steps []c.SequenceStep) {
	if l.sequences[id].State != c.SequenceConfirmed {
		return
	}
	last := -1
	for _, st := range l.seqSteps {
		if st.Seq == id {
			last = max(last, st.Position)
		}
	}
	for i, st := range steps {
		l.seqSteps[st.File] = memSeqStep{Seq: id, Position: last + 1 + i, Role: st.Role, Offered: true}
	}
}

// nanos is a time as sqlitelib stores it, Unix nanoseconds; the zero time is 0.
func nanos(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}

// fromNanos is nanos read back.
func fromNanos(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n)
}
