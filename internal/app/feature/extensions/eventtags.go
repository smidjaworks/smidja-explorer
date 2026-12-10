package extensions

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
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

// tagging runs write and tells each file's confirmed tags it changed;
// more files than a batch names as a reset.
func (w *Watched) tagging(ctx context.Context, files []c.FileID, write func() error) error {
	if !w.listens(ctx, extensions.EventTagsChanged) {
		return write()
	}
	if len(files) > eventCap {
		if err := write(); err != nil {
			return err
		}
		w.resets(ctx, extensions.EventTagsChanged)
		return nil
	}
	before := w.confirmed(ctx, files)
	if err := write(); err != nil {
		return err
	}
	after := w.confirmed(ctx, files)
	names := w.tagNames(ctx)
	var out []Change
	for _, f := range files {
		added, removed := diff(before[f], after[f])
		if len(added)+len(removed) > 0 {
			out = append(out, Change{
				Event: extensions.EventTagsChanged, Ref: f, Path: w.path(ctx, f),
				Added: named(added, names), Removed: named(removed, names),
			})
		}
	}
	w.tell(ctx, out...)
	return nil
}

// confirmed is each file's confirmed tags.
func (w *Watched) confirmed(ctx context.Context, files []c.FileID) map[c.FileID][]c.TagID {
	out := make(map[c.FileID][]c.TagID, len(files))
	for _, f := range files {
		as, err := w.Assignments(ctx, f)
		if err != nil {
			continue
		}
		for _, a := range as {
			if a.State == c.TagConfirmed {
				out[f] = append(out[f], a.Tag)
			}
		}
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

// tagNames is every tag's name, by ID; nil when they cannot be read.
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

// named is the tags' names; one not known is left out.
func named(tags []c.TagID, names map[c.TagID]string) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		if n, ok := names[t]; ok {
			out = append(out, n)
		}
	}
	return out
}

// PutTag tells a tag made, or one renamed.
func (w *Watched) PutTag(ctx context.Context, step c.StepID, t c.Tag) (c.TagID, error) {
	if !w.listens(ctx, extensions.EventVocabularyChanged) {
		return w.Library.PutTag(ctx, step, t)
	}
	before := w.tagNames(ctx)
	id, err := w.Library.PutTag(ctx, step, t)
	if err != nil {
		return id, err
	}
	switch old, ok := before[id]; {
	case !ok:
		w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMade, Tag: t.Name})
	case old != t.Name:
		w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyRenamed, Tag: old, To: t.Name})
	}
	return id, nil
}

// MergeTags tells a tag merged into another, and the files' tags as a
// reset.
func (w *Watched) MergeTags(ctx context.Context, step c.StepID, from, into c.TagID) error {
	if !w.listens(ctx, extensions.EventVocabularyChanged, extensions.EventTagsChanged) {
		return w.Library.MergeTags(ctx, step, from, into)
	}
	names := w.tagNames(ctx)
	if err := w.Library.MergeTags(ctx, step, from, into); err != nil {
		return err
	}
	w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMerged, Tag: names[from], To: names[into]},
		Change{Event: extensions.EventTagsChanged, Reset: true})
	return nil
}

// DeleteTag tells a tag removed, and the files' tags as a reset.
func (w *Watched) DeleteTag(ctx context.Context, step c.StepID, tag c.TagID) error {
	if !w.listens(ctx, extensions.EventVocabularyChanged, extensions.EventTagsChanged) {
		return w.Library.DeleteTag(ctx, step, tag)
	}
	names := w.tagNames(ctx)
	if err := w.Library.DeleteTag(ctx, step, tag); err != nil {
		return err
	}
	w.tell(ctx, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyRemoved, Tag: names[tag]},
		Change{Event: extensions.EventTagsChanged, Reset: true})
	return nil
}

// DeleteEmptyTags tells the tags removed.
func (w *Watched) DeleteEmptyTags(ctx context.Context, step c.StepID) ([]c.TagID, error) {
	if !w.listens(ctx, extensions.EventVocabularyChanged) {
		return w.Library.DeleteEmptyTags(ctx, step)
	}
	names := w.tagNames(ctx)
	ids, err := w.Library.DeleteEmptyTags(ctx, step)
	if err != nil {
		return ids, err
	}
	out := make([]Change, 0, len(ids))
	for _, id := range ids {
		out = append(out, Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyRemoved, Tag: names[id]})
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
