package app

import (
	"context"
	"log"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// UndoService is api.UndoAPI (ADR 0046 §3, board 42): one line of steps,
// walked back by Undo and forward by Redo, never out of order. A step of
// library rows is turned by the store; a step of files on disk by the app.
type UndoService struct {
	core *Core
	mu   sync.Mutex // one undo or redo at a time
}

var _ api.UndoAPI = (*UndoService)(nil)

func NewUndoService(core *Core) *UndoService { return &UndoService{core: core} }

func (s *UndoService) History(limit int) (api.UndoHistory, error) {
	ctx := context.Background()
	rev := s.core.Undo.Last()
	steps, err := s.core.Lib.Steps(ctx, c.UndoKeep)
	if err != nil {
		return api.UndoHistory{}, storeError(err, errNotBuilt())
	}
	out := api.UndoHistory{Rev: rev, Steps: listOut(steps[:min(max(limit, 0), len(steps))], stepOut)}
	if st, ok := toUndo(steps); ok {
		out.Undo = stepOut(st)
	}
	if st, ok := toRedo(steps); ok {
		out.Redo = stepOut(st)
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
		return nil, storeError(err, errNotBuilt())
	}
	at := slices.IndexFunc(steps, func(st c.Step) bool { return st.ID == c.StepID(step) })
	switch {
	case at < 0:
		return nil, errStepUnknown()
	case steps[at].State != c.StepDone:
		return []api.UndoResult{{Step: stepOut(steps[at]), State: string(steps[at].State), Reason: api.UndoNotInOrder, Left: []api.UndoLeft{}}}, nil
	}
	out := []api.UndoResult{}
	for _, st := range steps[:at+1] {
		if !st.Undoable() {
			continue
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
	steps, err := s.core.Lib.Steps(ctx, c.UndoKeep)
	if err != nil {
		return api.UndoResult{}, storeError(err, errNotBuilt())
	}
	pick := toRedo
	if back {
		pick = toUndo
	}
	st, ok := pick(steps)
	if !ok {
		return api.UndoResult{Reason: api.UndoNothing, Left: []api.UndoLeft{}}, nil
	}
	return s.core.turn(ctx, st, back)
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

// turn undoes a step (back) or does it again, and says what changed.
func (k *Core) turn(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	var (
		r   api.UndoResult
		err error
	)
	switch {
	case (st.Action == stepDupesRemove || st.Action == stepDupesKeepOnly) && st.Paths:
		r, err = k.turnRemoval(ctx, st, back)
	case st.Paths:
		r, err = k.turnFiles(ctx, st, back)
	default:
		r, err = k.turnRows(ctx, st, back)
	}
	if st.Paths && err == nil {
		k.MarkStep(ctx, st.ID) // the undo's lines in the file log meet the step they turned
	}
	k.Undo.Send()
	if r.Left == nil {
		r.Left = []api.UndoLeft{}
	}
	return r, err
}

// turnRows has the store write a step's rows back, or again.
func (k *Core) turnRows(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	turn := k.Lib.RedoStep
	if back {
		turn = k.Lib.UndoStep
	}
	res, err := turn(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, storeError(err, errStepUnknown())
	}
	st.State = res.State
	if res.State == c.StepBlocked {
		st.Reason = res.Reason
	}
	out := api.UndoResult{Step: stepOut(st), State: string(res.State), Reason: res.Reason, Done: len(res.Files), Gone: res.Gone}
	if res.Reason == "" {
		k.rowsTurned(ctx, res)
	}
	if res.Reason == "" && st.Action == stepRoleRule {
		k.roleRuleTurned(ctx, st)
	}
	if res.Reason == "" && !back && st.Action == stepSplit {
		logError("redo: Check again of a split", k.splitRedone(ctx, st))
	}
	return out, nil
}

// rowsTurned tells the views what an undo or a redo of rows changed, and
// has the files it touched merged again.
func (k *Core) rowsTurned(ctx context.Context, res c.UndoResult) {
	tables := map[string]bool{}
	for _, t := range res.Tables {
		tables[t] = true
	}
	if tables["tags"] || tables["aliases"] || tables["ignored_names"] || tables["tag_not_duplicates"] {
		k.TagsChanged.Reset()
		logError("undo: Check again of a split undone", k.dropStaleRechecks(ctx))
		logError("undo: the merge after a change of the vocabulary", k.Lib.MarkAllMergeDue(ctx))
		logError("undo: the merge", k.vocabularyChanged(ctx, nil, nil))
	} else if tables["file_tags"] {
		k.TagsChanged.Add(conv.Plain(res.Files)...)
		logError("undo: the merge", k.Lib.MarkMergeDue(ctx, res.Files, true))
		k.MergeDue()
	}
	k.listsTurned(tables)
	if tables["tags"] || tables["file_tags"] || tables["tag_faces"] {
		k.examplesTurned()
	}
	k.indexChanged()
}

// listsTurned tells the views of the lists an undo or a redo wrote:
// collections, saved views, batches, look-alike answers and sequences.
func (k *Core) listsTurned(tables map[string]bool) {
	if tables["collections"] || tables["collection_files"] {
		k.Colls.Send()
	}
	if tables["saved_views"] {
		k.Views.Send()
	}
	if tables["batches"] {
		k.SourcesChanged.Reset()
	}
	if tables["face_apart"] || tables["tag_faces"] {
		k.faceGroupsTurned()
	}
	if tables["lookalike_dismissed"] {
		k.lookalikeAnswersTurned()
	}
	if tables["sequences"] || tables["sequence_steps"] || tables["sequence_not"] {
		k.SequencesChanged.Reset()
	}
}

// examplesTurned has the tags an undo or a redo marked due fitted again
// soon, as the change itself does: the store marks a tag whose examples,
// answers for faces or switch Recognise by face were written back, and
// the loops are woken here (ADR 0065 §7). The scheduler looks again too:
// a switch back on has its examples looked at.
func (k *Core) examplesTurned() {
	k.faceLeft.forget()
	if k.Classifier != nil {
		k.Classifier.Kick()
	}
	if k.Describe != nil {
		k.Describe.Kick()
	}
}

// stepOut is a step as the history lists it.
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
		Undoable: st.NotUndoable == "", Reason: reason, CreatedMs: ms(st.Created), UndoneMs: ms(st.Undone),
		HasResult: st.HasResult,
	}
}

func errStepUnknown() error {
	return fail(api.APINotFound, api.ReasonStepUnknown, "This step is no longer in the history", nil)
}

// logError logs what went wrong after a change that went through.
func logError(what string, err error) {
	if err != nil {
		log.Printf("%s: %v", what, err)
	}
}
