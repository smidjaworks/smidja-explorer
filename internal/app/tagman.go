package app

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/tags/tagalike"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The tag manager, first version (board 32, ADR 0034): renaming, kinds,
// series, aliases, merging and deleting. Every change sends tags.changed as
// a reset, since a tag's name or kind shows wherever the tag does.

// Managed lists every tag, counted over every file, hidden ones too, with
// how many library files have it only suggested.
func (s *TagService) Managed() ([]api.Tag, error) {
	checks, err := s.checks(context.Background())
	if err != nil {
		return nil, err
	}
	suspect := map[string]bool{}
	for _, check := range checks {
		suspect[check.Text] = true
	}
	out, err := s.list(true, suspect)
	if err != nil {
		return nil, err
	}
	suggested, err := s.core.Counts.Suggested(context.Background())
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	for i := range out {
		out[i].Suggested = suggested[c.TagID(out[i].ID)]
	}
	return out, nil
}

// Duplicates lists the possible duplicates (ADR 0045 §9), without the pairs
// answered "Not the same".
func (s *TagService) Duplicates() ([]api.TagPair, error) {
	ctx := context.Background()
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return nil, tagError(err)
	}
	tags = s.core.shownTags(tags)
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	notSame, err := s.core.Lib.NotDuplicates(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	return conv.Map(tagalike.Pairs(tags, aliases, notSame), func(p tagalike.Pair) api.TagPair {
			return api.TagPair{A: int64(p.A), B: int64(p.B), Reason: p.Reason, Across: p.Across}
		}),

		nil
}

// NotDuplicates keeps "Not the same" for two tags.
func (s *TagService) NotDuplicates(a, b int64) error {
	if a == b {
		return errTagMergeSelf()
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.notSame", 0, tagArg{api.ValueTag, c.TagID(a)}, tagArg{"other", c.TagID(b)})
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		if err := s.core.Lib.SetNotDuplicate(ctx, step, c.NewTagPair(c.TagID(a), c.TagID(b))); err != nil {
			return tagError(err)
		}
		s.core.TagsChanged.Reset()
		return nil
	})
}

// Rename gives a tag another name of the same kind.
func (s *TagService) Rename(tag int64, name string) error {
	name = tagName(name)
	if name == "" {
		return errTagNameEmpty()
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.rename", 0, tagArg{api.ValueTag, c.TagID(tag)})
	info.Args["name"] = name
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.change(step, tag, func(t *c.Tag) error {
			t.Name = name
			return nil
		})
	})
}

// SetKind changes a tag's kind. A character that becomes something else
// loses its series, and a series its characters (the store's PutTag).
func (s *TagService) SetKind(tag int64, kind string) error {
	k := c.TagType(kind)
	if !knownKind(k) {
		return errTagKindUnknown(kind)
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.kind", 0, tagArg{api.ValueTag, c.TagID(tag)})
	info.Args["kind"] = kind
	err := s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.change(step, tag, func(t *c.Tag) error {
			t.Type = k
			return nil
		})
	})
	if err == nil {
		s.core.peopleChanged(ctx)
	}
	return err
}

// SetSeries replaces a character's series (ADR 0049 §4); none clears them.
func (s *TagService) SetSeries(tag int64, series []int64) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	t, list, err := seriesOf(vocab, tag, series)
	if err != nil {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.series", 0, tagArg{api.ValueTag, c.TagID(tag)})
	info.Args["count"] = strconv.Itoa(len(list))
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.SetSeries(ctx, step, t.ID, list), t.ID, tagkey.Alias(t.Name))
	})
}

// seriesOf checks a character and its series, each once.
func seriesOf(vocab map[c.TagID]c.Tag, tag int64, series []int64) (c.Tag, []c.TagID, error) {
	t, ok := vocab[c.TagID(tag)]
	switch {
	case !ok:
		return c.Tag{}, nil, errTagUnknown()
	case t.Type != c.TagCharacter:
		return c.Tag{}, nil, errTagNotCharacter()
	}
	list, err := seriesList(vocab, series)
	return t, list, err
}

// seriesList is a list of series by ID, each once, sorted; a tag that is
// not a series is refused.
func seriesList(vocab map[c.TagID]c.Tag, series []int64) ([]c.TagID, error) {
	list := []c.TagID{}
	for _, id := range series {
		st, ok := vocab[c.TagID(id)]
		switch {
		case !ok:
			return nil, errTagUnknown()
		case st.Type != c.TagSeries:
			return nil, errTagNotSeries(st.Name)
		}
		list = append(list, st.ID)
	}
	slices.Sort(list)
	return slices.Compact(list), nil
}

// AddAlias gives a tag another name, normalised, unless it names another
// thing (ADR 0049 §3); anyway lets through a text the sources state as
// another kind.
func (s *TagService) AddAlias(tag int64, alias string, anyway bool) error {
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.alias", 0, tagArg{api.ValueTag, c.TagID(tag)})
	info.Args["alias"] = tagkey.Alias(alias)
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.addAlias(step, tag, alias, aliasRule{origin: c.AliasManual, anyway: anyway})
	})
}

// aliasRule is how an other name is made: its origin, and whether a text
// the sources state as another kind is let through.
type aliasRule struct {
	origin c.AliasOrigin
	anyway bool
}

// addAlias gives a tag another name, normalised, as part of a step.
func (s *tagVocab) addAlias(step c.StepID, tag int64, alias string, rule aliasRule) error {
	text := tagkey.Alias(alias)
	if text == "" {
		return errAliasEmpty()
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return errTagUnknown()
	}
	owner, err := s.aliasOwner(text)
	switch {
	case err != nil:
		return err
	case owner == t.ID:
		return nil
	case owner != 0:
		return errAliasTaken(text, vocab[owner])
	}
	if err := s.aliasFits(vocab, t, text, rule.anyway); err != nil {
		return err
	}
	err = s.core.Lib.PutAlias(context.Background(), step, c.Alias{Text: text, Tag: t.ID, Origin: rule.origin})
	if taken, ok := errors.AsType[*c.AliasTakenError](err); ok {
		return errAliasTaken(text, vocab[taken.Tag])
	}
	return s.vocabularyChanged(err, t.ID, text)
}

// aliasFits refuses an other name of t that names a tag of another kind,
// or, unless anyway, that the sources state as another kind.
func (s *tagVocab) aliasFits(vocab map[c.TagID]c.Tag, t c.Tag, text string, anyway bool) error {
	if other, ok := otherKindNamed(vocab, t, text); ok {
		return errAliasIsTag(text, other)
	}
	if anyway {
		return nil
	}
	census, err := s.core.Lib.NameKinds(context.Background(), []string{text})
	if err != nil {
		return tagError(err)
	}
	if stated, ok := merge.Unfitting(census[text], t.Type); ok {
		return errAliasKindStated(text, stated)
	}
	return nil
}

// otherKindNamed finds a tag of another kind than t whose name is the
// text, a person's and an artist's of one name excepted (ADR 0049 §1).
func otherKindNamed(vocab map[c.TagID]c.Tag, t c.Tag, text string) (c.Tag, bool) {
	for _, other := range sortedTags(vocab) {
		if other.Type != t.Type && !merge.Roles(other.Type, t.Type) && tagkey.Alias(other.Name) == text {
			return other, true
		}
	}
	return c.Tag{}, false
}

// sortedTags is the vocabulary by ID.
func sortedTags(vocab map[c.TagID]c.Tag) []c.Tag {
	out := slices.Collect(maps.Values(vocab))
	slices.SortFunc(out, func(a, b c.Tag) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// RemoveAlias takes an alias off a tag; one the tag does not have is left.
func (s *TagService) RemoveAlias(tag int64, alias string) error {
	text := tagkey.Alias(alias)
	owner, err := s.aliasOwner(text)
	if err != nil || owner != c.TagID(tag) {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.unalias", 0, tagArg{api.ValueTag, c.TagID(tag)})
	info.Args["alias"] = text
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.DeleteAlias(ctx, step, text), c.TagID(tag), text)
	})
}

// Merge folds one tag into another of its kind; two kinds are refused
// (ADR 0049 §3).
func (s *TagService) Merge(from, into int64) error {
	return s.merge(stepMerge, from, into, false)
}

// ChangeKindAndMerge folds a tag into another whatever their kinds, in one
// step: "Change the kind and merge" of Possible duplicates.
func (s *TagService) ChangeKindAndMerge(from, into int64) error {
	return s.merge(stepKindMerge, from, into, true)
}

// merge folds from into into as one step; across lets two kinds through.
// A character keeps the series of both.
func (s *TagService) merge(action string, from, into int64, across bool) error {
	if from == into {
		return errTagMergeSelf()
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	src, okFrom := vocab[c.TagID(from)]
	dst, okInto := vocab[c.TagID(into)]
	switch {
	case !okFrom || !okInto:
		return errTagUnknown()
	case src.Type != dst.Type && !across:
		return errTagMergeKind(src, dst)
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, action, 0, tagArg{api.ValueTag, src.ID}, tagArg{api.ValueInto, dst.ID})
	return s.mergeAll(ctx, info, []c.Tag{src}, dst, nil)
}

// mergeAll folds every tag of from into into, in that order, as one step:
// the one merge of two tags and of several (board 74). then runs last in
// the same step, after the merges; nil for nothing. When one of from is
// never sent, into is not either from here on, and the step says so.
func (s *TagService) mergeAll(ctx context.Context, info c.StepInfo, from []c.Tag, into c.Tag, then func(step c.StepID) error) error {
	ids := conv.Map(from, func(t c.Tag) c.TagID { return t.ID })
	// The files of the tags are found while they are there; the merge then reads the new vocabulary.
	if err := s.core.vocabularyChanged(ctx, ids, nil); err != nil {
		return err
	}
	unsent, err := s.core.keepUnsent(ctx, ids, into.ID)
	if err != nil {
		return err
	}
	if unsent {
		info.Args[argState] = stateNeverSent
	}
	info.Args[argMerged], info.Args[argKept] = joinedIDs(ids), strconv.FormatInt(int64(into.ID), 10)
	keys := conv.Map(from, func(t c.Tag) string { return tagkey.Alias(t.Name) })
	merged := func() error { return s.vocabularyChanged(nil, into.ID, keys...) }
	err = s.core.InStepPartly(ctx, info, func(step c.StepID) error {
		if err := s.keepSeries(ctx, step, from, into); err != nil {
			return err
		}
		for _, src := range from {
			if err := s.core.Lib.MergeTags(ctx, step, src.ID, into.ID); err != nil {
				return tagError(err)
			}
		}
		if err := merged(); err != nil || then == nil {
			return err
		}
		return then(step)
	}, func() {
		logError("tags: a merge that failed half way", merged())
		s.core.peopleChanged(ctx)
	})
	if err == nil {
		s.core.peopleChanged(ctx)
	}
	return err
}

// keepSeries gives a character the series of every character merged into it.
func (s *TagService) keepSeries(ctx context.Context, step c.StepID, from []c.Tag, into c.Tag) error {
	if into.Type != c.TagCharacter {
		return nil
	}
	all := slices.Clone(into.Series)
	for _, t := range from {
		if t.Type == c.TagCharacter {
			all = append(all, t.Series...)
		}
	}
	slices.Sort(all)
	all = slices.Compact(all)
	if len(all) == len(into.Series) {
		return nil
	}
	return tagError(s.core.Lib.SetSeries(ctx, step, into.ID, all))
}

// Delete removes a tag from every file, with its aliases.
func (s *TagService) Delete(tag int64) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.delete", 0, tagArg{api.ValueTag, c.TagID(tag)})
	// The files of the tag are found while it is there; its name may be a new name after.
	if err := s.core.vocabularyChanged(ctx, []c.TagID{c.TagID(tag)}, nil); err != nil {
		return err
	}
	err = s.core.InStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.DeleteTag(ctx, step, c.TagID(tag)), 0, tagkey.Alias(vocab[c.TagID(tag)].Name))
	})
	if err == nil {
		s.core.peopleChanged(ctx)
	}
	return err
}

// DeleteEmpty deletes those of the tags that no file carries and says how
// many went: "Delete them all" names the tags its list shows.
func (s *TagService) DeleteEmpty(tags []int64) (int, error) {
	if len(tags) == 0 {
		return 0, nil // nil would be every tag to the store
	}
	ctx := context.Background()
	gone, err := asStep(ctx, s.core, stepOf("tags.deleteEmpty", 0), func(step c.StepID) ([]c.TagID, error) {
		return s.core.Lib.DeleteEmptyTags(ctx, step, conv.Typed[c.TagID](tags))
	})
	if err != nil {
		return 0, tagError(err)
	}
	if len(gone) == 0 {
		return 0, nil
	}
	s.core.TagsChanged.Reset()
	s.core.peopleChanged(ctx)
	// Their suggestions went with them; the items that named them are merged again.
	return len(gone), s.core.vocabularyChanged(ctx, gone, nil)
}

// change applies edit to a tag and stores it, unless another tag of its kind
// has its new name, or any other tag has it as an other name. An other name
// of its own that it takes as its name is that no more.
func (s *TagService) change(step c.StepID, tag int64, edit func(t *c.Tag) error) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	was, ok := vocab[c.TagID(tag)]
	if !ok {
		return errTagUnknown()
	}
	t := was
	if err := edit(&t); err != nil {
		return err
	}
	if other, taken := named(vocab, t); taken {
		return errTagNameTaken(other)
	}
	if err := s.renamedFits(vocab, was, t.Name); err != nil {
		return err
	}
	_, err = s.core.Lib.PutTag(context.Background(), step, t)
	if errors.Is(err, c.ErrTagTaken) {
		return s.takenNow(t)
	}
	if err == nil && t.Name != was.Name {
		err = s.nameNoAlias(step, t)
	}
	return s.vocabularyChanged(err, t.ID, tagkey.Alias(was.Name), tagkey.Alias(t.Name))
}

// renamedFits refuses a new name of a tag that is another tag's other name;
// one that only spells its own name otherwise makes no new text.
func (s *tagVocab) renamedFits(vocab map[c.TagID]c.Tag, was c.Tag, name string) error {
	if tagkey.Alias(name) == tagkey.Alias(was.Name) {
		return nil
	}
	return s.notAnOtherName(vocab, name, was.ID)
}

// nameNoAlias takes the name of a tag off its own other names.
func (s *tagVocab) nameNoAlias(step c.StepID, t c.Tag) error {
	text := tagkey.Alias(t.Name)
	owner, err := s.aliasOwner(text)
	if err != nil || owner != t.ID {
		return err
	}
	return s.core.Lib.DeleteAlias(context.Background(), step, text)
}

// takenNow is the refusal of a name another tag took since it was checked.
func (s *TagService) takenNow(t c.Tag) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	if other, taken := named(vocab, t); taken {
		return errTagNameTaken(other)
	}
	return errTagUnknown()
}

// named finds another tag of t's kind with t's name, told apart as the store
// does (tagkey.Fold).
func named(vocab map[c.TagID]c.Tag, t c.Tag) (c.Tag, bool) {
	for _, other := range vocab {
		if other.ID != t.ID && other.Type == t.Type && tagkey.Fold(other.Name) == tagkey.Fold(t.Name) {
			return other, true
		}
	}
	return c.Tag{}, false
}

// vocabulary is every tag by ID.
func (s *tagVocab) vocabulary() (map[c.TagID]c.Tag, error) {
	vocab, err := s.core.Vocabulary(context.Background())
	return vocab, tagError(err)
}

// aliasOwner is the tag an alias belongs to; 0 if none.
func (s *tagVocab) aliasOwner(text string) (c.TagID, error) {
	aliases, err := s.core.Lib.Aliases(context.Background())
	if err != nil {
		return 0, tagError(err)
	}
	for _, a := range aliases {
		if a.Text == text {
			return a.Tag, nil
		}
	}
	return 0, nil
}

// vocabularyChanged tells every view to read its tags again after a change
// that went through, and has the files it touches merged again: those with
// a suggestion or an item of the tag, or a new name of one of the keys.
func (s *tagVocab) vocabularyChanged(err error, tag c.TagID, keys ...string) error {
	if err != nil {
		return tagError(err)
	}
	s.core.TagsChanged.Reset()
	var tags []c.TagID
	if tag != 0 {
		tags = []c.TagID{tag}
	}
	return s.core.vocabularyChanged(context.Background(), tags, keys)
}

// knownKind reports whether a tag can be of this kind.
func knownKind(k c.TagType) bool { return slices.Contains(c.TagKinds, k) }

func errTagNotSeries(name string) error {
	return fail(api.APIInvalid, api.ReasonTagNotSeries, name+" is not a series", map[string]string{api.ValueName: name})
}

func errAliasTaken(alias string, other c.Tag) error {
	return fail(api.APIInvalid, api.ReasonAliasTaken, alias+" is another name of "+other.Name,
		map[string]string{api.ValueAlias: alias, api.ValueTag: strconv.FormatInt(int64(other.ID), 10), api.ValueName: other.Name})
}

func errAliasIsTag(alias string, other c.Tag) error {
	return fail(api.APIInvalid, api.ReasonAliasIsTag, alias+" is the name of the "+string(other.Type)+" "+other.Name,
		map[string]string{api.ValueAlias: alias, api.ValueTag: strconv.FormatInt(int64(other.ID), 10), api.ValueName: other.Name, api.ValueKind: string(other.Type)})
}

func errAliasKindStated(alias string, stated c.NameKind) error {
	return fail(api.APIInvalid, api.ReasonAliasKindStated, alias+" is named as "+string(stated.Kind)+" by the sources",
		map[string]string{api.ValueAlias: alias, api.ValueKind: string(stated.Kind), api.ValueCount: strconv.Itoa(stated.Files)})
}
