package folderimport

import (
	"context"
	"encoding/json"

	"reflib/internal/api"
	"reflib/internal/app/apierr"

	c "reflib/internal/contracts"
)

// An import's result is kept in library.db with the step of undo the
// import made, as long as that step is in the history (ADR 0052), so the
// history can show it again after the import screen moved on.

// Keep stores r with step, the import's step of undo; nothing when there
// is no step or no result. The files skipped as already there are tagged
// in that step first when Start was asked to (board 219, D2).
func (k *Importing) Keep(ctx context.Context, step c.StepID, r *api.FolderImportResult) {
	if step == 0 || r == nil {
		return
	}
	x := &k.imports
	x.mu.Lock()
	x.step = step
	x.mu.Unlock()
	kept := *r
	if k.sameTaggedInStep(ctx, step) {
		kept.TaggedSkipped = true
		x.set(true, func(f *api.FolderImport) {
			if f.Result != nil {
				f.Result.TaggedSkipped = true
			}
		})
	}
	k.putImportResult(ctx, step, kept)
}

// keepAgain stores the result shown now with the step of the import that
// made it, after "Add the tags to these too" changed it.
func (x *folderImports) keepAgain(ctx context.Context, k *Importing) {
	x.mu.Lock()
	step := x.step
	x.mu.Unlock()
	if r := x.state.Get().Result; step != 0 && r != nil {
		k.putImportResult(ctx, step, *r)
	}
}

// putImportResult stores r as JSON with step; a failure loses only the
// result kept, and is logged.
func (k *Importing) putImportResult(ctx context.Context, step c.StepID, r api.FolderImportResult) {
	data, err := json.Marshal(r)
	if err == nil {
		err = k.Lib.PutImportResult(context.WithoutCancel(ctx), step, string(data))
	}
	if err != nil {
		logger.Error("import result not kept", "step", step, "err", err)
		return
	}
	k.Undo.Send()
}

// Result reads the result kept with an import's step of undo
// (Step.HasResult); step_unknown when the step, or its result, is gone.
func (s *FolderImportService) Result(step int64) (api.FolderImportResult, error) {
	text, ok, err := s.f.Lib.ImportResult(context.Background(), c.StepID(step))
	if err != nil {
		return api.FolderImportResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	if !ok {
		return api.FolderImportResult{}, apierr.StepUnknown()
	}
	var r api.FolderImportResult
	if err := json.Unmarshal([]byte(text), &r); err != nil {
		return api.FolderImportResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	if r.NewTags == nil {
		r.NewTags = []string{}
	}
	return r, nil
}
