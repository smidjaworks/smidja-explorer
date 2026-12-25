package duplicates

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// Duplicates (ADR 0043). The groups are found from the hashes of the
// library's files (internal/dupes) and kept in memory: a call finds the
// pairs again only when the hashes changed, and groups again only the
// part an answer touched; what the owner answered is kept by pair in
// library.db. Removing a copy is a delete
// (ADR 0033): the switch, the checks of delete.go and the recycle bin.

// Duplicates is the duplicate groups of the library's files, kept between
// calls, and the owner's answers and removals of their copies. Its
// exported methods are LibraryService's calls of them.
type Duplicates struct {
	*base.Base
	finder dupeFinder
	// shown are the groups of the files shown alone, while files marked
	// NSFW are hidden.
	shown dupeFinder
	// Reread has the sources of the files read again at once (the
	// origins'); nil reads none.
	Reread func(ctx context.Context, files []c.FileID)
}

// NewDuplicates is the duplicates over the base; the assembly hands it
// the rest.
func NewDuplicates(b *base.Base) *Duplicates { return &Duplicates{Base: b} }

// The size of a page of groups.
const (
	duplicatePage    = 20
	duplicatePageMax = 100
)

// DuplicateGroups lists a page of the groups not answered yet that the
// query keeps, in its order.
func (k *Duplicates) DuplicateGroups(ctx context.Context, q api.DuplicateQuery, offset, limit int) (api.DuplicatePage, error) {
	groups, err := k.queryGroups(ctx, q)
	if err != nil {
		return api.DuplicatePage{}, apierr.Store(err, apierr.FileUnknown())
	}
	page := conv.Window(groups, offset, conv.Limit(limit, duplicatePage, duplicatePageMax))
	read, err := k.readPage(ctx, page)
	if err != nil {
		return api.DuplicatePage{}, apierr.Store(err, apierr.FileUnknown())
	}
	out := api.DuplicatePage{Groups: make([]api.DuplicateGroup, 0, len(page)), Total: len(groups)}
	for _, g := range page {
		out.Groups = append(out.Groups, k.duplicateGroup(ctx, g, read))
	}
	return out, nil
}

// DuplicateCount is how many groups there are.
func (k *Duplicates) DuplicateCount() (int, error) {
	groups, err := k.ShownGroups(context.Background())
	if err != nil {
		return 0, apierr.Store(err, apierr.FileUnknown())
	}
	return len(groups), nil
}

// Groups finds the groups of the library's files, leaving out the pairs
// the owner answered.
func (k *Duplicates) Groups(ctx context.Context) ([]dupes.Group, error) {
	return k.groupsWithout(ctx, &k.finder, nil)
}

// ShownGroups are the groups as the window shows them: while files marked
// NSFW are hidden, found among the others alone, so no group holds one and
// none is linked through one (ADR 0079).
func (k *Duplicates) ShownGroups(ctx context.Context) ([]dupes.Group, error) {
	hidden, err := k.WithHidden(ctx, nil)
	if err != nil {
		return nil, err
	}
	if len(hidden) == 0 {
		return k.Groups(ctx)
	}
	return k.groupsWithout(ctx, &k.shown, hidden)
}

// groupsWithout finds the groups of the files not left out.
func (k *Duplicates) groupsWithout(ctx context.Context, finder *dupeFinder, out map[c.FileID]bool) ([]dupes.Group, error) {
	hashes, err := k.Lib.DuplicateHashes(ctx)
	if err != nil {
		return nil, err
	}
	if len(out) > 0 {
		hashes = slices.DeleteFunc(hashes, func(h c.FileHash) bool { return out[h.ID] })
	}
	answered, err := k.Lib.DuplicateAnswers(ctx)
	if err != nil {
		return nil, err
	}
	finder.mu.Lock()
	defer finder.mu.Unlock()
	return finder.find.Groups(hashes, answered), nil
}

// dupeFinder is the groups kept between calls, one call at a time.
type dupeFinder struct {
	mu   sync.Mutex
	find dupes.Finder
}

// pageRead is what the cards of a page of groups show, read for the whole
// page at once rather than group by group and copy by copy: the rows, the
// files and their sites, by file.
type pageRead struct {
	rows  map[c.FileID]api.FileRow
	files map[c.FileID]c.File
	sites map[c.FileID]c.FileSite
	where *base.Places
}

// readPage reads the files of every group of the page.
func (k *Duplicates) readPage(ctx context.Context, page []dupes.Group) (*pageRead, error) {
	var all []c.FileID
	for _, g := range page {
		all = append(all, g.Files...)
	}
	rows, err := k.Rows(ctx, all)
	if err != nil {
		return nil, err
	}
	files, err := k.Lib.Files(ctx, all)
	if err != nil {
		return nil, err
	}
	sites, err := k.Lib.SitesOf(ctx, all)
	if err != nil {
		return nil, err
	}
	return &pageRead{
		rows:  conv.Keyed(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) }),
		files: conv.Keyed(files, func(f c.File) c.FileID { return f.ID }),
		sites: sites,
		where: k.NewPlaces(ctx),
	}, nil
}

// duplicateGroup is a group with its rows, what each card shows and the
// copy suggested to keep, in the order of the group's files.
func (k *Duplicates) duplicateGroup(ctx context.Context, g dupes.Group, read *pageRead) api.DuplicateGroup {
	rows := make([]api.FileRow, 0, len(g.Files))
	files := make([]c.File, 0, len(g.Files))
	for _, id := range g.Files {
		if r, ok := read.rows[id]; ok {
			rows = append(rows, r)
		}
		if f, ok := read.files[id]; ok {
			files = append(files, f)
		}
	}
	choices := conv.Map(files, func(f c.File) dupes.Choice {
		tagged := len(read.rows[f.ID].Tags) > 0
		return dupes.Choice{ID: f.ID, Size: f.Size, Created: f.CreatedAt, Owned: tagged || f.Note != ""}
	})

	keep, why := dupes.SuggestKeep(choices)
	copies := conv.Map(files, func(f c.File) api.DuplicateCopy { return k.duplicateCopy(ctx, g, f, read) })
	return api.DuplicateGroup{Exact: g.Exact, Files: rows, Copies: copies, Keep: int64(keep), KeepReason: string(why)}
}

// duplicateCopy is what the card of one file of a group shows besides its
// row: its folder, its note, its site and its pairs.
func (k *Duplicates) duplicateCopy(ctx context.Context, g dupes.Group, f c.File, read *pageRead) api.DuplicateCopy {
	out := api.DuplicateCopy{
		ID: int64(f.ID), Place: base.PlaceOf(k.PathOf(ctx, read.where, f.Dir), read.where.Roots), Note: f.Note,
		Pairs: conv.Plain(g.OpenWith(f.ID)), Kept: g.KeptCopy(f.ID),
	}
	if len(out.Pairs) == len(g.Files)-1 {
		out.Pairs, out.AllPairs = []int64{}, true
	}
	if site, ok := read.sites[f.ID]; ok {
		out.Site, out.SiteName = site.Site, base.SiteName(site.Site)
	}
	return out
}

// KeepAllDuplicates remembers that the owner keeps every one of the files.
func (k *Duplicates) KeepAllDuplicates(fileIDs []int64) error {
	return k.answer(fileIDs, c.AnswerKeepAll)
}

// answer records the owner's answer for every pair of the files.
func (k *Duplicates) answer(fileIDs []int64, answer c.DuplicateAnswer) error {
	distinct := map[int64]bool{}
	for _, id := range fileIDs {
		distinct[id] = true
	}
	if len(distinct) < 2 {
		return errTooFewFiles()
	}
	ctx := context.Background()
	return k.InStep(ctx, base.StepOf("duplicates."+string(answer), len(distinct)), func(step c.StepID) error {
		return apierr.Store(k.Lib.AnswerDuplicates(ctx, step, conv.Typed[c.FileID](fileIDs), answer), apierr.FileUnknown())
	})
}

// RemoveDuplicates keeps one file and sends each of the others to the
// recycle bin, one at a time, folding what was stored for each one that
// went into the file kept. Only a pair of the kept file in its group, as
// the group is found now, may go: the answers and the library folders are
// heeded as the list heeds them. The copies that went and their folds are
// one step of undo.
func (k *Duplicates) RemoveDuplicates(keep int64, remove []int64) (api.RemoveDuplicatesResult, error) {
	ctx := k.Owner(c.ByDelete)
	if !k.DeleteAllowed(ctx) {
		return api.RemoveDuplicatesResult{}, base.ErrDeleteOff()
	}
	kept, err := k.keepable(ctx, c.FileID(keep))
	if err != nil {
		return api.RemoveDuplicatesResult{}, err
	}
	group, err := k.duplicateGroupOf(ctx, kept.ID)
	if err != nil {
		return api.RemoveDuplicatesResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	step, err := k.Lib.NewStep(ctx, base.StepOf(StepRemove, len(remove), append(base.FilesArg(kept.ID), "name", kept.Name)...))
	if err != nil {
		return api.RemoveDuplicatesResult{}, apierr.Store(err, apierr.NotBuilt())
	}
	return k.removeAll(ctx, &removal{kept: kept, group: group, step: step, at: time.Now()}, remove)
}

// StepRemove is the action of a step of copies moved to the recycle bin:
// their paths, and the rows their folds wrote.
const StepRemove = "duplicates.remove"

// removal is one call of RemoveDuplicates, or one group of the bulk one:
// the file kept and its group, its step, and what became of the copies.
type removal struct {
	kept    c.File
	group   dupes.Group
	step    c.StepID
	at      time.Time
	life    context.Context // done once the app closes: no more copies go
	changes []c.PathChange  // paths of copies that went, not in the step yet
	inStep  bool            // the step has the paths of a copy
	folded  bool
}

// whileOpen runs a removal as work the app's end waits for: life is done
// once the app closes, and the removal ends between two copies.
func (k *Duplicates) whileOpen(remove func(life context.Context)) {
	if k.Life.Do(remove) {
		return
	}
	closed, cancel := context.WithCancel(context.Background())
	cancel()
	remove(closed)
}

// keepPaths records the paths of the copies that went in the step: at once
// after each copy, so a removal cut short can be undone. Paths not stored
// are tried again with the next.
func (k *Duplicates) keepPaths(ctx context.Context, rm *removal) {
	if len(rm.changes) == 0 {
		return
	}
	if err := k.Lib.AddPaths(context.WithoutCancel(ctx), rm.step, rm.changes); err != nil {
		logger.Error("the paths of a removal not kept for undo", "step", rm.step, "err", err)
		return
	}
	rm.changes, rm.inStep = nil, true
}

// removed says what changed once the copies went.
func (k *Duplicates) removed(ctx context.Context, rm *removal) {
	k.keepPaths(ctx, rm)
	if rm.inStep {
		k.MarkStep(ctx, rm.step)
	}
	k.Undo.Send()
	if rm.folded {
		k.folded(ctx, rm.kept.ID)
	}
}

// duplicateGroupOf is the group a file is in now; an empty group when it
// is in none.
func (k *Duplicates) duplicateGroupOf(ctx context.Context, id c.FileID) (dupes.Group, error) {
	groups, err := k.ShownGroups(ctx)
	if err != nil {
		return dupes.Group{}, err
	}
	g, _ := dupes.GroupOf(groups, id)
	return g, nil
}

// onDisk is the row of a file that is on disk and not deleted.
func (k *Duplicates) onDisk(ctx context.Context, id c.FileID) (c.File, error) {
	files, err := k.Lib.Files(ctx, []c.FileID{id})
	if err != nil {
		return c.File{}, apierr.Store(err, apierr.FileUnknown())
	}
	if len(files) == 0 || files[0].Missing || !files[0].DeletedAt.IsZero() {
		return c.File{}, apierr.FileUnknown()
	}
	return files[0], nil
}

// keepable is the row of a file to keep while its copies go: on disk now,
// as the library holds it. Its row alone may be behind the disk.
func (k *Duplicates) keepable(ctx context.Context, id c.FileID) (c.File, error) {
	f, err := k.onDisk(ctx, id)
	if err != nil {
		return c.File{}, err
	}
	if !k.stillThere(ctx, f) {
		return c.File{}, errKeptChanged()
	}
	return f, nil
}

// stillThere says whether a file is on disk with the size and the changed
// time of its row, so the bytes its hashes were read from.
func (k *Duplicates) stillThere(ctx context.Context, f c.File) bool {
	return len(k.Unchanged(ctx, []c.File{f})) == 1
}

// removeCopy sends one copy to the recycle bin and, once it is there,
// folds its row into the kept one's, in the removal's step. f is the zero
// File when the ID asked for has no row. The switch is read again for
// each copy.
func (k *Duplicates) removeCopy(ctx context.Context, rm *removal, f c.File, asked int64) api.DuplicateRemoval {
	out := api.DuplicateRemoval{ID: asked, Reason: k.removable(ctx, rm, f)}
	if out.Reason != "" {
		return out
	}
	out.Reason, out.Recycled = k.recycleCopy(ctx, rm, f)
	if !out.Recycled {
		return out
	}
	if err := k.Lib.MergeDuplicate(ctx, rm.step, f.ID, rm.kept.ID); err != nil {
		logger.Error("move a duplicate's records onto the kept file", "id", f.ID, "kept", rm.kept.ID, "err", err)
		out.Reason = api.ReasonFoldFailed
		return out
	}
	rm.folded = true
	return out
}

// removable is why a copy may not go, "" when it may: unknown, not a copy
// of the one kept, deleting turned off, the app closing, or the one kept
// not on disk as it was, which would leave no good copy.
func (k *Duplicates) removable(ctx context.Context, rm *removal, f c.File) string {
	switch {
	case f.ID == 0:
		return api.ReasonFileUnknown
	case f.ID == rm.kept.ID || !rm.group.Paired(rm.kept.ID, f.ID):
		return api.ReasonNotDuplicate
	case !k.DeleteAllowed(ctx):
		return api.ReasonDeleteOff
	case rm.life.Err() != nil:
		return api.ReasonDeleteFailed
	case !k.stillThere(ctx, rm.kept):
		return api.ReasonKeptChanged
	}
	return ""
}

// recycleCopy sends a copy unchanged since it was listed to the recycle
// bin and keeps the change for undo; recycled is false, with why, when it
// did not go. A source file of it that changed since it was listed stays
// (RecycleAll), with a line in the log.
func (k *Duplicates) recycleCopy(ctx context.Context, rm *removal, f c.File) (reason string, recycled bool) {
	ready := k.Unchanged(ctx, []c.File{f})
	if len(ready) == 0 {
		return api.ReasonChangedOnDisk, false
	}
	gone, err := k.RecycleAll(ctx, ready)
	if len(gone.Moved) == 0 {
		logger.Error("recycle bin refused a duplicate", "path", ready[0].Path, "err", err)
		return reasonOf(base.TrashError(err)), false
	}
	rm.changes = append(rm.changes, c.PathChange{
		Kind: c.PathFile, ID: int64(f.ID), Before: ready[0].Path, Size: f.Size, Modified: f.ModifiedAt, At: rm.at, Kept: rm.kept.ID,
	})
	rm.changes = append(rm.changes, base.CompanionChanges(gone.Travellers, rm.at)...)
	k.keepPaths(ctx, rm)
	return "", true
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
	return apierr.New(api.APIInvalid, api.ReasonTooFewFiles, "An answer needs two different files", nil)
}

func errKeptChanged() error {
	return apierr.New(api.APIInvalid, api.ReasonKeptChanged, "The copy to keep is not on disk, or changed since it was listed", nil)
}

// folded tells what changed once copies were folded into the file kept:
// its tags, its sources and the sequence it may have taken over. The sources job reads it again at once, so its
// site is current before the next pass.
func (k *Duplicates) folded(ctx context.Context, kept c.FileID) {
	k.TagsChanged.Add(int64(kept))
	k.SourcesChanged.Reset()
	k.SequencesChanged.Reset()
	if k.Reread != nil {
		k.Reread(ctx, []c.FileID{kept})
	}
}

// groupFilesChunk is how many files of the duplicates groups one read takes.
const groupFilesChunk = 5000

// filesOfGroups reads the files of every duplicates group, a chunk of
// groups at a time rather than one read a group.
func (k *Duplicates) filesOfGroups(ctx context.Context, groups []dupes.Group) (map[c.FileID]c.File, error) {
	out := map[c.FileID]c.File{}
	var ids []c.FileID
	flush := func() error {
		files, err := k.Lib.Files(ctx, ids)
		for _, f := range files {
			out[f.ID] = f
		}
		ids = ids[:0]
		return err
	}
	for _, g := range groups {
		ids = append(ids, g.Files...)
		if len(ids) >= groupFilesChunk {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	return out, flush()
}

// Copies names the copies of each duplicates group but the one suggested
// to keep: a duplicates group counts as one file in a look-alike group
// (handed to the look-alikes as DuplicateCopies). Whether a copy has tags
// is not asked here, only its note, size and age.
func (k *Duplicates) Copies(ctx context.Context) (func(c.FileID) bool, error) {
	groups, err := k.Groups(ctx)
	if err != nil {
		return nil, err
	}
	byID, err := k.filesOfGroups(ctx, groups)
	if err != nil {
		return nil, err
	}
	copies := map[c.FileID]bool{}
	for _, g := range groups {
		choices := make([]dupes.Choice, 0, len(g.Files))
		for _, id := range g.Files {
			if f, ok := byID[id]; ok {
				choices = append(choices, dupes.Choice{ID: f.ID, Size: f.Size, Created: f.CreatedAt, Owned: f.Note != ""})
			}
		}
		keep, _ := dupes.SuggestKeep(choices)
		for _, f := range g.Files {
			copies[f] = f != keep
		}
	}
	return func(f c.FileID) bool { return copies[f] }, nil
}
