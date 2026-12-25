package undo

import (
	"context"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// UndoService is api.UndoAPI (ADR 0046 §3, board 42): one line of steps,
// walked back by Undo and forward by Redo, never out of order. A step of
// library rows is turned by the store; a step of files on disk by the app.
type UndoService struct {
	core *Undoing
	mu   sync.Mutex // one undo or redo at a time
}

var _ api.UndoAPI = (*UndoService)(nil)

func NewUndoService(core *Undoing) *UndoService { return &UndoService{core: core} }

func (s *UndoService) History(limit int) (api.UndoHistory, error) {
	ctx := context.Background()
	rev := s.core.Undo.Last()
	steps, err := s.core.Lib.Steps(ctx, c.UndoKeep)
	if err != nil {
		return api.UndoHistory{}, apierr.Store(err, apierr.NotBuilt())
	}
	out := api.UndoHistory{Rev: rev, Steps: conv.Map(steps[:min(max(limit, 0), len(steps))], func(st c.Step) api.Step { return s.core.StepOut(ctx, st) })}
	if st, ok := toUndo(steps); ok {
		out.Undo = s.core.StepOut(ctx, st)
	}
	if st, ok := toRedo(steps); ok {
		out.Redo = s.core.StepOut(ctx, st)
	}
	return out, nil
}

func (s *UndoService) Undo() (api.UndoResult, error) { return s.walk(true) }

func (s *UndoService) Redo() (api.UndoResult, error) { return s.walk(false) }

// UndoTo undoes the steps from the newest down to and with the one asked
// for, one at a time; it stops at the first that is not undone.
func (s *UndoService) UndoTo(step int64) ([]api.UndoResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx := s.core.Owner(c.ByUndo)
	steps, err := s.core.Lib.Steps(ctx, c.UndoKeep)
	if err != nil {
		return nil, apierr.Store(err, apierr.NotBuilt())
	}
	at := slices.IndexFunc(steps, func(st c.Step) bool { return st.ID == c.StepID(step) })
	switch {
	case at < 0:
		return nil, apierr.StepUnknown()
	case steps[at].State != c.StepDone:
		return []api.UndoResult{{Step: s.core.StepOut(ctx, steps[at]), State: string(steps[at].State), Reason: api.UndoNotInOrder, Left: []api.UndoLeft{}}}, nil
	}
	out := []api.UndoResult{}
	for _, st := range steps[:at+1] {
		if !st.Undoable() {
			continue
		}
		if stopped, err := s.core.stillDone(ctx, st, out); err != nil || stopped {
			return out, err
		}
		r, err := s.core.turn(ctx, st, true)
		if err != nil {
			return out, err
		}
		out = append(out, r)
		if r.Reason != "" {
			break
		}
	}
	return out, nil
}

// walk undoes the newest step that can be, or does the oldest undone again.
func (s *UndoService) walk(back bool) (api.UndoResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx := s.core.Owner(c.ByUndo)
	st, ok, err := s.core.nextStep(ctx, back)
	if err != nil {
		return api.UndoResult{}, err
	}
	if !ok {
		return api.UndoResult{Reason: api.UndoNothing, Left: []api.UndoLeft{}}, nil
	}
	return s.core.turn(ctx, st, back)
}

// nextStep is the step Undo (back) or Redo takes. One of files is picked
// again once the transfers of the steps turned before it ended: one that
// moved nothing puts its step back (ADR 0046 §3), which is then the next.
func (k *Undoing) nextStep(ctx context.Context, back bool) (c.Step, bool, error) {
	pick := toRedo
	if back {
		pick = toUndo
	}
	for waited := false; ; waited = true {
		steps, err := k.Lib.Steps(ctx, c.UndoKeep)
		if err != nil {
			return c.Step{}, false, apierr.Store(err, apierr.NotBuilt())
		}
		st, ok := pick(steps)
		if !ok || !st.Paths || waited || k.Transfers == nil {
			return st, ok, nil
		}
		if err := k.Transfers.AwaitUndoing(ctx); err != nil {
			return c.Step{}, false, err
		}
	}
}

// stillDone waits, before the files of next are turned, for the transfer
// that undoes the step before it, the last of out. true when that one moved
// nothing, so its step is done as it was and the older ones stay: out says
// so.
func (k *Undoing) stillDone(ctx context.Context, next c.Step, out []api.UndoResult) (bool, error) {
	if len(out) == 0 || out[len(out)-1].Transfer == 0 || !next.Paths {
		return false, nil
	}
	if err := k.Transfers.AwaitUndoing(ctx); err != nil {
		return false, err
	}
	steps, err := k.Lib.Steps(ctx, c.UndoKeep)
	if err != nil {
		return false, apierr.Store(err, apierr.NotBuilt())
	}
	last := &out[len(out)-1]
	at := slices.IndexFunc(steps, func(st c.Step) bool { return int64(st.ID) == last.Step.ID })
	if at < 0 || steps[at].State != c.StepDone {
		return false, nil
	}
	last.Step, last.State, last.Reason = k.StepOut(ctx, steps[at]), string(c.StepDone), api.UndoFilesLeft
	return true, nil
}

// toUndo is the newest step Undo takes: steps that cannot be undone are
// passed over. Steps come newest first.
func toUndo(steps []c.Step) (c.Step, bool) {
	for _, st := range steps {
		if st.Undoable() {
			return st, true
		}
	}
	return c.Step{}, false
}

// toRedo is the oldest undone step: the undone ones are the newest, since
// a new step drops them.
func toRedo(steps []c.Step) (c.Step, bool) {
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].State == c.StepUndone {
			return steps[i], true
		}
	}
	return c.Step{}, false
}

// turn undoes a step (back) or does it again, and says what changed. A
// step of files waits for the transfer of the one turned before it.
func (k *Undoing) turn(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	var (
		r   api.UndoResult
		err error
	)
	if st.Paths && k.Transfers != nil {
		if err := k.Transfers.AwaitUndoing(ctx); err != nil {
			return api.UndoResult{}, err
		}
	}
	whole, ok := k.Turns.Steps[st.Action]
	switch {
	case ok && st.Paths:
		r, err = whole(ctx, st, back)
	case st.Paths:
		r, err = k.turnFiles(ctx, st, back)
	default:
		r, err = k.TurnRows(ctx, st, back)
	}
	if st.Paths && err == nil {
		k.MarkStep(ctx, st.ID) // the undo's lines in the file log meet the step they turned
	}
	k.Undo.Send()
	r.Left = k.leftOut(ctx, r.Left)
	return r, err
}

// TurnRows has the store write a step's rows back, or again, and tells
// the feature of its action, which a redo asks first.
func (k *Undoing) TurnRows(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	turn := k.Lib.RedoStep
	if back {
		turn = k.Lib.UndoStep
	} else if again, ok := k.Turns.Again[st.Action]; ok {
		if err := again(ctx, st); err != nil {
			return api.UndoResult{}, err
		}
	}
	res, err := turn(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	st.State = res.State
	if res.State == c.StepBlocked {
		st.Reason = res.Reason
	}
	out := api.UndoResult{Step: k.StepOut(ctx, st), State: string(res.State), Reason: res.Reason, Done: len(res.Files), Gone: res.Gone}
	if res.Reason == "" {
		k.rowsTurned(ctx, res)
	}
	if told, ok := k.Turns.Rows[st.Action]; ok && res.Reason == "" {
		told(ctx, st, back)
	}
	return out, nil
}

// rowsTurned tells the views of the lists in the base what an undo or a
// redo of rows wrote, then the features by the table of turns.
func (k *Undoing) rowsTurned(ctx context.Context, res c.UndoResult) {
	tables := map[string]bool{}
	for _, t := range res.Tables {
		tables[t] = true
	}
	if tables["collections"] || tables["collection_files"] {
		k.Colls.Send()
	}
	if tables["saved_views"] {
		k.Views.Send()
	}
	if tables["batches"] {
		k.SourcesChanged.Reset()
	}
	if tables["sequences"] || tables["sequence_steps"] || tables["sequence_not"] {
		k.SequencesChanged.Reset()
	}
	if tables["file_group_parts"] || tables["file_ungrouped"] {
		k.Scans.Changed(nil, true) // the tiles fold and unfold
	}
	for _, t := range k.Turns.Tables {
		if t.wrote(tables) {
			t.Turned(ctx, res, tables)
		}
	}
}

// stepOut is a step with every name it has.
func stepOut(st c.Step) api.Step {
	args := st.Args
	if args == nil {
		args = map[string]string{}
	}
	reason := st.Reason
	if st.NotUndoable != "" {
		reason = st.NotUndoable
	}
	return api.Step{
		ID: int64(st.ID), Action: st.Action, Args: args, Files: st.Files, State: string(st.State),
		Undoable: st.NotUndoable == "", Reason: reason, CreatedMs: base.Ms(st.Created), UndoneMs: base.Ms(st.Undone),
		HasResult: st.HasResult,
	}
}
