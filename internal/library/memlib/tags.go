package memlib

import (
	"context"
	"sort"
	"strings"

	c "reflib/internal/contracts"
)

// Tags lists the tags of one type sorted by name; an empty type lists all.
func (l *Library) Tags(_ context.Context, t c.TagType) ([]c.Tag, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Tag{}
	for _, tag := range l.tags {
		if t == "" || tag.Type == t {
			out = append(out, tag)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// PutTag creates a tag, or updates the one with the given ID. Creating a tag
// whose type and name already exist returns the existing ID.
func (l *Library) PutTag(_ context.Context, t c.Tag) (c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t.ID != 0 {
		old, ok := l.tags[t.ID]
		if !ok {
			return 0, ErrNotFound
		}
		if other, found := l.named(t.Type, t.Name); found && other != t.ID {
			return 0, c.ErrTagTaken
		}
		t.Description = old.Description // changed only by SetTagDescription
		l.tags[t.ID] = t
		return t.ID, nil
	}
	if id, found := l.named(t.Type, t.Name); found {
		return id, nil
	}
	l.nextTag++
	t.ID = l.nextTag
	l.tags[t.ID] = t
	return t.ID, nil
}

// named finds the tag of a type with a name, in any case. The lock is held.
func (l *Library) named(t c.TagType, name string) (c.TagID, bool) {
	for id, old := range l.tags {
		if old.Type == t && strings.EqualFold(old.Name, name) {
			return id, true
		}
	}
	return 0, false
}

func (l *Library) PutAlias(_ context.Context, a c.Alias) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[a.Tag]; !ok {
		return ErrNotFound
	}
	l.aliases[a.Text] = a.Tag
	return nil
}

// Resolve looks a raw tag up by tag name and by alias, which makes the
// library usable as a contracts.AliasResolver in tests.
func (l *Library) Resolve(raw c.RawTag) (c.Tag, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	text := c.NormalAlias(raw.Text)
	if id, ok := l.aliases[text]; ok {
		return l.tags[id], true
	}
	for _, t := range l.tags {
		if strings.ToLower(t.Name) == text {
			return t, true
		}
	}
	return c.Tag{}, false
}

// Assignments returns a file's tags in every state, ordered by tag ID.
func (l *Library) Assignments(_ context.Context, file c.FileID) ([]c.TagAssignment, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.TagAssignment, 0, len(l.assigned[file]))
	for _, a := range l.assigned[file] {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tag < out[j].Tag })
	return out, nil
}

func (l *Library) ReplaceSuggestions(_ context.Context, file c.FileID, r c.MergeResult) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[file] == nil {
		return ErrNotFound
	}
	on := l.assigned[file]
	if on == nil {
		on = map[c.TagID]c.TagAssignment{}
		l.assigned[file] = on
	}
	for id, a := range on {
		if a.State == c.TagSuggested {
			delete(on, id)
		}
	}
	for id, item := range l.reviews {
		if item.File == file {
			delete(l.reviews, id)
		}
	}
	now := l.Clock()
	for _, a := range r.Assignments {
		if _, decided := on[a.Tag]; decided {
			continue // confirmed or rejected by the owner: never changed here
		}
		a.File, a.State = file, c.TagSuggested
		if a.UpdatedAt.IsZero() {
			a.UpdatedAt = now
		}
		on[a.Tag] = a
	}
	for _, item := range r.Review {
		l.nextRev++
		item.ID, item.File = l.nextRev, file
		l.reviews[item.ID] = item
	}
	return nil
}

func (l *Library) SetState(_ context.Context, files []c.FileID, tag c.TagID, s c.TagState) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return ErrNotFound
	}
	now := l.Clock()
	for _, f := range files {
		if l.files[f] == nil {
			continue
		}
		on := l.assigned[f]
		if on == nil {
			on = map[c.TagID]c.TagAssignment{}
			l.assigned[f] = on
		}
		a, existed := on[tag]
		a.File, a.Tag, a.State, a.UpdatedAt = f, tag, s, now
		if !existed {
			a.Confidence, a.Producers = 1, []string{c.ProducerManual}
		}
		on[tag] = a
	}
	return nil
}

// ReviewItems returns open items of one kind, oldest first; an empty kind
// returns every kind.
func (l *Library) ReviewItems(_ context.Context, kind c.ReviewKind, limit int) ([]c.ReviewItem, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.ReviewItem{}
	for _, item := range l.reviews {
		if kind == "" || item.Kind == kind {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (l *Library) ResolveReview(_ context.Context, id c.ReviewID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.reviews[id]; !ok {
		return ErrNotFound
	}
	delete(l.reviews, id)
	return nil
}

// TakeOff is the owner taking a tag off files by hand (ADR 0034).
func (l *Library) TakeOff(_ context.Context, files []c.FileID, tag c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return ErrNotFound
	}
	now := l.Clock()
	for _, f := range files {
		a, ok := l.assigned[f][tag]
		switch {
		case !ok:
		case c.OnlyTheOwner(a.Producers):
			delete(l.assigned[f], tag)
		default:
			a.State, a.UpdatedAt = c.TagRejected, now
			l.assigned[f][tag] = a
		}
	}
	return nil
}

// countConfirmed counts the confirmed tags of the files. The lock is held.
func (l *Library) countConfirmed(files []c.FileID) map[c.TagID]int {
	out := map[c.TagID]int{}
	seen := map[c.FileID]bool{}
	for _, f := range files {
		if seen[f] {
			continue
		}
		seen[f] = true
		for id, a := range l.assigned[f] {
			if a.State == c.TagConfirmed {
				out[id]++
			}
		}
	}
	return out
}

// CountTags says, for each tag, how many of the files carry it confirmed.
func (l *Library) CountTags(_ context.Context, files []c.FileID) (map[c.TagID]int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.countConfirmed(files), nil
}

// CountTagsIn counts the confirmed tags over the files a query matches.
func (l *Library) CountTagsIn(ctx context.Context, q c.Query) (map[c.TagID]int, error) {
	q.Order = nil
	ids, err := l.QueryIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.countConfirmed(ids), nil
}

// Aliases lists every alias, by text.
func (l *Library) Aliases(_ context.Context) ([]c.Alias, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Alias, 0, len(l.aliases))
	for text, tag := range l.aliases {
		out = append(out, c.Alias{Text: text, Tag: tag})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Text < out[j].Text })
	return out, nil
}

// SetTagDescription stores what an image with the tag shows.
func (l *Library) SetTagDescription(_ context.Context, tag c.TagID, text string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.tags[tag]
	if !ok {
		return ErrNotFound
	}
	t.Description = text
	l.tags[tag] = t
	return nil
}

// TagsOf lists the confirmed tags of each file, by tag ID.
func (l *Library) TagsOf(_ context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.FileID][]c.TagID{}
	for _, f := range files {
		if _, done := out[f]; done {
			continue
		}
		var on []c.TagID
		for id, a := range l.assigned[f] {
			if a.State == c.TagConfirmed {
				on = append(on, id)
			}
		}
		if len(on) > 0 {
			sort.Slice(on, func(i, j int) bool { return on[i] < on[j] })
			out[f] = on
		}
	}
	return out, nil
}
