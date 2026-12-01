package app

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/search"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The look of an import from a folder (board 54, panels 3 to 6): From read
// through Files, each file's size and MD5; the library folder's MD5s
// waited for; the files it has already found by size and MD5; the names
// of the subfolders read against the tags.

// maxTreeRows caps the folders the preview lists.
const maxTreeRows = 200

// importPlan is a plan with what Start needs.
type importPlan struct {
	api.FolderImportPlan
	opts  api.FolderImportOptions
	files []found
	same  map[int]api.SameFile // by index in files
	twin  map[int]bool
	// names are the subfolder names by level and folded name: their index
	// in Names.
	names map[nameKey]int
}

// nameKey is a subfolder's name at a level.
type nameKey struct {
	level int
	name  string // folded
}

// planImport looks through From and the library folder.
func (k *Core) planImport(ctx context.Context, opts api.FolderImportOptions, library string) (*importPlan, error) {
	w, err := k.walkBelow(ctx, opts.From, true)
	if err != nil {
		return nil, diskError(opts.From, err)
	}
	if err := k.readImportMD5s(ctx, w.files); err != nil {
		return nil, err
	}
	if err := k.waitLibraryHashes(ctx, library); err != nil {
		return nil, err
	}
	p := &importPlan{opts: opts, files: w.files, same: map[int]api.SameFile{}, twin: map[int]bool{}}
	p.FolderImportPlan = api.FolderImportPlan{
		From: opts.From, Into: opts.Into, Library: library, FromName: filepath.Base(opts.From), IntoName: filepath.Base(opts.Into),
		Dest: filepath.Join(opts.Into, filepath.Base(opts.From)), Files: len(w.files), Folders: len(w.folders),
		AskSame: opts.AskSame, Same: []api.SameFile{}, Free: -1,
	}
	p.findTwins()
	if err := k.matchLibrary(ctx, p); err != nil {
		return nil, err
	}
	if err := k.readNames(ctx, p); err != nil {
		return nil, err
	}
	k.planFolders(ctx, p)
	if free, err := k.Plat.FreeSpace(opts.Into); err == nil {
		p.Free = free
	}
	return p, nil
}

// readImportMD5s reads every file's MD5, saying how far, held while the
// background work is held (rule 10).
func (k *Core) readImportMD5s(ctx context.Context, files []found) error {
	x := &k.folderImport
	x.set(true, func(f *api.FolderImport) { f.Phase, f.Total = api.FolderImportLooking, len(files) })
	all := make([]int, len(files))
	for i := range all {
		all[i] = i
	}
	for i := range files {
		files[i].md5 = ""
	}
	turn := func(ctx context.Context) bool { return k.importTurn(ctx) }
	return k.readMD5s(ctx, files, all, turn, func(n int) {
		x.set(false, func(f *api.FolderImport) { f.Done = n })
	})
}

// importTurn waits while the background work is held; false once ctx ends.
func (k *Core) importTurn(ctx context.Context) bool {
	for k.heldReason() != "" {
		if !sleep(ctx, backlogIdle) {
			return false
		}
	}
	return ctx.Err() == nil
}

// waitLibraryHashes waits until the library folder is walked and its
// files' MD5s read, as the import of an export does (board 43); it stops
// waiting after importStall with no file read.
func (k *Core) waitLibraryHashes(ctx context.Context, library string) error {
	d, err := k.Lib.DirByPath(ctx, library)
	if err != nil {
		return storeError(err, errFolderUnknown())
	}
	last, since := -1, time.Now()
	for {
		n, err := k.Lib.HashCounts(ctx, []c.DirID{d.ID}, preHashLimit)
		if err != nil {
			return storeError(err, errFolderUnknown())
		}
		listed := k.Scans == nil || scanEnded(k.Scans.Status(library).State)
		if listed && n.Hashed >= n.Files {
			return nil
		}
		k.folderImport.set(false, func(f *api.FolderImport) {
			f.Phase, f.Hashed, f.ToHash = api.FolderImportWaiting, n.Hashed, n.Files
		})
		if n.Hashed != last || !listed {
			last, since = n.Hashed, time.Now()
		}
		if time.Since(since) > importStall || !k.importTurn(ctx) || !sleep(ctx, backlogIdle) {
			return ctx.Err()
		}
	}
}

// matchLibrary finds the files the library folder has already: the same
// size and MD5, below the library folder imported into (Q3).
func (k *Core) matchLibrary(ctx context.Context, p *importPlan) error {
	var keys []c.ContentKey
	for _, f := range p.files {
		if f.md5 != "" {
			keys = append(keys, c.ContentKey{Size: f.size, MD5: f.md5})
		}
	}
	there := map[string]c.FileAt{}
	for start := 0; start < len(keys); start += importChunk {
		got, err := k.Lib.FilesByContent(ctx, keys[start:min(start+importChunk, len(keys))])
		if err != nil {
			return storeError(err, errFolderUnknown())
		}
		for _, f := range got {
			key := found{md5: f.MD5, size: f.Size}.contentKey()
			if _, ok := there[key]; !ok && c.Within(f.Path, p.Library) {
				there[key] = f
			}
		}
	}
	for i, f := range p.files {
		if at, ok := there[f.contentKey()]; ok && !p.twin[i] {
			rel, _ := filepath.Rel(p.Library, at.Path)
			s := api.SameFile{Path: f.rel, There: rel, ThereID: int64(at.ID), Size: f.size}
			p.same[i] = s
			p.Same = append(p.Same, s)
			p.SameBytes += f.size
		}
	}
	return nil
}

// findTwins skips a file identical to one before it in From.
func (p *importPlan) findTwins() {
	seen := map[string]bool{}
	for i, f := range p.files {
		p.Bytes += f.size
		key := f.contentKey()
		if key == "" {
			continue
		}
		if seen[key] {
			p.twin[i] = true
			p.Twins++
			p.TwinsBytes += f.size
		}
		seen[key] = true
	}
}

// copies are the indexes of the files to copy: every file but the twins,
// and but the files the library folder has unless withSame.
func (p *importPlan) copies(withSame bool) []int {
	var out []int
	for i := range p.files {
		if _, same := p.same[i]; p.twin[i] || (same && !withSame) {
			continue
		}
		out = append(out, i)
	}
	return out
}

// levelsOf are the names of the folders a file is in below From, the
// first at level 1.
func levelsOf(rel string) []string {
	dir := filepath.Dir(rel)
	if dir == "." {
		return nil
	}
	return strings.Split(dir, string(filepath.Separator))
}

// readNames reads the typed tags and every subfolder's name against the
// tags (rule 9).
func (k *Core) readNames(ctx context.Context, p *importPlan) error {
	l, err := (&TagService{core: k}).lookup(ctx)
	if err != nil {
		return err
	}
	p.Tags = []api.PlannedTag{}
	for _, text := range p.opts.Tags {
		t, ok, err := l.planned(text)
		if err != nil {
			return err
		}
		if ok {
			p.Tags = append(p.Tags, t)
		}
	}
	p.names = map[nameKey]int{}
	p.Names = []api.FolderName{}
	for _, i := range p.copies(true) {
		p.countNames(p.files[i].rel)
	}
	for i := range p.Names {
		l.becomes(&p.Names[i])
	}
	return nil
}

// countNames counts a file for each folder name it is below.
func (p *importPlan) countNames(rel string) {
	for i, name := range levelsOf(rel) {
		key := nameKey{i + 1, tagkey.Fold(name)}
		if at, ok := p.names[key]; ok {
			p.Names[at].Files++
			continue
		}
		p.names[key] = len(p.Names)
		p.Names = append(p.Names, api.FolderName{Name: name, Level: i + 1, Kind: p.kindAt(i + 1), Files: 1})
	}
}

// kindAt is the kind chosen for a level; "" for Not a tag.
func (p *importPlan) kindAt(level int) string {
	if !p.opts.ByNames || level > len(p.opts.Kinds) || !knownKind(c.TagType(p.opts.Kinds[level-1])) {
		return ""
	}
	return p.opts.Kinds[level-1]
}

// planned reads a tag typed for every file as the tag field reads it: the
// tag it names, or a new one of its kind, General without one.
func (l tagLookup) planned(text string) (api.PlannedTag, bool, error) {
	kind, name := search.SplitKind(text)
	if name = tagName(name); name == "" {
		return api.PlannedTag{}, false, nil
	}
	id, choose := l.match(kind, name)
	if len(choose) > 1 {
		return api.PlannedTag{}, false, errTagNameAmbiguous(name)
	}
	t := api.PlannedTag{Text: text, Tag: int64(id), Name: name, Kind: string(cmp.Or(kind, c.TagGeneral))}
	if tag, ok := l.byID(id); ok {
		t.Name, t.Kind = tag.Name, string(tag.Type)
	}
	return t, true, nil
}

// byID is the tag of an ID.
func (l tagLookup) byID(id c.TagID) (c.Tag, bool) {
	if id == 0 {
		return c.Tag{}, false
	}
	i := slices.IndexFunc(l.tags, func(t c.Tag) bool { return t.ID == id })
	if i < 0 {
		return c.Tag{}, false
	}
	return l.tags[i], true
}

// becomes says what a subfolder's name becomes at its level's kind: the
// tag of that kind by name or other name, a new tag, or, when a tag of
// another kind has the name, nothing until the owner answers (rule 9; ADR
// 0049: never an other name).
func (l tagLookup) becomes(n *api.FolderName) {
	if n.Kind == "" {
		n.Becomes = api.BecomesNone
		return
	}
	id, choose := l.match(c.TagType(n.Kind), n.Name)
	if id == 0 && len(choose) == 0 {
		if id, choose = l.match("", n.Name); id == 0 && len(choose) == 0 {
			n.Becomes = api.BecomesNew
			return
		}
		n.Becomes = api.BecomesOther
	}
	if id == 0 {
		id, n.Becomes = choose[0], api.BecomesOther
	}
	t, _ := l.byID(id)
	n.Tag, n.TagName, n.TagKind = int64(t.ID), t.Name, string(t.Type)
	byName := tagkey.Fold(t.Name) == tagkey.Fold(n.Name)
	switch {
	case n.Becomes == api.BecomesOther:
		n.ByAlias = !byName
	case byName:
		n.Becomes = api.BecomesTag
	default:
		n.Becomes = api.BecomesAlias
	}
}

// planFolders lists the folders the copy goes into for the preview, and
// counts those that are made.
func (k *Core) planFolders(ctx context.Context, p *importPlan) {
	p.NewFolders = len(k.foldersToMake(ctx, p, false))
	p.NewFoldersAll = len(k.foldersToMake(ctx, p, true))
	below := map[string]int{}
	for _, i := range p.copies(false) {
		for dir := filepath.Dir(p.files[i].rel); ; dir = filepath.Dir(dir) {
			below[dir]++
			if dir == "." {
				break
			}
		}
	}
	dirs := slices.Sorted(func(yield func(string) bool) {
		for d := range below {
			if !yield(d) {
				return
			}
		}
	})
	p.Tree = []api.FolderTreeRow{}
	for _, d := range dirs[:min(len(dirs), maxTreeRows)] {
		row := api.FolderTreeRow{Label: p.FromName, Files: below[d], New: !k.exists(ctx, p.Dest)}
		if d != "." {
			row.Label, row.Level = filepath.Base(d), len(levelsOf(filepath.Join(d, "x")))
			row.New = !k.exists(ctx, filepath.Join(p.Dest, d))
		}
		p.Tree = append(p.Tree, row)
	}
}

// foldersToMake are the folders the copies need that are not there,
// parents first: Dest, and each folder below it a copied file is in.
func (k *Core) foldersToMake(ctx context.Context, p *importPlan, withSame bool) []string {
	need := map[string]bool{}
	for _, i := range p.copies(withSame) {
		for dir := filepath.Dir(p.files[i].rel); ; dir = filepath.Dir(dir) {
			need[dir] = true
			if dir == "." {
				break
			}
		}
	}
	var out []string
	for d := range need {
		if path := filepath.Join(p.Dest, d); !k.exists(ctx, path) {
			out = append(out, path)
		}
	}
	slices.SortFunc(out, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.Count(a, string(filepath.Separator)), strings.Count(b, string(filepath.Separator))), cmp.Compare(a, b))
	})
	return out
}
