package app

import (
	"cmp"
	"context"
	"errors"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/search"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// New tags and the two ways to join names (board 49): "New tag" in the tag
// manager, and "Merge into" a name no tag has, which is a rename that keeps
// the old name as an other name. Each is one step of undo.

// Create makes a tag on no file, of the kind its prefix names, else of the
// kind given, General for none (ADR 0049 §6).
func (s *TagService) Create(kind, text string) (api.Tag, error) {
	t, err := s.newTag(kind, text)
	if err != nil {
		return api.Tag{}, err
	}
	ctx := context.Background()
	info := stepOf("tag.new", 0, "tag", t.Name, "tagKind", string(t.Type))
	id, err := asStep(ctx, s.core, info, func(step c.StepID) (c.TagID, error) {
		return s.core.Lib.PutTag(ctx, step, t)
	})
	if errors.Is(err, c.ErrTagTaken) {
		return api.Tag{}, s.takenNow(t)
	}
	if err != nil {
		return api.Tag{}, tagError(err)
	}
	t.ID = id
	// A new name of that text waits in Review: its files are merged again.
	if err := s.vocabularyChanged(nil, id, tagkey.Alias(t.Name)); err != nil {
		return api.Tag{}, err
	}
	return tagDTO(t, 0), nil
}

// newTag reads the text of a new tag and checks it: a known kind, a name,
// none a tag of the kind has, and none that is another tag's other name.
func (s *tagVocab) newTag(kind, text string) (c.Tag, error) {
	prefix, name := search.SplitKind(text)
	t := c.Tag{Type: cmp.Or(prefix, c.TagType(kind), c.TagGeneral), Name: tagName(name)}
	switch {
	case !knownKind(t.Type):
		return t, errTagKindUnknown(kind)
	case t.Name == "":
		return t, errTagNameEmpty()
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return t, err
	}
	if other, taken := kindNamed(vocab, t.Type, t.Name); taken {
		return t, errTagNameTaken(other)
	}
	return t, s.notAnOtherName(vocab, t.Name, 0)
}

// notAnOtherName refuses a name that is the other name of a tag but this
// one (0 for none): one text, one tag. The other names of a tag that is not
// in the vocabulary given, one folded in at once, are free.
func (s *tagVocab) notAnOtherName(vocab map[c.TagID]c.Tag, name string, this c.TagID) error {
	other, taken, err := s.otherNamed(vocab, name)
	if err != nil || !taken || other.ID == this {
		return err
	}
	return errTagNameIsAlias(tagkey.Alias(name), other)
}

// otherNamed finds the tag of the vocabulary whose other name the name is.
func (s *tagVocab) otherNamed(vocab map[c.TagID]c.Tag, name string) (c.Tag, bool, error) {
	owner, err := s.aliasOwner(tagkey.Alias(name))
	if err != nil {
		return c.Tag{}, false, err
	}
	other, found := vocab[owner]
	return other, found, nil
}

// RenameKeeping gives a tag a name no tag of its kind has and keeps its old
// name as an other name, in one step: "Merge into" a name no tag has.
func (s *TagService) RenameKeeping(tag int64, name string) error {
	name = tagName(name)
	if name == "" {
		return errTagNameEmpty()
	}
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	was, ok := vocab[c.TagID(tag)]
	if !ok {
		return errTagUnknown()
	}
	keep := tagkey.Alias(was.Name)
	if err := s.keptFits(vocab, was, name, keep); err != nil {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, "tag.renameKeep", 0, tagArg{api.ValueTag, was.ID})
	info.Args["name"] = name
	return s.core.InStep(ctx, info, func(step c.StepID) error {
		if err := s.change(step, tag, func(t *c.Tag) error { t.Name = name; return nil }); err != nil {
			return err
		}
		if keep == tagkey.Alias(name) {
			return nil
		}
		return s.addAlias(step, tag, keep, aliasRule{origin: c.AliasMerge, anyway: true})
	})
}

// keptFits checks a rename that keeps the old name before anything is
// changed: the new name no tag of the kind has and no other tag's other
// name, the old one no other tag's other name and no name of a tag of
// another kind. The vocabulary given is without the tags folded in at once:
// their other names go to this tag.
func (s *TagService) keptFits(vocab map[c.TagID]c.Tag, was c.Tag, name, keep string) error {
	renamed := was
	renamed.Name = name
	if other, taken := named(vocab, renamed); taken {
		return errTagNameTaken(other)
	}
	if err := s.renamedFits(vocab, was, name); err != nil {
		return err
	}
	owner, err := s.aliasOwner(keep)
	switch {
	case err != nil:
		return err
	case owner != 0 && owner != was.ID:
		if other, stays := vocab[owner]; stays {
			return errAliasTaken(keep, other)
		}
	}
	if other, ok := otherKindNamed(vocab, renamed, keep); ok {
		return errAliasIsTag(keep, other)
	}
	return nil
}

// errTagNameIsAlias refuses a tag's new name that is another tag's other
// name, in any kind: one text, one tag (ADR 0049 §3).
func errTagNameIsAlias(alias string, owner c.Tag) error {
	return fail(api.APIInvalid, api.ReasonTagNameIsAlias, alias+" is another name of "+owner.Name,
		map[string]string{
			api.ValueAlias: alias, api.ValueTag: strconv.FormatInt(int64(owner.ID), 10), api.ValueName: owner.Name, api.ValueKind: string(owner.Type),
		})
}
