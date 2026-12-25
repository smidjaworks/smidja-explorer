package folderimport

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/tags/tagkey"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// The copy of an import from a folder (board 54, panels 7 to 12): the
// tags settled and made first, then one copy through the transfer engine,
// each file tagged as it lands, by hand (ADR 0034), so a stopped import
// leaves its copies tagged.

// folderRun is the copy of a plan, and the tags each file gets. Its
// transfer carries it (transfer.Request.Of), so a copy tried again later,
// after other imports too, tags its files as this one does.
type folderRun struct {
	plan    *importPlan
	forAll  []c.TagID
	byName  map[nameKey]c.TagID // 0: Not a tag
	made    []string            // the names of the tags it made
	label   string              // its batches' label (Q9)
	planned int                 // the files it copies
	tagSame bool                // the files skipped as already there get its tags too (board 219)

	mu      sync.Mutex
	dir     string            // the folder whose files wait to be tagged
	waiting []c.ImportTagging // its copies, with their tags; also kept in library.db
	ids     []c.FileID
	put     map[c.TagID]bool // the tags put on the copies
}

// Start settles the tags and starts the copy (rules 7 to 11); with
// tagSame the files skipped as already there are tagged too (board 219).
func (s *FolderImportService) Start(plan int64, importSame, tagSame bool, answers []api.FolderNameAnswer, batchLabel string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.f
	x := &k.imports
	x.mu.Lock()
	p := x.plan
	x.mu.Unlock()
	ready := x.state.Get().Phase == api.FolderImportReady
	if p == nil || p.ID != plan || !ready {
		return 0, errPlanGone()
	}
	ctx := k.Run.Acting(context.Background(), c.ByImport, api.JobTransfer)
	run, err := k.settleFolderTags(ctx, p, answers)
	if err != nil {
		return 0, err
	}
	run.label, run.tagSame = batchLabel, tagSame && !importSame
	req := k.importRequest(ctx, p, importSame)
	run.planned, req.Of = len(req.Sources), run
	x.mu.Lock()
	x.run, x.step = run, 0
	x.mu.Unlock()
	if len(req.Sources) == 0 {
		return 0, x.nothingToCopy(ctx, k, run)
	}
	// Copying before the copy starts: a tiny copy may end before Start
	// returns, and finished records a result only while copying.
	x.set(true, func(f *api.FolderImport) { f.Phase = api.FolderImportCopying })
	id := k.Transfers.Start(req)
	x.set(true, func(f *api.FolderImport) { f.Transfer = id })
	return id, nil
}

// importRequest is the copy: each file to its place below Dest, the
// folders it needs made first.
func (k *Importing) importRequest(ctx context.Context, p *importPlan, withSame bool) transfer.Request {
	a, _ := c.ActorOf(ctx)
	r := transfer.Request{
		Op: transfer.Copy, Dest: p.Dest, Kind: transfer.KindImport, Actor: c.Actor{By: a.By},
		Dirs: k.foldersToMake(ctx, p, withSame), Args: map[string]string{"from": p.FromName},
	}
	for _, i := range p.copies(withSame) {
		f := p.files[i]
		r.Sources = append(r.Sources, f.path)
		r.To = append(r.To, filepath.Join(p.Dest, f.rel))
	}
	return r
}

// settleFolderTags reads the answers and makes the tags the import needs.
func (k *Importing) settleFolderTags(ctx context.Context, p *importPlan, answers []api.FolderNameAnswer) (*folderRun, error) {
	run := &folderRun{plan: p, byName: map[nameKey]c.TagID{}, put: map[c.TagID]bool{}}
	byKey := map[nameKey]api.FolderNameAnswer{}
	for _, a := range answers {
		byKey[nameKey{a.Level, tagkey.Fold(a.Name)}] = a
	}
	for _, t := range p.Tags {
		id, err := k.tagFor(ctx, run, c.TagType(t.Kind), t.Name, c.TagID(t.Tag))
		if err != nil {
			return nil, err
		}
		run.forAll = append(run.forAll, id)
	}
	for _, n := range p.Names {
		key := nameKey{n.Level, tagkey.Fold(n.Name)}
		id, err := k.nameTag(ctx, run, n, byKey[key])
		if err != nil {
			return nil, err
		}
		run.byName[key] = id
	}
	return run, nil
}

// nameTag is the tag a subfolder's name gives: the owner's answer, or what
// the plan said it becomes; 0 for Not a tag.
func (k *Importing) nameTag(ctx context.Context, run *folderRun, n api.FolderName, a api.FolderNameAnswer) (c.TagID, error) {
	switch a.Answer {
	case api.AnswerNone:
		return 0, nil
	case api.AnswerUse:
		return c.TagID(a.Tag), nil
	case api.AnswerNew:
		return k.tagFor(ctx, run, c.TagType(n.Kind), n.Name, 0)
	case api.AnswerText:
		return k.typedTag(ctx, run, a.Text)
	}
	switch n.Becomes {
	case api.BecomesNone:
		return 0, nil
	case api.BecomesTag, api.BecomesAlias:
		return c.TagID(n.Tag), nil
	case api.BecomesNew:
		return k.tagFor(ctx, run, c.TagType(n.Kind), n.Name, 0)
	}
	return 0, apierr.New(api.APIInvalid, api.ReasonImportUnanswered, "A subfolder's name waits for an answer", map[string]string{api.ValueName: n.Name})
}

// typedTag is the tag typed as an answer, read as the tag field reads it.
func (k *Importing) typedTag(ctx context.Context, run *folderRun, text string) (c.TagID, error) {
	l, err := k.Lookup(ctx)
	if err != nil {
		return 0, err
	}
	t, ok, err := l.planned(text)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, apierr.TagNameEmpty()
	}
	return k.tagFor(ctx, run, c.TagType(t.Kind), t.Name, c.TagID(t.Tag))
}

// tagFor is the tag id, or a new tag of the kind and name: by the identity
// rules of ADR 0049, never an other name. A tag made meanwhile is found.
func (k *Importing) tagFor(ctx context.Context, run *folderRun, kind c.TagType, name string, id c.TagID) (c.TagID, error) {
	if id != 0 {
		return id, nil
	}
	t, err := k.NewTag(string(kind), name)
	if err != nil {
		if found := k.madeMeanwhile(ctx, err, kind, name); found != 0 {
			return found, nil
		}
		return 0, err
	}
	made, err := k.Lib.PutTag(ctx, 0, t)
	if err != nil {
		return 0, apierr.Store(err, apierr.TagUnknown())
	}
	run.made = append(run.made, t.Name)
	return made, k.VocabularyChanged(nil, made, tagkey.Alias(t.Name))
}

// madeMeanwhile is the tag of the kind and name when err says the name
// is taken: one made since the plan was read; 0 otherwise.
func (k *Importing) madeMeanwhile(ctx context.Context, err error, kind c.TagType, name string) c.TagID {
	var e *api.APIError
	if !errors.As(err, &e) || e.Reason != api.ReasonTagNameTaken {
		return 0
	}
	l, lerr := k.Lookup(ctx)
	if lerr != nil {
		return 0
	}
	found, _ := l.Match(kind, name)
	return found
}

// tagsOf are the tags a file gets: those for every file and those of the
// names of the folders it is in.
func (run *folderRun) tagsOf(rel string) []c.TagID {
	out := append([]c.TagID(nil), run.forAll...)
	for i, name := range levelsOf(rel) {
		if id := run.byName[nameKey{i + 1, tagkey.Fold(name)}]; id != 0 {
			out = append(out, id)
		}
	}
	return out
}

// Arrived is told of each file the import copied: the files of a folder
// are tagged once the copy moves on from it, and at the end. Each copy is
// kept in library.db with its tags until then, so a stop of the app
// before leaves it to tag at the next start (tagLeftCopies). of is the
// import's run, as its transfer carries it.
func (k *Importing) Arrived(ctx context.Context, of any, d transfer.Done) {
	run, ok := of.(*folderRun)
	if !ok {
		return
	}
	run.mu.Lock()
	defer run.mu.Unlock()
	dir := filepath.Dir(d.To)
	if run.dir != "" && c.PathKey(run.dir) != c.PathKey(dir) {
		k.tagLanded(ctx, run)
	}
	rel, _ := filepath.Rel(run.plan.From, d.From)
	w := c.ImportTagging{Path: d.To, Tags: run.tagsOf(rel)}
	if err := k.Lib.PutImportTaggings(context.WithoutCancel(ctx), []c.ImportTagging{w}); err != nil {
		logger.Warn("folder waits for its tags in memory only", "folder", d.To, "err", err)
	}
	run.dir = dir
	run.waiting = append(run.waiting, w)
}

// tagLanded lists the folder whose files landed, so they have rows, and
// puts their tags on them; the lock is held.
func (k *Importing) tagLanded(ctx context.Context, run *folderRun) {
	dir, waiting := run.dir, run.waiting
	run.dir, run.waiting = "", nil
	if len(waiting) > 0 {
		run.ids = append(run.ids, k.tagCopies(ctx, dir, waiting, run.put)...)
	}
}

// tagCopies lists dir, so the copies that landed in it have rows, puts
// each its tags, and forgets them in library.db. A copy without a row
// after dir was listed is no longer there, and is forgotten too; when dir
// could not be listed, or a tag of it could not be put, it is kept for the
// next start. It returns the rows of the copies found.
func (k *Importing) tagCopies(ctx context.Context, dir string, copies []c.ImportTagging, put map[c.TagID]bool) []c.FileID {
	ctx = context.WithoutCancel(ctx)
	_, err := k.Scan.ScanDir(ctx, dir)
	listed := err == nil
	if !listed {
		logger.Error("listing a folder", "folder", dir, "err", err)
	}
	rows, err := k.EnsureRowsIn(ctx, dir)
	if err != nil {
		logger.Error("the rows of a folder", "folder", dir, "err", err)
		return nil
	}
	var ids []c.FileID
	var done []string
	byTag := map[c.TagID][]c.FileID{}
	for _, cp := range copies {
		id := rows[c.NameKey(filepath.Base(cp.Path))]
		if id != 0 || listed {
			done = append(done, cp.Path)
		}
		if id == 0 {
			continue
		}
		ids = append(ids, id)
		for _, tag := range cp.Tags {
			byTag[tag] = append(byTag[tag], id)
		}
	}
	if failed := k.putTags(ctx, 0, byTag, put); len(failed) > 0 {
		wait := k.stillWait(ctx, copies, failed)
		done = slices.DeleteFunc(done, func(path string) bool { return wait[path] })
	}
	if err := k.Lib.DropImportTaggings(ctx, done); err != nil {
		logger.Warn("tagged copies stay listed to tag", "folder", dir, "err", err)
	}
	return ids
}

// stillWait are the paths of the copies that miss a tag failed names. A tag
// deleted meanwhile is gone from what library.db keeps of a copy, and one
// merged is there as the tag it became, so a copy waits for the tags kept
// there and not put on it, and never for one that is gone. When they cannot
// be read, each copy with a failed tag waits.
func (k *Importing) stillWait(ctx context.Context, copies []c.ImportTagging, failed map[c.TagID]bool) map[string]bool {
	kept, err := k.Lib.ImportTaggings(ctx)
	if err != nil {
		logger.Warn("reading the copies left to tag", "err", err)
		kept = copies
	}
	tagsOf := make(map[string][]c.TagID, len(kept))
	for _, cp := range kept {
		tagsOf[cp.Path] = cp.Tags
	}
	wait := map[string]bool{}
	for _, cp := range copies {
		missing := func(t c.TagID) bool { return failed[t] || !slices.Contains(cp.Tags, t) }
		if slices.ContainsFunc(cp.Tags, func(t c.TagID) bool { return failed[t] }) && slices.ContainsFunc(tagsOf[cp.Path], missing) {
			wait[cp.Path] = true
		}
	}
	return wait
}

// TagLeftCopies tags, in the background, the copies an import made before
// the app stopped that were not tagged yet (ADR 0052 §3): as the import
// would have, folder by folder, with no step of undo.
func (k *Importing) TagLeftCopies() {
	k.Life.Go(k.TagLeft)
}

// TagLeft tags the copies an import left untagged now (TagLeftCopies).
func (k *Importing) TagLeft(ctx context.Context) {
	left, err := k.Lib.ImportTaggings(ctx)
	if err != nil {
		logger.Error("reading the copies left to tag", "err", err)
		return
	}
	byDir := map[string][]c.ImportTagging{}
	var dirs []string
	for _, cp := range left {
		dir := filepath.Dir(cp.Path)
		if _, ok := byDir[dir]; !ok {
			dirs = append(dirs, dir)
		}
		byDir[dir] = append(byDir[dir], cp)
	}
	for _, dir := range dirs {
		if ctx.Err() != nil {
			return
		}
		ids := k.tagCopies(ctx, dir, byDir[dir], map[c.TagID]bool{})
		logger.Info("copies a stopped import left tagged", "tagged", len(ids), "of", len(byDir[dir]), "folder", dir)
	}
}

// putTags confirms each tag on its files as part of step (0 for none), and
// returns the tags that could not be put.
func (k *Importing) putTags(ctx context.Context, step c.StepID, byTag map[c.TagID][]c.FileID, put map[c.TagID]bool) map[c.TagID]bool {
	failed := map[c.TagID]bool{}
	for tag, ids := range byTag {
		if err := k.Lib.SetState(ctx, step, ids, tag, c.TagConfirmed); err != nil {
			logger.Error("tagging files", "n", len(ids), "err", err)
			failed[tag] = true
			continue
		}
		put[tag] = true
		k.TagsChanged.Add(conv.Plain(ids)...)
	}
	return failed
}

// Finished is told the copy ended: the last files are tagged, the result
// shown, and the batches the copies make labelled once they are made (Q9).
// It returns the result, for keep; nil when of is no import's run.
func (k *Importing) Finished(ctx context.Context, of any, done []transfer.Done) *api.FolderImportResult {
	run, ok := of.(*folderRun)
	if !ok {
		return nil
	}
	run.mu.Lock()
	k.tagLanded(ctx, run)
	ids := append([]c.FileID(nil), run.ids...)
	r := run.result(done)
	run.mu.Unlock()
	k.destOf(ctx, run, &r)
	if k.LabelLater != nil && run.label != "" {
		k.LabelLater(ids, run.label)
	}
	if x := &k.imports; x.shows(run) {
		x.set(true, func(f *api.FolderImport) {
			if f.Phase == api.FolderImportCopying {
				f.Phase, f.Result = api.FolderImportDone, &r
			}
		})
	}
	return &r
}

// nothingToCopy shows the result of an import whose every file is already
// in the library folder, tagging them first as a step of their own when
// Start was asked to (board 219). The run stays, so "Add the tags to these
// too" can tag the files it skipped.
func (x *folderImports) nothingToCopy(ctx context.Context, k *Importing, run *folderRun) error {
	var err error
	if run.tagSame && len(run.plan.Same) > 0 {
		err = k.tagSameStep(k.Owner(c.ByImport), run, run.plan.Same)
	}
	run.mu.Lock()
	r := run.result(nil)
	run.mu.Unlock()
	r.TaggedSkipped = run.tagSame && err == nil
	k.destOf(ctx, run, &r)
	x.set(true, func(f *api.FolderImport) { f.Phase, f.Result = api.FolderImportDone, &r })
	return err
}

// destOf names in r the folder the import copies into, when it is listed.
func (k *Importing) destOf(ctx context.Context, run *folderRun, r *api.FolderImportResult) {
	if d, err := k.Lib.DirByPath(ctx, run.plan.Dest); err == nil {
		r.Dest = int64(d.ID)
	}
}

// result is what the copy did; the lock is held.
func (run *folderRun) result(done []transfer.Done) api.FolderImportResult {
	r := api.FolderImportResult{
		DestPath: run.plan.Dest, From: run.plan.From, Library: run.plan.Library,
		NewTags: append([]string{}, run.made...),
		Skipped: len(run.plan.files) - run.planned,
	}
	for _, d := range done {
		if !d.Dir {
			r.Copied++
		}
	}
	forAll := conv.Set(run.forAll)
	for tag := range run.put {
		r.Tags++
		if forAll[tag] {
			r.ForAll++
		} else {
			r.FromNames++
		}
	}
	return r
}
