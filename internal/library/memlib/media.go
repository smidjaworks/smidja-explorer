package memlib

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// The medium filter (board 58): a file's medium is its medium tag
// confirmed or, while it has none confirmed, suggested or Not sure, as
// "Tags in this view" counts a tag (board 53).

// mediaOf is the file's media as the filter reads them. The lock is held.
func (l *Library) mediaOf(f c.FileID) []c.TagID {
	var confirmed, suggested []c.TagID
	for id, a := range l.assigned[f] {
		if l.tags[id].Type != c.TagMedium {
			continue
		}
		switch a.State {
		case c.TagConfirmed:
			confirmed = append(confirmed, id)
		case c.TagSuggested:
			suggested = append(suggested, id)
		default:
		}
	}
	if len(confirmed) > 0 {
		return confirmed
	}
	return append(suggested, l.unsureMedia(f)...)
}

// unsureMedia are the medium tags of the file's Not sure items, but for a
// tag the file has a row of. The lock is held.
func (l *Library) unsureMedia(f c.FileID) []c.TagID {
	var out []c.TagID
	for _, r := range l.reviews {
		tag, ok := unsureTag(r)
		if !ok || r.File != f || l.tags[tag].Type != c.TagMedium {
			continue
		}
		if _, has := l.assigned[f][tag]; !has {
			out = append(out, tag)
		}
	}
	return out
}

// hasMedium says the file's medium is one of the tags; never for a file
// whose kind is its medium. The lock is held.
func (l *Library) hasMedium(f c.FileID, tags []c.TagID) bool {
	if file := l.files[f]; file != nil && file.Kind.OwnMedium() {
		return false
	}
	for _, m := range l.mediaOf(f) {
		for _, t := range tags {
			if m == t {
				return true
			}
		}
	}
	return false
}

// media: the media the file must have one of, and those it must have none of.
func (m *matcher) media(f *c.File) bool {
	asked := len(m.q.Media)+len(m.q.MediaKinds) > 0
	if asked && !slices.Contains(m.q.MediaKinds, f.Kind) && !m.l.hasMedium(f.ID, m.q.Media) {
		return false
	}
	return !slices.Contains(m.q.NoMediaKinds, f.Kind) && !m.l.hasMedium(f.ID, m.q.NoMedia)
}

// CountMediaIn counts, for each set of medium tags, the files a query
// matches whose medium is one of them.
func (l *Library) CountMediaIn(ctx context.Context, q c.Query, sets [][]c.TagID) ([]int, error) {
	ids, err := l.matchingIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]int, len(sets))
	for _, f := range ids {
		for i, set := range sets {
			if l.hasMedium(f, set) {
				out[i]++
			}
		}
	}
	return out, nil
}
