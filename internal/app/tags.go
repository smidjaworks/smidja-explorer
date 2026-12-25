package app

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/search"
	"reflib/internal/tags/tagkey"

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
func (s *TagService) Tags() ([]api.Tag, error) {
	return s.list(s.core.ShowsHidden(), nil)
}

// shownTags are the tags the window names: without the tag NSFW while the
// files that have it are hidden (ADR 0079).
func (k *Core) shownTags(tags []c.Tag) []c.Tag {
	if !k.HidesNsfw() {
		return tags
	}
	return slices.DeleteFunc(tags, func(t c.Tag) bool { return t.Builtin == c.TagNsfw })
}

// list is every tag with its aliases and its use over the files shown, or
// over every file with hidden; suspect marks the other names to check.
func (s *TagService) list(hidden bool, suspect map[string]bool) ([]api.Tag, error) {
	ctx := context.Background()
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	tags = s.core.shownTags(tags)
	uses, err := s.core.Counts.TagUses(ctx, hidden)
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	out, err := s.detailed(ctx, hidden, tags, charactersOf(tags), uses, suspect)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(out, func(a, b api.Tag) int { return cmp.Compare(b.Count, a.Count) })
	return out, nil
}

// detailed is each of the tags as the UI gets it, in their order: its use as
// given, its aliases, links, picture, and the files the match by face finds
// it on. characters are the characters of each series.
func (s *TagService) detailed(ctx context.Context, hidden bool, tags []c.Tag, characters, uses map[c.TagID]int, suspect map[string]bool) ([]api.Tag, error) {
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	links, err := s.core.Lib.TagLinks(ctx, conv.Map(tags, func(t c.Tag) c.TagID { return t.ID }))
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	byTag := aliasesByTag(aliases)
	out := conv.Map(tags, func(t c.Tag) api.Tag {
		d := tagDTO(t, uses[t.ID])
		d.Characters = characters[t.ID]
		d.Links = conv.Map(links[t.ID], linkDTO)
		for _, a := range byTag[t.ID] {
			d.Aliases = append(d.Aliases, a.Text)
			d.OtherNames = append(d.OtherNames, aliasDTO(a, suspect[a.Text]))
		}
		return d
	})

	if err := s.core.withPictures(ctx, out); err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	return out, storeError(s.core.foundByFace(ctx, hidden, out), errTagUnknown())
}

// foundByFace fills, for each person recognised by face, how many library
// files the match by face suggests it on that are not tagged (board 159);
// none while the face models are not there.
func (k *Core) foundByFace(ctx context.Context, hidden bool, tags []api.Tag) error {
	if _, ok := k.faceModels(); !ok {
		return nil
	}
	var people []c.TagID
	for _, t := range tags {
		if t.ByFace && t.Type == string(c.TagPerson) {
			people = append(people, c.TagID(t.ID))
		}
	}
	if len(people) == 0 {
		return nil
	}
	found, err := k.Lib.CountFoundByFace(ctx, c.Query{WholeLibrary: true, ShowHidden: hidden, Nsfw: k.Nsfw()}, people)
	for i := range tags {
		tags[i].FoundByFace = found[c.TagID(tags[i].ID)]
	}
	return err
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
func aliasDTO(a c.Alias, suspect bool) api.Alias {
	return api.Alias{Text: a.Text, Origin: string(a.Origin), Site: a.Site, Suspect: suspect}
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

func tagDTO(t c.Tag, count int) api.Tag {
	series := conv.Plain(t.Series)
	slices.Sort(series)
	return api.Tag{
		ID: int64(t.ID), Name: t.Name, Type: string(t.Type), Series: series,
		Count: count, Aliases: []string{}, OtherNames: []api.Alias{}, Description: t.Description,
		Media: string(t.Media.Or()), Links: []api.TagLink{}, ByFace: t.ByFace,
		Builtin: t.Builtin,
	}
}

// linkDTO is a tag's link as the UI gets it.
func linkDTO(l c.TagLink) api.TagLink { return api.TagLink{URL: l.URL, Title: l.Title} }

// Counts says how many of the files carry each tag, the most common first.
func (s *TagService) Counts(files []int64) ([]api.TagCount, error) {
	ctx := context.Background()
	shown, err := s.core.ShownFiles(ctx, conv.Typed[c.FileID](files))
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	counts, err := s.core.Lib.CountTags(ctx, shown)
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
	q, _, found, err := s.core.FilterQuery(ctx, f)
	if err != nil || !found {
		return []api.TagInView{}, storeError(err, errFolderUnknown())
	}
	q, none, err := s.core.Sentences.ShownOnly(ctx, f, q)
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
	err := s.core.InStep(ctx, s.core.tagStep(ctx, "tag.description", 0, tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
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
	if k.CaptionMatch != nil {
		k.CaptionMatch.Kick() // the tag is read again and matched again (board 111)
	}
	k.MergeDue()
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
	from, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	if from.Media.Or() == to {
		return nil
	}
	err = s.core.InStep(ctx, s.core.tagStep(ctx, "tag.media", 0, tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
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
	return s.core.addTag(context.Background(), files, tag)
}

// addTag is Add, by whoever ctx names: the owner, or an assistant (ADR 0028).
func (k *Core) addTag(ctx context.Context, files []int64, tag int64) error {
	return k.InStep(ctx, k.tagStep(ctx, "tags.add", len(files), tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
		return k.addIn(ctx, step, files, c.TagID(tag))
	})
}

// AddMany puts several tags on files by hand, confirmed at once, as one
// step of undo. One tag is Add's step; more name the first and count them.
// An unknown tag refuses them all before anything is written.
func (s *TagService) AddMany(files []int64, tags []int64) error {
	return s.core.addTags(context.Background(), files, tags)
}

// addTags is AddMany, by whoever ctx names.
func (k *Core) addTags(ctx context.Context, files []int64, tags []int64) error {
	tags = conv.Distinct(tags)
	switch len(tags) {
	case 0:
		return nil
	case 1:
		return k.addTag(ctx, files, tags[0])
	}
	if err := k.knownTags(ctx, tags); err != nil {
		return err
	}
	// The label names the first two tags; the toast of two names both (board 64).
	info := k.tagStep(ctx, "tags.addMany", len(files), tagArg{api.ValueTag, c.TagID(tags[0])}, tagArg{"second", c.TagID(tags[1])})
	info.Args["tags"] = strconv.Itoa(len(tags))
	return k.InStep(ctx, info, func(step c.StepID) error {
		for _, tag := range tags {
			if err := k.addIn(ctx, step, files, c.TagID(tag)); err != nil {
				return err
			}
		}
		return nil
	})
}

// knownTags is nil when the library has every tag, else the error of an
// unknown one.
func (k *Core) knownTags(ctx context.Context, tags []int64) error {
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return tagError(err)
	}
	for _, tag := range tags {
		if _, ok := vocab[c.TagID(tag)]; !ok {
			return errTagUnknown()
		}
	}
	return nil
}

// add puts a tag on files as part of a step.
func (s *TagService) add(step c.StepID, files []int64, tag c.TagID) error {
	return s.core.addIn(context.Background(), step, files, tag)
}

// addIn puts a tag on files as part of a step.
func (k *Core) addIn(ctx context.Context, step c.StepID, files []int64, tag c.TagID) error {
	err := k.Lib.SetState(ctx, step, conv.Typed[c.FileID](files), tag, c.TagConfirmed)
	if err == nil {
		k.TagsChanged.Add(files...)
		k.nsfwTagged(ctx, tag)
	}
	return tagError(err)
}

// AddNew puts the tag that was typed on the files (ADR 0049 §6): a kind
// prefix names its kind; the tag Complete matches, else a new one of the
// kind, General without a prefix.
func (s *TagService) AddNew(files []int64, text string) (api.Tag, error) {
	kind, name := search.SplitKind(text)
	if name = tagName(name); name == "" {
		return api.Tag{}, errTagNameEmpty()
	}
	ctx := context.Background()
	l, err := s.lookup(ctx)
	if err != nil {
		return api.Tag{}, err
	}
	id, choose := l.match(kind, name)
	if len(choose) > 1 {
		return api.Tag{}, errTagNameAmbiguous(name)
	}
	isNew := id == 0
	key := tagkey.Alias(name) // a new name of that text waits in Review: its files are merged again
	err = s.core.InStepPartly(ctx, stepOf("tags.add", len(files), "tag", name), func(step c.StepID) error {
		if isNew {
			if id, err = s.core.Lib.PutTag(ctx, step, c.Tag{Type: cmp.Or(kind, c.TagGeneral), Name: name}); err != nil {
				return storeError(err, errTagUnknown())
			}
		}
		return s.add(step, files, id)
	}, func() { logError("tags: a new tag put on no file", s.vocabularyChanged(nil, id, key)) })
	switch {
	case err != nil:
		return api.Tag{}, err
	case isNew && len(files) == 0:
		err = s.vocabularyChanged(nil, id, key)
	case isNew: // add told the files that have it; no other shows it
		err = s.core.vocabularyChanged(ctx, []c.TagID{id}, []string{key})
	}
	if err != nil {
		return api.Tag{}, err
	}
	return s.tag(id)
}

// tagName is a tag's name as typed, with one space between words.
func tagName(name string) string { return strings.Join(strings.Fields(name), " ") }

// tag is one tag with its use, as the list of tags has it, made without the
// others.
func (s *TagService) tag(id c.TagID) (api.Tag, error) {
	ctx := context.Background()
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return api.Tag{}, tagError(err)
	}
	at := slices.IndexFunc(tags, func(t c.Tag) bool { return t.ID == id })
	if at < 0 {
		return api.Tag{}, errTagUnknown()
	}
	one := []c.Tag{tags[at]}
	if len(s.core.shownTags(slices.Clone(one))) == 0 {
		return tagDTO(one[0], 0), nil // NSFW, put on files that are hidden by it: not in the list
	}
	out, err := s.detailed(ctx, s.core.ShowsHidden(), one, charactersOf(tags), nil, nil)
	if err != nil {
		return api.Tag{}, err
	}
	return s.counted(out[0])
}

// counted is a tag just written with its uses counted now: the uses the
// count service holds follow the write a moment later (ADR 0051).
func (s *TagService) counted(t api.Tag) (api.Tag, error) {
	id := c.TagID(t.ID)
	uses, err := s.core.Lib.CountTagsIn(context.Background(), c.Query{ShowHidden: s.core.ShowsHidden(), Nsfw: s.core.Nsfw(), AllTags: []c.TagID{id}})
	if err != nil {
		return api.Tag{}, storeError(err, errTagUnknown())
	}
	t.Count = uses[id]
	return t, nil
}

// TakeOff takes a tag off files by hand.
func (s *TagService) TakeOff(files []int64, tag int64) error {
	return s.core.takeOff(context.Background(), files, []int64{tag})
}

// takeOff takes tags off files, by whoever ctx names, as one step: one
// tag is TakeOff's step; more name the first two and count them.
func (k *Core) takeOff(ctx context.Context, files []int64, tags []int64) error {
	tags = conv.Distinct(tags)
	if len(tags) == 0 {
		return nil
	}
	info := k.tagStep(ctx, "tags.off", len(files), tagArg{api.ValueTag, c.TagID(tags[0])})
	if len(tags) > 1 {
		if err := k.knownTags(ctx, tags); err != nil {
			return err
		}
		info = k.tagStep(ctx, "tags.offMany", len(files), tagArg{api.ValueTag, c.TagID(tags[0])}, tagArg{"second", c.TagID(tags[1])})
		info.Args["tags"] = strconv.Itoa(len(tags))
	}
	told := func() {
		k.TagsChanged.Add(files...)
		k.nsfwTagged(ctx, conv.Typed[c.TagID](tags)...)
	}
	err := k.InStepPartly(ctx, info, func(step c.StepID) error {
		for _, tag := range tags {
			if err := k.Lib.TakeOff(ctx, step, conv.Typed[c.FileID](files), c.TagID(tag)); err != nil {
				return tagError(err)
			}
		}
		return nil
	}, told)
	if err == nil {
		told()
	}
	return err
}

// tagError is a store error of a call about a tag: a missing row is the tag.
// The tag NSFW, which comes with the app, is neither renamed nor deleted.
func tagError(err error) error {
	if errors.Is(err, c.ErrBuiltinTag) {
		return apierr.TagBuiltin(c.NsfwName)
	}
	return storeError(err, errTagUnknown())
}

func errTagMediaUnknown(media string) error {
	return fail(api.APIInvalid, api.ReasonTagMediaUnknown, "A tag is for any file, images or videos, not "+media,
		map[string]string{"media": media})
}
