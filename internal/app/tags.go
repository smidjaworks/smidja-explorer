package app

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// TagService is api.TagAPI: tags added and taken off by hand (ADR 0034).
type TagService struct {
	tagVocab
}

var _ api.TagAPI = (*TagService)(nil)

func NewTagService(core *Core) *TagService { return &TagService{tagVocab{core: core}} }

// tagVocab is the work on the vocabulary the tag service shares with the
// rest of the core: the lookup of typed names, new tags and other names,
// and what a change of the vocabulary sets off. It is no service, so none
// of it is callable from the UI.
type tagVocab struct {
	core *Core
}

// tagVocab is the core's work on the vocabulary.
func (k *Core) tagVocab() *tagVocab { return &tagVocab{core: k} }

// Tags lists every tag with its use and aliases, most used first, then by name.
func (s *TagService) Tags() ([]api.TagDTO, error) {
	return s.list(s.core.showsHidden(), nil)
}

// list is every tag with its aliases and its use over the files shown, or
// over every file with hidden; suspect marks the other names to check.
func (s *TagService) list(hidden bool, suspect map[string]bool) ([]api.TagDTO, error) {
	ctx := context.Background()
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	uses, err := s.core.Counts.TagUses(ctx, hidden)
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	byTag, characters := aliasesByTag(aliases), charactersOf(tags)
	out := conv.Map(tags, func(t c.Tag) api.TagDTO {
		d := tagDTO(t, uses[t.ID])
		d.Characters = characters[t.ID]
		for _, a := range byTag[t.ID] {
			d.Aliases = append(d.Aliases, a.Text)
			d.OtherNames = append(d.OtherNames, aliasDTO(a, suspect[a.Text]))
		}
		return d
	})

	slices.SortStableFunc(out, func(a, b api.TagDTO) int { return cmp.Compare(b.Count, a.Count) })
	return out, nil
}

// aliasesByTag are the other names of each tag.
func aliasesByTag(aliases []c.Alias) map[c.TagID][]c.Alias {
	byTag := map[c.TagID][]c.Alias{}
	for _, a := range aliases {
		byTag[a.Tag] = append(byTag[a.Tag], a)
	}
	return byTag
}

// charactersOf counts, for each series, the characters in it.
func charactersOf(tags []c.Tag) map[c.TagID]int {
	characters := map[c.TagID]int{}
	for _, t := range tags {
		for _, series := range t.Series {
			characters[series]++
		}
	}
	return characters
}

// aliasDTO is an other name as the UI gets it.
func aliasDTO(a c.Alias, suspect bool) api.AliasDTO {
	return api.AliasDTO{Text: a.Text, Origin: string(a.Origin), Site: a.Site, Suspect: suspect}
}

// AnsweredFiles counts, by tag type, the files with a tag of it the owner
// confirmed or rejected.
func (s *TagService) AnsweredFiles() (map[string]int, error) {
	counts, err := s.core.Lib.CountAnswered(context.Background())
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	out := make(map[string]int, len(counts))
	for typ, n := range counts {
		out[string(typ)] = n
	}
	return out, nil
}

func tagDTO(t c.Tag, count int) api.TagDTO {
	series := conv.Plain(t.Series)
	slices.Sort(series)
	return api.TagDTO{
		ID: int64(t.ID), Name: t.Name, Type: string(t.Type), Series: series,
		Count: count, Aliases: []string{}, OtherNames: []api.AliasDTO{}, Description: t.Description,
		Media: string(t.Media.Or()),
	}
}

// Counts says how many of the files carry each tag, the most common first.
func (s *TagService) Counts(files []int64) ([]api.TagCount, error) {
	counts, err := s.core.Lib.CountTags(context.Background(), conv.Typed[c.FileID](files))
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	return countList(counts), nil
}

// InView counts the tags of the files a filter matches, without its tag
// filters: confirmed and suggested (board 53), by kind in the kind order,
// then the most files first.
func (s *TagService) InView(f api.Filter) ([]api.TagInView, error) {
	ctx := context.Background()
	q, _, found, err := s.core.filterQuery(ctx, f)
	if err != nil || !found {
		return []api.TagInView{}, storeError(err, errFolderUnknown())
	}
	q, none, err := s.core.shownOnly(ctx, f, q)
	if err != nil || none {
		return []api.TagInView{}, storeError(err, errFolderUnknown())
	}
	uses, err := s.core.Counts.InView(ctx, withoutTagFilters(q))
	if err != nil {
		return nil, storeError(err, errFolderUnknown())
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return nil, err
	}
	return inViewList(uses, vocab), nil
}

// inViewList is the tags in view with their kinds, in the kind order, then
// the most files first, confirmed and suggested together, then by ID.
func inViewList(uses map[c.TagID]c.TagUse, vocab map[c.TagID]c.Tag) []api.TagInView {
	out := make([]api.TagInView, 0, len(uses))
	for tag, use := range uses {
		if t, ok := vocab[tag]; ok {
			out = append(out, api.TagInView{Tag: int64(tag), Kind: string(t.Type), Count: use.Confirmed, Suggested: use.Suggested})
		}
	}
	rank := func(kind string) int { return slices.Index(c.TagKinds, c.TagType(kind)) }
	slices.SortFunc(out, func(a, b api.TagInView) int {
		return cmp.Or(cmp.Compare(rank(a.Kind), rank(b.Kind)),
			cmp.Compare(b.Count+b.Suggested, a.Count+a.Suggested), cmp.Compare(a.Tag, b.Tag))
	})
	return out
}

// SetDescription stores what an image with the tag shows. Blanks around it go.
func (s *TagService) SetDescription(tag int64, text string) error {
	ctx := context.Background()
	err := s.core.inStep(ctx, s.core.tagStep(ctx, "tag.description", 0, tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
		return tagError(s.core.Lib.SetTagDescription(ctx, step, c.TagID(tag), strings.TrimSpace(text)))
	})
	if err != nil {
		return err
	}
	return s.core.descriptionChanged(ctx, c.TagID(tag))
}

// descriptionChanged has the files with a suggestion or item of the tag
// merged again: the description model's checks of it were made against
// the old description and no longer count (ADR 0036).
func (k *Core) descriptionChanged(ctx context.Context, tag c.TagID) error {
	if err := k.Lib.MarkMergeDueFor(ctx, []c.TagID{tag}, nil); err != nil {
		return tagError(err)
	}
	if k.Merge != nil {
		k.Merge.VocabularyChanged()
	}
	k.mergeDue()
	return nil
}

// SetMedia stores which files the tag is for, as one step, and has the
// files it changes for merged again: those with a suggestion or item of
// it when it narrows, every file when it may now fit files it did not.
func (s *TagService) SetMedia(tag int64, media string) error {
	ctx := context.Background()
	to := c.TagMedia(media)
	if !to.Valid() {
		return errTagMediaUnknown(media)
	}
	vocab, err := s.core.vocabulary(ctx)
	if err != nil {
		return tagError(err)
	}
	from, ok := vocab[c.TagID(tag)]
	if !ok {
		return errTagUnknown()
	}
	if from.Media.Or() == to {
		return nil
	}
	err = s.core.inStep(ctx, s.core.tagStep(ctx, "tag.media", 0, tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
		return tagError(s.core.Lib.SetTagMedia(ctx, step, c.TagID(tag), to))
	})
	if err != nil {
		return err
	}
	if from.Media.Or() != c.TagForAny {
		if err := s.core.Lib.MarkAllMergeDue(ctx); err != nil {
			return tagError(err)
		}
	}
	return s.core.vocabularyChanged(ctx, []c.TagID{c.TagID(tag)}, nil)
}

// countList is a count of tags, the most common first, then by ID.
func countList(counts map[c.TagID]int) []api.TagCount {
	out := make([]api.TagCount, 0, len(counts))
	for tag, n := range counts {
		out = append(out, api.TagCount{Tag: int64(tag), Count: n})
	}
	slices.SortFunc(out, func(a, b api.TagCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Tag, b.Tag))
	})
	return out
}

// Add puts a tag on files by hand: confirmed at once.
func (s *TagService) Add(files []int64, tag int64) error {
	ctx := context.Background()
	return s.core.inStep(ctx, s.core.tagStep(ctx, "tags.add", len(files), tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
		return s.add(step, files, c.TagID(tag))
	})
}

// AddMany puts several tags on files by hand, confirmed at once, as one
// step of undo. One tag is Add's step; more name the first and count them.
// An unknown tag refuses them all before anything is written.
func (s *TagService) AddMany(files []int64, tags []int64) error {
	ctx := context.Background()
	tags = firstOfEach(tags)
	switch len(tags) {
	case 0:
		return nil
	case 1:
		return s.Add(files, tags[0])
	}
	vocab, err := s.core.vocabulary(ctx)
	if err != nil {
		return tagError(err)
	}
	for _, tag := range tags {
		if _, ok := vocab[c.TagID(tag)]; !ok {
			return errTagUnknown()
		}
	}
	// The label names the first two tags; the toast of two names both (board 64).
	info := s.core.tagStep(ctx, "tags.addMany", len(files), tagArg{api.ValueTag, c.TagID(tags[0])}, tagArg{"second", c.TagID(tags[1])})
	info.Args["tags"] = strconv.Itoa(len(tags))
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		for _, tag := range tags {
			if err := s.add(step, files, c.TagID(tag)); err != nil {
				return err
			}
		}
		return nil
	})
}

// firstOfEach is a list without the repeats, in its order.
func firstOfEach[T comparable](in []T) []T {
	seen := make(map[T]bool, len(in))
	out := make([]T, 0, len(in))
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// add puts a tag on files as part of a step.
func (s *TagService) add(step c.StepID, files []int64, tag c.TagID) error {
	err := s.core.Lib.SetState(context.Background(), step, conv.Typed[c.FileID](files), tag, c.TagConfirmed)
	if err == nil {
		s.core.TagsChanged.Add(files...)
	}
	return tagError(err)
}

// AddNew puts the tag that was typed on the files (ADR 0049 §6): a kind
// prefix names its kind; the tag Complete matches, else a new one of the
// kind, General without a prefix.
func (s *TagService) AddNew(files []int64, text string) (api.TagDTO, error) {
	kind, name := search.SplitKind(text)
	if name = tagName(name); name == "" {
		return api.TagDTO{}, errTagNameEmpty()
	}
	ctx := context.Background()
	l, err := s.lookup(ctx)
	if err != nil {
		return api.TagDTO{}, err
	}
	id, err := asStep(ctx, s.core, stepOf("tags.add", len(files), "tag", name), func(step c.StepID) (c.TagID, error) {
		id, choose := l.match(kind, name)
		if len(choose) > 1 {
			return 0, errTagNameAmbiguous(name)
		}
		if id == 0 {
			if id, err = s.core.Lib.PutTag(ctx, step, c.Tag{Type: cmp.Or(kind, c.TagGeneral), Name: name}); err != nil {
				return 0, storeError(err, errTagUnknown())
			}
		}
		return id, s.add(step, files, id)
	})
	if err != nil {
		return api.TagDTO{}, err
	}
	return s.tag(id)
}

// tagName is a tag's name as typed, with one space between words.
func tagName(name string) string { return strings.Join(strings.Fields(name), " ") }

// tag is one tag with its use, as the list of tags has it.
func (s *TagService) tag(id c.TagID) (api.TagDTO, error) {
	tags, err := s.Tags()
	if err != nil {
		return api.TagDTO{}, err
	}
	for _, t := range tags {
		if t.ID == int64(id) {
			return s.counted(t)
		}
	}
	return api.TagDTO{}, errTagUnknown()
}

// counted is a tag just written with its uses counted now: the uses the
// count service holds follow the write a moment later (ADR 0051).
func (s *TagService) counted(t api.TagDTO) (api.TagDTO, error) {
	id := c.TagID(t.ID)
	uses, err := s.core.Lib.CountTagsIn(context.Background(), c.Query{ShowHidden: s.core.showsHidden(), AllTags: []c.TagID{id}})
	if err != nil {
		return api.TagDTO{}, storeError(err, errTagUnknown())
	}
	t.Count = uses[id]
	return t, nil
}

// TakeOff takes a tag off files by hand.
func (s *TagService) TakeOff(files []int64, tag int64) error {
	ctx := context.Background()
	return s.core.inStep(ctx, s.core.tagStep(ctx, "tags.off", len(files), tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
		err := s.core.Lib.TakeOff(ctx, step, conv.Typed[c.FileID](files), c.TagID(tag))
		if err == nil {
			s.core.TagsChanged.Add(files...)
		}
		return tagError(err)
	})
}

// tagError is a store error of a call about a tag: a missing row is the tag.
func tagError(err error) error { return storeError(err, errTagUnknown()) }
