package app

import (
	"cmp"
	"context"

	"reflib/internal/api"
)

// WorkService is api.WorkAPI.
type WorkService struct{ core *Core }

var _ api.WorkAPI = (*WorkService)(nil)

func NewWorkService(core *Core) *WorkService { return &WorkService{core: core} }

// Now is every lane with what it has in hand.
func (s *WorkService) Now() (api.WorkNow, error) { return s.core.Work.Now(), nil }

// Done is a page of Processed files.
func (s *WorkService) Done(_ context.Context, q api.WorkQuery, offset, limit int) (api.WorkPage, error) {
	return s.core.Work.Done(q, offset, limit), nil
}

// Watch has work.now sent while the Queue is shown.
func (s *WorkService) Watch(on bool) error {
	s.core.Work.Watch(on)
	return nil
}

// TryAgain puts the file's work back in its model's line.
func (s *WorkService) TryAgain(file int64, kind, model string) error {
	return s.Retry([]api.WorkAgain{{File: file, Kind: kind, Model: model}})
}

// Retry puts the work of every file picked back in its line (board 108);
// the first that cannot be is said, after the others went.
func (s *WorkService) Retry(files []api.WorkAgain) error {
	var first error
	for _, f := range files {
		if err := s.core.workAgain(context.Background(), f.File, f.Kind, f.Model); err != nil {
			jobsLog.Error("work: try a file again", "file", f.File, "err", err)
			first = cmp.Or(first, err)
		}
	}
	if first != nil {
		return storeError(first, errNotBuilt())
	}
	return nil
}
