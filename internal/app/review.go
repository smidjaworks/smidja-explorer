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
var reviewKinds = []c.ReviewKind{c.ReviewSuggested, c.ReviewUnsure, c.ReviewConflict, c.ReviewUnresolved}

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
		NewNamesFromSites: r.NewNamesFromSites, Total: r.Total(), Files: r.Files,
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
	return api.ReviewGroupPage{Groups: mapSlice(groups, func(g c.ReviewGroup) api.ReviewGroupDTO {
		return groupDTO(g, series)
	}), Total: total}, nil
}

// groupDTO is a group as the UI gets it, a new character with the series
// the taggers propose.
func groupDTO(g c.ReviewGroup, series func(string) []string) api.ReviewGroupDTO {
	out := api.ReviewGroupDTO{
		Kind: string(g.Kind), Key: g.Key, Tags: plain(c.ReviewKeyTags(g.Key)),
		Name: g.Name, Type: string(g.Type), Files: g.Files, Score: share(float64(g.Score)),
		Site: g.Site, SiteName: siteName(g.Site), Series: []string{},
	}
	if g.Kind == c.ReviewUnresolved && g.Type == c.TagCharacter {
		out.Series = series(g.Key)
	}
	return out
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

func (s *ReviewService) MapName(key string, tag int64) error {
	key = tagkey.Alias(key)
	if key == "" {
		return errAliasEmpty()
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "review.alias", 0, tagArg{"tag", c.TagID(tag)})
	info.Args["name"] = key
	// The alias has the files of the name merged again.
	return s.core.inStep(ctx, info, func(step c.StepID) error { return NewTagService(s.core).addAlias(step, tag, key) })
}

func (s *ReviewService) CreateTags(names []api.NewTagDTO) ([]api.TagDTO, error) {
	ctx := context.Background()
	info := stepOf("review.create", 0, "count", strconv.Itoa(len(names)))
	if len(names) > 0 {
		info.Args["name"] = tagName(names[0].Name)
	}
	made, err := asStep(ctx, s.core, info, func(step c.StepID) ([]c.Tag, error) {
		made := make([]c.Tag, 0, len(names))
		for _, n := range names {
			t, err := s.create(ctx, step, n)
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
	keys := mapSlice(names, func(n api.NewTagDTO) string { return tagkey.Alias(n.Key) })
	err = s.core.vocabularyChanged(ctx, mapSlice(made, func(t c.Tag) c.TagID { return t.ID }), keys)
	return mapSlice(made, func(t c.Tag) api.TagDTO { return tagDTO(t, 0) }), err
}

// create makes the tag of one new name, and the name an alias of it when
// the tag's own name does not give its key.
func (s *ReviewService) create(ctx context.Context, step c.StepID, n api.NewTagDTO) (c.Tag, error) {
	kind, name, key := c.TagType(n.Kind), tagName(n.Name), tagkey.Alias(n.Key)
	switch {
	case !knownKind(kind):
		return c.Tag{}, errTagKindUnknown(n.Kind)
	case name == "":
		return c.Tag{}, errTagNameEmpty()
	case key == "":
		return c.Tag{}, errAliasEmpty()
	}
	id, err := s.core.Lib.PutTag(ctx, step, c.Tag{Type: kind, Name: name})
	if err != nil {
		return c.Tag{}, tagError(err)
	}
	if tagkey.Alias(name) != key {
		if err := NewTagService(s.core).addAlias(step, int64(id), key); err != nil {
			return c.Tag{}, err
		}
	}
	return c.Tag{ID: id, Type: kind, Name: name}, nil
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
