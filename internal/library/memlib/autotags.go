package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The owner's rules that put a tag on by the classifier's score, and what
// they tagged (ADR 0085).

func (l *Library) AutoRules(context.Context) ([]c.AutoRule, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.SortedFunc(maps.Values(l.autoRules), func(a, b c.AutoRule) int { return cmp.Compare(a.Tag, b.Tag) }), nil
}

func (l *Library) PutAutoRule(ctx context.Context, r c.AutoRule) error {
	if err := r.Valid(); err != nil {
		return err
	}
	l.mu.Lock()
	_, known := l.tags[r.Tag]
	if known {
		l.autoRules[r.Tag] = r
	}
	l.mu.Unlock()
	switch {
	case !known:
		return c.ErrNoRow
	case r.On:
		return l.MarkMergeDueFor(ctx, []c.TagID{r.Tag}, nil)
	}
	return nil
}

func (l *Library) DeleteAutoRule(_ context.Context, tag c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.autoRules, tag)
	return nil
}

func (l *Library) AutoOpen(_ context.Context, tag c.TagID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	touched := l.touchedBy([]c.TagID{tag}, nil)
	out := []c.FileID{}
	for _, f := range slices.Sorted(maps.Keys(touched)) {
		if _, before := l.autoTagged[fileTag{f, tag}]; !before {
			out = append(out, f)
		}
	}
	return out, nil
}

// dropRuledMedia takes off the file the media a rule put on, when the owner
// confirmed another. The lock is held.
func (l *Library) dropRuledMedia(file c.FileID, tag c.TagID) {
	if l.tags[tag].Type != c.TagMedium {
		return
	}
	for other, a := range l.assigned[file] {
		if other != tag && l.tags[other].Type == c.TagMedium && c.RuleMade(a) {
			delete(l.assigned[file], other)
		}
	}
}

func (l *Library) AutoTag(_ context.Context, run time.Time, tags []c.TagAssignment) (_ []c.FileID, err error) {
	ids := conv.Map(tags, func(a c.TagAssignment) c.TagID { return a.Tag })
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|l.nsfwArea(ids...), &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	var tagged []c.FileID
	for _, a := range tags {
		if l.autoTag(run, a) {
			tagged = append(tagged, a.File)
		}
	}
	slices.Sort(tagged)
	tagged = slices.Compact(tagged)
	l.markDue(false, tagged...)
	return tagged, nil
}

// autoTag puts one tag on its file, unless the owner answered for it or a
// rule put it there before; it says whether it did. The lock is held.
func (l *Library) autoTag(run time.Time, a c.TagAssignment) bool {
	key := fileTag{a.File, a.Tag}
	_, known := l.tags[a.Tag]
	have, on := l.assigned[a.File][a.Tag]
	_, before := l.autoTagged[key]
	if l.files[a.File] == nil || !known || before || (on && have.State != c.TagSuggested) {
		return false
	}
	l.autoTagged[key] = run
	a.State, a.UpdatedAt = c.TagConfirmed, l.Clock()
	a.Producers = append(slices.Clone(a.Producers), c.ProducerAutoTag)
	setAssigned(l, key, &a)
	return true
}

func (l *Library) AutoRuns(_ context.Context, tag c.TagID, limit int, nsfw c.NsfwChoice) ([]c.AutoRun, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	files := map[int64]int{}
	for key, run := range l.autoTagged {
		if key.tag == tag && c.RuleMade(l.assigned[key.file][tag]) && l.takes(nsfw, l.files[key.file]) {
			files[run.UnixNano()]++
		}
	}
	out := []c.AutoRun{}
	for _, at := range slices.Backward(slices.Sorted(maps.Keys(files))) {
		out = append(out, c.AutoRun{Tag: tag, At: time.Unix(0, at), Files: files[at]})
	}
	return conv.First(out, limit), nil
}

func (l *Library) TakeBackAutoRun(_ context.Context, step c.StepID, tag c.TagID, run time.Time) (files []c.FileID, err error) {
	defer l.changes.Told(c.AreaTags|c.AreaSuggestions|l.nsfwArea(tag), &err)
	err = l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		files = []c.FileID{}
		for key, at := range l.autoTagged {
			if key.tag == tag && at.Equal(run) && c.RuleMade(l.assigned[key.file][tag]) {
				files = append(files, key.file)
				delete(l.assigned[key.file], tag)
			}
		}
		slices.Sort(files)
		l.markDue(true, files...)
		return nil
	})
	return files, err
}
