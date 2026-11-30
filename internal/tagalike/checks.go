package tagalike

import (
	"cmp"
	"slices"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// Other names to check (ADR 0049 §7): the other names that may name
// another entity than their tag, and why.

// The reasons an other name is listed, in the order they are tried.
const (
	// CheckLegacy is an alias made before ADR 0049, of a character or a
	// series, whose text the sources state as an artist.
	CheckLegacy = "legacy"
	// CheckStatedKind is a text the sources state as another kind.
	CheckStatedKind = "stated_kind"
	// CheckOtherKindName is the name of a tag of another kind.
	CheckOtherKindName = "other_kind_name"
	// CheckSiteAccount is a site account or author the sources recorded,
	// the other name of a tag that is neither an artist nor a person.
	CheckSiteAccount = "site_account"
)

// Check is an other name to check: the alias, why, the count behind the
// reason (files for a stated kind, 0 otherwise), the kind the sources or
// the other tag give it (Artist when none does), and for
// CheckOtherKindName the tag so named.
type Check struct {
	Alias  c.Alias
	Reason string
	Count  int
	Kind   c.TagType
	Other  c.TagID
}

// CheckInput is what the checks read: the vocabulary, the name census by
// key (tagkey.Alias), the keys of the site accounts and authors the
// sources recorded, and the counts the owner answered "It is the same" at,
// by alias text.
type CheckInput struct {
	Tags     []c.Tag
	Aliases  []c.Alias
	Census   map[string][]c.NameKind
	Accounts map[string]bool
	Kept     map[string]int
}

// Descriptive says whether a kind describes the image rather than naming a
// thing (ADR 0049 §1).
func Descriptive(k c.TagType) bool {
	return k == c.TagMedium || k == c.TagSubject || k == c.TagGeneral || k == c.TagMeta
}

// SameFamily says whether a name stated as one kind may be an other name of
// a tag of another: the same kind, or two descriptive kinds (ADR 0049 §3).
func SameFamily(stated, kind c.TagType) bool {
	return stated == kind || (Descriptive(stated) && Descriptive(kind))
}

// Roles says whether two kinds are a person and an artist: one human shown
// and making the pictures may be both, under one name (ADR 0049 §1).
func Roles(a, b c.TagType) bool {
	return (a == c.TagPerson && b == c.TagArtist) || (a == c.TagArtist && b == c.TagPerson)
}

// Fits says whether a stated kind is no reason against an other name of a
// tag of kind: the same family, or a person and an artist.
func Fits(stated, kind c.TagType) bool { return SameFamily(stated, kind) || Roles(stated, kind) }

// Unfitting is the kind the census states a key as most, among those that
// do not fit a tag of kind, with its files; ok is false when there is none.
func Unfitting(kinds []c.NameKind, kind c.TagType) (c.NameKind, bool) {
	for _, k := range kinds {
		if k.Files > 0 && !Fits(k.Kind, kind) {
			return k, true
		}
	}
	return c.NameKind{}, false
}

// Checks lists the other names to check, by tag and text. An alias the
// owner kept is left out until its reason's count is at least double the
// one it was kept at.
func Checks(in CheckInput) []Check {
	byID := map[c.TagID]c.Tag{}
	byName := map[string][]c.Tag{}
	for _, t := range in.Tags {
		byID[t.ID] = t
		key := tagkey.Alias(t.Name)
		byName[key] = append(byName[key], t)
	}
	out := []Check{}
	for _, a := range in.Aliases {
		t, ok := byID[a.Tag]
		if !ok {
			continue
		}
		check, ok := checkOf(in, a, t, byName[a.Text])
		if ok && !kept(in.Kept, a, check.Count) {
			out = append(out, check)
		}
	}
	slices.SortFunc(out, func(x, y Check) int {
		return cmp.Or(cmp.Compare(x.Alias.Tag, y.Alias.Tag), cmp.Compare(x.Alias.Text, y.Alias.Text))
	})
	return out
}

// kept says whether the owner answered "It is the same" for the alias and
// its reason has not doubled since.
func kept(at map[string]int, a c.Alias, count int) bool {
	if a.CheckedAt.IsZero() {
		return false
	}
	was, ok := at[a.Text]
	return !ok || count < 2*max(was, 1)
}

// checkOf is the first reason an alias of t is listed for; named are the
// tags whose name is its text.
func checkOf(in CheckInput, a c.Alias, t c.Tag, named []c.Tag) (Check, bool) {
	stated, isStated := Unfitting(in.Census[a.Text], t.Type)
	if isStated && a.Origin == c.AliasLegacy && (t.Type == c.TagCharacter || t.Type == c.TagSeries) &&
		stated.Kind == c.TagArtist {
		return Check{Alias: a, Reason: CheckLegacy, Count: stated.Files, Kind: c.TagArtist}, true
	}
	if isStated {
		return Check{Alias: a, Reason: CheckStatedKind, Count: stated.Files, Kind: stated.Kind}, true
	}
	for _, other := range named {
		if other.Type != t.Type && !Roles(other.Type, t.Type) {
			return Check{Alias: a, Reason: CheckOtherKindName, Kind: other.Type, Other: other.ID}, true
		}
	}
	if in.Accounts[a.Text] && t.Type != c.TagArtist && t.Type != c.TagPerson {
		return Check{Alias: a, Reason: CheckSiteAccount, Kind: c.TagArtist}, true
	}
	return Check{}, false
}
