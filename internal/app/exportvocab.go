package app

import (
	"context"
	"maps"
	"path/filepath"
	"slices"

	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// What the export writes besides its file lines (ADR 0046 §4): the roots,
// the tags with their aliases, the ignored names, the pairs answered "Not
// the same", the collections, the views and the batches, read before the
// files and each in one read.

// exportVocab is the library's vocabulary as the export writes it.
type exportVocab struct {
	roots       *rootSet
	tags        []c.Tag
	aliases     map[c.TagID][]string
	ignored     []c.IgnoredName
	notSame     []c.TagPair
	collections []c.Collection
	views       []c.SavedView
	batches     map[c.BatchID]c.Batch
	batchDirs   map[c.BatchID]string
	places      map[c.FileID][][2]int // [collection, place] of each file
	answers     map[c.FileID][]exchange.Answer
}

// readVocab reads the vocabulary; in, not 0, keeps only that collection
// and leaves out the views, ignored names and pairs.
func (k *Core) readVocab(ctx context.Context, in c.CollectionID) (*exportVocab, error) {
	v := &exportVocab{aliases: map[c.TagID][]string{}, places: map[c.FileID][][2]int{}, batchDirs: map[c.BatchID]string{}}
	var err error
	if v.roots, err = k.exportRoots(ctx); err != nil {
		return nil, err
	}
	for _, read := range []func(context.Context, *exportVocab, c.CollectionID) error{
		k.readTagVocab, k.readCollections, k.readBatches, k.readAnswers,
	} {
		if err := read(ctx, v, in); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func (k *Core) readTagVocab(ctx context.Context, v *exportVocab, in c.CollectionID) error {
	var err error
	if v.tags, err = k.Lib.Tags(ctx, ""); err != nil {
		return err
	}
	aliases, err := k.Lib.Aliases(ctx)
	if err != nil {
		return err
	}
	for _, a := range aliases {
		v.aliases[a.Tag] = append(v.aliases[a.Tag], a.Text)
	}
	if in != 0 {
		return nil
	}
	if v.ignored, err = k.Lib.IgnoredNames(ctx); err != nil {
		return err
	}
	if v.notSame, err = k.Lib.NotDuplicates(ctx); err != nil {
		return err
	}
	v.views, err = k.Lib.Views(ctx)
	return err
}

func (k *Core) readCollections(ctx context.Context, v *exportVocab, in c.CollectionID) error {
	all, err := k.Lib.Collections(ctx)
	if err != nil {
		return err
	}
	for _, col := range all {
		if in != 0 && col.ID != in {
			continue
		}
		files, err := k.Lib.CollectionFiles(ctx, col.ID)
		if err != nil {
			return err
		}
		for place, f := range files {
			v.places[f] = append(v.places[f], [2]int{int(col.ID), place})
		}
		v.collections = append(v.collections, col)
	}
	return nil
}

func (k *Core) readBatches(ctx context.Context, v *exportVocab, _ c.CollectionID) error {
	all, err := k.Lib.Batches(ctx)
	if err != nil {
		return err
	}
	v.batches = make(map[c.BatchID]c.Batch, len(all))
	for _, b := range all {
		v.batches[b.ID] = b
		if b.Dir == 0 {
			continue
		}
		if d, err := k.Lib.Dir(ctx, b.Dir); err == nil {
			v.batchDirs[b.ID] = d.Path
		}
	}
	return nil
}

// readAnswers reads the duplicate answers, each kept on the line of its
// pair's first file and naming the other by its root, path and MD5.
func (k *Core) readAnswers(ctx context.Context, v *exportVocab, _ c.CollectionID) error {
	answers, err := k.Lib.DuplicateAnswers(ctx)
	if err != nil || len(answers) == 0 {
		return err
	}
	v.answers = map[c.FileID][]exchange.Answer{}
	var others []c.FileID
	for p := range answers {
		others = append(others, p.B)
	}
	files, err := k.Lib.ExportFiles(ctx, others)
	if err != nil {
		return err
	}
	byID := map[c.FileID]c.ExportFile{}
	for _, f := range files {
		byID[f.ID] = f
	}
	for p, ans := range answers {
		if other, ok := byID[p.B]; ok {
			root, rel := v.roots.place(other.Path)
			v.answers[p.A] = append(v.answers[p.A], exchange.Answer{Root: root, Path: rel, MD5: other.MD5, Answer: string(ans)})
		}
	}
	return nil
}

// rootSet is the roots of an export: the library folders, then the drives
// of files outside them, as they are met. It counts the files of each.
type rootSet struct {
	roots []exchange.Root
}

// exportRoots starts the roots with the library folders.
func (k *Core) exportRoots(ctx context.Context) (*rootSet, error) {
	dirs, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	s := &rootSet{}
	for i, d := range dirs {
		s.roots = append(s.roots, exchange.Root{ID: i + 1, Path: d.Path, Library: true})
	}
	return s, nil
}

// place is the root a path is below, the deepest, and the path below it
// with / between the parts. A path outside every library folder takes the
// root of its drive, made when first met.
func (s *rootSet) place(path string) (int, string) {
	best := -1
	for i, r := range s.roots {
		if c.Within(path, r.Path) && (best < 0 || len(r.Path) > len(s.roots[best].Path)) {
			best = i
		}
	}
	if best < 0 {
		drive := filepath.VolumeName(path) + string(filepath.Separator)
		s.roots = append(s.roots, exchange.Root{ID: len(s.roots) + 1, Path: drive})
		best = len(s.roots) - 1
	}
	rel, err := filepath.Rel(s.roots[best].Path, path)
	if err != nil {
		rel = filepath.Base(path)
	}
	return s.roots[best].ID, filepath.ToSlash(rel)
}

// count counts a file of a root.
func (s *rootSet) count(id int) {
	if id >= 1 && id <= len(s.roots) {
		s.roots[id-1].Files++
	}
}

// vocabLines are the lines after the header: the tags (with tags, only
// those, and their series), the ignored names, the pairs, the collections,
// the views and the batches (with batches, only those).
func (v *exportVocab) vocabLines(tags map[c.TagID]bool, batches map[c.BatchID]bool) []any {
	var out []any
	for _, t := range v.tags {
		if tags == nil || tags[t.ID] {
			out = append(out, tagLine(t, v.aliases[t.ID]))
		}
	}
	for _, n := range v.ignored {
		out = append(out, exchange.Ignored{Type: exchange.TypeIgnored, Key: n.Key, Ignored: n.Ignored})
	}
	for _, p := range v.notSame {
		out = append(out, exchange.NotSame{Type: exchange.TypeNotSame, Tags: [2]int{int(p.A), int(p.B)}})
	}
	for _, col := range v.collections {
		out = append(out, exchange.Collection{Type: exchange.TypeCollection, ID: int(col.ID), Name: col.Name, Builtin: col.Builtin})
	}
	for _, view := range v.views {
		out = append(out, v.viewLine(view))
	}
	for _, id := range slices.Sorted(maps.Keys(batches)) {
		if b, ok := v.batches[id]; ok {
			out = append(out, v.batchLine(b))
		}
	}
	return out
}

func tagLine(t c.Tag, aliases []string) exchange.Tag {
	if aliases == nil {
		aliases = []string{}
	}
	return exchange.Tag{
		Type: exchange.TypeTag, ID: int(t.ID), Kind: string(t.Type), Name: t.Name,
		Aliases: aliases, Description: t.Description, Series: int(t.Parent),
	}
}

func (v *exportVocab) viewLine(view c.SavedView) exchange.View {
	line := exchange.View{Type: exchange.TypeView, Name: view.Name, Query: view.Query}
	if view.Path != "" {
		line.Root, line.Path = v.roots.placeDir(view.Path)
	}
	return line
}

func (v *exportVocab) batchLine(b c.Batch) exchange.Batch {
	line := exchange.Batch{
		Type: exchange.TypeBatch, ID: int(b.ID), Site: b.Site, Label: b.Label,
		StartedAt: unixMs(b.StartedAt), EndedAt: unixMs(b.EndedAt),
	}
	if dir := v.batchDirs[b.ID]; dir != "" {
		line.Root, line.Path = v.roots.placeDir(dir)
	}
	return line
}

// placeDir is place for a folder: below a library folder, or, outside
// them, root 0 and the path as it is.
func (s *rootSet) placeDir(path string) (int, string) {
	for _, r := range s.roots {
		if r.Library && c.Within(path, r.Path) {
			rel, err := filepath.Rel(r.Path, path)
			if err == nil && rel == "." {
				return r.ID, ""
			}
			if err == nil {
				return r.ID, filepath.ToSlash(rel)
			}
		}
	}
	return 0, path
}
