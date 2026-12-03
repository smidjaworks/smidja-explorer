package memlib

import (
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The copies of imports from a folder waiting for their tags (ADR 0052 §3).

func (l *Library) PutImportTaggings(_ context.Context, copies []c.ImportTagging) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, cp := range copies {
		if len(cp.Tags) == 0 {
			continue
		}
		if l.taggings == nil {
			l.taggings = map[string]map[c.TagID]bool{}
		}
		tags := l.taggings[cp.Path]
		if tags == nil {
			tags = map[c.TagID]bool{}
			l.taggings[cp.Path] = tags
		}
		for _, t := range cp.Tags {
			if _, ok := l.tags[t]; ok { // a tag that does not exist is skipped
				tags[t] = true
			}
		}
		if len(tags) == 0 {
			delete(l.taggings, cp.Path)
		}
	}
	return nil
}

// moveTaggings has the copies that wait for from wait for into; nil into
// drops them, as the foreign key does. The lock is held.
func (l *Library) moveTaggings(from c.TagID, into *c.TagID) {
	for path, tags := range l.taggings {
		if !tags[from] {
			continue
		}
		delete(tags, from)
		if into != nil {
			tags[*into] = true
		}
		if len(tags) == 0 {
			delete(l.taggings, path)
		}
	}
}

func (l *Library) ImportTaggings(context.Context) ([]c.ImportTagging, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.ImportTagging, 0, len(l.taggings))
	for _, path := range slices.Sorted(maps.Keys(l.taggings)) {
		out = append(out, c.ImportTagging{Path: path, Tags: slices.Sorted(maps.Keys(l.taggings[path]))})
	}
	return out, nil
}

func (l *Library) DropImportTaggings(_ context.Context, paths []string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, p := range paths {
		delete(l.taggings, p)
	}
	return nil
}
