package extensions

import (
	"cmp"
	"context"
	"slices"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/extensions"
)

// The tags' events of the watched library: tags.changed with each file's
// confirmed tags before and after a write, vocabulary.changed with the
// tags' names; a write too wide to name (an undo, an import, a merge of
// tags) as resets.

// SetState tells the tags confirmed or taken off by the write.
func (w *Watched) SetState(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) error {
	return w.tagging(ctx, files, func() error { return w.Library.SetState(ctx, step, files, tag, s) })
}

// TakeOff tells the tag taken off.
func (w *Watched) TakeOff(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID) error {
	return w.tagging(ctx, files, func() error { return w.Library.TakeOff(ctx, step, files, tag) })
}

// SettleTags tells the review's answers.
func (w *Watched) SettleTags(ctx context.Context, step c.StepID, files []c.FileID, decisions []c.TagDecision) error {
	return w.tagging(ctx, files, func() error { return w.Library.SettleTags(ctx, step, files, decisions) })
}

// AutoTag tells the tags the owner's rules put on.
func (w *Watched) AutoTag(ctx context.Context, run time.Time, tags []c.TagAssignment) (tagged []c.FileID, err error) {
	files := conv.Map(tags, func(a c.TagAssignment) c.FileID { return a.File })
	err = w.tagging(ctx, files, func() error {
		tagged, err = w.Library.AutoTag(ctx, run, tags)
		return err
	})
	return tagged, err
}

// TakeBackAutoRun tells the files' tags as a reset.
func (w *Watched) TakeBackAutoRun(ctx context.Context, step c.StepID, tag c.TagID, run time.Time) ([]c.FileID, error) {
	files, err := w.Library.TakeBackAutoRun(ctx, step, tag, run)
	if err == nil && len(files) > 0 {
		w.resets(ctx, extensions.EventTagsChanged)
	}
	return files, err
}

// tagging runs write and tells each file's confirmed tags it changed, a
// file once however often files names it; more files than a batch names as a reset.
func (w *Watched) tagging(ctx context.Context, files []c.FileID, write func() error) error {
	if !w.listens(ctx, extensions.EventTagsChanged) {
		return write()
	}
	files = conv.Distinct(files) // AutoTag names a file once per tag
	if len(files) > eventCap {
		if err := write(); err != nil {
			return err
		}
		w.resets(ctx, extensions.EventTagsChanged)
		return nil
	}
	before, errBefore := w.TagsOf(ctx, files)
	if err := write(); err != nil {
		return err
	}
	after, errAfter := w.TagsOf(ctx, files)
	if err := cmp.Or(errBefore, errAfter); err != nil { // what changed is not known: read again
		logger.Error("events: read the files' tags", "err", err)
		w.resets(ctx, extensions.EventTagsChanged)
		return nil
	}
	w.tell(ctx, w.tagChanges(ctx, files, before, after)...)
	return nil
}

// tagChanges are the files' tags.changed from before to after: the names
// of only the tags that changed, the paths of only the files that did.
func (w *Watched) tagChanges(ctx context.Context, files []c.FileID, before, after map[c.FileID][]c.TagID) []Change {
	type tagDiff struct {
		file           c.FileID
		added, removed []c.TagID
	}
	var diffs []tagDiff
	var changed []c.FileID
	var tags []c.TagID
	for _, f := range files {
		added, removed := diff(before[f], after[f])
		if len(added)+len(removed) > 0 {
			diffs = append(diffs, tagDiff{f, added, removed})
			changed = append(changed, f)
			tags = append(append(tags, added...), removed...)
		}
	}
	if len(diffs) == 0 {
		return nil
	}
	names, paths := w.namesOf(ctx, tags), w.paths(ctx, changed)
	out := make([]Change, 0, len(diffs))
	for _, d := range diffs {
		out = append(out, Change{
			Event: extensions.EventTagsChanged, Ref: d.file, Path: paths[d.file], Added: named(d.added, names), Removed: named(d.removed, names),
		})
	}
	return out
}

// namesOf is the names of the tags, by ID; nil when they cannot be read.
func (w *Watched) namesOf(ctx context.Context, ids []c.TagID) map[c.TagID]string {
	if len(ids) == 0 {
		return nil
	}
	tags, err := w.TagsByID(ctx, ids)
	if err != nil {
		return nil
	}
	out := make(map[c.TagID]string, len(tags))
	for id, t := range tags {
		out[id] = t.Name
	}
	return out
}

// diff is what after has that before had not, and the other way round.
func diff(before, after []c.TagID) (added, removed []c.TagID) {
	for _, t := range after {
		if !slices.Contains(before, t) {
			added = append(added, t)
		}
	}
	for _, t := range before {
		if !slices.Contains(after, t) {
			removed = append(removed, t)
		}
	}
	return added, removed
}

// tagNames is every tag's name, by ID; nil when they cannot be read: for
// DeleteEmptyTags alone, whose tags are known only once gone.
func (w *Watched) tagNames(ctx context.Context) map[c.TagID]string {
	tags, err := w.Tags(ctx, "")
	if err != nil {
		return nil
	}
	out := make(map[c.TagID]string, len(tags))
	for _, t := range tags {
		out[t.ID] = t.Name
	}
	return out
}

// named is the tags with their names; one not known is left out.
func named(tags []c.TagID, names map[c.TagID]string) []TagNamed {
	out := make([]TagNamed, 0, len(tags))
	for _, t := range tags {
		if n, ok := names[t]; ok {
			out = append(out, TagNamed{t, n})
		}
	}
	return out
}

// PutTag tells a tag made, or one renamed; one of its type and name made
// again is neither.
func (w *Watched) PutTag(ctx context.Context, step c.StepID, t c.Tag) (c.TagID, error) {
	if !w.listens(ctx, extensions.EventVocabularyChanged) {
		return w.Library.PutTag(ctx, step, t)
	}
	old, existed := w.tagBefore(ctx, t)
	id, err := w.Library.PutTag(ctx, step, t)
	if err != nil {
		return id, err
	}
	switch {
	case !existed:
		w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMade, Tag: TagNamed{id, t.Name}})
	case t.ID != 0 && old != t.Name:
		w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyRenamed, Tag: TagNamed{id, old}, To: TagNamed{id, t.Name}})
	}
	return id, nil
}

// tagBefore is the name of the tag PutTag writes as it is before, and
// whether there is one: the tag of t's ID, else one of its type and name.
func (w *Watched) tagBefore(ctx context.Context, t c.Tag) (string, bool) {
	if t.ID != 0 {
		tags, err := w.TagsByID(ctx, []c.TagID{t.ID})
		old, ok := tags[t.ID]
		return old.Name, err == nil && ok
	}
	_, err := w.TagNamed(ctx, t.Type, t.Name)
	return t.Name, err == nil
}

// MergeTags tells a tag merged into another, and the files' tags as a
// reset.
func (w *Watched) MergeTags(ctx context.Context, step c.StepID, from, into c.TagID) error {
	if !w.listens(ctx, extensions.EventVocabularyChanged, extensions.EventTagsChanged) {
		return w.Library.MergeTags(ctx, step, from, into)
	}
	names := w.namesOf(ctx, []c.TagID{from, into})
	if err := w.Library.MergeTags(ctx, step, from, into); err != nil {
		return err
	}
	w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMerged, Tag: TagNamed{from, names[from]}, To: TagNamed{into, names[into]}})
	w.resets(ctx, extensions.EventTagsChanged)
	return nil
}

// DeleteTag tells a tag removed, and the files' tags as a reset.
func (w *Watched) DeleteTag(ctx context.Context, step c.StepID, tag c.TagID) error {
	if !w.listens(ctx, extensions.EventVocabularyChanged, extensions.EventTagsChanged) {
		return w.Library.DeleteTag(ctx, step, tag)
	}
	names := w.namesOf(ctx, []c.TagID{tag})
	if err := w.Library.DeleteTag(ctx, step, tag); err != nil {
		return err
	}
	w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyRemoved, Tag: TagNamed{tag, names[tag]}})
	w.resets(ctx, extensions.EventTagsChanged)
	return nil
}

// DeleteEmptyTags tells the tags removed.
func (w *Watched) DeleteEmptyTags(ctx context.Context, step c.StepID, only []c.TagID) ([]c.TagID, error) {
	if !w.listens(ctx, extensions.EventVocabularyChanged) {
		return w.Library.DeleteEmptyTags(ctx, step, only)
	}
	names := w.tagNames(ctx)
	ids, err := w.Library.DeleteEmptyTags(ctx, step, only)
	if err != nil {
		return ids, err
	}
	out := make([]Change, 0, len(ids))
	for _, id := range ids {
		out = append(out, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyRemoved, Tag: TagNamed{id, names[id]}})
	}
	w.tell(ctx, out...)
	return ids, nil
}

// The writes that touch many tables, told as resets.

// UndoStep tells the tags and the vocabulary as resets.
func (w *Watched) UndoStep(ctx context.Context, step c.StepID) (c.UndoResult, error) {
	r, err := w.Library.UndoStep(ctx, step)
	if err == nil {
		w.resets(ctx, extensions.EventTagsChanged, extensions.EventVocabularyChanged)
	}
	return r, err
}

// RedoStep tells the tags and the vocabulary as resets.
func (w *Watched) RedoStep(ctx context.Context, step c.StepID) (c.UndoResult, error) {
	r, err := w.Library.RedoStep(ctx, step)
	if err == nil {
		w.resets(ctx, extensions.EventTagsChanged, extensions.EventVocabularyChanged)
	}
	return r, err
}

// ImportFiles tells the tags and the vocabulary as resets.
func (w *Watched) ImportFiles(ctx context.Context, step c.StepID, files []c.ImportFile) (c.ImportCounts, error) {
	n, err := w.Library.ImportFiles(ctx, step, files)
	if err == nil {
		w.resets(ctx, extensions.EventTagsChanged, extensions.EventVocabularyChanged)
	}
	return n, err
}

// MergeDuplicate tells the tags as a reset: the copy kept took the other's.
func (w *Watched) MergeDuplicate(ctx context.Context, step c.StepID, removed, kept c.FileID) error {
	err := w.Library.MergeDuplicate(ctx, step, removed, kept)
	if err == nil {
		w.resets(ctx, extensions.EventTagsChanged)
	}
	return err
}
