package app

import (
	"context"
	"errors"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The tag manager, first version (board 32, ADR 0034): renaming, kinds,
// series, aliases, merging and deleting. Every change sends tags.changed as
// a reset, since a tag's name or kind shows wherever the tag does.

// Managed lists every tag, counted over every file, hidden ones too.
func (s *TagService) Managed() ([]api.TagDTO, error) { return s.list(true) }

// Rename gives a tag another name of the same kind.
func (s *TagService) Rename(tag int64, name string) error {
	name = tagName(name)
	if name == "" {
		return errTagNameEmpty()
	}
	_, err := s.change(tag, func(t *c.Tag) error {
		t.Name = name
		return nil
	})
	return err
}

// SetKind changes a tag's kind. A character that becomes something else
// loses its series, and a series its characters.
func (s *TagService) SetKind(tag int64, kind string) error {
	k := c.TagType(kind)
	if !knownKind(k) {
		return errTagKindUnknown(kind)
	}
	was, err := s.change(tag, func(t *c.Tag) error {
		t.Type = k
		if k != c.TagCharacter {
			t.Parent = 0
		}
		return nil
	})
	if err != nil || was.Type != c.TagSeries || k == c.TagSeries {
		return err
	}
	return s.dropCharacters(was.ID)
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
	_, err := s.change(tag, func(t *c.Tag) error {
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
}

// AddAlias gives a tag another name, normalised.
func (s *TagService) AddAlias(tag int64, alias string) error {
	text := c.NormalAlias(alias)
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
	return s.vocabularyChanged(s.core.Lib.PutAlias(context.Background(), c.Alias{Text: text, Tag: c.TagID(tag)}))
}

// RemoveAlias takes an alias off a tag; one the tag does not have is left.
func (s *TagService) RemoveAlias(tag int64, alias string) error {
	text := c.NormalAlias(alias)
	owner, err := s.aliasOwner(text)
	if err != nil || owner != c.TagID(tag) {
		return err
	}
	return s.vocabularyChanged(s.core.Lib.DeleteAlias(context.Background(), text))
}

// Merge folds one tag into another.
func (s *TagService) Merge(from, into int64) error {
	if from == into {
		return errTagMergeSelf()
	}
	return s.vocabularyChanged(s.core.Lib.MergeTags(context.Background(), c.TagID(from), c.TagID(into)))
}

// Delete removes a tag from every file, with its aliases.
func (s *TagService) Delete(tag int64) error {
	return s.vocabularyChanged(s.core.Lib.DeleteTag(context.Background(), c.TagID(tag)))
}

// DeleteEmpty deletes every tag no file carries and says how many went.
func (s *TagService) DeleteEmpty() (int, error) {
	gone, err := s.core.Lib.DeleteEmptyTags(context.Background())
	if err != nil {
		return 0, tagError(err)
	}
	if len(gone) > 0 {
		s.core.TagsChanged.Reset()
	}
	return len(gone), nil
}

// change applies edit to a tag and stores it, unless another tag of its kind
// has its new name. It returns the tag as it was.
func (s *TagService) change(tag int64, edit func(t *c.Tag) error) (c.Tag, error) {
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
	_, err = s.core.Lib.PutTag(context.Background(), t)
	if errors.Is(err, c.ErrTagTaken) {
		return was, s.takenNow(t)
	}
	return was, s.vocabularyChanged(err)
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
func (s *TagService) dropCharacters(series c.TagID) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	for _, t := range vocab {
		if t.Parent != series {
			continue
		}
		t.Parent = 0
		if _, err := s.core.Lib.PutTag(context.Background(), t); err != nil {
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
// that went through.
func (s *TagService) vocabularyChanged(err error) error {
	if err == nil {
		s.core.TagsChanged.Reset()
	}
	return tagError(err)
}

// knownKind reports whether a tag can be of this kind.
func knownKind(k c.TagType) bool {
	switch k {
	case c.TagCharacter, c.TagSeries, c.TagArtist, c.TagGeneral, c.TagMedium, c.TagSubject:
		return true
	}
	return false
}
