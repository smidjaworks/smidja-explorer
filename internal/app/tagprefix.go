package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/search"
	"reflib/internal/tagkey"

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
	return api.TagCompletion{
		Kind: string(kind), Name: name,
		Tags:  plain(l.found(kind, name)),
		Match: int64(l.match(kind, name)),
	}, nil
}

// tagLookup is the vocabulary a typed name is looked up in.
type tagLookup struct {
	tags    []c.Tag
	aliases map[c.TagID][]string
}

func (s *TagService) lookup(ctx context.Context) (tagLookup, error) {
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

// match is the tag a typed name is: with a kind, the tag of that kind by
// name, then by an other name; without one, the tag of the name in any
// kind, General first, then in the kind order. 0 for none: a new tag.
func (l tagLookup) match(kind c.TagType, name string) c.TagID {
	if name == "" {
		return 0
	}
	key, alias := tagkey.Fold(name), tagkey.Alias(name)
	var best c.Tag
	for _, t := range l.tags {
		if (kind == "" || t.Type == kind) && tagkey.Fold(t.Name) == key && (best.ID == 0 || before(t.Type, best.Type)) {
			best = t
		}
	}
	if best.ID != 0 || kind == "" {
		return best.ID
	}
	for _, t := range l.tags {
		if t.Type == kind && slices.Contains(l.aliases[t.ID], alias) {
			return t.ID
		}
	}
	return 0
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
	case folded == key:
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
