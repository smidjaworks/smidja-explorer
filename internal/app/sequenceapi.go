package app

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// SequenceService is the sequences as the UI calls them (ADR 0061, board
// 117). Every change is one step of undo, and sends sequences.changed
// with the files whose step changed.
type SequenceService struct{ core *Core }

var _ api.SequenceAPI = (*SequenceService)(nil)

func NewSequenceService(core *Core) *SequenceService { return &SequenceService{core: core} }

// Of is the sequence a file is a step of, with its steps' rows; nil for none.
func (s *SequenceService) Of(file int64) (*api.Sequence, error) {
	ctx := context.Background()
	seq, ok, err := s.core.Lib.SequenceOf(ctx, c.FileID(file))
	if err != nil || !ok {
		return nil, storeError(err, errFileUnknown())
	}
	out, err := s.core.sequenceOut(ctx, seq)
	return &out, err
}

// Get is a sequence by its ID, with its steps' rows; nil when it went.
func (s *SequenceService) Get(id int64) (*api.Sequence, error) {
	ctx := context.Background()
	seq, err := s.core.Lib.Sequence(ctx, c.SequenceID(id))
	if errors.Is(err, c.ErrNoRow) {
		return nil, nil
	}
	if err != nil {
		return nil, sequenceError(err)
	}
	out, err := s.core.sequenceOut(ctx, seq)
	return &out, err
}

// In lists the sequences with a step in the folder, by ID; none for a
// folder not in the library.
func (s *SequenceService) In(dir string) ([]api.SequenceBrief, error) {
	ctx := context.Background()
	d, err := s.core.Lib.DirByPath(ctx, c.CleanDirPath(dir))
	if errors.Is(err, c.ErrNoRow) {
		return []api.SequenceBrief{}, nil
	}
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	seqs, err := s.core.Lib.SequencesIn(ctx, d.ID)
	if err != nil {
		return nil, sequenceError(err)
	}
	return conv.Map(seqs, func(q c.Sequence) api.SequenceBrief {
		return api.SequenceBrief{ID: int64(q.ID), Name: q.Name, State: string(q.State), Steps: len(q.Steps), First: int64(q.Steps[0].File)}
	}), nil
}

// Pickable lists the pictures of the folder of the sequence's first step
// that are not steps of it, by name.
func (s *SequenceService) Pickable(id int64) ([]api.FileRow, error) {
	ctx := context.Background()
	seq, err := s.core.Lib.Sequence(ctx, c.SequenceID(id))
	if err != nil {
		return nil, sequenceError(err)
	}
	first, err := s.core.Lib.Files(ctx, []c.FileID{seq.Steps[0].File})
	if err != nil || len(first) == 0 {
		return nil, storeError(err, errSequenceUnknown())
	}
	in, err := s.core.Lib.SequenceInputs(ctx, first[0].Dir)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	in = slices.DeleteFunc(in, func(p c.SequenceInput) bool {
		return slices.ContainsFunc(seq.Steps, func(st c.SequenceStep) bool { return st.File == p.ID })
	})
	rows, err := s.core.rows(ctx, conv.Map(in, func(p c.SequenceInput) c.FileID { return p.ID }))
	slices.SortFunc(rows, func(a, b api.FileRow) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return rows, err
}

// sequenceOut is a sequence as the UI gets it.
func (k *Core) sequenceOut(ctx context.Context, seq c.Sequence) (api.Sequence, error) {
	rows, err := k.rows(ctx, conv.Map(seq.Steps, func(st c.SequenceStep) c.FileID { return st.File }))
	if err != nil {
		return api.Sequence{}, err
	}
	byID := map[int64]api.FileRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	out := api.Sequence{
		ID: int64(seq.ID), UID: seq.UID, Name: seq.Name, State: string(seq.State),
		FoundBy: strings.Split(seq.FoundBy, ","), Steps: []api.SequenceStep{},
	}
	if seq.FoundBy == "" {
		out.FoundBy = []string{}
	}
	for _, st := range seq.Steps {
		if r, ok := byID[int64(st.File)]; ok {
			out.Steps = append(out.Steps, api.SequenceStep{Row: r, Role: string(st.Role), Offered: st.Offered})
		}
	}
	return out, nil
}

// Make makes a sequence of the files, in their order, named by the part
// of the names they share; the roles are those the names say.
func (s *SequenceService) Make(files []int64) (api.SequenceMade, error) {
	ctx := context.Background()
	ids := conv.Typed[c.FileID](files)
	rows, err := s.core.Lib.Files(ctx, ids)
	if err != nil {
		return api.SequenceMade{}, storeError(err, errFileUnknown())
	}
	marks, err := s.core.Lib.SequenceMarks(ctx, ids)
	if err != nil {
		return api.SequenceMade{}, storeError(err, errFileUnknown())
	}
	names := map[c.FileID]string{}
	for _, f := range rows {
		names[f.ID] = f.Name
	}
	steps := conv.Map(ids, func(id c.FileID) c.SequenceStep {
		tok, _ := sequences.StepOf(names[id])
		return c.SequenceStep{File: id, Role: tok.Role}
	})
	name := madeName(conv.Map(ids, func(id c.FileID) string { return names[id] }))
	info := stepOf("sequence.make", len(files), "name", name)
	if len(marks) > 0 {
		info = stepOf("sequence.make_moved", len(files), "name", name, "moved", strconv.Itoa(len(marks)))
	}
	plan := labelPlan{source: c.LabelMakeSequence, same: true, pairs: allPairs(ids), together: togetherIn(ids, marks)}
	made, err := asStep(ctx, s.core, info, func(step c.StepID) (c.SequenceID, error) {
		made, err := s.core.Lib.MakeSequence(ctx, step, c.Sequence{Name: name, State: c.SequenceConfirmed, FoundBy: c.FoundByOwner, Steps: steps})
		if err == nil {
			s.core.recordLabels(ctx, step, plan)
		}
		return made, err
	})
	if err != nil {
		return api.SequenceMade{}, sequenceError(err)
	}
	s.core.sequencesChanged(ids, marks)
	return api.SequenceMade{ID: int64(made), Name: name, Steps: len(steps), Moved: len(marks)}, nil
}

// madeName is the stem most of the names share once their step token is
// off, else the part they all begin with, else the first name without its
// extension.
func madeName(names []string) string {
	count, spelled := map[string]int{}, map[string]string{}
	best := ""
	for _, n := range names {
		if tok, ok := sequences.StepOf(n); ok {
			count[tok.Key]++
			if _, seen := spelled[tok.Key]; !seen {
				spelled[tok.Key] = tok.Stem
			}
			if best == "" || count[tok.Key] > count[best] {
				best = tok.Key
			}
		}
	}
	if best != "" && count[best] > 1 {
		return spelled[best]
	}
	bare := conv.Map(names, stemOf)
	if prefix := strings.Trim(commonPrefix(bare), " _.-("); prefix != "" {
		return prefix
	}
	if len(bare) == 0 {
		return ""
	}
	return bare[0]
}

// stemOf is a name without its extension.
func stemOf(name string) string {
	if i := strings.LastIndex(name, "."); i > 0 {
		return name[:i]
	}
	return name
}

// commonPrefix is the part every name begins with.
func commonPrefix(names []string) string {
	if len(names) == 0 {
		return ""
	}
	p := []rune(names[0])
	for _, n := range names[1:] {
		for !strings.HasPrefix(n, string(p)) {
			p = p[:len(p)-1]
		}
	}
	return string(p)
}

// Add puts the files at the end of the sequence; each is labelled a step
// with each step it had.
func (s *SequenceService) Add(id int64, files []int64) error {
	var plan labelPlan
	return s.edit(id, "sequence.add", len(files), func(steps []c.SequenceStep) ([]c.SequenceStep, error) {
		var added []c.FileID
		had := stepFiles(steps)
		for _, f := range conv.Typed[c.FileID](files) {
			if !slices.ContainsFunc(steps, func(st c.SequenceStep) bool { return st.File == f }) {
				steps = append(steps, c.SequenceStep{File: f})
				added = append(added, f)
			}
		}
		plan = labelPlan{source: c.LabelAdd, same: true, pairs: pairsWith(added, had)}
		return steps, nil
	}, &plan)
}

// Move puts a step at another position.
func (s *SequenceService) Move(id, file int64, to int) error {
	return s.edit(id, "sequence.move", 1, func(steps []c.SequenceStep) ([]c.SequenceStep, error) {
		at := stepAt(steps, file)
		if at < 0 {
			return nil, errSequenceUnknown()
		}
		st := steps[at]
		steps = slices.Delete(steps, at, at+1)
		to = min(max(to, 0), len(steps))
		return slices.Insert(steps, to, st), nil
	}, nil)
}

// SetRole gives a step a role.
func (s *SequenceService) SetRole(id, file int64, role string) error {
	return s.edit(id, "sequence.role", 1, func(steps []c.SequenceStep) ([]c.SequenceStep, error) {
		at := stepAt(steps, file)
		if at < 0 {
			return nil, errSequenceUnknown()
		}
		steps[at].Role = c.StepRole(role)
		return steps, nil
	}, nil, "role", role)
}

// stepAt is the place of a file among the steps; -1 for none.
func stepAt(steps []c.SequenceStep, file int64) int {
	return slices.IndexFunc(steps, func(st c.SequenceStep) bool { return int64(st.File) == file })
}

// edit changes a sequence's steps as one step of undo, with the labelled
// pairs of plan when it is given, as change leaves it.
func (s *SequenceService) edit(id int64, action string, files int, change func([]c.SequenceStep) ([]c.SequenceStep, error), plan *labelPlan, pairs ...string) error {
	ctx := context.Background()
	seq, err := s.core.Lib.Sequence(ctx, c.SequenceID(id))
	if err != nil {
		return sequenceError(err)
	}
	steps, err := change(slices.Clone(seq.Steps))
	if err != nil {
		return err
	}
	info := stepOf(action, files, append([]string{"name", seq.Name}, pairs...)...)
	_, err = asStep(ctx, s.core, info, func(step c.StepID) (struct{}, error) {
		err := s.core.Lib.SetSequenceSteps(ctx, step, seq.ID, steps)
		if err == nil && plan != nil {
			s.core.recordLabels(ctx, step, *plan)
		}
		return struct{}{}, err
	})
	if err != nil {
		return sequenceError(err)
	}
	s.core.sequencesChanged(slices.Concat(stepFiles(seq.Steps), stepFiles(steps)), nil)
	return nil
}

// Rename names a sequence.
func (s *SequenceService) Rename(id int64, name string) error {
	name = strings.TrimSpace(name)
	return s.answer(id, "sequence.rename", func(ctx context.Context, step c.StepID) error {
		return s.core.Lib.RenameSequence(ctx, step, c.SequenceID(id), name)
	}, nil, "newName", name)
}

// Confirm confirms a sequence and the steps offered to it: every two of
// them are labelled steps of one.
func (s *SequenceService) Confirm(id int64) error {
	return s.answer(id, "sequence.confirm", func(ctx context.Context, step c.StepID) error {
		return s.core.Lib.ConfirmSequence(ctx, step, c.SequenceID(id))
	}, func(seq c.Sequence) labelPlan {
		files := stepFiles(seq.Steps)
		return labelPlan{source: c.LabelConfirm, same: true, pairs: allPairs(files), together: conv.Set(allPairs(files))}
	})
}

// NotSequence answers "Not a sequence": no two of its steps are.
func (s *SequenceService) NotSequence(id int64) error {
	return s.answer(id, "sequence.not_sequence", func(ctx context.Context, step c.StepID) error {
		return s.core.Lib.RejectSequence(ctx, step, c.SequenceID(id))
	}, func(seq c.Sequence) labelPlan {
		return labelPlan{source: c.LabelNotSequence, pairs: allPairs(stepFiles(seq.Steps))}
	})
}

// NotStep answers "Not a step of this" for one step: it and each other
// step are not.
func (s *SequenceService) NotStep(id, file int64) error {
	return s.answer(id, "sequence.not_step", func(ctx context.Context, step c.StepID) error {
		return s.core.Lib.NotStep(ctx, step, c.SequenceID(id), c.FileID(file))
	}, func(seq c.Sequence) labelPlan {
		return labelPlan{source: c.LabelNotStep, pairs: pairsWith([]c.FileID{c.FileID(file)}, stepFiles(seq.Steps))}
	}, "file", strconv.FormatInt(file, 10))
}

// answer runs one change of a sequence as a step whose label names it,
// with the labelled pairs plan makes of the sequence as it was, if any,
// then says its files changed.
func (s *SequenceService) answer(id int64, action string, do func(ctx context.Context, step c.StepID) error, plan func(c.Sequence) labelPlan, pairs ...string) error {
	ctx := context.Background()
	seq, err := s.core.Lib.Sequence(ctx, c.SequenceID(id))
	if err != nil {
		return sequenceError(err)
	}
	info := stepOf(action, len(seq.Steps), append([]string{"name", seq.Name}, pairs...)...)
	_, err = asStep(ctx, s.core, info, func(step c.StepID) (struct{}, error) {
		err := do(ctx, step)
		if err == nil && plan != nil {
			s.core.recordLabels(ctx, step, plan(seq))
		}
		return struct{}{}, err
	})
	if err != nil {
		return sequenceError(err)
	}
	s.core.sequencesChanged(stepFiles(seq.Steps), nil)
	return nil
}

// stepFiles are the files of the steps.
func stepFiles(steps []c.SequenceStep) []c.FileID {
	return conv.Map(steps, func(st c.SequenceStep) c.FileID { return st.File })
}

// sequencesChanged sends sequences.changed for the files, and for the
// other steps of the sequences they were in (marks).
func (k *Core) sequencesChanged(files []c.FileID, marks map[c.FileID]c.SequenceMark) {
	if len(marks) > 0 {
		k.SequencesChanged.Reset() // the sequences they left changed too
		return
	}
	k.SequencesChanged.Add(conv.Plain(files)...)
}

// withSequences puts each row's step of a sequence on it.
func (k *Core) withSequences(ctx context.Context, rows []api.FileRow) error {
	marks, err := k.Lib.SequenceMarks(ctx, rowFiles(rows))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	for i := range rows {
		if m, ok := marks[c.FileID(rows[i].ID)]; ok {
			rows[i].Sequence = &api.SequenceMark{
				ID: int64(m.Sequence), Name: m.Name, Step: m.Step, Steps: m.Steps, Role: string(m.Role),
				State: string(m.State), Offered: m.Offered,
			}
		}
	}
	return nil
}

// sequenceError is a store's error of the sequences as the UI gets it.
func sequenceError(err error) error {
	if errors.Is(err, c.ErrBadSequence) {
		return fail(api.APIInvalid, api.ReasonSequenceBad, "A sequence is 2 to 50 pictures with a name", nil)
	}
	return storeError(err, errSequenceUnknown())
}

func errSequenceUnknown() error {
	return fail(api.APINotFound, api.ReasonSequenceUnknown, "This sequence is no longer there", nil)
}
