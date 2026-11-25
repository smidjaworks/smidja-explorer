package memlib

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// The tag manager's changes to the vocabulary (ADR 0034).

// DeleteAlias removes the alias with this text.
func (l *Library) DeleteAlias(_ context.Context, text string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.aliases[text]; !ok {
		return ErrNotFound
	}
	delete(l.aliases, text)
	return nil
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
	for id, t := range l.tags {
		if t.Parent == tag {
			t.Parent = 0
			l.tags[id] = t
		}
	}
}

// DeleteEmptyTags deletes every tag that no file carries confirmed.
func (l *Library) DeleteEmptyTags(_ context.Context) ([]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	used := map[c.TagID]bool{}
	for _, on := range l.assigned {
		for id, a := range on {
			if a.State == c.TagConfirmed {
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
	l.dropTag(from)
	return nil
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
	text := c.NormalAlias(src.Name)
	if _, taken := l.aliases[text]; text != "" && !taken && text != c.NormalAlias(dst.Name) {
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
