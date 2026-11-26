package merge

import (
	"cmp"
	"slices"
	"strings"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// maxSplitWords is the most words of a Danbooru name one known key may
// take.
const maxSplitWords = 6

// Vocabulary is what a raw tag is looked up in: the tags by the key of
// their names, the aliases, and the ignored names (ADR 0045 §3).
type Vocabulary struct {
	byID    map[c.TagID]c.Tag
	names   map[string][]c.Tag // by tagkey.Alias of the name, by ID
	aliases map[string]c.TagID
	ignored map[string]bool
}

// NewVocabulary builds the vocabulary. The ignored names are the built-in
// list with the owner's words on top.
func NewVocabulary(tags []c.Tag, aliases []c.Alias, ignored []c.IgnoredName) *Vocabulary {
	v := &Vocabulary{
		byID: map[c.TagID]c.Tag{}, names: map[string][]c.Tag{},
		aliases: map[string]c.TagID{}, ignored: map[string]bool{},
	}
	for _, t := range tags {
		v.byID[t.ID] = t
		key := tagkey.Alias(t.Name)
		v.names[key] = append(v.names[key], t)
	}
	for _, list := range v.names {
		slices.SortFunc(list, func(a, b c.Tag) int { return cmp.Compare(a.ID, b.ID) })
	}
	for _, a := range aliases {
		v.aliases[a.Text] = a.Tag
	}
	for _, key := range Housekeeping {
		v.ignored[key] = true
	}
	for _, n := range ignored {
		v.ignored[n.Key] = n.Ignored
	}
	return v
}

// Tag is the tag with this ID.
func (v *Vocabulary) Tag(id c.TagID) (c.Tag, bool) {
	t, ok := v.byID[id]
	return t, ok
}

// Ignored says whether the merge drops a key.
func (v *Vocabulary) Ignored(key string) bool { return v.ignored[key] }

// BuiltIn says whether a key is one of the built-in housekeeping names.
func BuiltIn(key string) bool { return slices.Contains(Housekeeping, key) }

// IgnoredKeys lists the keys the merge drops, sorted.
func (v *Vocabulary) IgnoredKeys() []string {
	out := []string{}
	for key, on := range v.ignored {
		if on {
			out = append(out, key)
		}
	}
	slices.Sort(out)
	return out
}

// Lookup finds the tag of a key: with a kind, a tag of that kind with the
// name; without one, the only tag with the name; then the alias. An alias
// is the owner's mapping and holds whatever the kind.
func (v *Vocabulary) Lookup(key string, kind c.TagType) (c.Tag, bool) {
	named := v.names[key]
	if kind != "" {
		for _, t := range named {
			if t.Type == kind {
				return t, true
			}
		}
	} else if len(named) == 1 {
		return named[0], true
	}
	if id, ok := v.aliases[key]; ok {
		t, ok := v.byID[id]
		return t, ok
	}
	return c.Tag{}, false
}

// split matches a Danbooru name's tag part against the known keys,
// greedily, longest first; the words left over are dropped.
func (v *Vocabulary) split(text string) []c.Tag {
	words := strings.Fields(tagkey.Alias(text))
	var out []c.Tag
	for i := 0; i < len(words); {
		n, t := v.longest(words[i:])
		if n == 0 {
			i++
			continue
		}
		out = append(out, t)
		i += n
	}
	return out
}

// longest is the longest run of words at the start that is a known key
// not ignored, and its tag; 0 when none is.
func (v *Vocabulary) longest(words []string) (int, c.Tag) {
	for n := min(maxSplitWords, len(words)); n > 0; n-- {
		key := strings.Join(words[:n], " ")
		if v.ignored[key] {
			continue
		}
		if t, ok := v.Lookup(key, ""); ok {
			return n, t
		}
	}
	return 0, c.Tag{}
}
