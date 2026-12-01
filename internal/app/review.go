package app

import (
	"context"
	"log"
	"math"
	"slices"
	"strconv"
	"sync"

	"reflib/internal/api"
	"reflib/internal/merge"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The review screen (ADR 0045 §7, board 4): what the merge proposed,
// grouped across files, with its evidence, and the owner's answers. Each
// answer is one store call in one transaction; its files are merged again
// at once, and tags.changed and review.count say what changed.

// reviewPageMax is the most groups one page lists.
const reviewPageMax = 500

// reviewKinds are the kinds the review screen lists.
var reviewKinds = []c.ReviewKind{c.ReviewSuggested, c.ReviewUnsure, c.ReviewConflict, c.ReviewUnresolved, c.ReviewRecheck}

// reviewEvents sends review.count when the counts change.
type reviewEvents struct {
	emit Emit
	revs sequence

	mu   sync.Mutex
	last *api.ReviewCount // what was sent last; nil before the first
}

// send sends the counts unless they are the ones sent last.
func (e *reviewEvents) send(counts api.ReviewCount) {
	e.revs.send(e.emit, api.EvReviewCount, func(rev api.Rev) (any, bool) {
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.last != nil && *e.last == counts {
			return nil, false
		}
		e.last = &counts
		counts.Rev = rev
		return counts, true
	})
}

// reviewCount is the counts as the UI gets them, without a revision.
func reviewCount(r c.ReviewCounts) api.ReviewCount {
	return api.ReviewCount{
		Suggested: r.Suggested, Unsure: r.Unsure, Conflicts: r.Conflicts, NewNames: r.NewNames,
		NewNamesFromSites: r.NewNamesFromSites, Recheck: r.Recheck, Total: r.Total(), Files: r.Files,
	}
}

// sendReviewCount reads the counts and sends review.count if they changed.
func (k *Core) sendReviewCount(ctx context.Context) {
	counts, err := k.Lib.ReviewCounts(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("review counts: %v", err)
		}
		return
	}
	out := reviewCount(counts)
	if out.Waiting, err = waitingNames(ctx, k.Lib); err != nil {
		log.Printf("review counts: the names waiting: %v", err)
	}
	k.review.send(out)
}

// ReviewService is api.ReviewAPI. Every exported method is callable from
// the UI.
type ReviewService struct{ core *Core }

var _ api.ReviewAPI = (*ReviewService)(nil)

func NewReviewService(core *Core) *ReviewService { return &ReviewService{core: core} }

func (s *ReviewService) Counts() (api.ReviewCount, error) {
	counts, err := s.core.Lib.ReviewCounts(context.Background())
	if err != nil {
		return api.ReviewCount{}, storeError(err, errFileUnknown())
	}
	out := reviewCount(counts)
	out.Rev = s.core.review.revs.last()
	if out.Waiting, err = waitingNames(context.Background(), s.core.Lib); err != nil {
		return api.ReviewCount{}, storeError(err, errFileUnknown())
	}
	return out, nil
}

func (s *ReviewService) Groups(kind string, fromSites bool, offset, limit int) (api.ReviewGroupPage, error) {
	k := c.ReviewKind(kind)
	if !slices.Contains(reviewKinds, k) {
		return api.ReviewGroupPage{}, errReviewKind(kind)
	}
	f := c.ReviewFilter{FromSites: fromSites && k == c.ReviewUnresolved}
	groups, total, err := s.core.Lib.ReviewGroups(context.Background(), k, f, max(offset, 0), min(max(limit, 1), reviewPageMax))
	if err != nil {
		return api.ReviewGroupPage{}, storeError(err, errTagUnknown())
	}
	series := s.core.seriesProposer()
	out := mapSlice(groups, func(g c.ReviewGroup) api.ReviewGroupDTO { return groupDTO(g, series) })
	if k == c.ReviewUnresolved {
		if err := s.nameOrigins(context.Background(), groups, out); err != nil {
			return api.ReviewGroupPage{}, err
		}
	}
	return api.ReviewGroupPage{Groups: out, Total: total}, nil
}

// groupDTO is a group as the UI gets it, a new character with the series
// the taggers propose.
func groupDTO(g c.ReviewGroup, series func(string) []string) api.ReviewGroupDTO {
	out := api.ReviewGroupDTO{
		Kind: string(g.Kind), Key: g.Key, Tags: plain(c.ReviewKeyTags(g.Key)),
		Name: g.Name, Type: string(g.Type), Files: g.Files, Score: share(float64(g.Score)),
		Site: g.Site, SiteName: siteName(g.Site), Series: []string{}, KindSource: string(g.KindSource),
	}
	if g.Kind == c.ReviewUnresolved && g.Type == c.TagCharacter {
		out.Series = series(g.Key)
	}
	return out
}

// nameOrigins says of each new name where it came from (the first piece
// of evidence behind it on the group's first file), the rule its kind was
// guessed by and the translated name it came with (ADR 0049 §9): the merge
// keeps none of them, so the sample file is merged again here.
func (s *ReviewService) nameOrigins(ctx context.Context, groups []c.ReviewGroup, out []api.ReviewGroupDTO) error {
	samples := mapSlice(groups, func(g c.ReviewGroup) c.FileID { return g.Sample })
	inputs, err := s.core.Lib.MergeInputs(ctx, slices.Compact(slices.Sorted(slices.Values(samples))))
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	v, err := s.core.hintedVocabulary(ctx, inputs)
	if err != nil {
		return tagError(err)
	}
	byFile := map[c.FileID][]merge.Candidate{}
	for _, in := range inputs {
		byFile[in.File] = merge.Candidates(in.Evidence, v, s.core.mergeRules())
	}
	for i, g := range groups {
		if cand, ok := newNameIn(byFile[g.Sample], g.Key); ok {
			fillOrigin(&out[i], cand)
		}
	}
	return nil
}

// newNameIn is the new name of the key among a file's candidates.
func newNameIn(cands []merge.Candidate, key string) (merge.Candidate, bool) {
	for _, cand := range cands {
		if cand.Tag == 0 && cand.Key == key && len(cand.Pieces) > 0 {
			return cand, true
		}
	}
	return merge.Candidate{}, false
}

// fillOrigin puts where a new name came from, its kind's rule and its pair
// on its group.
func fillOrigin(g *api.ReviewGroupDTO, cand merge.Candidate) {
	p := cand.Pieces[0]
	g.From = &api.NameFromDTO{Producer: p.Producer, Format: p.Format, From: p.From, Text: p.Text}
	if cand.KindSource == c.KindGuessed {
		g.KindReason = string(cand.KindReason)
	}
	for _, raw := range cand.Raw {
		if raw.Pair != "" {
			g.Pair = raw.Pair
			break
		}
	}
}

func (s *ReviewService) GroupFiles(kind, key string) ([]api.ReviewFileDTO, error) {
	k := c.ReviewKind(kind)
	if !slices.Contains(reviewKinds, k) {
		return nil, errReviewKind(kind)
	}
	entries, err := s.core.Lib.ReviewGroupFiles(context.Background(), k, key)
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	return mapSlice(entries, func(e c.ReviewEntry) api.ReviewFileDTO {
		return api.ReviewFileDTO{
			File: int64(e.File), Item: int64(e.Item), Score: share(float64(e.Score)), Producers: orEmpty(e.Producers),
		}
	}), nil
}

// share is a confidence as the UI gets it: to three places.
func share(p float64) float64 { return math.Round(p*1000) / 1000 }

func (s *ReviewService) Confirm(files []int64, tag int64) error {
	info := s.core.tagStep(context.Background(), "review.confirm", len(files), tagArg{"tag", c.TagID(tag)})
	return s.answer(info, files, []c.TagDecision{{Tag: c.TagID(tag), State: c.TagConfirmed}})
}

func (s *ReviewService) Reject(files []int64, tag int64) error {
	info := s.core.tagStep(context.Background(), "review.reject", len(files), tagArg{"tag", c.TagID(tag)})
	return s.answer(info, files, []c.TagDecision{{Tag: c.TagID(tag), State: c.TagRejected}})
}

func (s *ReviewService) ConfirmFile(file int64, tags []int64) error {
	if len(tags) == 0 {
		return nil
	}
	decisions := mapSlice(slices.Compact(slices.Sorted(slices.Values(tags))), func(t int64) c.TagDecision {
		return c.TagDecision{Tag: c.TagID(t), State: c.TagConfirmed}
	})
	info := s.core.tagStep(context.Background(), "review.confirmFile", 1, tagArg{"tag", decisions[0].Tag})
	info.Args["count"] = strconv.Itoa(len(decisions))
	return s.answer(info, []int64{file}, decisions)
}

func (s *ReviewService) Pick(files []int64, key string, chosen int64) error {
	tags := c.ReviewKeyTags(key)
	if len(tags) < 2 || (chosen != 0 && !slices.Contains(tags, c.TagID(chosen))) {
		return errReviewPick(key, chosen)
	}
	decisions := mapSlice(tags, func(t c.TagID) c.TagDecision {
		if t == c.TagID(chosen) {
			return c.TagDecision{Tag: t, State: c.TagConfirmed}
		}
		return c.TagDecision{Tag: t, State: c.TagRejected}
	})
	info := s.core.tagStep(context.Background(), "review.pick", len(files), tagArg{"tag", c.TagID(chosen)})
	return s.answer(info, files, decisions)
}

// answer stores the owner's answers for the files in one call, then says
// what changed and has the files merged again.
func (s *ReviewService) answer(info c.StepInfo, files []int64, decisions []c.TagDecision) error {
	ctx := context.Background()
	err := s.core.inStep(ctx, info, func(step c.StepID) error {
		return tagError(s.core.Lib.SettleTags(ctx, step, ids[c.FileID](files), decisions))
	})
	if err != nil {
		return err
	}
	s.core.TagsChanged.Add(files...)
	s.core.mergeDue()
	s.core.sendReviewCount(ctx)
	return nil
}

// MapName makes a new name another name of a tag, unless a source stated
// the name as a kind the tag is not (ADR 0049 §3).
func (s *ReviewService) MapName(key string, tag int64) error {
	key = tagkey.Alias(key)
	if key == "" {
		return errAliasEmpty()
	}
	ctx := context.Background()
	vocab, err := s.core.vocabulary(ctx)
	if err != nil {
		return tagError(err)
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return errTagUnknown()
	}
	stated, err := s.core.statedKind(ctx, key)
	if err != nil {
		return err
	}
	if stated != "" && !merge.SameFamily(stated, t.Type) {
		return errAliasKindMismatch(key, stated, t)
	}
	info := s.core.tagStep(ctx, "review.alias", 0, tagArg{"tag", t.ID})
	info.Args["name"] = key
	// The alias has the files of the name merged again.
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		return NewTagService(s.core).addAlias(step, tag, key, aliasRule{origin: c.AliasReview, anyway: true})
	})
}

// statedKind is the kind a source stated for a new name, from its review
// items; empty when it was guessed or no item has it.
func (k *Core) statedKind(ctx context.Context, key string) (c.TagType, error) {
	entries, err := k.Lib.ReviewGroupFiles(ctx, c.ReviewUnresolved, key)
	if err != nil || len(entries) == 0 {
		return "", storeError(err, errTagUnknown())
	}
	items, err := k.Lib.ReviewOf(ctx, entries[0].File)
	if err != nil {
		return "", storeError(err, errFileUnknown())
	}
	for _, item := range items {
		if item.Kind == c.ReviewUnresolved && item.Key == key && stated(item) {
			return item.Type, nil
		}
	}
	return "", nil
}

// stated says whether a source stated a new name's kind; a guessed kind
// is no reason to refuse.
func stated(item c.ReviewItem) bool { return item.KindSource == c.KindStated }

// CreateTags makes a tag of each new name, in one step; a name taken in its
// kind is refused before anything is made (ADR 0049 §3).
func (s *ReviewService) CreateTags(names []api.NewTagDTO) ([]api.TagDTO, error) {
	ctx := context.Background()
	plans, err := s.plan(ctx, names)
	if err != nil {
		return nil, err
	}
	info := stepOf("review.create", 0, "count", strconv.Itoa(len(names)))
	if len(names) > 0 {
		info.Args["name"] = tagName(names[0].Name)
	}
	return s.createAll(ctx, info, plans)
}

// MapToNewTag makes a tag of the kind and name and the new name its other
// name, in one step: the last row of "Another name for…" (board 49).
func (s *ReviewService) MapToNewTag(key, kind, name string) (api.TagDTO, error) {
	ctx := context.Background()
	plans, err := s.plan(ctx, []api.NewTagDTO{{Key: key, Name: name, Kind: kind, KeepKey: true}})
	if err != nil {
		return api.TagDTO{}, err
	}
	info := stepOf("review.aliasNew", 0, "name", plans[0].key, "tag", plans[0].tag.Name, "tagKind", kind)
	made, err := s.createAll(ctx, info, plans)
	if err != nil || len(made) == 0 {
		return api.TagDTO{}, err
	}
	return made[0], nil
}

// createAll makes the tags planned as one step, then has the files of
// their names merged again.
func (s *ReviewService) createAll(ctx context.Context, info c.StepInfo, plans []newTag) ([]api.TagDTO, error) {
	made, err := asStep(ctx, s.core, info, func(step c.StepID) ([]c.Tag, error) {
		made := make([]c.Tag, 0, len(plans))
		for _, p := range plans {
			t, err := s.create(ctx, step, p)
			if err != nil {
				return nil, err
			}
			made = append(made, t)
		}
		return made, nil
	})
	if err != nil {
		return nil, err
	}
	keys := mapSlice(plans, func(p newTag) string { return p.key })
	err = s.core.vocabularyChanged(ctx, mapSlice(made, func(t c.Tag) c.TagID { return t.ID }), keys)
	return mapSlice(made, func(t c.Tag) api.TagDTO { return tagDTO(t, 0) }), err
}

// newTag is a new name's tag as checked: its kind, name and series, its
// key, and whether the key becomes its other name.
type newTag struct {
	tag  c.Tag
	key  string
	keep bool
}

// plan checks every new name before anything is made.
func (s *ReviewService) plan(ctx context.Context, names []api.NewTagDTO) ([]newTag, error) {
	vocab, err := s.core.vocabulary(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	out := make([]newTag, 0, len(names))
	planned := map[vocabKey]bool{}
	for _, n := range names {
		p, err := s.planOne(ctx, vocab, n)
		if err != nil {
			return nil, err
		}
		at := vocabKey{p.tag.Type, tagkey.Fold(p.tag.Name)}
		if planned[at] {
			return nil, errTagNameTaken(p.tag)
		}
		planned[at] = true
		out = append(out, p)
	}
	return out, nil
}

// planOne checks one new name: a known kind, a name no tag of the kind
// has, series only for a character, and whether its key is kept.
func (s *ReviewService) planOne(ctx context.Context, vocab map[c.TagID]c.Tag, n api.NewTagDTO) (newTag, error) {
	p := newTag{tag: c.Tag{Type: c.TagType(n.Kind), Name: tagName(n.Name)}, key: tagkey.Alias(n.Key)}
	switch {
	case !knownKind(p.tag.Type):
		return p, errTagKindUnknown(n.Kind)
	case p.tag.Name == "":
		return p, errTagNameEmpty()
	case p.key == "":
		return p, errAliasEmpty()
	case len(n.Series) > 0 && p.tag.Type != c.TagCharacter:
		return p, errTagNotCharacter()
	}
	if other, taken := kindNamed(vocab, p.tag.Type, p.tag.Name); taken {
		return p, errTagNameTaken(other)
	}
	var err error
	if p.tag.Series, err = seriesList(vocab, n.Series); err != nil {
		return p, err
	}
	if !n.KeepKey || tagkey.Alias(p.tag.Name) == p.key {
		return p, nil
	}
	stated, err := s.core.statedKind(ctx, p.key)
	p.keep = stated == "" || merge.SameFamily(stated, p.tag.Type)
	return p, err
}

// kindNamed finds the tag of a kind with the name, as PutTag would.
func kindNamed(vocab map[c.TagID]c.Tag, kind c.TagType, name string) (c.Tag, bool) {
	for _, t := range sortedTags(vocab) {
		if t.Type == kind && tagkey.Fold(t.Name) == tagkey.Fold(name) {
			return t, true
		}
	}
	return c.Tag{}, false
}

// create makes the tag of one new name, with its series, and its key its
// other name when asked.
func (s *ReviewService) create(ctx context.Context, step c.StepID, p newTag) (c.Tag, error) {
	id, err := s.core.Lib.PutTag(ctx, step, c.Tag{Type: p.tag.Type, Name: p.tag.Name})
	if err != nil {
		return c.Tag{}, tagError(err)
	}
	t := p.tag
	t.ID = id
	if len(t.Series) > 0 {
		if err := s.core.Lib.SetSeries(ctx, step, id, t.Series); err != nil {
			return c.Tag{}, tagError(err)
		}
	}
	if p.keep {
		rule := aliasRule{origin: c.AliasReview, anyway: true}
		if err := NewTagService(s.core).addAlias(step, int64(id), p.key, rule); err != nil {
			return c.Tag{}, err
		}
	}
	return t, nil
}

// Recheck answers Check again for the tag on files: kept, or taken off.
func (s *ReviewService) Recheck(files []int64, tag int64, keep bool) error {
	ctx := context.Background()
	if !keep {
		info := s.core.tagStep(ctx, "review.recheck", len(files), tagArg{"tag", c.TagID(tag)})
		err := s.core.inStep(ctx, info, func(step c.StepID) error {
			return tagError(s.core.Lib.TakeOff(ctx, step, ids[c.FileID](files), c.TagID(tag)))
		})
		if err != nil {
			return err
		}
		s.core.TagsChanged.Add(files...)
		s.core.mergeDue()
	}
	if err := s.core.Lib.ResolveRecheck(ctx, ids[c.FileID](files), c.TagID(tag)); err != nil {
		return tagError(err)
	}
	s.core.sendReviewCount(ctx)
	return nil
}

func (s *ReviewService) NotATag(keys []string) error {
	ctx := context.Background()
	v, err := readVocabulary(ctx, s.core.Lib)
	if err != nil {
		return tagError(err)
	}
	info := stepOf("review.notATag", 0, "count", strconv.Itoa(len(keys)))
	if len(keys) > 0 {
		info.Args["name"] = tagkey.Alias(keys[0])
	}
	return s.core.inStep(ctx, info, func(step c.StepID) error { return s.ignore(ctx, step, v, keys) })
}

// ignore keeps the names as not tags, as part of a step, and has their files
// merged again.
func (s *ReviewService) ignore(ctx context.Context, step c.StepID, v *merge.Vocabulary, keys []string) error {
	var tags []c.TagID
	normal := []string{}
	for _, raw := range keys {
		key := tagkey.Alias(raw)
		if key == "" {
			continue
		}
		if err := s.core.Lib.SetIgnored(ctx, step, key, true); err != nil {
			return tagError(err)
		}
		if t, ok := v.Lookup(key, ""); ok {
			tags = append(tags, t.ID)
		}
		normal = append(normal, key)
	}
	return s.core.vocabularyChanged(ctx, tags, normal)
}

func (s *ReviewService) StopIgnoring(key string) error {
	ctx := context.Background()
	err := s.core.inStep(ctx, stepOf("review.stopIgnoring", 0, "name", tagkey.Alias(key)), func(step c.StepID) error {
		return tagError(s.core.Lib.SetIgnored(ctx, step, tagkey.Alias(key), false))
	})
	if err != nil {
		return err
	}
	// Which files carry the name is not kept while it is ignored.
	if err := s.core.Lib.MarkAllMergeDue(ctx); err != nil {
		return tagError(err)
	}
	return s.core.vocabularyChanged(ctx, nil, nil)
}

func (s *ReviewService) Ignored() ([]api.IgnoredNameDTO, error) {
	v, err := readVocabulary(context.Background(), s.core.Lib)
	if err != nil {
		return nil, tagError(err)
	}
	out := mapSlice(v.IgnoredKeys(), func(key string) api.IgnoredNameDTO {
		return api.IgnoredNameDTO{Key: key, BuiltIn: merge.BuiltIn(key)}
	})
	// The owner's first, then the built-in ones; each stays by key.
	slices.SortStableFunc(out, func(a, b api.IgnoredNameDTO) int { return cmpBool(a.BuiltIn, b.BuiltIn) })
	return out, nil
}

// cmpBool orders false before true.
func cmpBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// vocabularyChanged has the files a change of the vocabulary touches
// merged again first (ADR 0045 §6), with the vocabulary read again.
func (k *Core) vocabularyChanged(ctx context.Context, tags []c.TagID, keys []string) error {
	if len(tags) > 0 || len(keys) > 0 {
		if err := k.Lib.MarkMergeDueFor(ctx, tags, keys); err != nil {
			return tagError(err)
		}
	}
	if k.Merge != nil {
		k.Merge.VocabularyChanged()
	}
	return nil
}

// FileReview lists everything waiting on one file, with its evidence
// worked out again from what is stored.
func (s *ReviewService) FileReview(file int64) (api.FileReviewDTO, error) {
	ctx := context.Background()
	id := c.FileID(file)
	assigned, err := s.core.Lib.Assignments(ctx, id)
	if err != nil {
		return api.FileReviewDTO{}, storeError(err, errFileUnknown())
	}
	items, err := s.core.Lib.ReviewOf(ctx, id)
	if err != nil {
		return api.FileReviewDTO{}, storeError(err, errFileUnknown())
	}
	why, err := s.explain(ctx, id)
	if err != nil {
		return api.FileReviewDTO{}, err
	}
	due, err := s.core.Lib.IsMergeDue(ctx, id)
	if err != nil {
		return api.FileReviewDTO{}, storeError(err, errFileUnknown())
	}
	out := api.FileReviewDTO{File: file, Entries: []api.ReviewEntryDTO{}, Due: due}
	for _, a := range assigned {
		if a.State == c.TagSuggested {
			out.Entries = append(out.Entries, why.suggestion(a))
		}
	}
	for _, item := range items {
		out.Entries = append(out.Entries, why.item(item))
	}
	for _, cand := range why.ignored {
		out.Entries = append(out.Entries, why.ignoredEntry(cand))
	}
	return out, nil
}
