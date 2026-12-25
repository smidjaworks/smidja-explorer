package app

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The review screen (ADR 0045 §7, board 4): what the merge proposed,
// grouped across files, with its evidence, and the owner's answers. Each
// answer is one store call in one transaction; its files are merged again
// at once, and tags.changed says what changed; the count service sends
// the counts (counts/counts.go), and each answer returns its write's sequence.

// The size of a page of review groups: the most one page lists.
const (
	reviewPage    = 100
	reviewPageMax = 500
)

// reviewKinds are the kinds the review screen lists.
var reviewKinds = []c.ReviewKind{c.ReviewSuggested, c.ReviewUnsure, c.ReviewConflict, c.ReviewUnresolved, c.ReviewRecheck}

// ReviewService is api.ReviewAPI. Every exported method is callable from
// the UI.
type ReviewService struct{ core *Core }

var _ api.ReviewAPI = (*ReviewService)(nil)

func NewReviewService(core *Core) *ReviewService { return &ReviewService{core: core} }

// Counts is the review counts the count service holds, at once (ADR 0051).
func (s *ReviewService) Counts() (api.ReviewCount, error) {
	out, err := s.core.Counts.Review(context.Background())
	if err != nil {
		return api.ReviewCount{}, storeError(err, errFileUnknown())
	}
	return out, nil
}

// Seq is the library's write sequence now: what an answer that returns
// something else is counted by in the review screen (ADR 0051 §4).
func (s *ReviewService) Seq() int64 { return s.core.Counts.Answered() }

func (s *ReviewService) Groups(ctx context.Context, kind string, q api.ReviewQuery, offset, limit int) (api.ReviewGroupPage, error) {
	k := c.ReviewKind(kind)
	if !slices.Contains(reviewKinds, k) {
		return api.ReviewGroupPage{}, errReviewKind(kind)
	}
	groups, total, err := s.reviewGroups(ctx, k, q, max(offset, 0), pageLimit(limit, reviewPage, reviewPageMax))
	if err != nil {
		return api.ReviewGroupPage{}, storeError(err, errTagUnknown())
	}
	series := s.core.seriesProposer()
	out := conv.Map(groups, func(g c.ReviewGroup) api.ReviewGroup { return groupDTO(g, series) })
	if k == c.ReviewUnresolved {
		if err := s.nameOrigins(ctx, groups, out); err != nil {
			return api.ReviewGroupPage{}, err
		}
	}
	return api.ReviewGroupPage{Groups: out, Total: total}, nil
}

// groupDTO is a group as the UI gets it, a new character with the series
// the taggers propose.
func groupDTO(g c.ReviewGroup, series func(string) []string) api.ReviewGroup {
	out := api.ReviewGroup{
		Kind: string(g.Kind), Key: g.Key, Tags: conv.Plain(c.ReviewKeyTags(g.Key)),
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
func (s *ReviewService) nameOrigins(ctx context.Context, groups []c.ReviewGroup, out []api.ReviewGroup) error {
	samples := conv.Map(groups, func(g c.ReviewGroup) c.FileID { return g.Sample })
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
func fillOrigin(g *api.ReviewGroup, cand merge.Candidate) {
	p := cand.Pieces[0]
	g.From = &api.NameFrom{Producer: p.Producer, Format: p.Format, From: p.From, Text: p.Text}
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

func (s *ReviewService) GroupFiles(kind, key string) ([]api.ReviewFile, error) {
	k := c.ReviewKind(kind)
	if !slices.Contains(reviewKinds, k) {
		return nil, errReviewKind(kind)
	}
	ctx := context.Background()
	entries, err := s.core.Lib.ReviewGroupFiles(ctx, k, key)
	if err == nil {
		entries, err = s.core.shownEntries(ctx, entries)
	}
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	return conv.Map(entries, func(e c.ReviewEntry) api.ReviewFile {
			return api.ReviewFile{
				File: int64(e.File), Item: int64(e.Item), Score: share(float64(e.Score)), Producers: orEmpty(e.Producers),
			}
		}),

		nil
}

// shownEntries are the entries of files not hidden.
func (k *Core) shownEntries(ctx context.Context, entries []c.ReviewEntry) ([]c.ReviewEntry, error) {
	return base.ShownOf(ctx, k.Base, entries, func(e c.ReviewEntry) c.FileID { return e.File })
}

// share is a confidence as the UI gets it: to three places.
func share(p float64) float64 { return math.Round(p*1000) / 1000 }

func (s *ReviewService) Confirm(files []int64, tag int64) (int64, error) {
	return s.answered(s.core.settleSuggestion(context.Background(), files, tag, true))
}

func (s *ReviewService) Reject(files []int64, tag int64) (int64, error) {
	return s.answered(s.core.settleSuggestion(context.Background(), files, tag, false))
}

// settleSuggestion accepts or rejects a suggested tag on files, by
// whoever ctx names (an assistant, ADR 0028).
func (k *Core) settleSuggestion(ctx context.Context, files []int64, tag int64, accept bool) error {
	action, state := "review.reject", c.TagRejected
	if accept {
		action, state = "review.confirm", c.TagConfirmed
	}
	info := k.tagStep(ctx, action, len(files), tagArg{api.ValueTag, c.TagID(tag)})
	return k.settle(ctx, info, files, []c.TagDecision{{Tag: c.TagID(tag), State: state}})
}

func (s *ReviewService) ConfirmFile(file int64, tags []int64) (int64, error) {
	if len(tags) == 0 {
		return s.answered(nil)
	}
	decisions := conv.Map(slices.Compact(slices.Sorted(slices.Values(tags))), func(t int64) c.TagDecision {
		return c.TagDecision{Tag: c.TagID(t), State: c.TagConfirmed}
	})

	info := s.core.tagStep(context.Background(), "review.confirmFile", 1, tagArg{api.ValueTag, decisions[0].Tag})
	info.Args["count"] = strconv.Itoa(len(decisions))
	return s.answer(info, []int64{file}, decisions)
}

func (s *ReviewService) Pick(files []int64, key string, chosen int64) (int64, error) {
	tags := c.ReviewKeyTags(key)
	if len(tags) < 2 || (chosen != 0 && !slices.Contains(tags, c.TagID(chosen))) {
		return 0, errReviewPick(key, chosen)
	}
	decisions := conv.Map(tags, func(t c.TagID) c.TagDecision {
		if t == c.TagID(chosen) {
			return c.TagDecision{Tag: t, State: c.TagConfirmed}
		}
		return c.TagDecision{Tag: t, State: c.TagRejected}
	})

	info := s.core.tagStep(context.Background(), "review.pick", len(files), tagArg{api.ValueTag, c.TagID(chosen)})
	return s.answer(info, files, decisions)
}

// answer stores the owner's answers for the files in one call, then says
// what changed and has the files merged again. It returns the write's
// sequence (ADR 0051 §4).
func (s *ReviewService) answer(info c.StepInfo, files []int64, decisions []c.TagDecision) (int64, error) {
	return s.answered(s.core.settle(context.Background(), info, files, decisions))
}

// settle is answer, by whoever ctx names.
func (k *Core) settle(ctx context.Context, info c.StepInfo, files []int64, decisions []c.TagDecision) error {
	err := k.InStep(ctx, info, func(step c.StepID) error {
		return tagError(k.Lib.SettleTags(ctx, step, conv.Typed[c.FileID](files), decisions))
	})
	if err != nil {
		return err
	}
	k.TagsChanged.Add(files...)
	k.nsfwTagged(ctx, conv.Map(decisions, func(d c.TagDecision) c.TagID { return d.Tag })...)
	k.MergeDue()
	return nil
}

// answered is an answer's sequence, or its error.
func (s *ReviewService) answered(err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	return s.core.Counts.Answered(), nil
}

// MapName makes a new name another name of a tag, unless a source stated
// the name as a kind the tag is not (ADR 0049 §3).
func (s *ReviewService) MapName(key string, tag int64) (int64, error) {
	return s.answered(s.mapName(key, tag))
}

// mapName is the work of MapName, without the answer's sequence.
func (s *ReviewService) mapName(key string, tag int64) error {
	key = tagkey.Alias(key)
	if key == "" {
		return errAliasEmpty()
	}
	ctx := context.Background()
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	stated, err := s.core.statedKind(ctx, key)
	if err != nil {
		return err
	}
	if stated != "" && !merge.SameFamily(stated, t.Type) {
		return errAliasKindMismatch(key, stated, t)
	}
	info := s.core.tagStep(ctx, "review.alias", 0, tagArg{api.ValueTag, t.ID})
	info.Args["name"] = key
	// The alias has the files of the name merged again.
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.core.tagVocab().addAlias(step, tag, key, aliasRule{origin: c.AliasReview, anyway: true})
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
func (s *ReviewService) CreateTags(names []api.NewTag) ([]api.Tag, error) {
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
func (s *ReviewService) MapToNewTag(key, kind, name string) (api.Tag, error) {
	ctx := context.Background()
	plans, err := s.plan(ctx, []api.NewTag{{Key: key, Name: name, Kind: kind, KeepKey: true}})
	if err != nil {
		return api.Tag{}, err
	}
	info := stepOf("review.aliasNew", 0, "name", plans[0].key, "tag", plans[0].tag.Name, "tagKind", kind)
	made, err := s.createAll(ctx, info, plans)
	if err != nil || len(made) == 0 {
		return api.Tag{}, err
	}
	return made[0], nil
}

// createAll makes the tags planned as one step, then has the files of
// their names merged again.
func (s *ReviewService) createAll(ctx context.Context, info c.StepInfo, plans []newTag) ([]api.Tag, error) {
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
	keys := conv.Map(plans, func(p newTag) string { return p.key })
	err = s.core.vocabularyChanged(ctx, conv.Map(made, func(t c.Tag) c.TagID { return t.ID }), keys)
	return conv.Map(made, func(t c.Tag) api.Tag { return tagDTO(t, 0) }), err
}

// newTag is a new name's tag as checked: its kind, name and series, its
// key, and whether the key becomes its other name.
type newTag struct {
	tag  c.Tag
	key  string
	keep bool
}

// newTagKey is a new tag as PutTag finds it: its kind and folded name.
type newTagKey struct {
	kind c.TagType
	name string
}

// plan checks every new name before anything is made.
func (s *ReviewService) plan(ctx context.Context, names []api.NewTag) ([]newTag, error) {
	vocab, err := s.core.Vocabulary(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	out := make([]newTag, 0, len(names))
	planned := map[newTagKey]bool{}
	for _, n := range names {
		p, err := s.planOne(ctx, vocab, n)
		if err != nil {
			return nil, err
		}
		at := newTagKey{p.tag.Type, tagkey.Fold(p.tag.Name)}
		if planned[at] {
			return nil, errTagNameTaken(p.tag)
		}
		planned[at] = true
		out = append(out, p)
	}
	return out, nil
}

// planOne checks one new name: a known kind, a name no tag of the kind
// has and none that is a tag's other name (newNameFits), series only for a character, and whether its key is kept.
func (s *ReviewService) planOne(ctx context.Context, vocab map[c.TagID]c.Tag, n api.NewTag) (newTag, error) {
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
	if err := s.newNameFits(ctx, vocab, p.tag); err != nil {
		return p, err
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

// newNameFits refuses the name of a tag to be made that is a tag's other
// name: one text, one tag (ADR 0049 §3). A name the sources state as the
// new tag's kind is free when it is the other name of a tag of another kind:
// the merge never crosses a stated kind (§8), so its tag is made here.
func (s *ReviewService) newNameFits(ctx context.Context, vocab map[c.TagID]c.Tag, t c.Tag) error {
	names, text := s.core.tagVocab(), tagkey.Alias(t.Name)
	refused := names.notAnOtherName(vocab, t.Name, 0)
	if refused == nil {
		return nil
	}
	owner, err := names.aliasOwner(text)
	if err != nil || merge.SameFamily(vocab[owner].Type, t.Type) {
		return cmp.Or(err, refused)
	}
	stated, err := s.core.statedKind(ctx, text)
	if err != nil {
		return err
	}
	if stated != "" && merge.SameFamily(stated, t.Type) {
		return nil
	}
	return refused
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
		if err := s.core.tagVocab().addAlias(step, int64(id), p.key, rule); err != nil {
			return c.Tag{}, err
		}
	}
	return t, nil
}

// Recheck answers Check again for the tag on files: kept, or taken off.
func (s *ReviewService) Recheck(files []int64, tag int64, keep bool) (int64, error) {
	return s.answered(s.recheck(files, tag, keep))
}

// recheck is the work of Recheck, without the answer's sequence.
func (s *ReviewService) recheck(files []int64, tag int64, keep bool) error {
	ctx := context.Background()
	if !keep {
		info := s.core.tagStep(ctx, "review.recheck", len(files), tagArg{api.ValueTag, c.TagID(tag)})
		err := s.core.InStep(ctx, info, func(step c.StepID) error {
			return tagError(s.core.Lib.TakeOff(ctx, step, conv.Typed[c.FileID](files), c.TagID(tag)))
		})
		if err != nil {
			return err
		}
		s.core.TagsChanged.Add(files...)
		s.core.MergeDue()
	}
	return tagError(s.core.Lib.ResolveRecheck(ctx, conv.Typed[c.FileID](files), c.TagID(tag)))
}

func (s *ReviewService) NotATag(keys []string) (int64, error) {
	return s.answered(s.notATag(keys))
}

// notATag is the work of NotATag, without the answer's sequence.
func (s *ReviewService) notATag(keys []string) error {
	ctx := context.Background()
	v, err := readVocabulary(ctx, s.core.Lib)
	if err != nil {
		return tagError(err)
	}
	info := stepOf("review.notATag", 0, "count", strconv.Itoa(len(keys)))
	if len(keys) > 0 {
		info.Args["name"] = tagkey.Alias(keys[0])
	}
	return s.core.InStep(ctx, info, func(step c.StepID) error { return s.ignore(ctx, step, v, keys) })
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
	err := s.core.InStep(ctx, stepOf("review.stopIgnoring", 0, "name", tagkey.Alias(key)), func(step c.StepID) error {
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

func (s *ReviewService) Ignored() ([]api.IgnoredName, error) {
	v, err := readVocabulary(context.Background(), s.core.Lib)
	if err != nil {
		return nil, tagError(err)
	}
	out := conv.Map(v.IgnoredKeys(), func(key string) api.IgnoredName {
		return api.IgnoredName{Key: key, BuiltIn: merge.BuiltIn(key)}
	})

	// The owner's first, then the built-in ones; each stays by key.
	slices.SortStableFunc(out, func(a, b api.IgnoredName) int { return cmpBool(a.BuiltIn, b.BuiltIn) })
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
func (s *ReviewService) FileReview(file int64) (api.FileReview, error) {
	ctx := context.Background()
	id := c.FileID(file)
	if _, err := s.core.File(ctx, id); err != nil {
		return api.FileReview{}, err
	}
	assigned, err := s.core.Lib.Assignments(ctx, id)
	if err != nil {
		return api.FileReview{}, storeError(err, errFileUnknown())
	}
	items, err := s.core.Lib.ReviewOf(ctx, id)
	if err != nil {
		return api.FileReview{}, storeError(err, errFileUnknown())
	}
	why, err := s.explain(ctx, id)
	if err != nil {
		return api.FileReview{}, err
	}
	due, err := s.core.Lib.IsMergeDue(ctx, id)
	if err != nil {
		return api.FileReview{}, storeError(err, errFileUnknown())
	}
	out := api.FileReview{File: file, Entries: []api.ReviewEntry{}, Due: due}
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

func errAliasKindMismatch(key string, stated c.TagType, tag c.Tag) error {
	return fail(api.APIInvalid, api.ReasonAliasKindMismatch, key+" is stated as "+string(stated)+", not as "+string(tag.Type),
		map[string]string{
			"key": key, api.ValueKind: string(stated), api.ValueTag: strconv.FormatInt(int64(tag.ID), 10),
			api.ValueName: tag.Name, "tagKind": string(tag.Type),
		})
}

func errReviewKind(kind string) error {
	return fail(api.APIInvalid, api.ReasonReviewKind, "There is nothing to review of the kind "+kind, map[string]string{api.ValueKind: kind})
}

func errReviewPick(key string, tag int64) error {
	return fail(api.APIInvalid, api.ReasonReviewPick, "The tag is not one of the conflict's candidates",
		map[string]string{"key": key, api.ValueTag: strconv.FormatInt(tag, 10)})
}
