package memlib

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// A tag's links (ADR 0036, board 111).

// TagLinks lists the links of the tags, in the owner's order; nil lists every tag's.
func (l *Library) TagLinks(_ context.Context, tags []c.TagID) (map[c.TagID][]c.TagLink, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.TagID][]c.TagLink{}
	for tag, links := range l.tagLinks {
		if len(links) > 0 && (tags == nil || slices.Contains(tags, tag)) {
			out[tag] = slices.Clone(links)
		}
	}
	return out, nil
}

// setTagLinks replaces a tag's links.
func (l *Library) setTagLinks(tag c.TagID, links []c.TagLink) error {
	clean, ok := c.CleanTagLinks(links)
	if !ok {
		return c.ErrBadTagLink
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return c.ErrNoRow
	}
	if len(clean) == 0 {
		delete(l.tagLinks, tag)
		return nil
	}
	l.tagLinks[tag] = clean
	return nil
}
