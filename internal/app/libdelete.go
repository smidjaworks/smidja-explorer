package app

import (
	"context"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Delete moves files to the recycle bin and hides their rows. A file that is
// no longer what the library listed (gone, changed, not a plain file) is
// skipped, not deleted. The parts of the group a deleted file leads and the
// travellers of them all, companions and source files, go with it, in the
// same step (ADR 0083); what is answered names only those the window
// lists, as the question before it counted them.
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
	parts, err := s.core.GoingWith(ctx, conv.Map(ready, func(d base.Doomed) c.FileID { return d.ID }))
	if err != nil {
		return none, storeError(err, errFileUnknown())
	}
	unlisted, err := s.core.Unlisted(ctx, parts)
	if err != nil {
		return none, storeError(err, errFileUnknown())
	}
	asked := len(fileIDs) + len(parts)
	files, ready = append(files, parts...), append(ready, s.core.Unchanged(ctx, parts)...)
	at := time.Now()
	moved, companions, err := s.core.RecycleAllBut(ctx, ready, s.heldBack(ctx, parts, ready))
	s.core.DeleteStep(ctx, files, ready, moved, companionChanges(companions, at), at)
	listed := slices.DeleteFunc(slices.Clone(moved), func(f c.FileID) bool { return unlisted[f] })
	res := api.DeleteResult{Recycled: conv.Plain(listed), Skipped: asked - len(ready)}
	if err != nil {
		return res, trashError(err)
	}
	return res, nil
}

// heldBack are the paths of the parts that are not going: changed on disk
// since they were listed, so skipped, and left beside their picture.
func (s *LibraryService) heldBack(ctx context.Context, parts []c.File, ready []base.Doomed) []string {
	going := conv.Set(conv.Map(ready, func(d base.Doomed) c.FileID { return d.ID }))
	var held []string
	for _, f := range parts {
		if path, err := s.core.Lib.Path(ctx, f.ID); err == nil && !going[f.ID] {
			held = append(held, path)
		}
	}
	return held
}
