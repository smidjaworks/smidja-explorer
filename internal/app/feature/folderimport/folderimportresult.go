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

// Keep stores r with step, the step of undo of the import of; nothing when
// there is no step or no result. The files skipped as already there are
// tagged in that step first when Start was asked to (board 219, D2).
func (k *Importing) Keep(ctx context.Context, of any, step c.StepID, r *api.FolderImportResult) {
	run, ok := of.(*folderRun)
	if !ok || step == 0 || r == nil {
		return
	}
	x := &k.imports
	shown := x.shows(run)
	if shown {
		x.mu.Lock()
		x.step = step
		x.mu.Unlock()
	}
	kept := *r
	if k.sameTaggedInStep(ctx, run, step) {
		kept.TaggedSkipped = true
		if shown {
			x.set(true, func(f *api.FolderImport) {
				if f.Result != nil {
					f.Result.TaggedSkipped = true
				}
			})
		}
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
	return s.f.shownResult(context.Background(), r), nil
}

// shownResult is a result without the folders hidden now (ADR 0079).
func (k *Importing) shownResult(ctx context.Context, r api.FolderImportResult) api.FolderImportResult {
	hidden := k.HiddenPaths(ctx, r.DestPath, r.From, r.Library)
	if hidden[r.DestPath] {
		r.Dest, r.DestPath = 0, ""
	}
	if hidden[r.From] {
		r.From = ""
	}
	if hidden[r.Library] {
		r.Library = ""
	}
	return r
}

// shownImport is the import that runs or ran last as the window reads it:
// one from or into a folder hidden now says how far it is, with no plan and
// no name.
func (k *Importing) shownImport(f api.FolderImport) api.FolderImport {
	ctx := context.Background()
	hidden := k.HiddenPaths(ctx, f.From, f.Library)
	if f.Result != nil {
		r := k.shownResult(ctx, *f.Result)
		f.Result = &r
	}
	if len(hidden) > 0 {
		f.From, f.FromName, f.IntoName, f.Library, f.Plan = "", "", "", "", nil
	}
	return f
}
