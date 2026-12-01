package memlib

import (
	"context"

	c "reflib/internal/contracts"
)

// The medium filter (board 58): a file's medium is its medium tag
// confirmed, or suggested while it has none confirmed.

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
	return suggested
}

// hasMedium says the file's medium is one of the tags. The lock is held.
func (l *Library) hasMedium(f c.FileID, tags []c.TagID) bool {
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
func (m *matcher) media(f c.FileID) bool {
	if len(m.q.Media) > 0 && !m.l.hasMedium(f, m.q.Media) {
		return false
	}
	return len(m.q.NoMedia) == 0 || !m.l.hasMedium(f, m.q.NoMedia)
}

// CountMediaIn counts, for each set of medium tags, the files a query
// matches whose medium is one of them.
func (l *Library) CountMediaIn(ctx context.Context, q c.Query, sets [][]c.TagID) ([]int, error) {
	q.Order = nil
	ids, err := l.QueryIDs(ctx, q)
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
