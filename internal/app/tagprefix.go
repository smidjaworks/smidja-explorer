package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/search"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// maxCompletions caps the tags Complete lists.
const maxCompletions = 50

// Complete reads what was typed in the tag field (ADR 0049 §6): the kind
// its prefix names, the name, the tags found, and the one AddNew would
// put on the files.
func (s *TagService) Complete(text string) (api.TagCompletion, error) {
	kind, name := search.SplitKind(text)
	name = tagName(name)
	l, err := s.lookup(context.Background())
	if err != nil {
		return api.TagCompletion{}, err
	}
	l.tags = s.core.shownTags(l.tags) // the tag NSFW is not offered while hidden; typed whole, AddNew finds it
	match, choose := l.match(kind, name)
	return api.TagCompletion{
		Kind: string(kind), Name: name,
		Tags:   conv.Plain(l.found(kind, name)),
		Match:  int64(match),
		Choose: conv.Plain(choose),
	}, nil
}

// tagLookup is the vocabulary a typed name is looked up in.
type tagLookup struct {
	tags    []c.Tag
	aliases map[c.TagID][]string
}

func (s *tagVocab) lookup(ctx context.Context) (tagLookup, error) {
	tags, err := s.core.Lib.Tags(ctx, "")
	if err != nil {
		return tagLookup{}, tagError(err)
	}
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return tagLookup{}, tagError(err)
	}
	l := tagLookup{tags: tags, aliases: map[c.TagID][]string{}}
	for _, a := range aliases {
		l.aliases[a.Tag] = append(l.aliases[a.Tag], a.Text)
	}
	return l, nil
}

// match is the tag a typed name is: the tag of the name, of the kind if
// given, else in any kind with General first, then in the kind order;
// failing that, the tag whose other name it is, of the kind if given. 0
// for none: a new tag. An other name of tags of several kinds is none of
// them: choose lists them, and nothing is made (the tag field shows them).
func (l tagLookup) match(kind c.TagType, name string) (c.TagID, []c.TagID) {
	if name == "" {
		return 0, nil
	}
	key, alias := tagkey.Fold(name), tagkey.Alias(name)
	var best c.Tag
	for _, t := range l.tags {
		if (kind == "" || t.Type == kind) && tagkey.Fold(t.Name) == key && (best.ID == 0 || before(t.Type, best.Type)) {
			best = t
		}
	}
	if best.ID != 0 {
		return best.ID, nil
	}
	var owners []c.TagID
	for _, t := range l.tags {
		if (kind == "" || t.Type == kind) && slices.Contains(l.aliases[t.ID], alias) {
			owners = append(owners, t.ID)
		}
	}
	if len(owners) == 1 {
		return owners[0], nil
	}
	return 0, owners
}

// before says a tag of kind a is taken before one of kind b for a name
// typed without a kind: General first, then the kind order.
func before(a, b c.TagType) bool {
	rank := func(k c.TagType) int {
		if k == c.TagGeneral {
			return -1
		}
		return slices.Index(c.TagKinds, k)
	}
	return rank(a) < rank(b)
}

// found lists the tags whose name or other name holds the typed one, of
// the kind if given: an exact name first, then a name starting with it,
// one holding it, an other name holding it; then by name. A kind with no
// name lists that kind's tags; no kind and no name, none.
func (l tagLookup) found(kind c.TagType, name string) []c.TagID {
	if name == "" && kind == "" {
		return []c.TagID{}
	}
	key, alias := tagkey.Fold(name), tagkey.Alias(name)
	type hit struct {
		tag  c.Tag
		rank int
	}
	var hits []hit
	for _, t := range l.tags {
		if kind != "" && t.Type != kind {
			continue
		}
		if r := l.rank(t, key, alias); r >= 0 {
			hits = append(hits, hit{t, r})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(tagkey.Fold(a.tag.Name), tagkey.Fold(b.tag.Name)),
			cmp.Compare(a.tag.ID, b.tag.ID))
	})
	out := make([]c.TagID, 0, min(len(hits), maxCompletions))
	for _, h := range hits[:min(len(hits), maxCompletions)] {
		out = append(out, h.tag.ID)
	}
	return out
}

// rank is how well a tag fits a typed name, folded as a name (key) and as
// an other name (alias): 0 best; -1 not at all.
func (l tagLookup) rank(t c.Tag, key, alias string) int {
	folded := tagkey.Fold(t.Name)
	switch {
	case folded == key, slices.Contains(l.aliases[t.ID], alias):
		return 0
	case strings.HasPrefix(folded, key):
		return 1
	case strings.Contains(folded, key):
		return 2
	case slices.ContainsFunc(l.aliases[t.ID], func(a string) bool { return strings.Contains(a, alias) }):
		return 3
	}
	return -1
}
