package memlib

import (
	"context"
	"sort"
	"strings"

	c "reflib/internal/contracts"
)

// QueryIDs filters and sorts in memory. Text is matched as a plain substring
// of the file name, the note and the names of the file's tags; the real store
// uses a full-text index over more fields.
func (l *Library) QueryIDs(_ context.Context, q c.Query) ([]c.FileID, error) {
	if q.Semantic || q.SimilarTo != 0 || q.Sort == c.SortSimilarity {
		return nil, ErrUnsupported
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	inDirs := l.dirSet(q.Dirs, q.Recursive)
	states := map[c.TagState]bool{c.TagConfirmed: true}
	if len(q.TagStates) > 0 {
		states = map[c.TagState]bool{}
		for _, s := range q.TagStates {
			states[s] = true
		}
	}
	kinds := map[c.MediaKind]bool{}
	for _, k := range q.Kinds {
		kinds[k] = true
	}
	text := strings.ToLower(strings.TrimSpace(q.Text))

	has := func(f c.FileID, t c.TagID) bool {
		a, ok := l.assigned[f][t]
		return ok && states[a.State]
	}

	var hits []*c.File
	for _, f := range l.files {
		switch {
		case f.Missing != q.Missing:
		case inDirs != nil && !inDirs[f.Dir]:
		case len(kinds) > 0 && !kinds[f.Kind]:
		case q.Batch != 0 && l.inBatch[f.ID] != q.Batch:
		case q.Site != "" && !l.fromSite(f.ID, q.Site):
		case q.NeedsReview && !l.needsReview(f.ID):
		case !all(q.AllTags, func(t c.TagID) bool { return has(f.ID, t) }):
		case len(q.AnyTags) > 0 && !anyOf(q.AnyTags, func(t c.TagID) bool { return has(f.ID, t) }):
		case anyOf(q.NoTags, func(t c.TagID) bool { return has(f.ID, t) }):
		case text != "" && !l.matchesText(f, text):
		default:
			hits = append(hits, f)
		}
	}

	less := func(a, b *c.File) bool {
		switch q.Sort {
		case c.SortName:
			if x, y := strings.ToLower(a.Name), strings.ToLower(b.Name); x != y {
				return x < y
			}
		case c.SortSize:
			if a.Size != b.Size {
				return a.Size < b.Size
			}
		case c.SortModified:
			if !a.ModifiedAt.Equal(b.ModifiedAt) {
				return a.ModifiedAt.Before(b.ModifiedAt)
			}
		default:
			if !a.CreatedAt.Equal(b.CreatedAt) {
				return a.CreatedAt.Before(b.CreatedAt)
			}
		}
		return a.ID < b.ID // a fixed order for ties
	}
	sort.Slice(hits, func(i, j int) bool {
		if q.Ascending {
			return less(hits[i], hits[j])
		}
		return less(hits[j], hits[i])
	})

	ids := make([]c.FileID, len(hits))
	for i, f := range hits {
		ids[i] = f.ID
	}
	return ids, nil
}

// dirSet returns the folders a query covers, or nil for "every folder".
func (l *Library) dirSet(roots []c.DirID, recursive bool) map[c.DirID]bool {
	if len(roots) == 0 {
		return nil
	}
	set := map[c.DirID]bool{}
	for _, id := range roots {
		set[id] = true
	}
	if !recursive {
		return set
	}
	for id := range l.dirs {
		for up := id; up != 0; up = l.dirs[up].Parent {
			if set[up] {
				set[id] = true
				break
			}
		}
	}
	return set
}

func (l *Library) fromSite(f c.FileID, site string) bool {
	for _, sid := range l.links[f] {
		if strings.EqualFold(l.sources[sid].Site, site) {
			return true
		}
	}
	return false
}

func (l *Library) needsReview(f c.FileID) bool {
	for _, a := range l.assigned[f] {
		if a.State == c.TagSuggested {
			return true
		}
	}
	for _, r := range l.reviews {
		if r.File == f {
			return true
		}
	}
	return false
}

func (l *Library) matchesText(f *c.File, text string) bool {
	if strings.Contains(strings.ToLower(f.Name), text) || strings.Contains(strings.ToLower(f.Note), text) {
		return true
	}
	for id, a := range l.assigned[f.ID] {
		if a.State != c.TagRejected && strings.Contains(strings.ToLower(l.tags[id].Name), text) {
			return true
		}
	}
	return false
}

func all[T any](xs []T, ok func(T) bool) bool {
	for _, x := range xs {
		if !ok(x) {
			return false
		}
	}
	return true
}

func anyOf[T any](xs []T, ok func(T) bool) bool {
	for _, x := range xs {
		if ok(x) {
			return true
		}
	}
	return false
}
