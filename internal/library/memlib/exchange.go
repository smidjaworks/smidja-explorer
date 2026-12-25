package memlib

import (
	"context"
	"path/filepath"
	"slices"

	c "reflib/internal/contracts"
)

// The export's reads and the import's writes (ADR 0046 §4, §5), as
// sqlitelib does them.

func (l *Library) ExportIDs(_ context.Context, in c.CollectionID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for _, id := range l.sortedFiles() {
		f := l.files[id]
		if !f.DeletedAt.IsZero() {
			continue
		}
		if (l.holdsWork(f) && l.exportedIn(in, id)) || l.anchorOfExported(in, id) {
			out = append(out, id)
		}
	}
	return out, nil
}

// exportedIn says whether a file is in the collection; every file is
// when in is 0. The caller holds mu.
func (l *Library) exportedIn(in c.CollectionID, id c.FileID) bool {
	_, ok := l.inColl[member{coll: in, file: id}]
	return in == 0 || ok
}

// anchorOfExported says whether a file is the anchor of a look-alike
// answer whose file is exported: not deleted, and in the collection. The
// caller holds mu.
func (l *Library) anchorOfExported(in c.CollectionID, id c.FileID) bool {
	for p := range l.lookalikes {
		if p.Anchor != id {
			continue
		}
		if f := l.files[p.File]; f != nil && f.DeletedAt.IsZero() && l.exportedIn(in, p.File) {
			return true
		}
	}
	return false
}

// holdsWork says whether a file holds something of the owner's. The
// caller holds mu.
func (l *Library) holdsWork(f *c.File) bool {
	if f.Note != "" || f.Turn != 0 || len(l.links[f.ID]) > 0 || l.ownTags(f.ID) {
		return true
	}
	if _, ok := l.origins[f.ID]; ok {
		return true
	}
	if b, ok := l.inBatch[f.ID]; ok && l.batches[b].Label != "" {
		return true
	}
	if l.ownCaption(f.ID).Text != "" {
		return true
	}
	for m := range l.inColl {
		if m.file == f.ID {
			return true
		}
	}
	for p := range l.answers {
		if p.A == f.ID || p.B == f.ID {
			return true
		}
	}
	return len(l.anchorsOf(f.ID)) > 0 || l.holdsAnswers(f.ID)
}

// holdsAnswers says whether the owner said the file is not together with
// another in a sequence, or cut a tag's picture from it. The caller holds
// mu.
func (l *Library) holdsAnswers(id c.FileID) bool {
	for p := range l.seqNot {
		if p.A == id || p.B == id {
			return true
		}
	}
	for _, p := range l.tagPics {
		if p.File == id {
			return true
		}
	}
	return false
}

// ownTags says whether a file has a tag confirmed or rejected. The caller
// holds mu.
func (l *Library) ownTags(id c.FileID) bool {
	for _, a := range l.assigned[id] {
		if a.State != c.TagSuggested {
			return true
		}
	}
	return false
}

func (l *Library) ExportFiles(_ context.Context, ids []c.FileID) ([]c.ExportFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.ExportFile, 0, len(ids))
	for _, id := range ids {
		if f := l.files[id]; f != nil {
			out = append(out, l.exportFile(f))
		}
	}
	return out, nil
}

// exportFile is one file as the export reads it. The caller holds mu.
func (l *Library) exportFile(f *c.File) c.ExportFile {
	e := c.ExportFile{
		ID: f.ID, Path: filepath.Join(l.dirs[f.Dir].Path, f.Name), Size: f.Size, MD5: f.MD5,
		Created: f.CreatedAt, Modified: f.ModifiedAt, Note: f.Note, Turn: f.Turn,
		Tags: []c.FileTag{}, Batch: l.inBatch[f.ID], Sources: []c.Source{}, NotAlike: l.anchorsOf(f.ID), Own: l.ownCaption(f.ID),
	}
	for _, a := range l.assigned[f.ID] {
		if a.State != c.TagSuggested {
			e.Tags = append(e.Tags, c.FileTag{Tag: a.Tag, State: a.State})
		}
	}
	slices.SortFunc(e.Tags, func(a, b c.FileTag) int { return int(a.Tag - b.Tag) })
	for _, s := range l.links[f.ID] {
		e.Sources = append(e.Sources, l.sources[s])
	}
	if o, ok := l.origins[f.ID]; ok {
		e.Origin = &o
	}
	return e
}

func (l *Library) FilesByContent(_ context.Context, keys []c.ContentKey) ([]c.FileAt, error) {
	want := map[c.ContentKey]bool{}
	for _, k := range keys {
		want[k] = true
	}
	return l.filesWhere(func(f *c.File) bool { return f.MD5 != "" && want[c.ContentKey{Size: f.Size, MD5: f.MD5}] }), nil
}

func (l *Library) FilesAt(_ context.Context, paths []string) ([]c.FileAt, error) {
	want := map[string]bool{}
	for _, p := range paths {
		want[c.PathKey(p)] = true
	}
	return l.filesWhere(func(f *c.File) bool { return want[c.PathKey(filepath.Join(l.dirs[f.Dir].Path, f.Name))] }), nil
}

// filesWhere lists the files on disk, not deleted, that ok takes, by ID.
func (l *Library) filesWhere(ok func(f *c.File) bool) []c.FileAt {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileAt{}
	for _, id := range l.sortedFiles() {
		f := l.files[id]
		if f.Missing || !f.DeletedAt.IsZero() || !ok(f) {
			continue
		}
		out = append(out, c.FileAt{
			ID: id, Path: filepath.Join(l.dirs[f.Dir].Path, f.Name), Size: f.Size, MD5: f.MD5, Modified: f.ModifiedAt,
		})
	}
	return out
}

func (l *Library) HashCounts(_ context.Context, dirs []c.DirID, maxSize int64) (c.HashCount, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var n c.HashCount
	if len(dirs) == 0 {
		return n, nil
	}
	below := l.dirSet(c.Query{Dirs: dirs, Recursive: true, ShowHidden: true})
	for _, f := range l.files {
		if !below[f.Dir] || f.Missing || !f.DeletedAt.IsZero() {
			continue
		}
		n.Files++
		if f.MD5 != "" || (maxSize > 0 && f.Size > maxSize) {
			n.Hashed++
		}
	}
	return n, nil
}

func (l *Library) ImportFiles(_ context.Context, step c.StepID, files []c.ImportFile) (_ c.ImportCounts, err error) {
	defer l.changes.Told(c.AreaAll, &err)
	return stepped(l, step, func() (c.ImportCounts, error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		var n c.ImportCounts
		for _, in := range files {
			f := l.files[in.File]
			if f == nil {
				continue
			}
			n.Files++
			if l.importNote(f, in.Note) {
				n.NotesKept++
			}
			if l.importOwn(in.File, in.Own) {
				n.DescriptionsKept++
			}
			if f.Turn == 0 {
				f.Turn = c.TurnOf(in.Turn)
			}
			l.importTags(in.File, in.Tags)
			l.importSources(in)
			for _, a := range in.NotAlike {
				if l.files[a] != nil && a != in.File {
					l.lookalikes[c.LookalikePair{File: in.File, Anchor: a}] = true
				}
			}
			l.markDue(false, in.File)
		}
		return n, nil
	})
}

// importNote writes the export's note where the file has none, and says
// whether a different one was kept. The caller holds mu.
func (l *Library) importNote(f *c.File, note string) bool {
	switch {
	case note == "" || note == f.Note:
		return false
	case f.Note == "":
		f.Note = note
		return false
	}
	return true
}

// ownCaption is the owner's own description of a file. The caller holds mu.
func (l *Library) ownCaption(id c.FileID) c.OwnCaption {
	for _, e := range l.evidence {
		if e.File == id && e.Producer == c.ProducerManual && e.Kind == c.EvidenceOwnCaption {
			return c.OwnCaptionOf(e)
		}
	}
	return c.OwnCaption{}
}

// importOwn writes the export's own description where the file has none,
// and says whether a different one was kept. The caller holds mu.
func (l *Library) importOwn(id c.FileID, own c.OwnCaption) bool {
	switch was := l.ownCaption(id).Text; {
	case own.Text == "" || own.Text == was:
		return false
	case was == "":
		l.putEvidence([]c.Evidence{c.OwnCaptionEvidence(id, own)})
		return false
	}
	return true
}

// importTags gives the file the owner's states it does not have yet. The
// caller holds mu.
func (l *Library) importTags(file c.FileID, tags []c.FileTag) {
	now := l.Clock()
	for _, t := range tags {
		if _, ok := l.tags[t.Tag]; !ok || t.State == c.TagSuggested {
			continue
		}
		on := l.assigned[file]
		if on == nil {
			on = map[c.TagID]c.TagAssignment{}
			l.assigned[file] = on
		}
		a, existed := on[t.Tag]
		if existed && a.State != c.TagSuggested {
			continue
		}
		if existed {
			a.Producers = c.Answered(a.Producers, t.State)
		} else {
			a.Confidence, a.Producers = 1, []string{c.ProducerManual}
		}
		a.File, a.Tag, a.State, a.UpdatedAt = file, t.Tag, t.State, now
		on[t.Tag] = a
	}
}

// importSources links the sources, puts the file in its batch and keeps
// its origin, where it has none of these. The caller holds mu.
func (l *Library) importSources(in c.ImportFile) {
	if _, ok := l.inBatch[in.File]; !ok && in.Batch != 0 {
		if b, ok := l.batches[in.Batch]; ok {
			l.inBatch[in.File] = in.Batch
			b.FileCount++
			l.batches[in.Batch] = b
		}
	}
	if _, ok := l.origins[in.File]; !ok && in.Origin != nil {
		l.origins[in.File] = *in.Origin
		l.given.origins[in.File] = true
	}
	for _, s := range in.Sources {
		id := l.storeSource(s)
		if !slices.Contains(l.links[in.File], id) {
			l.links[in.File] = append(l.links[in.File], id)
		}
		l.given.links[givenLink{in.File, id}] = true
	}
}

// storeSource is the source of another library as it is stored here: a post
// stored already stays as it is, and its ID there means nothing here. The
// caller holds mu.
func (l *Library) storeSource(s c.Source) c.SourceID {
	s.ID = 0
	if s.PostURL != "" {
		for id, old := range l.sources {
			if old.PostURL == s.PostURL && old.MediaURL == s.MediaURL {
				return id
			}
		}
	}
	l.nextSrc++
	s.ID = l.nextSrc
	l.sources[s.ID] = s
	return s.ID
}
