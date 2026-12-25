package memlib

import (
	"cmp"
	"context"
	"slices"
	"sort"
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/tags/tagkey"
)

// QueryIDs filters and sorts in memory. Words are matched in the name, as
// any part of it, and in the in-memory index (search.go), as SQLite does.
func (l *Library) QueryIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	dated, err := l.QueryDated(ctx, q)
	if err != nil {
		return nil, err
	}
	ids := make([]c.FileID, len(dated))
	for i, d := range dated {
		ids[i] = d.ID
	}
	return ids, nil
}

// CountQuery counts the files QueryIDs lists.
func (l *Library) CountQuery(ctx context.Context, q c.Query) (int, error) {
	ids, err := l.matchingIDs(ctx, q)
	return len(ids), err
}

// matchingIDs lists the files a query matches in no set order: the query's
// order is not read, so a count or a scope takes any order.
func (l *Library) matchingIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	q.Order = nil
	return l.QueryIDs(ctx, q)
}

// QueryDated is QueryIDs with the date of the order's first key beside
// each file; zero when that key is not a date.
func (l *Library) QueryDated(_ context.Context, q c.Query) ([]c.DatedFile, error) {
	if q.Semantic || q.SimilarTo != 0 || q.Sorts(c.SortSimilarity) {
		return nil, c.ErrNotSupported
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	hits := l.hits(q)
	order := q.Ordered()
	scores := l.orderScores(q, order[0].Key, hits)
	sort.Slice(hits, func(i, j int) bool { return before(order, scores, hits[i], hits[j]) })
	return dated(hits, q.DateKey()), nil
}

// hits are the files the query matches, in no order. The lock is held.
func (l *Library) hits(q c.Query) []*c.File {
	m := l.newMatcher(q)
	var hits []*c.File
	for _, f := range l.files {
		if m.matches(f) {
			hits = append(hits, f)
		}
	}
	return hits
}

// orderScores are the scores an order by key sorts by: the match's or the
// collection's positions; nil for an order by the files' own fields. The
// lock is held.
func (l *Library) orderScores(q c.Query, key c.SortKey, hits []*c.File) map[c.FileID]float64 {
	switch key {
	case c.SortMatch:
		switch {
		case q.Ranked():
			return l.rankScores(q.Words)
		case q.Coloured():
			return l.coverScores(hits, q.Colours)
		}
		return l.personScores(hits, q.People)
	case c.SortPosition:
		return l.positions(q.Collection)
	}
	return nil
}

// dated is the files with the date of key beside each; zero when key is
// not a date.
func dated(hits []*c.File, key c.SortKey) []c.DatedFile {
	out := make([]c.DatedFile, len(hits))
	for i, f := range hits {
		out[i] = c.DatedFile{ID: f.ID}
		switch key {
		case c.SortCreated:
			out[i].At = f.CreatedAt
		case c.SortModified:
			out[i].At = f.ModifiedAt
		}
	}
	return out
}

// matcher is a Query prepared for testing one file after another.
type matcher struct {
	l      *Library
	q      c.Query
	dirs   map[c.DirID]bool // nil = every folder
	states map[c.TagState]bool
	kinds  map[c.MediaKind]bool
	only   map[c.FileID]bool // nil = every file
}

func (l *Library) newMatcher(q c.Query) *matcher {
	m := &matcher{
		l:      l,
		q:      q,
		dirs:   l.dirSet(q),
		states: map[c.TagState]bool{},
		kinds:  map[c.MediaKind]bool{},
	}
	for _, s := range q.TagStates {
		m.states[s] = true
	}
	if len(m.states) == 0 {
		m.states[c.TagConfirmed] = true
	}
	if len(q.Only) > 0 {
		m.only = map[c.FileID]bool{}
		for _, f := range q.Only {
			m.only[f] = true
		}
	}
	for _, k := range q.Kinds {
		m.kinds[k] = true
	}
	return m
}

func (m *matcher) matches(f *c.File) bool {
	return m.place(f) && m.tags(f.ID) && m.media(f) && m.rest(f) && sizes(f, m.q)
}

// place: which folder, which kind, present or missing.
func (m *matcher) place(f *c.File) bool {
	switch {
	case f.Missing != m.q.Missing && m.q.Collection == 0, !f.DeletedAt.IsZero(), f.Hidden && !m.q.ShowHidden:
	case m.q.Collection != 0 && !m.l.inCollectionNow(m.q.Collection, f.ID):
	case !m.inFolders(f.Dir), !m.l.takes(m.q.Nsfw, f):
	case !m.isOf(f):
	case m.only != nil && !m.only[f.ID]:
	case m.q.Unprobed && f.Probed:
	case !m.q.AppFiles && c.IsAppMetaFile(f.Name):
	default:
		return true
	}
	return false
}

// isOf: of the kinds and the extensions asked for.
func (m *matcher) isOf(f *c.File) bool {
	return (len(m.kinds) == 0 || m.kinds[f.Kind]) &&
		(len(m.q.Exts) == 0 || slices.Contains(m.q.Exts, c.FileExt(f.Name)))
}

// inFolders: in the folders asked for (outside a collection), and not
// below one left out.
func (m *matcher) inFolders(dir c.DirID) bool {
	if m.q.Collection == 0 && m.dirs != nil && !m.dirs[dir] {
		return false
	}
	return !m.l.under(dir, m.q.NotUnder)
}

func (m *matcher) tags(f c.FileID) bool {
	has := func(t c.TagID) bool {
		a, ok := m.l.assigned[f][t]
		return ok && m.states[a.State] && (!m.q.OwnersOnly || !c.RuleMade(a))
	}
	switch {
	case !all(m.q.AllTags, has):
	case len(m.q.AnyTags) > 0 && !anyOf(m.q.AnyTags, has):
	case !all(m.q.TagSets, func(set []c.TagID) bool { return anyOf(set, has) }):
	case anyOf(m.q.NoTags, has):
	case !all(m.q.SuggestedTags, func(t c.TagID) bool { return m.l.suggestedOrConfirmed(f, t) }):
	case !m.l.people(f, m.q):
	default:
		return true
	}
	return false
}

// suggestedOrConfirmed says the file has the tag confirmed or suggested, or
// as a Not sure item the owner did not reject.
func (l *Library) suggestedOrConfirmed(f c.FileID, tag c.TagID) bool {
	if a, ok := l.assigned[f][tag]; ok {
		return a.State == c.TagConfirmed || a.State == c.TagSuggested
	}
	for _, r := range l.reviews {
		if t, ok := unsureTag(r); ok && r.File == f && t == tag {
			return true
		}
	}
	return false
}

// sequenced: the sequence: terms, and a later step left out while the
// sequences are folded.
func (m *matcher) sequenced(id c.FileID) bool {
	return m.l.inSequences(id, m.q.Sequences) && (!m.q.FoldSequences || !m.laterStep(id))
}

// grouped: a part left out while the file groups are folded.
func (m *matcher) grouped(f *c.File) bool { return m.q.Folds() && m.l.folded(f, m.q.ShowHidden) }

// rest: batch, site, review and words.
func (m *matcher) rest(f *c.File) bool {
	switch {
	case (m.q.Batch != 0 || m.q.Site != "" || m.q.WholeLibrary) && !m.l.isLibrary(f.Dir): // sites and batches cover the library folders only
		return false
	case m.q.Batch != 0 && m.l.inBatch[f.ID] != m.q.Batch:
	case m.q.Site != "" && !m.l.fromSite(f.ID, m.q.Site):
	case m.q.NeedsReview && !m.l.needsReview(f.ID):
	case !m.sequenced(f.ID) || m.grouped(f):
	case !m.l.matchesWords(f, m.q.Words, m.q.Folds()):
	case !m.l.colours(f.ID, m.q.Colours):
	default:
		return true
	}
	return false
}

// before orders two files by each key in turn, then by the ID in the
// direction of the last key, as the SQLite store does.
func before(order []c.SortBy, scores map[c.FileID]float64, a, b *c.File) bool {
	for _, by := range order {
		if by.Key == c.SortPixels {
			if n := comparePixels(a, b, by.Ascending); n != 0 {
				return n < 0
			}
			continue
		}
		n := compare(by.Key, a, b)
		if by.Key == c.SortMatch || by.Key == c.SortPosition {
			n = cmp.Compare(scores[a.ID], scores[b.ID]) // no score sorts as the worst, as NULL does in SQLite
		}
		if n != 0 {
			return (n < 0) == by.Ascending
		}
	}
	return (a.ID < b.ID) == order[len(order)-1].Ascending
}

// compare is negative when a sorts before b in ascending order, 0 when the key ties.
func compare(key c.SortKey, a, b *c.File) int {
	switch key {
	case c.SortName:
		return strings.Compare(c.NameKey(a.Name), c.NameKey(b.Name))
	case c.SortSize:
		return cmp.Compare(a.Size, b.Size)
	case c.SortModified:
		return a.ModifiedAt.Compare(b.ModifiedAt)
	case c.SortKind:
		return strings.Compare(string(a.Kind), string(b.Kind))
	case c.SortExt:
		return strings.Compare(c.FileExt(a.Name), c.FileExt(b.Name))
	default:
		return a.CreatedAt.Compare(b.CreatedAt)
	}
}

// dirSet returns the folders a query covers, or nil for "every folder".
func (l *Library) dirSet(q c.Query) map[c.DirID]bool {
	if len(q.Dirs) == 0 || q.WholeLibrary {
		return nil
	}
	roots := map[c.DirID]bool{}
	for _, id := range q.Dirs {
		roots[id] = true
	}
	if !q.Recursive {
		return roots
	}
	set := map[c.DirID]bool{}
	for id := range l.dirs {
		for up := id; up != 0; up = l.dirs[up].Parent {
			if roots[up] {
				set[id] = true
				break
			}
			if cutOff(l.dirs[up], q) {
				break
			}
		}
	}
	for id := range roots {
		set[id] = true
	}
	return set
}

// under says a folder is one of roots or below one of them.
func (l *Library) under(id c.DirID, roots []c.DirID) bool {
	if len(roots) == 0 {
		return false
	}
	for up := id; up != 0; {
		if slices.Contains(roots, up) {
			return true
		}
		d := l.dirs[up]
		if d == nil {
			return false
		}
		up = d.Parent
	}
	return false
}

// cutOff reports whether a folder below the roots of a recursive query
// leaves itself and what is below it out: an excluded folder with
// InLibrary, a hidden one without ShowHidden.
func cutOff(d *dir, q c.Query) bool {
	excluded := q.InLibrary && d.Excluded != "" && !d.own
	return excluded || (d.Hidden && !q.ShowHidden)
}

func (l *Library) fromSite(f c.FileID, site string) bool {
	if site == c.SiteUnknown {
		r, ok := l.reads[f]
		return ok && r.Site == ""
	}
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

// inSequences says the file fits each sequence: term, as sqlitelib's
// bySequences.
func (l *Library) inSequences(f c.FileID, terms []c.SequenceTerm) bool {
	for _, t := range terms {
		if l.inSequence(f, t) == t.Negated {
			return false
		}
	}
	return true
}

// inSequence says the file is a step, not only offered, of a sequence
// that is not a maybe, of the term's state and name.
func (l *Library) inSequence(f c.FileID, t c.SequenceTerm) bool {
	st, ok := l.seqSteps[f]
	if !ok || st.Offered {
		return false
	}
	row := l.sequences[st.Seq]
	return !row.Maybe && (t.State == "" || row.State == t.State) && (t.Name == "" || tagkey.Fold(row.Name) == tagkey.Fold(t.Name))
}

// laterStep says the file is a step of a confirmed sequence after another
// of its steps on disk, neither offered, as sqlitelib's laterStep; one
// folded into a group has no tile to be under.
func (m *matcher) laterStep(f c.FileID) bool {
	l := m.l
	me, ok := l.seqSteps[f]
	if !ok || me.Offered || l.sequences[me.Seq].State != c.SequenceConfirmed {
		return false
	}
	for id, st := range l.seqSteps {
		other := l.files[id]
		if st.Seq == me.Seq && !st.Offered && st.Position < me.Position && other != nil && other.DeletedAt.IsZero() && !other.Missing && !m.grouped(other) {
			return true
		}
	}
	return false
}
