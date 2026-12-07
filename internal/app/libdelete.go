package app

import (
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Delete moves files to the recycle bin and hides their rows. A file that is
// no longer what the library listed (gone, changed, not a plain file) is
// skipped, not deleted.
func (s *LibraryService) Delete(fileIDs []int64) (api.DeleteResult, error) {
	ctx := s.core.Owner(c.ByDelete)
	none := api.DeleteResult{Recycled: []int64{}}
	if !s.core.DeleteAllowed(ctx) {
		return none, errDeleteOff()
	}
	files, err := s.core.Lib.Files(ctx, conv.Typed[c.FileID](fileIDs))
	if err != nil {
		return none, storeError(err, errFileUnknown())
	}
	ready := s.core.Unchanged(ctx, files)
	at := time.Now()
	moved, companions, err := s.core.RecycleAll(ctx, ready)
	s.core.DeleteStep(ctx, files, ready, moved, companionChanges(companions, at), at)
	res := api.DeleteResult{Recycled: conv.Plain(moved), Skipped: len(fileIDs) - len(ready)}
	if err != nil {
		return res, trashError(err)
	}
	return res, nil
}
