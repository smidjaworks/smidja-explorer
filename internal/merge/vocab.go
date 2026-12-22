package merge

import (
	"cmp"
	"slices"
	"strings"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// maxSplitWords is the most words of a Danbooru name one known key may
// take.
const maxSplitWords = 6

// Vocabulary is what a raw tag is looked up in: the tags by the key of
// their names, the aliases, and the ignored names (ADR 0045 §3); the
// aliases under suspicion (ADR 0049 §7), and the hints a new name's kind
// is guessed from.
type Vocabulary struct {
	byID    map[c.TagID]c.Tag
	names   map[string][]c.Tag // by tagkey.Alias of the name, by ID
	aliases map[string]c.TagID
	ignored map[string]bool
	suspect map[string]bool // alias texts under suspicion
	hints   Hints
}

// Hints are what the library knows of names beyond its tags, for guessing
// the kind of a new name (ADR 0049 §5): the census's stated kinds and the
// counted taggers' labels.
type Hints struct {
	// Stated are the census's stated kinds by key, each key's sorted the
	// most files first (contracts.Library.NameKinds).
	Stated map[string][]c.NameKind
	// Labels are the kinds of the counted taggers' labels by key
	// (LabelKinds).
	Labels map[string]c.TagType
}

// NewVocabulary builds the vocabulary. The ignored names are the built-in
// list with the owner's words on top.
func NewVocabulary(tags []c.Tag, aliases []c.Alias, ignored []c.IgnoredName) *Vocabulary {
	v := &Vocabulary{
		byID: map[c.TagID]c.Tag{}, names: map[string][]c.Tag{},
		aliases: map[string]c.TagID{}, ignored: map[string]bool{}, suspect: map[string]bool{},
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

// Suspect puts these aliases under suspicion: what they resolve is held
// at Not sure (ADR 0049 §7, §8). Call it before the vocabulary is used.
func (v *Vocabulary) Suspect(checks []AliasCheck) {
	for _, ch := range checks {
		v.suspect[ch.Text] = true
	}
}

// Suspected says whether an alias is under suspicion.
func (v *Vocabulary) Suspected(text string) bool { return v.suspect[text] }

// With is the vocabulary with these hints, for the files they were read
// for; v is not changed.
func (v *Vocabulary) With(h Hints) *Vocabulary {
	out := *v
	out.hints = h
	return &out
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

// Lookup finds the tag of a key by kind family (ADR 0049 §8). With an
// identity kind, the tag of that kind by name, then an alias whose tag is
// of that kind, nothing else; with a descriptive kind, the descriptive
// kinds the same way, its own first. Without a kind, the only tag with the
// name, then the alias in any kind.
func (v *Vocabulary) Lookup(key string, kind c.TagType) (c.Tag, bool) {
	t, _, ok := v.lookup(key, kind)
	return t, ok
}

// lookup is Lookup, and whether the tag was found by an alias.
func (v *Vocabulary) lookup(key string, kind c.TagType) (t c.Tag, byAlias, ok bool) {
	if kind == "" {
		if named := v.names[key]; len(named) == 1 {
			return named[0], false, true
		}
		t, ok = v.alias(key)
		return t, ok, ok
	}
	for _, k := range family(kind) {
		if t, ok := v.named(key, k); ok {
			return t, false, true
		}
		if t, ok := v.alias(key); ok && t.Type == k {
			return t, true, true
		}
	}
	return c.Tag{}, false, false
}

// family is the kinds a stated kind may find, its own first: itself for
// an identity kind, every descriptive kind for a descriptive one, in the
// kind order.
func family(kind c.TagType) []c.TagType {
	out := []c.TagType{kind}
	if !descriptive[kind] {
		return out
	}
	for _, k := range c.TagKinds {
		if descriptive[k] && k != kind {
			out = append(out, k)
		}
	}
	return out
}

// named is the tag of the kind with the name's key.
func (v *Vocabulary) named(key string, kind c.TagType) (c.Tag, bool) {
	for _, t := range v.names[key] {
		if t.Type == kind {
			return t, true
		}
	}
	return c.Tag{}, false
}

// alias is the tag an alias maps the key to.
func (v *Vocabulary) alias(key string) (c.Tag, bool) {
	id, ok := v.aliases[key]
	if !ok {
		return c.Tag{}, false
	}
	t, ok := v.byID[id]
	return t, ok
}

// found is a tag a bare key finds, and whether by an alias.
type found struct {
	tag     c.Tag
	byAlias bool
}

// anyKind is what a bare key finds: the tag of its name in each kind, and
// the alias's tag when no tag of that kind has the name.
func (v *Vocabulary) anyKind(key string) []found {
	var out []found
	kinds := map[c.TagType]bool{}
	for _, t := range v.names[key] {
		out = append(out, found{tag: t})
		kinds[t.Type] = true
	}
	if t, ok := v.alias(key); ok && !kinds[t.Type] {
		out = append(out, found{tag: t, byAlias: true})
	}
	return out
}

// split matches a Danbooru name's tag part against the known keys,
// greedily, longest first; the words left over are dropped, and so is a
// known artist's key: the artist part of the name says who drew it.
func (v *Vocabulary) split(text string) []c.Tag {
	words := strings.Fields(tagkey.Alias(text))
	var out []c.Tag
	for i := 0; i < len(words); {
		n, t := v.longest(words[i:])
		if n == 0 {
			i++
			continue
		}
		if t.Type != c.TagArtist {
			out = append(out, t)
		}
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

// artistParts are the artists a stated artist's key names when no artist
// has the whole key and it joins known artists' keys with " and ": a
// Danbooru drawn_by_a_and_b (ADR 0049 §5). Otherwise none.
func (v *Vocabulary) artistParts(key string) []string {
	if _, ok := v.Lookup(key, c.TagArtist); ok {
		return nil
	}
	parts := strings.Split(key, " and ")
	if len(parts) < 2 {
		return nil
	}
	for _, p := range parts {
		if _, ok := v.Lookup(p, c.TagArtist); !ok {
			return nil
		}
	}
	return parts
}

// seriesForm is the series a key of the form "name (series)" names, when
// a series has that key.
func (v *Vocabulary) seriesForm(key string) (c.Tag, bool) {
	name, rest, ok := strings.Cut(key, " (")
	inner, closed := strings.CutSuffix(rest, ")")
	if !ok || !closed || name == "" || inner == "" {
		return c.Tag{}, false
	}
	return v.Lookup(inner, c.TagSeries)
}

// censusKind is the kind the census states a key as (CensusKind).
func (v *Vocabulary) censusKind(key string) (c.TagType, bool) { return CensusKind(v.hints.Stated[key]) }

// CensusKind is the kind a bare name is guessed from the census's rows of
// its key, sorted the most files first (ADR 0049 §5 rule 3): the most
// stated kind, on at least censusMinFiles files and more than any other.
func CensusKind(rows []c.NameKind) (c.TagType, bool) {
	if len(rows) == 0 || rows[0].Files < censusMinFiles || (len(rows) > 1 && rows[1].Files == rows[0].Files) {
		return "", false
	}
	return rows[0].Kind, true
}
