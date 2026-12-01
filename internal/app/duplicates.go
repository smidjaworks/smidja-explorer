package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// Duplicates (ADR 0043). The groups are found from the hashes of the
// library's files (internal/dupes) and kept in memory: a call finds the
// pairs again only when the hashes changed, and groups again only the
// part an answer touched; what the owner answered is kept by pair in
// library.db. Removing a copy is a delete
// (ADR 0033): the switch, the checks of delete.go and the recycle bin.

var _ api.DuplicatesAPI = (*LibraryService)(nil)

// The size of a page of groups.
const (
	duplicatePage    = 20
	duplicatePageMax = 100
)

// DuplicateGroups lists a page of the groups not answered yet that the
// query keeps, in its order.
func (s *LibraryService) DuplicateGroups(q api.DuplicateQuery, offset, limit int) (api.DuplicatePage, error) {
	ctx := context.Background()
	groups, err := s.core.queryGroups(ctx, q)
	if err != nil {
		return api.DuplicatePage{}, storeError(err, errFileUnknown())
	}
	page := pageOf(groups, offset, limit)
	out := api.DuplicatePage{Groups: make([]api.DuplicateGroup, 0, len(page)), Total: len(groups)}
	where := s.core.newPlaces(ctx)
	for _, g := range page {
		dto, err := s.duplicateGroup(ctx, g, where)
		if err != nil {
			return api.DuplicatePage{}, storeError(err, errFileUnknown())
		}
		out.Groups = append(out.Groups, dto)
	}
	return out, nil
}

// DuplicateCount is how many groups there are.
func (s *LibraryService) DuplicateCount() (int, error) {
	groups, err := s.core.duplicateGroups(context.Background())
	if err != nil {
		return 0, storeError(err, errFileUnknown())
	}
	return len(groups), nil
}

// pageOf is the groups from offset, at most limit of them: 20 when limit
// is 0 or less, 100 at most.
func pageOf[T any](groups []T, offset, limit int) []T {
	if limit <= 0 {
		limit = duplicatePage
	}
	limit = min(limit, duplicatePageMax)
	offset = min(max(offset, 0), len(groups))
	return groups[offset:min(offset+limit, len(groups))]
}

// duplicateGroups finds the groups of the library's files, leaving out
// the pairs the owner answered.
func (k *Core) duplicateGroups(ctx context.Context) ([]dupes.Group, error) {
	hashes, err := k.Lib.DuplicateHashes(ctx)
	if err != nil {
		return nil, err
	}
	answered, err := k.Lib.DuplicateAnswers(ctx)
	if err != nil {
		return nil, err
	}
	k.dupes.mu.Lock()
	defer k.dupes.mu.Unlock()
	return k.dupes.find.Groups(hashes, func(p c.DuplicatePair) c.DuplicateAnswer { return answered[p] }), nil
}

// dupeFinder is the groups kept between calls, one call at a time.
type dupeFinder struct {
	mu   sync.Mutex
	find dupes.Finder
}

// duplicateGroup is a group with its rows, what each card shows and the
// copy suggested to keep.
func (s *LibraryService) duplicateGroup(ctx context.Context, g dupes.Group, where *places) (api.DuplicateGroup, error) {
	rows, err := s.Rows(plain(g.Files))
	if err != nil {
		return api.DuplicateGroup{}, err
	}
	files, err := s.core.Lib.Files(ctx, g.Files)
	if err != nil {
		return api.DuplicateGroup{}, err
	}
	tagged := map[c.FileID]bool{}
	for _, r := range rows {
		tagged[c.FileID(r.ID)] = len(r.Tags) > 0
	}
	choices := mapSlice(files, func(f c.File) dupes.Choice {
		return dupes.Choice{ID: f.ID, Size: f.Size, Created: f.CreatedAt, Owned: tagged[f.ID] || f.Note != ""}
	})
	keep, why := dupes.SuggestKeep(choices)
	copies := make([]api.DuplicateCopy, 0, len(files))
	for _, f := range files {
		cp, err := s.core.duplicateCopy(ctx, g, f, where)
		if err != nil {
			return api.DuplicateGroup{}, err
		}
		copies = append(copies, cp)
	}
	return api.DuplicateGroup{Exact: g.Exact, Files: rows, Copies: copies, Keep: int64(keep), KeepReason: string(why)}, nil
}

// duplicateCopy is what the card of one file of a group shows besides its
// row: its folder, its note, its site and its pairs.
func (k *Core) duplicateCopy(ctx context.Context, g dupes.Group, f c.File, where *places) (api.DuplicateCopy, error) {
	out := api.DuplicateCopy{
		ID: int64(f.ID), Place: placeOf(k.pathOf(ctx, where, f.Dir), where.roots), Note: f.Note, Pairs: pairsOf(g, f.ID),
		Kept: g.KeptCopy(f.ID),
	}
	read, ok, err := k.Lib.SiteOf(ctx, f.ID)
	if err != nil {
		return out, err
	}
	if ok {
		out.Site, out.SiteName = read.Site, siteName(read.Site)
	}
	return out, nil
}

// pairsOf are the files of the group a file is a pair of, the pair not
// answered.
func pairsOf(g dupes.Group, id c.FileID) []int64 {
	out := []int64{}
	for _, p := range g.Pairs {
		if !g.Open(p.A, p.B) {
			continue
		}
		switch id {
		case p.A:
			out = append(out, int64(p.B))
		case p.B:
			out = append(out, int64(p.A))
		}
	}
	return out
}

// KeepAllDuplicates remembers that the owner keeps every one of the files.
func (s *LibraryService) KeepAllDuplicates(fileIDs []int64) error {
	return s.answer(fileIDs, c.AnswerKeepAll)
}

// NotTheSamePicture remembers that two files only look alike.
func (s *LibraryService) NotTheSamePicture(a, b int64) error {
	return s.answer([]int64{a, b}, c.AnswerNotSame)
}

// answer records the owner's answer for every pair of the files.
func (s *LibraryService) answer(fileIDs []int64, answer c.DuplicateAnswer) error {
	distinct := map[int64]bool{}
	for _, id := range fileIDs {
		distinct[id] = true
	}
	if len(distinct) < 2 {
		return errTooFewFiles()
	}
	ctx := context.Background()
	return s.core.inStep(ctx, stepOf("duplicates."+string(answer), len(distinct)), func(step c.StepID) error {
		return storeError(s.core.Lib.AnswerDuplicates(ctx, step, ids[c.FileID](fileIDs), answer), errFileUnknown())
	})
}

// RemoveDuplicates keeps one file and sends each of the others to the
// recycle bin, one at a time, folding what was stored for each one that
// went into the file kept. Only a pair of the kept file in its group, as
// the group is found now, may go: the answers and the library folders are
// heeded as the list heeds them. The copies that went and their folds are
// one step of undo.
func (s *LibraryService) RemoveDuplicates(keep int64, remove []int64) (api.RemoveDuplicatesResult, error) {
	ctx := owner(c.ByDelete)
	if !s.core.deleteAllowed(ctx) {
		return api.RemoveDuplicatesResult{}, errDeleteOff()
	}
	kept, err := s.core.onDisk(ctx, c.FileID(keep))
	if err != nil {
		return api.RemoveDuplicatesResult{}, err
	}
	group, err := s.core.duplicateGroupOf(ctx, kept.ID)
	if err != nil {
		return api.RemoveDuplicatesResult{}, storeError(err, errFileUnknown())
	}
	files, err := s.core.Lib.Files(ctx, ids[c.FileID](remove))
	if err != nil {
		return api.RemoveDuplicatesResult{}, storeError(err, errFileUnknown())
	}
	step, err := s.core.Lib.NewStep(ctx, stepOf(stepDupesRemove, len(remove), "name", kept.Name))
	if err != nil {
		return api.RemoveDuplicatesResult{}, storeError(err, errNotBuilt())
	}
	byID := keyed(files, func(f c.File) c.FileID { return f.ID })
	rm := &removal{kept: kept, group: group, step: step, at: time.Now()}
	out := api.RemoveDuplicatesResult{Files: make([]api.DuplicateRemoval, 0, len(remove))}
	for _, id := range remove {
		out.Files = append(out.Files, s.core.removeCopy(ctx, rm, byID[c.FileID(id)], id))
	}
	s.core.removed(ctx, rm)
	return out, nil
}

// stepDupesRemove is the action of a step of copies moved to the recycle
// bin: their paths, and the rows their folds wrote.
const stepDupesRemove = "duplicates.remove"

// removal is one call of RemoveDuplicates: the file kept and its group,
// its step, and the copies that went.
type removal struct {
	kept    c.File
	group   dupes.Group
	step    c.StepID
	at      time.Time
	changes []c.PathChange
	folded  bool
}

// removed records the paths of the copies that went in the step, and
// says what changed.
func (k *Core) removed(ctx context.Context, rm *removal) {
	if len(rm.changes) > 0 {
		if err := k.Lib.AddPaths(context.WithoutCancel(ctx), rm.step, rm.changes); err != nil {
			log.Printf("undo: the step of %s was not kept: %v", stepDupesRemove, err)
		} else {
			k.markStep(ctx, rm.step)
		}
	}
	k.undo.send()
	if rm.folded {
		k.folded(ctx, rm.kept.ID)
	}
}

// duplicateGroupOf is the group a file is in now; an empty group when it
// is in none.
func (k *Core) duplicateGroupOf(ctx context.Context, id c.FileID) (dupes.Group, error) {
	groups, err := k.duplicateGroups(ctx)
	if err != nil {
		return dupes.Group{}, err
	}
	g, _ := dupes.GroupOf(groups, id)
	return g, nil
}

// deleteAllowed says whether the owner has switched deleting on; a setting
// that cannot be read is off.
func (k *Core) deleteAllowed(ctx context.Context) bool {
	on, err := readSetting[bool](ctx, k.Lib, keyAllowDelete)
	return err == nil && on
}

// onDisk is the row of a file that is on disk and not deleted.
func (k *Core) onDisk(ctx context.Context, id c.FileID) (c.File, error) {
	files, err := k.Lib.Files(ctx, []c.FileID{id})
	if err != nil {
		return c.File{}, storeError(err, errFileUnknown())
	}
	if len(files) == 0 || files[0].Missing || !files[0].DeletedAt.IsZero() {
		return c.File{}, errFileUnknown()
	}
	return files[0], nil
}

// removeCopy sends one copy to the recycle bin and, once it is there,
// folds its row into the kept one's, in the removal's step. f is the zero
// File when the ID asked for has no row. The switch is read again for
// each copy.
func (k *Core) removeCopy(ctx context.Context, rm *removal, f c.File, asked int64) api.DuplicateRemoval {
	out := api.DuplicateRemoval{ID: asked}
	switch {
	case f.ID == 0:
		out.Reason = api.ReasonFileUnknown
	case f.ID == rm.kept.ID || !rm.group.Paired(rm.kept.ID, f.ID):
		out.Reason = api.ReasonNotDuplicate
	case !k.deleteAllowed(ctx):
		out.Reason = api.ReasonDeleteOff
	}
	if out.Reason != "" {
		return out
	}
	ready := k.unchanged(ctx, []c.File{f})
	if len(ready) == 0 {
		out.Reason = api.ReasonChangedOnDisk
		return out
	}
	moved, err := k.recycle(ctx, ready)
	if len(moved) == 0 {
		log.Printf("duplicates: the recycle bin refused %s: %v", ready[0].path, err)
		out.Reason = reasonOf(trashError(err))
		return out
	}
	out.Recycled = true
	rm.changes = append(rm.changes, c.PathChange{
		Kind: c.PathFile, ID: int64(f.ID), Before: ready[0].path, Size: f.Size, Modified: f.ModifiedAt, At: rm.at,
	})
	if err := k.Lib.MergeDuplicate(ctx, rm.step, f.ID, rm.kept.ID); err != nil {
		log.Printf("duplicates: moving what %d had onto %d: %v", f.ID, rm.kept.ID, err)
		out.Reason = api.ReasonFoldFailed
		return out
	}
	rm.folded = true
	return out
}

// reasonOf is the Reason code of an error made here; delete_failed for
// any other.
func reasonOf(err error) string {
	var e *api.APIError
	if errors.As(err, &e) && e.Reason != "" {
		return e.Reason
	}
	return api.ReasonDeleteFailed
}

func errTooFewFiles() error {
	return fail(api.APIInvalid, api.ReasonTooFewFiles, "An answer needs two different files", nil)
}

// folded tells what changed once copies were folded into the file kept:
// its tags and its sources. The sources job reads it again at once, so its
// site is current before the next pass.
func (k *Core) folded(ctx context.Context, kept c.FileID) {
	k.TagsChanged.Add(int64(kept))
	k.SourcesChanged.Reset()
	if k.Sources != nil {
		k.Sources.Reread(ctx, []c.FileID{kept})
	}
}
