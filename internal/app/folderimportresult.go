package app

import (
	"context"
	"encoding/json"
	"log"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// An import's result is kept in library.db with the step of undo the
// import made, as long as that step is in the history (ADR 0052), so the
// history can show it again after the import screen moved on.

// keep stores r with step, the import's step of undo; nothing when there
// is no step or no result.
func (x *folderImports) keep(ctx context.Context, k *Core, step c.StepID, r *api.FolderImportResult) {
	if step == 0 || r == nil {
		return
	}
	x.mu.Lock()
	x.step = step
	x.mu.Unlock()
	k.putImportResult(ctx, step, *r)
}

// keepAgain stores the result shown now with the step of the import that
// made it, after "Add the tags to these too" changed it.
func (x *folderImports) keepAgain(ctx context.Context, k *Core) {
	x.mu.Lock()
	step, r := x.step, x.now.Result
	var copied api.FolderImportResult
	if r != nil {
		copied = *r
	}
	x.mu.Unlock()
	if step != 0 && r != nil {
		k.putImportResult(ctx, step, copied)
	}
}

// putImportResult stores r as JSON with step; a failure loses only the
// result kept, and is logged.
func (k *Core) putImportResult(ctx context.Context, step c.StepID, r api.FolderImportResult) {
	data, err := json.Marshal(r)
	if err == nil {
		err = k.Lib.PutImportResult(context.WithoutCancel(ctx), step, string(data))
	}
	if err != nil {
		log.Printf("import: the result of step %d was not kept: %v", step, err)
		return
	}
	k.undo.send()
}

// Result reads the result kept with an import's step of undo
// (StepDTO.HasResult); step_unknown when the step, or its result, is gone.
func (s *FolderImportService) Result(step int64) (api.FolderImportResult, error) {
	text, ok, err := s.core.Lib.ImportResult(context.Background(), c.StepID(step))
	if err != nil {
		return api.FolderImportResult{}, storeError(err, errStepUnknown())
	}
	if !ok {
		return api.FolderImportResult{}, errStepUnknown()
	}
	var r api.FolderImportResult
	if err := json.Unmarshal([]byte(text), &r); err != nil {
		return api.FolderImportResult{}, storeError(err, errStepUnknown())
	}
	if r.NewTags == nil {
		r.NewTags = []string{}
	}
	return r, nil
}
