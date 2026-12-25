// Package memlib is contracts.Library held in memory. It exists so the core
// (scanner, scheduler, merge, services) can be built and tested before the
// SQLite library is written, and stays afterwards as the fake for unit tests.
//
// It follows the rules written on the interfaces, so a test that passes
// against it should pass against the real store. Its full-text search
// finds what FTS5 finds (search.go); it does no similarity search: a Query
// that asks for it returns c.ErrNotSupported.
package memlib

import (
	"cmp"
	"context"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/library/changes"
)

type dir struct {
	c.Dir
	own bool // Library set on this folder itself; Dir.Library is worked out on read
}

type fileKey struct {
	dir  c.DirID
	name string
}

// Library implements contracts.Library. Create it with New.
type Library struct {
	// Clock is used for every timestamp. Tests replace it.
	Clock func() time.Time

	mu sync.Mutex

	dirs      map[c.DirID]*dir
	dirByPath map[string]c.DirID
	files     map[c.FileID]*c.File
	fileByKey map[fileKey]c.FileID
	nextDir   c.DirID
	nextFile  c.FileID

	// written are the metadata files the app wrote, by what they describe.
	written map[writtenKey]c.WrittenFile

	origins map[c.FileID]c.Origin
	sources map[c.SourceID]c.Source
	links   map[c.FileID][]c.SourceID
	given   givenSources
	batches map[c.BatchID]c.Batch
	inBatch map[c.FileID]c.BatchID
	nextSrc c.SourceID
	nextBat c.BatchID
	reads   map[c.FileID]c.FileSite // the last read of each file's sources; made on first use

	evidence []c.Evidence
	nextEv   c.EvidenceID

	tags    map[c.TagID]c.Tag
	aliases map[string]c.Alias
	// charSeries are the characters' series (ADR 0049 §4); nameKinds the
	// name census' stated kinds.
	charSeries map[seriesKey]bool
	tagLinks   map[c.TagID][]c.TagLink  // a tag's links, in the owner's order (board 111)
	tagFaces   map[faceKey]c.FaceAnswer // the owner's answers for faces (board 147)
	tagPics    map[c.TagID]c.TagPicture // the pictures the owner gave tags (ADR 0078)
	facesApart map[c.FaceApart]bool     // faces the owner said are not the same person (ADR 0070 §4)
	facesHid   map[c.FaceSpot]bool      // faces of groups of strangers the owner hid (ADR 0070 §4)
	faceMarks  map[markKey]markVal      // the owner's marks on faces: not a face, drawn (ADR 0065 §8)
	extensions map[string]c.Extension   // the registered extensions, by ID
	extResults map[resultKey]c.ExtensionResult
	nameKinds  []c.NameKind
	assigned   map[c.FileID]map[c.TagID]c.TagAssignment
	reviews    map[c.ReviewID]c.ReviewItem
	notDupes   map[c.TagPair]bool // pairs answered "Not the same"
	nextTag    c.TagID
	nextRev    c.ReviewID

	jobs    map[c.JobID]*c.Job
	nextJob c.JobID
	visible map[c.FileID]int // file -> position in the last SetVisible call

	sent []c.SentRecord

	settings map[string]string

	pins    []c.Pin // in the owner's order; Position is worked out on read
	nextPin c.PinID

	fresh   map[c.FileID]bool       // new to the scan, not yet matched (ADR 0043)
	choices map[c.FileID][]c.FileID // new file -> the missing files it could be

	answers map[c.DuplicatePair]c.DuplicateAnswer // what the owner said of duplicates (ADR 0043)

	due     map[c.FileID]dueMark // files due for the merge (ADR 0045); made on first use
	nextDue int64
	ignored map[string]c.IgnoredName // the owner's word on ignored names; made on first use
	search  searchIndex              // the full-text index (ADR 0045); its maps are made on first use

	collections map[c.CollectionID]memCollection // favourites and collections (ADR 0046)
	inColl      map[member]memberRow
	nextColl    c.CollectionID
	views       map[c.ViewID]memView // saved views (ADR 0046)
	nextView    c.ViewID
	steps       []*memStep // the undo log, oldest first (ADR 0046)
	nextStep    c.StepID
	taggings    map[string]map[c.TagID]bool // the copies of imports waiting for their tags (ADR 0052); made on first use
	palettes    map[c.FileID]c.Palette      // each file's palette (ADR 0057); made on first use

	phase4      // the models, their roles and the classifier's tables (ADR 0047); models.go
	seqTables   // the sequences (ADR 0061); sequences.go
	groupTables // the file groups (ADR 0083); filegroups.go

	changes changes.Teller // tells each write's areas (ADR 0051)
}

var _ c.Library = (*Library)(nil)

// OnChange sets the function told of each write's areas (ADR 0051).
func (l *Library) OnChange(fn func(c.Change)) { l.changes.OnChange(fn) }

// LastMarked is the Seq of the last write that marked any of the areas.
func (l *Library) LastMarked(areas c.Area) uint64 { return l.changes.LastMarked(areas) }

// SetClock replaces the clock used for every timestamp.
func (l *Library) SetClock(now func() time.Time) { l.Clock = now }

func New() *Library {
	l := &Library{
		Clock:      time.Now,
		dirs:       map[c.DirID]*dir{},
		dirByPath:  map[string]c.DirID{},
		files:      map[c.FileID]*c.File{},
		fileByKey:  map[fileKey]c.FileID{},
		given:      newGivenSources(),
		origins:    map[c.FileID]c.Origin{},
		sources:    map[c.SourceID]c.Source{},
		links:      map[c.FileID][]c.SourceID{},
		batches:    map[c.BatchID]c.Batch{},
		inBatch:    map[c.FileID]c.BatchID{},
		tags:       map[c.TagID]c.Tag{},
		aliases:    map[string]c.Alias{},
		charSeries: map[seriesKey]bool{},
		tagLinks:   map[c.TagID][]c.TagLink{},
		tagFaces:   map[faceKey]c.FaceAnswer{},
		tagPics:    map[c.TagID]c.TagPicture{},
		facesApart: map[c.FaceApart]bool{},
		facesHid:   map[c.FaceSpot]bool{},
		faceMarks:  map[markKey]markVal{},
		extensions: map[string]c.Extension{},
		extResults: map[resultKey]c.ExtensionResult{},
		assigned:   map[c.FileID]map[c.TagID]c.TagAssignment{},
		reviews:    map[c.ReviewID]c.ReviewItem{},
		notDupes:   map[c.TagPair]bool{},
		jobs:       map[c.JobID]*c.Job{},
		visible:    map[c.FileID]int{},
		settings:   map[string]string{},
		fresh:      map[c.FileID]bool{},
		choices:    map[c.FileID][]c.FileID{},
		answers:    map[c.DuplicatePair]c.DuplicateAnswer{},

		collections: map[c.CollectionID]memCollection{favourites.ID: favourites},
		inColl:      map[member]memberRow{},
		nextColl:    favourites.ID,
		views:       map[c.ViewID]memView{},
	}
	l.phase4 = newPhase4()
	l.seqTables = newSeqTables()
	l.groupTables = newGroupTables()
	l.seedMedia()
	l.seedNsfw()
	return l
}

// ---- folders ----

func (l *Library) ensureDir(path string) *dir {
	path = c.CleanDirPath(path)
	if id, ok := l.dirByPath[c.PathKey(path)]; ok {
		return l.dirs[id]
	}
	var parent c.DirID
	if up := filepath.Dir(path); up != path {
		parent = l.ensureDir(up).ID
	}
	name := filepath.Base(path)
	if parent == 0 {
		name = path // a drive root has no last element worth showing
	}
	l.nextDir++
	d := &dir{Dir: c.Dir{ID: l.nextDir, Parent: parent, Name: name, Path: path, VisitedAt: l.Clock()}} // a new folder is not pruned at once
	l.dirs[d.ID] = d
	l.dirByPath[c.PathKey(path)] = d.ID
	return d
}

// isLibrary reports whether the folder or any folder above it is marked,
// with no excluded folder first on the way up.
func (l *Library) isLibrary(id c.DirID) bool {
	for id != 0 {
		d := l.dirs[id]
		if d == nil {
			return false
		}
		if d.own {
			return true
		}
		if d.Excluded != "" {
			return false
		}
		id = d.Parent
	}
	return false
}

// heldBelow reports whether the folder, or a folder above it, is marked as
// a library folder or is one of the open folders (by path key). An
// excluded folder on the way does not matter.
func (l *Library) heldBelow(id c.DirID, open map[string]bool) bool {
	for id != 0 {
		d := l.dirs[id]
		if d == nil {
			return false
		}
		if d.own || open[c.PathKey(d.Path)] {
			return true
		}
		id = d.Parent
	}
	return false
}

func (l *Library) view(d *dir) c.Dir {
	out := d.Dir
	out.Library = l.isLibrary(d.ID)
	out.NsfwBy = l.nsfwBy(d.ID)
	return out
}

// EnsureDir keeps the visit of a folder it knows: listings call it for
// every folder they pass.
func (l *Library) EnsureDir(_ context.Context, path string) (c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.ensureDir(path)
	d.Missing = false
	return l.view(d), nil
}

// EnsureDirs is EnsureDir for many folders, under one lock.
func (l *Library) EnsureDirs(_ context.Context, paths []string) ([]c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Dir, 0, len(paths))
	for _, path := range paths {
		d := l.ensureDir(path)
		d.Missing = false
		out = append(out, l.view(d))
	}
	return out, nil
}

func (l *Library) VisitDir(_ context.Context, id c.DirID, below bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.dirs[id]; !ok {
		return c.ErrNoRow
	}
	for v := range l.dirSet(c.Query{Dirs: []c.DirID{id}, Recursive: below, ShowHidden: true}) {
		l.dirs[v].VisitedAt = l.Clock()
	}
	return nil
}

// HasChildren finds the folders with a shown subfolder.
func (l *Library) HasChildren(_ context.Context, ids []c.DirID, showHidden bool, nsfw c.NsfwChoice) (map[c.DirID]bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	wanted := map[c.DirID]bool{}
	for _, id := range ids {
		wanted[id] = true
	}
	out := map[c.DirID]bool{}
	for _, d := range l.dirs {
		if wanted[d.Parent] && !d.Missing && (showHidden || !d.Hidden) && choice(nsfw, l.nsfwBy(d.ID) != 0) {
			out[d.Parent] = true
		}
	}
	return out, nil
}

func (l *Library) MarkDirsMissing(ctx context.Context, ids []c.DirID) error {
	return l.MarkGone(ctx, ids, nil)
}

func (l *Library) MarkGone(_ context.Context, dirs []c.DirID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(dirs) == 0 && len(files) == 0 {
		return nil
	}
	at := l.Clock()
	gone := l.dirSet(c.Query{Dirs: dirs, Recursive: true, ShowHidden: true}) // nil without folders
	for id := range gone {
		if d := l.dirs[id]; d != nil {
			d.Missing = true
		}
	}
	for _, f := range l.files {
		if gone[f.Dir] {
			markGone(f, at)
		}
	}
	for _, id := range files {
		if f := l.files[id]; f != nil {
			markGone(f, at)
		}
	}
	l.keepNsfwOnGone()
	return nil
}

// markGone marks a file missing since at, unless it is missing already.
func markGone(f *c.File, at time.Time) {
	if !f.Missing {
		f.Missing, f.MissingAt = true, at
	}
}

func (l *Library) Dir(_ context.Context, id c.DirID) (c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	d, ok := l.dirs[id]
	if !ok {
		return c.Dir{}, c.ErrNoRow
	}
	return l.view(d), nil
}

func (l *Library) DirByPath(_ context.Context, path string) (c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	id, ok := l.dirByPath[c.PathKey(c.CleanDirPath(path))]
	if !ok {
		return c.Dir{}, c.ErrNoRow
	}
	return l.view(l.dirs[id]), nil
}

// FileCounts counts the files directly in each folder.
func (l *Library) FileCounts(_ context.Context, dirs []c.DirID, showHidden, fold bool, nsfw c.NsfwChoice) (map[c.DirID]int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	wanted := map[c.DirID]bool{}
	for _, d := range dirs {
		wanted[d] = true
	}
	out := map[c.DirID]int{}
	for _, f := range l.files {
		if wanted[f.Dir] && !f.Missing && f.DeletedAt.IsZero() && (showHidden || !f.Hidden) && l.takes(nsfw, f) && (!fold || !l.folded(f, showHidden)) {
			out[f.Dir]++
		}
	}
	return out, nil
}

// ChildDirs returns the subfolders sorted by name. Parent 0 lists the roots.
func (l *Library) ChildDirs(_ context.Context, parent c.DirID) ([]c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Dir{}
	for _, d := range l.dirs {
		if d.Parent == parent {
			out = append(out, l.view(d))
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.NameKey(out[i].Name) < c.NameKey(out[j].Name) })
	return out, nil
}

func (l *Library) FileNames(_ context.Context, dir c.DirID) ([]c.FileName, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileName{}
	for _, f := range l.files {
		if f.Dir == dir && !f.Missing && f.DeletedAt.IsZero() {
			out = append(out, c.FileName{ID: f.ID, Name: f.Name})
		}
	}
	slices.SortFunc(out, func(a, b c.FileName) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (l *Library) ScanState(_ context.Context, dir c.DirID) ([]c.ScanKnown, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.ScanKnown{}
	for _, f := range l.files {
		if f.Dir != dir || l.fileByKey[fileKey{dir, c.NameKey(f.Name)}] != f.ID {
			continue // another folder's, or set aside
		}
		out = append(out, c.ScanKnown{
			ID: f.ID, Name: f.Name, Size: f.Size, ModifiedAt: f.ModifiedAt, Missing: f.Missing, Deleted: !f.DeletedAt.IsZero(),
		})
	}
	slices.SortFunc(out, func(a, b c.ScanKnown) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (l *Library) SetLibrary(_ context.Context, id c.DirID, on bool) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return edit(l, l.dirs, id, func(d *dir) { d.own = on })
}

func (l *Library) SetExcluded(_ context.Context, id c.DirID, why string) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return edit(l, l.dirs, id, func(d *dir) { d.Excluded = why })
}

func (l *Library) SetDirHidden(_ context.Context, id c.DirID, hidden bool) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return edit(l, l.dirs, id, func(d *dir) { d.Hidden = hidden })
}

func (l *Library) SetDirsModified(_ context.Context, times map[c.DirID]time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for id, at := range times {
		if d := l.dirs[id]; d != nil {
			d.ModifiedAt = at
		}
	}
	return nil
}

func (l *Library) ExcludedDirs(context.Context) ([]c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Dir{}
	for _, d := range l.dirs {
		if d.Excluded != "" && !d.Missing {
			out = append(out, l.view(d))
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.PathKey(out[i].Path) < c.PathKey(out[j].Path) })
	return out, nil
}

func (l *Library) SetDirOrder(_ context.Context, id c.DirID, order []c.SortBy) error {
	clean := c.CleanOrder(order)
	if len(clean) == 0 {
		clean = nil
	}
	return edit(l, l.dirs, id, func(d *dir) { d.Order = clean })
}

func (l *Library) SetDirShows(_ context.Context, id c.DirID, shows string) error {
	return edit(l, l.dirs, id, func(d *dir) { d.Shows = c.CleanShows(shows) })
}

func (l *Library) LibraryDirs(context.Context) ([]c.Dir, error) {
	return l.dirsWhere(func(d *dir) bool { return d.own }), nil
}

// dirsWhere are the folders that pass, by path.
func (l *Library) dirsWhere(pass func(*dir) bool) []c.Dir {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Dir{}
	for _, d := range l.dirs {
		if pass(d) {
			out = append(out, l.view(d))
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.PathKey(out[i].Path) < c.PathKey(out[j].Path) })
	return out
}

// hasUserData reports whether a file carries something that cannot be made
// again: a tag the owner decided on, a note, a turn, a source, a tag's
// picture cut from it, their own description, or an answer about a face.
func (l *Library) hasUserData(f *c.File) bool {
	if f.Note != "" || f.Turn != 0 || len(l.links[f.ID]) > 0 || l.ownCaption(f.ID).Text != "" {
		return true
	}
	for _, a := range l.assigned[f.ID] {
		if a.State != c.TagSuggested {
			return true
		}
	}
	for _, p := range l.tagPics {
		if p.File == f.ID {
			return true
		}
	}
	return l.hasFaceAnswers(f.ID)
}

// hasFaceAnswers reports whether the owner answered for a face of a file.
func (l *Library) hasFaceAnswers(f c.FileID) bool {
	for k := range l.tagFaces {
		if k.file == f {
			return true
		}
	}
	for k := range l.facesApart {
		if k.A.File == f || k.B.File == f {
			return true
		}
	}
	for k := range l.facesHid {
		if k.File == f {
			return true
		}
	}
	for k := range l.faceMarks {
		if k.file == f {
			return true
		}
	}
	return false
}

// answeredDirs are the folders of what else the owner answered, as
// sqlitelib's answeredDirs finds them: sequences, groups by hand,
// duplicates, look-alikes, labelled batches, and the folders with a model
// rule. Call it with the lock held.
func (l *Library) answeredDirs() []c.DirID {
	out := []c.DirID{}
	for _, id := range slices.Concat(l.inOwnSequences(), l.inOwnGroups(), l.inOwnPairs()) {
		if f := l.files[id]; f != nil {
			out = append(out, f.Dir)
		}
	}
	for k := range l.roleRules {
		out = append(out, k.dir)
	}
	return out
}

// inOwnSequences are the files of the sequences the owner confirmed, less
// the steps only offered, and of the pairs they answered for.
func (l *Library) inOwnSequences() []c.FileID {
	out := []c.FileID{}
	for id, st := range l.seqSteps {
		if !st.Offered && l.sequences[st.Seq].State == c.SequenceConfirmed {
			out = append(out, id)
		}
	}
	for k := range l.seqLabels {
		out = append(out, k.a, k.b)
	}
	for p := range l.seqNot {
		out = append(out, p.A, p.B)
	}
	return out
}

// inOwnGroups are the files the owner grouped or took apart, and those of
// the batches they labelled.
func (l *Library) inOwnGroups() []c.FileID {
	out := []c.FileID{}
	for id, p := range l.parts {
		if p.FoundBy == c.GroupedByOwner {
			out = append(out, id, p.Lead)
		}
	}
	for k := range l.apart {
		out = append(out, k.File, k.Lead)
	}
	for id, b := range l.inBatch {
		if l.batches[b].Label != "" {
			out = append(out, id)
		}
	}
	return out
}

// inOwnPairs are the files the owner answered for as duplicates or as
// look-alikes.
func (l *Library) inOwnPairs() []c.FileID {
	out := []c.FileID{}
	for p := range l.answers {
		out = append(out, p.A, p.B)
	}
	for p := range l.lookalikes {
		out = append(out, p.File, p.Anchor)
	}
	return out
}

// PruneVisited deletes everything at once: in memory there is no
// transaction to keep short. It honours a context that ended before it.
func (l *Library) PruneVisited(ctx context.Context, before time.Time, open []string) (_ []c.FileID, err error) {
	var areas c.Area
	defer l.changes.ToldAs(&areas, &err)
	if err := ctx.Err(); err != nil {
		return []c.FileID{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	keep := l.kept(before, open)

	removed := []c.FileID{}
	for id, f := range l.files {
		if !keep[f.Dir] {
			removed = append(removed, id)
			l.dropFile(id)
			areas = c.AreaFiles
		}
	}
	for id, d := range l.dirs {
		if !keep[id] {
			if l.dirByPath[c.PathKey(d.Path)] == id {
				delete(l.dirByPath, c.PathKey(d.Path)) // a row set aside no longer holds its path
			}
			delete(l.dirs, id)
			l.dropRoleRules(id)
			delete(l.seqDirs, id)
		}
	}
	sort.Slice(removed, func(i, j int) bool { return removed[i] < removed[j] })
	return removed, nil
}

// kept are the folders PruneVisited leaves: a folder is kept if it, or
// anything below it, has a reason to stay. Call it with the lock held.
func (l *Library) kept(before time.Time, open []string) map[c.DirID]bool {
	keep := map[c.DirID]bool{}
	mark := func(id c.DirID) {
		for id != 0 && !keep[id] {
			keep[id] = true
			id = l.dirs[id].Parent
		}
	}
	held := map[string]bool{}
	for _, p := range open {
		held[c.PathKey(p)] = true
	}
	for _, d := range l.dirs {
		if l.heldBelow(d.ID, held) || !d.VisitedAt.Before(before) || d.Nsfw {
			mark(d.ID)
		}
	}
	for _, f := range l.files {
		if l.hasUserData(f) {
			mark(f.Dir)
		}
	}
	for _, d := range slices.Concat(l.pinned(), l.inCollection(), l.answeredDirs()) {
		mark(d)
	}
	return keep
}

// dropFile removes a file and everything stored for it.
func (l *Library) dropFile(id c.FileID) {
	f := l.files[id]
	if f == nil {
		return
	}
	if k := (fileKey{f.Dir, c.NameKey(f.Name)}); l.fileByKey[k] == id {
		delete(l.fileByKey, k) // a row set aside no longer holds its name
	}
	delete(l.files, id)
	delete(l.origins, id)
	delete(l.links, id)
	l.given.drop(id)
	delete(l.inBatch, id)
	delete(l.assigned, id)
	delete(l.visible, id)
	delete(l.fresh, id)
	delete(l.choices, id)
	delete(l.due, id)
	delete(l.palettes, id)
	maps.DeleteFunc(l.inColl, func(k member, _ memberRow) bool { return k.file == id })
	delete(l.reads, id)
	l.dropAnswers(id)
	maps.DeleteFunc(l.tagFaces, func(k faceKey, _ c.FaceAnswer) bool { return k.file == id })
	maps.DeleteFunc(l.facesApart, func(k c.FaceApart, _ bool) bool { return k.A.File == id || k.B.File == id })
	maps.DeleteFunc(l.facesHid, func(k c.FaceSpot, _ bool) bool { return k.File == id })
	maps.DeleteFunc(l.faceMarks, func(k markKey, _ markVal) bool { return k.file == id })
	maps.DeleteFunc(l.extResults, func(k resultKey, _ c.ExtensionResult) bool { return k.file == id })
	l.dropSeqFile(id)
	l.dropGroupFile(id)
	l.dropPhase4File(id)
	l.dropFileRows(id)
}

// dropFileRows drops the rows of a file kept by their own IDs: its
// evidence, review items, jobs and sent log, as SQLite's cascades do.
func (l *Library) dropFileRows(id c.FileID) {
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool { return e.File == id })
	l.sent = slices.DeleteFunc(l.sent, func(r c.SentRecord) bool { return r.File == id })
	maps.DeleteFunc(l.reviews, func(_ c.ReviewID, r c.ReviewItem) bool { return r.File == id })
	maps.DeleteFunc(l.jobs, func(_ c.JobID, j *c.Job) bool { return j.File == id })
	maps.DeleteFunc(l.written, func(k writtenKey, _ c.WrittenFile) bool { return k.file == id && k.kind != c.WrittenSequence })
}

// ---- files ----

func (l *Library) UpsertScan(_ context.Context, dirPath string, entries []c.ScanEntry) (err error) {
	var areas c.Area
	defer l.changes.ToldAs(&areas, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.ensureDir(dirPath)
	d.ListedAt = l.Clock()
	d.Denied, d.Missing = false, false
	var added []c.FileID
	for _, e := range entries {
		k := fileKey{d.ID, c.NameKey(e.Name)}
		if id, ok := l.fileByKey[k]; ok {
			f := l.files[id]
			if f.Size != e.Size || !f.ModifiedAt.Equal(e.ModifiedAt) {
				l.contentChanged(f)
			}
			if f.Missing || !f.DeletedAt.IsZero() || f.Hidden != e.Hidden {
				areas = c.AreaFiles // it counts again, or its hidden mark changed
			}
			f.ScanEntry = e
			f.Missing, f.MissingAt = false, time.Time{}
			f.DeletedAt = time.Time{}
			f.SeenAt = d.ListedAt
			continue
		}
		l.nextFile++
		l.files[l.nextFile] = &c.File{ID: l.nextFile, Dir: d.ID, ScanEntry: e, SeenAt: d.ListedAt}
		l.fileByKey[k] = l.nextFile
		l.fresh[l.nextFile] = true
		added = append(added, l.nextFile)
		areas = c.AreaFiles
	}
	l.keepNsfw(added)
	return nil
}

// contentChanged clears the probe of a file whose content changed and
// drops the evidence read from its bytes (c.ContentProducers) and its
// palette (ADR 0057), made again from the new thumbnail; its vectors are
// listed stale.
func (l *Library) contentChanged(f *c.File) {
	f.Probed, f.ProbeInfo = false, c.ProbeInfo{}
	delete(l.palettes, f.ID)
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool {
		return e.File == f.ID && slices.Contains(c.ContentProducers, e.Producer)
	})
	l.staleVectors[f.ID] = true
	l.markDue(false, f.ID)
}

func (l *Library) MarkMissing(ctx context.Context, ids []c.FileID) error {
	return l.MarkGone(ctx, nil, ids)
}

func (l *Library) RemoveMissing(_ context.Context, ids []c.FileID) (_ []c.FileID, err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	gone := []c.FileID{}
	for _, id := range ids {
		if f := l.files[id]; f != nil && f.Missing {
			l.dropFile(id)
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	return gone, nil
}

func (l *Library) MarkDeleted(_ context.Context, ids []c.FileID, when time.Time) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range ids {
		if f := l.files[id]; f != nil {
			f.DeletedAt = when
		}
	}
	return nil
}

func (l *Library) SetProbe(_ context.Context, id c.FileID, p c.ProbeInfo) error {
	return edit(l, l.files, id, func(f *c.File) { f.ProbeInfo, f.Probed = p, true })
}

func (l *Library) SetVideoProbe(_ context.Context, id c.FileID, p c.VideoProbe) error {
	return edit(l, l.files, id, func(f *c.File) {
		f.Width, f.Height, f.DurationMs, f.Format, f.Probed = p.Width, p.Height, p.DurationMs, p.Format, true
	})
}

func (l *Library) SetDuration(_ context.Context, id c.FileID, ms int64) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.files[id]
	if f == nil || !f.Probed {
		return c.ErrNoRow
	}
	f.DurationMs = ms
	return nil
}

func (l *Library) ProbedByExtension(_ context.Context, exts []string, after c.FileID, limit int) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	found := map[c.FileID]bool{}
	for id, f := range l.files {
		if f.Probed && f.DeletedAt.IsZero() && slices.Contains(exts, c.FileExt(f.Name)) {
			found[id] = true
		}
	}
	return conv.PageOf(found, after, max(limit, 0)), nil
}

func (l *Library) setNote(id c.FileID, note string) error {
	return edit(l, l.files, id, func(f *c.File) { f.Note = note })
}

func (l *Library) SetTurn(_ context.Context, id c.FileID, turn int) error {
	return edit(l, l.files, id, func(f *c.File) { f.Turn = c.TurnOf(turn) })
}

// Files returns the rows in the order of ids. An unknown ID is skipped.
func (l *Library) Files(_ context.Context, ids []c.FileID) ([]c.File, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.File, 0, len(ids))
	for _, id := range ids {
		if f := l.files[id]; f != nil {
			out = append(out, *f)
		}
	}
	return out, nil
}

func (l *Library) ExistingFiles(_ context.Context, ids []c.FileID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for _, id := range ids {
		if l.files[id] != nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (l *Library) Path(_ context.Context, id c.FileID) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.files[id]
	if f == nil {
		return "", c.ErrNoRow
	}
	return filepath.Join(l.dirs[f.Dir].Path, f.Name), nil
}
