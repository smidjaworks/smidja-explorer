package memlib

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The tag manager's changes to the vocabulary (ADR 0034).

// DeleteAlias removes the alias with this text.
func (l *Library) DeleteAlias(_ context.Context, text string) error {
	return remove(l, l.aliases, text)
}

// DeleteTag removes a tag with its aliases and assignments.
func (l *Library) DeleteTag(_ context.Context, tag c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return ErrNotFound
	}
	l.dropTag(tag)
	return nil
}

// dropTag does what the foreign keys do in SQLite. The lock is held.
func (l *Library) dropTag(tag c.TagID) {
	delete(l.tags, tag)
	for text, id := range l.aliases {
		if id == tag {
			delete(l.aliases, text)
		}
	}
	for _, on := range l.assigned {
		delete(on, tag)
	}
	l.dropPairs(tag)
	for id, t := range l.tags {
		if t.Parent == tag {
			t.Parent = 0
			l.tags[id] = t
		}
	}
}

// DeleteEmptyTags deletes every tag that no file carries, confirmed or suggested.
func (l *Library) DeleteEmptyTags(_ context.Context) ([]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	used := map[c.TagID]bool{}
	for _, on := range l.assigned {
		for id, a := range on {
			if a.State == c.TagConfirmed || a.State == c.TagSuggested {
				used[id] = true
			}
		}
	}
	gone := []c.TagID{}
	for id := range l.tags {
		if !used[id] {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	for _, id := range gone {
		l.dropTag(id)
	}
	return gone, nil
}

// rank orders the states of a tag on a file for a merge.
func rank(s c.TagState) int {
	switch s {
	case c.TagConfirmed:
		return 2
	case c.TagRejected:
		return 1
	}
	return 0
}

// MergeTags folds from into into.
func (l *Library) MergeTags(_ context.Context, from, into c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	src, ok := l.tags[from]
	dst, found := l.tags[into]
	if !ok || !found || from == into {
		return ErrNotFound
	}
	l.mergeAssignments(from, into)
	l.mergeAliases(src, dst)
	l.mergeTagFields(src, dst)
	l.dropPairs(into)
	l.dropTag(from)
	return nil
}

// ---- the counts and pairs of the tag manager's second half (ADR 0045 §9) ----

// SuggestedCounts counts, per tag, the library files on disk that have it suggested.
func (l *Library) SuggestedCounts(_ context.Context) (map[c.TagID]int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.TagID]int{}
	for f, on := range l.assigned {
		if !l.mergedNow(f) {
			continue
		}
		for id, a := range on {
			if a.State == c.TagSuggested {
				out[id]++
			}
		}
	}
	return out, nil
}

func (l *Library) NotDuplicates(_ context.Context) ([]c.TagPair, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.TagPair, 0, len(l.notDupes))
	for p := range l.notDupes {
		out = append(out, p)
	}
	slices.SortFunc(out, func(x, y c.TagPair) int { return cmp.Or(cmp.Compare(x.A, y.A), cmp.Compare(x.B, y.B)) })
	return out, nil
}

func (l *Library) SetNotDuplicate(_ context.Context, p c.TagPair) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	p = c.NewTagPair(p.A, p.B)
	_, okA := l.tags[p.A]
	_, okB := l.tags[p.B]
	if p.A == p.B || !okA || !okB {
		return ErrNotFound
	}
	l.notDupes[p] = true
	return nil
}

// dropPairs forgets the pairs answered "Not the same" of a tag. The lock is held.
func (l *Library) dropPairs(tag c.TagID) {
	for p := range l.notDupes {
		if p.A == tag || p.B == tag {
			delete(l.notDupes, p)
		}
	}
}

// mergeAssignments moves the rows of from to into, the stronger state
// winning on a file that has both. The lock is held.
func (l *Library) mergeAssignments(from, into c.TagID) {
	for _, on := range l.assigned {
		a, ok := on[from]
		if !ok {
			continue
		}
		if b, both := on[into]; both && rank(a.State) <= rank(b.State) {
			continue
		}
		a.Tag = into
		on[into] = a
	}
}

// mergeAliases gives into the aliases and the name of from. The lock is held.
func (l *Library) mergeAliases(src, dst c.Tag) {
	for text, id := range l.aliases {
		if id == src.ID {
			l.aliases[text] = dst.ID
		}
	}
	text := tagkey.Alias(src.Name)
	if _, taken := l.aliases[text]; text != "" && !taken && text != tagkey.Alias(dst.Name) {
		l.aliases[text] = dst.ID
	}
}

// mergeTagFields keeps from's description and characters on into. The lock is held.
func (l *Library) mergeTagFields(src, dst c.Tag) {
	if dst.Description == "" {
		dst.Description = src.Description
		l.tags[dst.ID] = dst
	}
	if dst.Type != c.TagSeries {
		return
	}
	for id, t := range l.tags {
		if t.Parent == src.ID {
			t.Parent = dst.ID
			l.tags[id] = t
		}
	}
}
