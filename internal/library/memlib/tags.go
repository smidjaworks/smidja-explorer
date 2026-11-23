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
		if _, ok := l.tags[t.ID]; !ok {
			return 0, ErrNotFound
		}
		l.tags[t.ID] = t
		return t.ID, nil
	}
	for id, old := range l.tags {
		if old.Type == t.Type && strings.EqualFold(old.Name, t.Name) {
			return id, nil
		}
	}
	l.nextTag++
	t.ID = l.nextTag
	l.tags[t.ID] = t
	return t.ID, nil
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
	text := strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(raw.Text), "#"), "_", " "))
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
