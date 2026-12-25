package app

import (
	"cmp"
	"context"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// Several tags merged into one (board 74, ADR 0047 question 18): the merge
// of two, over every tag picked, as one step of undo; the tag kept may take
// another name and keep its own as an other name, as board 49's rename.

// MergeMany folds the tags of from into the tag into, as one step. A name
// that is not into's own renames it after the merges and keeps its old name;
// a name of one of the tags picked keeps that tag instead.
func (s *TagService) MergeMany(from []int64, into int64, name string) error {
	vocab, err := s.vocabulary()
	if err != nil {
		return err
	}
	set, err := pickedSet(vocab, from, into)
	if err != nil {
		return err
	}
	set = set.named(tagName(name))
	if err := s.renameFits(vocab, set); err != nil {
		return err
	}
	if err := s.byFiles(set.from); err != nil {
		return err
	}
	ctx := context.Background()
	info := s.core.tagStep(ctx, stepMergeMany, 0, tagArg{api.ValueInto, set.into.ID})
	info.Args["tags"] = strconv.Itoa(len(set.from) + 1)
	if set.name != "" {
		info.Args["into"] = set.name // the label names the tag as it is called after
	}
	return s.mergeAll(ctx, info, set.from, set.into, set.rename(s))
}

// mergeSet is a merge of several tags: those folded in, the one kept, and
// the name it takes after ("" for its own).
type mergeSet struct {
	from []c.Tag
	into c.Tag
	name string
}

// pickedSet reads the tags picked, each once and into apart: all there, at
// least two, and of one kind (ADR 0049 §3).
func pickedSet(vocab map[c.TagID]c.Tag, from []int64, into int64) (mergeSet, error) {
	kept, ok := vocab[c.TagID(into)]
	if !ok {
		return mergeSet{}, errTagUnknown()
	}
	set := mergeSet{into: kept}
	for _, id := range from {
		t, ok := vocab[c.TagID(id)]
		switch {
		case !ok:
			return mergeSet{}, errTagUnknown()
		case t.ID == kept.ID || slices.ContainsFunc(set.from, func(x c.Tag) bool { return x.ID == t.ID }):
			continue
		case t.Type != kept.Type:
			return mergeSet{}, errTagMergeKind(t, kept)
		}
		set.from = append(set.from, t)
	}
	if len(set.from) == 0 {
		return mergeSet{}, errTagMergeSelf()
	}
	return set, nil
}

// named settles the name the kept tag takes: its own is none; the name of
// another tag picked keeps that tag in its place, under the name as typed.
func (m mergeSet) named(name string) mergeSet {
	at := slices.IndexFunc(m.from, func(t c.Tag) bool { return tagkey.Fold(t.Name) == tagkey.Fold(name) })
	if name != "" && at >= 0 {
		m.from[at], m.into = m.into, m.from[at]
	}
	if name != m.into.Name {
		m.name = name
	}
	return m
}

// renameFits checks the name the kept tag takes before anything changes:
// no tag of the kind but those picked has it, and the old name can stay as
// an other name. A name only in another case is a plain rename.
func (s *TagService) renameFits(vocab map[c.TagID]c.Tag, m mergeSet) error {
	if m.name == "" || m.caseOnly() {
		return nil
	}
	rest := without(vocab, m.from)
	return s.keptFits(rest, m.into, m.name, tagkey.Alias(m.into.Name))
}

// caseOnly reports whether the new name is the kept tag's in another case or
// character form (tagkey.Fold).
func (m mergeSet) caseOnly() bool { return tagkey.Fold(m.name) == tagkey.Fold(m.into.Name) }

// without is the vocabulary without the tags folded in: their names are free.
func without(vocab map[c.TagID]c.Tag, gone []c.Tag) map[c.TagID]c.Tag {
	out := make(map[c.TagID]c.Tag, len(vocab))
	for id, t := range vocab {
		if !slices.ContainsFunc(gone, func(g c.Tag) bool { return g.ID == id }) {
			out[id] = t
		}
	}
	return out
}

// byFiles orders the tags folded in by how many files have them, most
// first: the description of the next on most files is the one taken when
// the kept tag has none (board 74, rule 5).
func (s *TagService) byFiles(from []c.Tag) error {
	uses, err := s.core.Counts.TagUses(context.Background(), true)
	if err != nil {
		return tagError(err)
	}
	slices.SortStableFunc(from, func(a, b c.Tag) int {
		return cmp.Or(cmp.Compare(uses[b.ID], uses[a.ID]), cmp.Compare(a.ID, b.ID))
	})
	return nil
}

// rename is the last part of the step: the kept tag takes the new name and
// keeps its own as an other name, as RenameKeeping does; nil for none.
func (m mergeSet) rename(s *TagService) func(step c.StepID) error {
	if m.name == "" {
		return nil
	}
	return func(step c.StepID) error {
		if err := s.change(step, int64(m.into.ID), func(t *c.Tag) error { t.Name = m.name; return nil }); err != nil {
			return err
		}
		keep := tagkey.Alias(m.into.Name)
		if keep == tagkey.Alias(m.name) {
			return nil
		}
		return s.addAlias(step, int64(m.into.ID), keep, aliasRule{origin: c.AliasMerge, anyway: true})
	}
}

func errTagMergeSelf() error {
	return fail(api.APIInvalid, api.ReasonTagMergeSelf, "A tag cannot be merged into itself", nil)
}

func errTagMergeKind(from, into c.Tag) error {
	return fail(api.APIInvalid, api.ReasonTagMergeKind, "Only tags of one kind are merged",
		map[string]string{
			api.ValueTag: strconv.FormatInt(int64(from.ID), 10), api.ValueName: from.Name, api.ValueKind: string(from.Type),
			api.ValueInto: strconv.FormatInt(int64(into.ID), 10), "intoName": into.Name, "intoKind": string(into.Type),
		})
}
