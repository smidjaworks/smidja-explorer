package memlib

import (
	"cmp"
	"context"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strconv"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The classifier's rules and the tags due for a fit (ADR 0047 §8), the
// census of the taggers' names (§3), and the look-alike answers (§7).
//
// Where SQLite marks a tag due with triggers, this store finds the due
// tags itself, as it does for the search index: a tag's fingerprint is its
// description, its files confirmed (but by a rule) and rejected, its switch Recognise by
// face, its answers for faces and the marks made by hand; a tag whose
// fingerprint differs from the one its last fit was cleared at is due. A
// fingerprint seen for the first time takes the next
// mark, so the due tags come in the order they changed.

// classDue is what the store knows of each tag's fingerprint.
type classDue struct {
	seen  map[c.TagID]classSeen // the fingerprint last seen and the mark it took
	saved map[c.TagID]uint64    // the fingerprint a fit was cleared at
	bumps map[c.TagID]int       // marks made by MarkClassifierDue
	next  int64
}

type classSeen struct {
	print uint64
	mark  int64
}

func newClassDue() classDue {
	return classDue{seen: map[c.TagID]classSeen{}, saved: map[c.TagID]uint64{}, bumps: map[c.TagID]int{}}
}

// forget drops what is known of a tag that is gone.
func (d *classDue) forget(tag c.TagID) {
	delete(d.seen, tag)
	delete(d.saved, tag)
	delete(d.bumps, tag)
}

// classPrint is a tag's fingerprint. The lock is held.
func (l *Library) classPrint(tag c.TagID) uint64 {
	h := fnv.New64a()
	write := func(s string) {
		_, _ = h.Write([]byte(s))
		_, _ = h.Write([]byte{0})
	}
	write(l.tags[tag].Description)
	write(strconv.Itoa(l.classDue.bumps[tag]))
	for _, f := range l.sortedFiles() {
		if a, ok := l.assigned[f][tag]; ok && a.State != c.TagSuggested && !c.RuleMade(a) {
			write(strconv.FormatInt(int64(f), 10) + string(a.State))
		}
	}
	l.printFaces(tag, write)
	return h.Sum64()
}

// printFaces adds the tag's switch Recognise by face and its answers for
// faces to its fingerprint (ADR 0065); nothing for a tag with neither.
// The lock is held.
func (l *Library) printFaces(tag c.TagID, write func(string)) {
	if l.tags[tag].ByFace {
		write("by face")
	}
	for _, f := range l.facesWhere(func(k faceKey) bool { return k.tag == tag }) {
		write(fmt.Sprint(f.File, f.Box, f.Answer))
	}
}

// blankPrint is the fingerprint of a tag with nothing to fit: no
// description, no examples, no marks. A tag never fitted is cleared at it.
func blankPrint() uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte("0"))
	_, _ = h.Write([]byte{0})
	return h.Sum64()
}

// observe takes in every tag's fingerprint; one that changed takes a new
// mark. The lock is held.
func (l *Library) observe() {
	for _, tag := range slices.Sorted(maps.Keys(l.tags)) {
		p := l.classPrint(tag)
		if s, ok := l.classDue.seen[tag]; !ok || s.print != p {
			l.classDue.next++
			l.classDue.seen[tag] = classSeen{print: p, mark: l.classDue.next}
		}
	}
}

// classIsDue says whether a tag's fingerprint differs from the one its
// last fit was cleared at. The lock is held, after observe.
func (l *Library) classIsDue(tag c.TagID) bool {
	saved, ok := l.classDue.saved[tag]
	if !ok {
		saved = blankPrint()
	}
	return l.classDue.seen[tag].print != saved
}

func (l *Library) MarkClassifierDue(_ context.Context, tags []c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, t := range tags {
		if _, ok := l.tags[t]; ok {
			l.classDue.bumps[t]++
		}
	}
	return nil
}

func (l *Library) ClassifierDue(_ context.Context, limit int) ([]c.ClassifierTicket, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.observe()
	out := []c.ClassifierTicket{}
	for tag, s := range l.classDue.seen {
		if l.tags[tag].ID != 0 && l.classIsDue(tag) {
			out = append(out, c.ClassifierTicket{Tag: tag, Mark: s.mark})
		}
	}
	slices.SortFunc(out, func(a, b c.ClassifierTicket) int { return cmp.Compare(a.Mark, b.Mark) })
	return conv.First(out, limit), nil
}

func (l *Library) ClearClassifierDue(_ context.Context, t c.ClassifierTicket) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.observe()
	if s, ok := l.classDue.seen[t.Tag]; ok && s.mark == t.Mark {
		l.classDue.saved[t.Tag] = s.print
	}
	return nil
}

func (l *Library) PutClassifierRule(_ context.Context, r c.ClassifierRule) (err error) {
	defer l.changes.Told(c.AreaRules, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[r.Tag]; !ok {
		return c.ErrNoRow
	}
	r.Weights = slices.Clone(r.Weights)
	l.rules[ruleKey{r.Tag, r.Model}] = r
	return nil
}

func (l *Library) DeleteClassifierRule(_ context.Context, tag c.TagID, model string) (err error) {
	defer l.changes.Told(c.AreaRules, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.rules, ruleKey{tag, model})
	return nil
}

func (l *Library) ClassifierRules(_ context.Context, model string) ([]c.ClassifierRule, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.ClassifierRule{}
	for k, r := range l.rules {
		if k.model == model {
			r.Weights = slices.Clone(r.Weights)
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b c.ClassifierRule) int { return cmp.Compare(a.Tag, b.Tag) })
	return out, nil
}

// ---- the census ----

func (l *Library) ReplaceCensus(_ context.Context, files map[string]int, due []c.FileID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.census = maps.Clone(files)
	if l.census == nil {
		l.census = map[string]int{}
	}
	l.markDue(false, due...)
	return nil
}

func (l *Library) CensusCounts(_ context.Context, keys []string) (map[string]int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]int{}
	for _, k := range keys {
		if n, ok := l.census[k]; ok {
			out[k] = n
		}
	}
	return out, nil
}

// gated leaves out the review items waiting for the census whose key is on
// fewer than CensusMin files. The lock is held.
func (l *Library) gated(items []c.ReviewItem) []c.ReviewItem {
	return slices.DeleteFunc(slices.Clone(items), func(item c.ReviewItem) bool {
		return c.CensusGated(item) && l.census[item.Key] < c.CensusMin
	})
}

func (l *Library) EvidenceAfter(_ context.Context, producer string, after c.FileID, limit int) ([]c.Evidence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	byFile := map[c.FileID][]c.Evidence{}
	for _, e := range l.evidence {
		if e.Producer == producer && e.File > after {
			byFile[e.File] = append(byFile[e.File], e)
		}
	}
	out := []c.Evidence{}
	for _, f := range conv.First(slices.Sorted(maps.Keys(byFile)), limit) {
		rows := byFile[f]
		slices.SortFunc(rows, func(a, b c.Evidence) int { return cmp.Compare(a.ID, b.ID) })
		out = append(out, rows...)
	}
	return out, nil
}

// ---- look-alike answers ----

func (l *Library) DismissLookalikes(_ context.Context, step c.StepID, anchor c.FileID, files []c.FileID) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		for _, f := range append([]c.FileID{anchor}, files...) {
			if l.files[f] == nil {
				return c.ErrNoRow
			}
		}
		for _, f := range files {
			if f != anchor {
				l.lookalikes[c.LookalikePair{File: f, Anchor: anchor}] = true
			}
		}
		return nil
	})
}

func (l *Library) LookalikeDismissed(_ context.Context, files []c.FileID) ([]c.LookalikePair, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.LookalikePair{}
	for p := range l.lookalikes {
		if len(files) == 0 || slices.Contains(files, p.File) || slices.Contains(files, p.Anchor) {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b c.LookalikePair) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Anchor, b.Anchor))
	})
	return out, nil
}

// anchorsOf are the anchors a file was taken out of a group with, by ID.
// The lock is held.
func (l *Library) anchorsOf(id c.FileID) []c.FileID {
	out := []c.FileID{}
	for p := range l.lookalikes {
		if p.File == id {
			out = append(out, p.Anchor)
		}
	}
	slices.Sort(out)
	return out
}
