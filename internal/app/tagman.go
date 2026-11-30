package app

import (
	"context"
	"errors"
	"strings"

	"reflib/internal/api"
	"reflib/internal/tagalike"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The tag manager, first version (board 32, ADR 0034): renaming, kinds,
// series, aliases, merging and deleting. Every change sends tags.changed as
// a reset, since a tag's name or kind shows wherever the tag does.

// Managed lists every tag, counted over every file, hidden ones too, with
// how many library files have it only suggested.
func (s *TagService) Managed() ([]api.TagDTO, error) {
	out, err := s.list(true)
	if err != nil {
		return nil, err
	}
	suggested, err := s.core.Lib.SuggestedCounts(context.Background())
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
func (s *TagService) Duplicates() ([]api.TagPairDTO, error) {
	ctx := context.Background()
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return nil, tagError(err)
	}
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	notSame, err := s.core.Lib.NotDuplicates(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	return mapSlice(tagalike.Pairs(tags, aliases, notSame), func(p tagalike.Pair) api.TagPairDTO {
		return api.TagPairDTO{A: int64(p.A), B: int64(p.B), Reason: p.Reason}
	}), nil
}

// NotDuplicates keeps "Not the same" for two tags.
func (s *TagService) NotDuplicates(a, b int64) error {
	if a == b {
		return errTagMergeSelf()
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.notSame", 0, tagArg{"tag", c.TagID(a)}, tagArg{"other", c.TagID(b)})
	return s.core.inStep(ctx, info, func(step c.StepID) error {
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
	info := s.core.tagStep(ctx, "tag.rename", 0, tagArg{"tag", c.TagID(tag)})
	info.Args["name"] = name
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		_, err := s.change(step, tag, func(t *c.Tag) error {
			t.Name = name
			return nil
		})
		return err
	})
}

// SetKind changes a tag's kind. A character that becomes something else
// loses its series, and a series its characters.
func (s *TagService) SetKind(tag int64, kind string) error {
	k := c.TagType(kind)
	if !knownKind(k) {
		return errTagKindUnknown(kind)
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.kind", 0, tagArg{"tag", c.TagID(tag)})
	info.Args["kind"] = kind
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		was, err := s.change(step, tag, func(t *c.Tag) error {
			t.Type = k
			if k != c.TagCharacter {
				t.Parent = 0
			}
			return nil
		})
		if err != nil || was.Type != c.TagSeries || k == c.TagSeries {
			return err
		}
		return s.dropCharacters(step, was.ID)
	})
}

// SetSeries sets a character's series; 0 clears it.
func (s *TagService) SetSeries(tag, series int64) error {
	var parent c.Tag
	if series != 0 {
		vocab, err := s.vocabulary()
		if err != nil {
			return err
		}
		found, ok := vocab[c.TagID(series)]
		if !ok {
			return errTagUnknown()
		}
		parent = found
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.series", 0, tagArg{"tag", c.TagID(tag)}, tagArg{"series", c.TagID(series)})
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		_, err := s.change(step, tag, func(t *c.Tag) error {
			switch {
			case t.Type != c.TagCharacter:
				return errTagNotCharacter()
			case series != 0 && parent.Type != c.TagSeries:
				return errTagNotSeries(parent.Name)
			}
			t.Parent = parent.ID
			return nil
		})
		return err
	})
}

// AddAlias gives a tag another name, normalised.
func (s *TagService) AddAlias(tag int64, alias string) error {
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.alias", 0, tagArg{"tag", c.TagID(tag)})
	info.Args["alias"] = tagkey.Alias(alias)
	return s.core.inStep(ctx, info, func(step c.StepID) error { return s.addAlias(step, tag, alias) })
}

// addAlias gives a tag another name, normalised, as part of a step.
func (s *TagService) addAlias(step c.StepID, tag int64, alias string) error {
	text := tagkey.Alias(alias)
	if text == "" {
		return errAliasEmpty()
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	if _, ok := vocab[c.TagID(tag)]; !ok {
		return errTagUnknown()
	}
	owner, err := s.aliasOwner(text)
	switch {
	case err != nil:
		return err
	case owner == c.TagID(tag):
		return nil
	case owner != 0:
		return errAliasTaken(text, vocab[owner])
	}
	return s.vocabularyChanged(s.core.Lib.PutAlias(context.Background(), step, c.Alias{Text: text, Tag: c.TagID(tag)}), c.TagID(tag), text)
}

// RemoveAlias takes an alias off a tag; one the tag does not have is left.
func (s *TagService) RemoveAlias(tag int64, alias string) error {
	text := tagkey.Alias(alias)
	owner, err := s.aliasOwner(text)
	if err != nil || owner != c.TagID(tag) {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.unalias", 0, tagArg{"tag", c.TagID(tag)})
	info.Args["alias"] = text
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.DeleteAlias(ctx, step, text), c.TagID(tag), text)
	})
}

// Merge folds one tag into another.
func (s *TagService) Merge(from, into int64) error {
	if from == into {
		return errTagMergeSelf()
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	key := tagkey.Alias(vocab[c.TagID(from)].Name)
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.merge", 0, tagArg{"tag", c.TagID(from)}, tagArg{"into", c.TagID(into)})
	// The files of from are found while it is there; the merge then reads the new vocabulary.
	if err := s.core.vocabularyChanged(ctx, []c.TagID{c.TagID(from)}, nil); err != nil {
		return err
	}
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.MergeTags(ctx, step, c.TagID(from), c.TagID(into)), c.TagID(into), key)
	})
}

// Delete removes a tag from every file, with its aliases.
func (s *TagService) Delete(tag int64) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.delete", 0, tagArg{"tag", c.TagID(tag)})
	// The files of the tag are found while it is there; its name may be a new name after.
	if err := s.core.vocabularyChanged(ctx, []c.TagID{c.TagID(tag)}, nil); err != nil {
		return err
	}
	return s.core.inStep(ctx, info, func(step c.StepID) error {
		return s.vocabularyChanged(s.core.Lib.DeleteTag(ctx, step, c.TagID(tag)), 0, tagkey.Alias(vocab[c.TagID(tag)].Name))
	})
}

// DeleteEmpty deletes every tag no file carries and says how many went.
func (s *TagService) DeleteEmpty() (int, error) {
	ctx := context.Background()
	gone, err := asStep(ctx, s.core, stepOf("tags.deleteEmpty", 0), func(step c.StepID) ([]c.TagID, error) {
		return s.core.Lib.DeleteEmptyTags(ctx, step)
	})
	if err != nil {
		return 0, tagError(err)
	}
	if len(gone) == 0 {
		return 0, nil
	}
	s.core.TagsChanged.Reset()
	// Their suggestions went with them; the items that named them are merged again.
	return len(gone), s.core.vocabularyChanged(ctx, gone, nil)
}

// change applies edit to a tag and stores it, unless another tag of its kind
// has its new name. It returns the tag as it was.
func (s *TagService) change(step c.StepID, tag int64, edit func(t *c.Tag) error) (c.Tag, error) {
	vocab, err := s.vocabulary()
	if err != nil {
		return c.Tag{}, err
	}
	was, ok := vocab[c.TagID(tag)]
	if !ok {
		return c.Tag{}, errTagUnknown()
	}
	t := was
	if err := edit(&t); err != nil {
		return was, err
	}
	if other, taken := named(vocab, t); taken {
		return was, errTagNameTaken(other)
	}
	_, err = s.core.Lib.PutTag(context.Background(), step, t)
	if errors.Is(err, c.ErrTagTaken) {
		return was, s.takenNow(t)
	}
	return was, s.vocabularyChanged(err, t.ID, tagkey.Alias(was.Name), tagkey.Alias(t.Name))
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

// named finds another tag of t's kind with t's name, in any case.
func named(vocab map[c.TagID]c.Tag, t c.Tag) (c.Tag, bool) {
	for _, other := range vocab {
		if other.ID != t.ID && other.Type == t.Type && strings.EqualFold(other.Name, t.Name) {
			return other, true
		}
	}
	return c.Tag{}, false
}

// dropCharacters clears the series of the characters of a tag that is no
// longer a series.
func (s *TagService) dropCharacters(step c.StepID, series c.TagID) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	for _, t := range vocab {
		if t.Parent != series {
			continue
		}
		t.Parent = 0
		if _, err := s.core.Lib.PutTag(context.Background(), step, t); err != nil {
			return tagError(err)
		}
	}
	return nil
}

// vocabulary is every tag by ID.
func (s *TagService) vocabulary() (map[c.TagID]c.Tag, error) {
	vocab, err := s.core.vocabulary(context.Background())
	return vocab, tagError(err)
}

// vocabulary is every tag by ID, as the store has them.
func (k *Core) vocabulary(ctx context.Context) (map[c.TagID]c.Tag, error) {
	tags, err := k.Lib.Tags(ctx, "")
	return keyed(tags, func(t c.Tag) c.TagID { return t.ID }), err
}

// aliasOwner is the tag an alias belongs to; 0 if none.
func (s *TagService) aliasOwner(text string) (c.TagID, error) {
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
func (s *TagService) vocabularyChanged(err error, tag c.TagID, keys ...string) error {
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
func knownKind(k c.TagType) bool {
	switch k {
	case c.TagCharacter, c.TagSeries, c.TagArtist, c.TagGeneral, c.TagMedium, c.TagSubject:
		return true
	}
	return false
}
