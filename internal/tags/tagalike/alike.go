// Package tagalike finds the tags the tag manager points out as possible
// duplicates (ADR 0045 §9, board 38). Two tags are alike when
//
//   - their names are the same once folded (tagkey) with spaces, '_' and
//     '-' left out;
//   - one tag's other name (an alias) is the other tag's name;
//   - their names, so folded, are one edit apart (Levenshtein: one letter
//     put in, taken out or changed), both of MinLetters or more.
//
// Two tags of different kinds with the same name are always listed, but a
// person and an artist of the same name (one human who is shown and makes
// the pictures, ADR 0049 §1); a pair of two kinds is marked Across, and
// the tag manager never offers it a plain merge. A tag's name that is an
// other name of a tag of another kind is not a pair: it goes to Other
// names to check (merge.AliasChecks). It is pure and never compares every
// tag with every other: names are bucketed by their folded form, and the one-edit test looks names up by their
// deletion neighbourhood, each name with one letter taken out, so the work
// grows with the letters of all names, not with the square of their number.
package tagalike

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/merge"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The reason codes of a pair, in the order the tag manager lists them.
const (
	// Alike is names alike: the same once folded, or one edit apart.
	Alike = "alike"
	// Kind is the same name in two kinds.
	Kind = "kind"
	// Alias is one tag's name that is another tag's other name.
	Alias = "alias"
)

// MinLetters is the fewest letters both names need to be told alike by
// one edit.
const MinLetters = 6

// Pair is two tags that may be the same. For Alias, A's name is an alias
// of B; otherwise A has the lower ID. Across says they are of two kinds.
type Pair struct {
	A, B   c.TagID
	Reason string
	Across bool
}

// rank orders the reasons when a pair has several: the strongest is kept.
var rank = map[string]int{Alike: 1, Alias: 2, Kind: 3}

// order is where each reason comes in the list.
var order = map[string]int{Alike: 0, Kind: 1, Alias: 2}

// squash is a name as the rules compare it: folded, without spaces, '_'
// and '-'.
func squash(name string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(tagkey.Alias(name))
}

// finder gathers the pairs, each once, with its strongest reason.
type finder struct {
	found map[c.TagPair]Pair
}

// add keeps a pair unless it has a stronger reason already.
func (f *finder) add(a, b c.Tag, reason string) {
	if a.ID == b.ID {
		return
	}
	key := c.NewTagPair(a.ID, b.ID)
	if had, ok := f.found[key]; ok && rank[had.Reason] >= rank[reason] {
		return
	}
	p := Pair{A: key.A, B: key.B, Reason: reason, Across: a.Type != b.Type}
	if reason == Alias {
		p.A, p.B = a.ID, b.ID
	}
	f.found[key] = p
}

// Pairs lists the possible duplicates among the tags, leaving out the
// pairs answered "Not the same": by reason, then by A and B.
func Pairs(tags []c.Tag, aliases []c.Alias, notSame []c.TagPair) []Pair {
	f := &finder{found: map[c.TagPair]Pair{}}
	buckets := bucketed(tags)
	f.sameSquashed(buckets)
	f.aliased(tags, aliases)
	f.oneEdit(buckets)
	for _, p := range notSame {
		delete(f.found, c.NewTagPair(p.A, p.B))
	}
	out := make([]Pair, 0, len(f.found))
	for _, p := range f.found {
		out = append(out, p)
	}
	slices.SortFunc(out, func(x, y Pair) int {
		return cmp.Or(cmp.Compare(order[x.Reason], order[y.Reason]), cmp.Compare(x.A, y.A), cmp.Compare(x.B, y.B))
	})
	return out
}

// bucketed groups the tags by their squashed name, each bucket by ID.
func bucketed(tags []c.Tag) map[string][]c.Tag {
	out := map[string][]c.Tag{}
	for _, t := range tags {
		if key := squash(t.Name); key != "" {
			out[key] = append(out[key], t)
		}
	}
	for _, list := range out {
		slices.SortFunc(list, func(a, b c.Tag) int { return cmp.Compare(a.ID, b.ID) })
	}
	return out
}

// sameSquashed pairs the tags of each bucket: the same name in two kinds,
// or names alike.
func (f *finder) sameSquashed(buckets map[string][]c.Tag) {
	for _, list := range buckets {
		for i, a := range list {
			for _, b := range list[i+1:] {
				reason := Alike
				if a.Type != b.Type && tagkey.Alias(a.Name) == tagkey.Alias(b.Name) {
					if merge.Roles(a.Type, b.Type) {
						continue
					}
					reason = Kind
				}
				f.add(a, b, reason)
			}
		}
	}
}

// aliased pairs each tag whose name is an alias of another tag of its
// kind with it.
func (f *finder) aliased(tags []c.Tag, aliases []c.Alias) {
	byName := map[string][]c.Tag{}
	known := map[c.TagID]c.Tag{}
	for _, t := range tags {
		key := tagkey.Alias(t.Name)
		byName[key] = append(byName[key], t)
		known[t.ID] = t
	}
	for _, a := range aliases {
		owner, ok := known[a.Tag]
		if !ok {
			continue
		}
		for _, t := range byName[a.Text] {
			if t.Type == owner.Type {
				f.add(t, owner, Alias)
			}
		}
	}
}

// oneEdit pairs the tags of buckets whose keys are one edit apart, both of
// MinLetters or more. A key with one letter taken out that is another key
// is one letter put in or taken out; two keys of one length that are the
// same with the letter at one place taken out are one letter changed.
func (f *finder) oneEdit(buckets map[string][]c.Tag) {
	changed := map[string][]string{} // a key without the letter at a place, and the place -> the keys
	for key := range buckets {
		letters := []rune(key)
		if len(letters) < MinLetters {
			continue
		}
		for i := range letters {
			shorter := string(letters[:i]) + string(letters[i+1:])
			if len(letters)-1 >= MinLetters && buckets[shorter] != nil {
				f.across(buckets[key], buckets[shorter])
			}
			at := shorter + "\x00" + strconv.Itoa(i)
			changed[at] = append(changed[at], key)
		}
	}
	for _, keys := range changed {
		for i, a := range keys {
			for _, b := range keys[i+1:] {
				f.across(buckets[a], buckets[b])
			}
		}
	}
}

// across pairs every tag of one bucket with every tag of another, as alike.
func (f *finder) across(xs, ys []c.Tag) {
	for _, x := range xs {
		for _, y := range ys {
			f.add(x, y, Alike)
		}
	}
}
