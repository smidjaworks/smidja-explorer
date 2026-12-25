package memlib

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The merge of phase 3 (ADR 0045 §6, §7): due files, inputs, results, the
// review screen's groups and answers, and the ignored names.

// dueMark is a file's mark for the merge.
type dueMark struct {
	seq   int64
	front bool
}

// markDue marks the files due in the order of their IDs; unknown ones are
// left out. The lock is held.
func (l *Library) markDue(front bool, ids ...c.FileID) {
	if l.due == nil {
		l.due = map[c.FileID]dueMark{}
	}
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if l.files[id] == nil {
			continue
		}
		l.nextDue++
		l.due[id] = dueMark{seq: l.nextDue, front: front || l.due[id].front}
	}
}

func (l *Library) MarkMergeDue(_ context.Context, files []c.FileID, front bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.markDue(front, files...)
	return nil
}

func (l *Library) MarkAllMergeDue(_ context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range l.sortedFiles() {
		if l.counted(id) {
			l.markDue(false, id)
		}
	}
	return nil
}

// sortedFiles is every file's ID, in order. The lock is held.
func (l *Library) sortedFiles() []c.FileID {
	ids := make([]c.FileID, 0, len(l.files))
	for id := range l.files {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// counted says whether the counts and the merge take a file: on disk, not
// deleted, in a library folder (sqlitelib's countedFile). The lock is held.
func (l *Library) counted(id c.FileID) bool {
	f := l.files[id]
	return f != nil && !f.Missing && f.DeletedAt.IsZero() && l.inLibrary(id)
}

func (l *Library) MarkMergeDueFor(_ context.Context, tags []c.TagID, keys []string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.markDueFor(tags, keys)
	return nil
}

// markDueFor marks the files the tags and keys touch due, first. The lock
// is held.
func (l *Library) markDueFor(tags []c.TagID, keys []string) {
	touched := l.touchedBy(tags, keys)
	for _, id := range l.sortedFiles() {
		if touched[id] {
			l.markDue(true, id)
		}
	}
}

// touchedBy are the files with a suggestion or an open item of the tags, or
// a new name of the keys. The lock is held.
func (l *Library) touchedBy(tags []c.TagID, keys []string) map[c.FileID]bool {
	touched := map[c.FileID]bool{}
	for f, on := range l.assigned {
		for _, t := range tags {
			if a, ok := on[t]; ok && a.State == c.TagSuggested {
				touched[f] = true
			}
		}
	}
	for _, item := range l.reviews {
		if namesTag(item, tags) || (item.Kind == c.ReviewUnresolved && slices.Contains(keys, item.Key)) {
			touched[item.File] = true
		}
	}
	return touched
}

// namesTag says whether an unsure or conflict item names one of the tags.
func namesTag(item c.ReviewItem, tags []c.TagID) bool {
	if item.Kind != c.ReviewUnsure && item.Kind != c.ReviewConflict {
		return false
	}
	for _, t := range tags {
		if strings.Contains(item.Key, c.ReviewKey([]c.TagID{t})) {
			return true
		}
	}
	return false
}

func (l *Library) IsMergeDue(_ context.Context, file c.FileID) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, marked := l.due[file]
	return marked && l.counted(file), nil
}

func (l *Library) CountMergeDue(context.Context) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for id := range l.due {
		if l.counted(id) {
			n++
		}
	}
	return n, nil
}

func (l *Library) MergeDue(_ context.Context, limit int) ([]c.MergeTicket, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	all := make([]c.MergeTicket, 0, len(l.due))
	for id, m := range l.due {
		if !l.counted(id) {
			delete(l.due, id)
			continue
		}
		all = append(all, c.MergeTicket{File: id, Mark: m.seq})
	}
	slices.SortFunc(all, func(a, b c.MergeTicket) int {
		fa, fb := l.due[a.File].front, l.due[b.File].front
		if fa != fb {
			if fa {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Mark, b.Mark)
	})
	return conv.First(all, limit), nil
}

func (l *Library) MergeInputs(_ context.Context, files []c.FileID) ([]c.MergeInput, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.MergeInput{}
	for _, id := range files {
		if l.files[id] == nil {
			continue
		}
		in := c.MergeInput{File: id, Kind: l.files[id].Kind, Evidence: []c.Evidence{}, Decided: []c.TagAssignment{}}
		for _, e := range l.evidence {
			if e.File == id {
				in.Evidence = append(in.Evidence, e)
			}
		}
		for _, a := range l.sortedAssigned(id) {
			if a.State != c.TagSuggested {
				in.Decided = append(in.Decided, a)
			}
		}
		out = append(out, in)
	}
	return out, nil
}

// sortedAssigned is a file's tags in every state, by tag. The lock is held.
func (l *Library) sortedAssigned(file c.FileID) []c.TagAssignment {
	out := make([]c.TagAssignment, 0, len(l.assigned[file]))
	for _, a := range l.assigned[file] {
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b c.TagAssignment) int { return cmp.Compare(a.Tag, b.Tag) })
	return out
}

func (l *Library) SaveMerges(_ context.Context, out []c.MergeOutput) (_ []c.FileID, err error) {
	defer l.changes.Told(c.AreaSuggestions|c.AreaReview, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	changed := []c.FileID{}
	for _, o := range out {
		if l.files[o.File] == nil {
			continue
		}
		before := l.shapeOf(o.File)
		l.replaceMerge(o.File, o.Result)
		if l.shapeOf(o.File) != before {
			changed = append(changed, o.File)
		}
		if m, ok := l.due[o.File]; ok && m.seq == o.Mark {
			delete(l.due, o.File)
		}
	}
	slices.Sort(changed)
	return slices.Compact(changed), nil
}

// shapeOf is what the merge left on a file, to compare two merges by. The
// lock is held.
func (l *Library) shapeOf(file c.FileID) string {
	type shaped struct {
		Tag        c.TagID
		Confidence float32
		Producers  []string
	}
	var s struct {
		Suggested []shaped
		Items     []c.ReviewItem
	}
	for _, a := range l.sortedAssigned(file) {
		if a.State == c.TagSuggested {
			s.Suggested = append(s.Suggested, shaped{a.Tag, a.Confidence, a.Producers})
		}
	}
	for _, item := range l.itemsOf(file) {
		if item.Kind.Merged() {
			item.ID = 0
			s.Items = append(s.Items, item)
		}
	}
	slices.SortFunc(s.Items, func(a, b c.ReviewItem) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Key, b.Key))
	})
	b, _ := json.Marshal(s)
	return string(b)
}

// itemsOf is a file's review items, by ID. The lock is held.
func (l *Library) itemsOf(file c.FileID) []c.ReviewItem {
	out := []c.ReviewItem{}
	for _, item := range l.reviews {
		if item.File == file {
			out = append(out, item)
		}
	}
	slices.SortFunc(out, func(a, b c.ReviewItem) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// replaceMerge swaps a file's suggested rows and review items (but the
// kept ones: new_tag, recheck) for the result's. The lock is held.
func (l *Library) replaceMerge(file c.FileID, r c.MergeResult) {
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
		if item.File == file && item.Kind.Merged() {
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
	for _, item := range l.gated(r.Review) {
		l.nextRev++
		item.ID, item.File = l.nextRev, file
		l.reviews[item.ID] = item
	}
}

// ---- the review screen ----

func (l *Library) ReviewCounts(_ context.Context, nsfw c.NsfwChoice) (c.ReviewCounts, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out c.ReviewCounts
	waiting := map[c.FileID]bool{}
	l.countSuggested(&out, waiting, nsfw)
	l.countItems(&out, waiting, nsfw)
	out.Files = len(waiting)
	for _, g := range l.groups(c.ReviewUnresolved, nsfw) {
		if g.Site != "" {
			out.NewNamesFromSites++
		}
	}
	return out, nil
}

// countSuggested counts the suggested tags of the counted files, marking
// those files waiting. The lock is held.
func (l *Library) countSuggested(out *c.ReviewCounts, waiting map[c.FileID]bool, nsfw c.NsfwChoice) {
	for f, on := range l.assigned {
		if !l.countedAs(f, nsfw) {
			continue
		}
		for _, a := range on {
			if a.State == c.TagSuggested {
				out.Suggested++
				waiting[f] = true
			}
		}
	}
}

// countItems counts the review items of the counted files by kind, and
// the new names once each, marking those files waiting. The lock is held.
func (l *Library) countItems(out *c.ReviewCounts, waiting map[c.FileID]bool, nsfw c.NsfwChoice) {
	names := map[string]bool{}
	for _, item := range l.reviews {
		if !l.countedAs(item.File, nsfw) || item.Kind == c.ReviewNewTag {
			continue
		}
		waiting[item.File] = true
		switch item.Kind {
		case c.ReviewUnsure:
			out.Unsure++
		case c.ReviewConflict:
			out.Conflicts++
		case c.ReviewUnresolved:
			names[item.Key] = true
		case c.ReviewRecheck:
			out.Recheck++
		}
	}
	out.NewNames = len(names)
}

func (l *Library) ReviewGroups(_ context.Context, kind c.ReviewKind, f c.ReviewFilter, offset, limit int) ([]c.ReviewGroup, int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	groups := l.groups(kind, f.Nsfw)
	if f.FromSites {
		groups = slices.DeleteFunc(groups, func(g c.ReviewGroup) bool { return g.Site == "" })
	}
	if f.Site != "" || len(f.From) > 0 {
		kept := l.filteredKeys(kind, f)
		groups = slices.DeleteFunc(groups, func(g c.ReviewGroup) bool { return !kept[g.Key] })
	}
	slices.SortFunc(groups, func(a, b c.ReviewGroup) int {
		if a.Files != b.Files {
			return cmp.Compare(b.Files, a.Files)
		}
		if kind == c.ReviewSuggested {
			return cmp.Compare(c.ReviewKeyTags(a.Key)[0], c.ReviewKeyTags(b.Key)[0])
		}
		return cmp.Compare(a.Key, b.Key)
	})
	return conv.Window(groups, offset, limit), len(groups), nil
}

// groups is every group of one kind, unsorted. The lock is held.
func (l *Library) groups(kind c.ReviewKind, nsfw c.NsfwChoice) []c.ReviewGroup {
	t := groupTally{l: l, kind: kind, byKey: map[string]*c.ReviewGroup{}, sums: map[string]float64{}, sites: map[string]map[string]int{}}
	for _, e := range l.entries(kind, "", nsfw) {
		if kind == c.ReviewSuggested {
			t.add(e, l.tags[c.ReviewKeyTags(e.key)[0]].Type, "", "")
			continue
		}
		item := l.reviews[e.Item]
		t.add(e, item.Type, itemName(item), item.KindSource)
	}
	return t.list()
}

// groupTally gathers the groups of one kind, entry by entry. The lock is
// held.
type groupTally struct {
	l     *Library
	kind  c.ReviewKind
	byKey map[string]*c.ReviewGroup
	sums  map[string]float64        // the scores' sum per key
	sites map[string]map[string]int // the files per site, per key
}

// add counts one entry in its group, made on first use.
func (t *groupTally) add(e keyedEntry, typ c.TagType, name string, from c.KindSource) {
	key := e.key
	g := t.byKey[key]
	if g == nil {
		g = &c.ReviewGroup{Kind: t.kind, Key: key, Type: typ, Name: name, Sample: e.File}
		t.byKey[key] = g
		t.sites[key] = map[string]int{}
	}
	g.Files++
	g.Sample = min(g.Sample, e.File)
	g.KindSource = max(g.KindSource, from)
	t.sums[key] += float64(e.Score)
	if r, ok := t.l.reads[e.File]; ok && t.kind != c.ReviewSuggested {
		t.sites[key][r.Site]++
	}
	if typ < g.Type {
		g.Type = typ
	}
	if name != "" && (g.Name == "" || name < g.Name) {
		g.Name = name
	}
}

// list is the groups with their mean score and common site, unsorted.
func (t *groupTally) list() []c.ReviewGroup {
	out := make([]c.ReviewGroup, 0, len(t.byKey))
	for key, g := range t.byKey {
		g.Score = float32(t.sums[key] / float64(g.Files))
		g.Site = commonSite(t.sites[key])
		out = append(out, *g)
	}
	return out
}

// itemName is the name a review item's group shows: a new name as found,
// or the other name Check again is about.
func itemName(item c.ReviewItem) string {
	switch {
	case item.Kind == c.ReviewRecheck && len(item.Raw) > 0:
		return item.Raw[0].Text
	case item.Proposed != nil:
		return item.Proposed.Name
	}
	return ""
}

// commonSite is the known site most files came from, the first by ID on a
// tie; empty when none is known.
func commonSite(counts map[string]int) string {
	best, most := "", 0
	for site, n := range counts {
		if site == "" || site == c.SiteUnknown {
			continue
		}
		if n > most || (n == most && site < best) {
			best, most = site, n
		}
	}
	return best
}

// keyedEntry is an entry with the key of its group.
type keyedEntry struct {
	c.ReviewEntry
	key  string
	tags []c.TagID // the suggestion's tag, or the item's candidates
}

// entries is every entry of one kind on the files the review counts, those
// nsfw takes, of one key or, with key empty, of all. The lock is held.
func (l *Library) entries(kind c.ReviewKind, key string, nsfw c.NsfwChoice) []keyedEntry {
	out := []keyedEntry{}
	if kind == c.ReviewSuggested {
		for f, on := range l.assigned {
			for _, a := range on {
				k := c.ReviewKey([]c.TagID{a.Tag})
				if a.State == c.TagSuggested && l.countedAs(f, nsfw) && (key == "" || key == k) {
					e := c.ReviewEntry{File: f, Score: a.Confidence, Producers: sortedProducers(a.Producers)}
					out = append(out, keyedEntry{e, k, []c.TagID{a.Tag}})
				}
			}
		}
		return out
	}
	for _, item := range l.reviews {
		if item.Kind == kind && l.countedAs(item.File, nsfw) && (key == "" || key == item.Key) {
			e := c.ReviewEntry{File: item.File, Item: item.ID, Score: item.Score, Producers: c.ItemProducers(item.Candidates)}
			out = append(out, keyedEntry{e, item.Key, candidateTags(item.Candidates)})
		}
	}
	return out
}

func (l *Library) ReviewGroupFiles(_ context.Context, kind c.ReviewKind, key string) ([]c.ReviewEntry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	keyed := l.entries(kind, key, c.NsfwAll)
	slices.SortFunc(keyed, func(a, b keyedEntry) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.File, b.File))
	})
	out := make([]c.ReviewEntry, len(keyed))
	for i, e := range keyed {
		out[i] = e.ReviewEntry
	}
	return out, nil
}

func (l *Library) ReviewOf(_ context.Context, file c.FileID) ([]c.ReviewItem, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.itemsOf(file), nil
}

func (l *Library) settleTags(files []c.FileID, decisions []c.TagDecision) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, d := range decisions {
		if _, ok := l.tags[d.Tag]; !ok {
			return c.ErrNoRow
		}
	}
	if len(decisions) == 0 {
		return nil
	}
	for _, f := range files {
		if l.files[f] != nil {
			l.settle(f, decisions)
		}
	}
	return nil
}

// settle answers for one file: its rows of the tags, from its review
// items' candidates where it had none, and the items that named a tag go.
// The lock is held.
func (l *Library) settle(f c.FileID, decisions []c.TagDecision) {
	tags := make([]c.TagID, len(decisions))
	for i, d := range decisions {
		tags[i] = d.Tag
	}
	candidates := map[c.TagID]c.TagAssignment{}
	for _, item := range l.itemsOf(f) {
		if item.Kind != c.ReviewUnsure && item.Kind != c.ReviewConflict {
			continue
		}
		for _, cand := range item.Candidates {
			candidates[cand.Tag] = cand
		}
		if namesTag(item, tags) {
			delete(l.reviews, item.ID)
		}
	}
	if l.assigned[f] == nil {
		l.assigned[f] = map[c.TagID]c.TagAssignment{}
	}
	now := l.Clock()
	for _, d := range decisions {
		a, ok := l.assigned[f][d.Tag]
		if !ok {
			a, ok = candidates[d.Tag]
		}
		if !ok {
			a = c.TagAssignment{Confidence: 1, Producers: []string{c.ProducerManual}}
		}
		a.File, a.Tag, a.State, a.UpdatedAt = f, d.Tag, d.State, now
		a.Producers = c.Answered(a.Producers, d.State)
		l.assigned[f][d.Tag] = a
		if d.State == c.TagConfirmed {
			l.dropRuledMedia(f, d.Tag)
		}
	}
	l.markDue(true, f)
}

// ---- ignored names ----

func (l *Library) IgnoredNames(_ context.Context) ([]c.IgnoredName, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.IgnoredName, 0, len(l.ignored))
	for _, n := range l.ignored {
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b c.IgnoredName) int { return cmp.Compare(a.Key, b.Key) })
	return out, nil
}

func (l *Library) setIgnored(key string, ignored bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ignored == nil {
		l.ignored = map[string]c.IgnoredName{}
	}
	l.ignored[key] = c.IgnoredName{Key: key, Ignored: ignored, At: l.Clock()}
	return nil
}

// sortedProducers is a suggestion's producers, each once, sorted.
func sortedProducers(producers []string) []string {
	return c.ItemProducers([]c.TagAssignment{{Producers: producers}})
}

// candidateTags are the tags of an item's candidates.
func candidateTags(candidates []c.TagAssignment) []c.TagID {
	out := make([]c.TagID, len(candidates))
	for i, cand := range candidates {
		out[i] = cand.Tag
	}
	return out
}

// byModels says whether an entry's file has what the filter's Models and
// Rules ask (board 60): evidence of one of its producers by one of the
// models, and classifier evidence by one of the rules scoring a tag of the
// entry. The lock is held.
func (l *Library) byModels(e keyedEntry, f c.ReviewFilter) bool {
	models := len(f.Models) == 0
	rules := len(f.Rules) == 0
	for _, ev := range l.evidence {
		if ev.File != e.File {
			continue
		}
		models = models || slices.Contains(f.From, ev.Producer) && slices.Contains(f.Models, ev.Model)
		rules = rules || ruleScores(ev, f.Rules, e.tags)
	}
	return models && rules
}

// ruleScores says whether a piece of evidence is the classifier's by one
// of the rules and scores one of the tags.
func ruleScores(ev c.Evidence, rules []c.RuleKind, tags []c.TagID) bool {
	kind, _, ok := strings.Cut(ev.Model, ":")
	if !ok || ev.Producer != c.ProducerClassifier || ev.Kind != c.EvidenceTagScores || !slices.Contains(rules, c.RuleKind(kind)) {
		return false
	}
	var scores c.TagScores
	if json.Unmarshal(ev.Payload, &scores) != nil {
		return false
	}
	return slices.ContainsFunc(scores.Tags, func(t c.TagID) bool { return slices.Contains(tags, t) })
}

// filteredKeys are the keys of the groups with a file from the filter's
// site, and with a file whose producers include one of its own. The lock
// is held.
func (l *Library) filteredKeys(kind c.ReviewKind, f c.ReviewFilter) map[string]bool {
	site, from := map[string]bool{}, map[string]bool{}
	for _, e := range l.entries(kind, "", c.NsfwAll) {
		if r, ok := l.reads[e.File]; ok && kind != c.ReviewSuggested && r.Site == f.Site && l.countedAs(e.File, f.Nsfw) {
			site[e.key] = true
		}
		if slices.ContainsFunc(e.Producers, func(p string) bool { return slices.Contains(f.From, p) }) && l.byModels(e, f) {
			from[e.key] = true
		}
	}
	out := map[string]bool{}
	for _, e := range l.entries(kind, "", c.NsfwAll) {
		if (f.Site == "" || site[e.key]) && (len(f.From) == 0 || from[e.key]) {
			out[e.key] = true
		}
	}
	return out
}
