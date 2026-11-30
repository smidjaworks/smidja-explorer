package merge

import (
	"cmp"
	"slices"
	"strings"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// Tag identity (ADR 0049 §7, §8, §11): the aliases under suspicion, the
// tags a file loses with a new vocabulary, and what the name census counts.

// Why an alias is under suspicion (ADR 0049 §7), in the order they are
// tried.
const (
	CheckLegacy        = "legacy"          // made before ADR 0049, of a character or series, stated as an artist
	CheckStatedKind    = "stated_kind"     // sources state its text as another kind on library files
	CheckOtherKindName = "other_kind_name" // its text is the name of a tag of another kind
	CheckSiteAccount   = "site_account"    // a site account or author the sources recorded, on neither an artist nor a person
)

// AliasCheck is an alias under suspicion, a row of Other names to check:
// its text, its tag, the reason, on how many files the reason holds (0
// but for a stated kind), the kind the sources or the other tag give it
// (Artist when none does), and for CheckOtherKindName the tag so named.
type AliasCheck struct {
	Text   string
	Tag    c.TagID
	Reason string
	Count  int
	Kind   c.TagType
	Other  c.TagID
}

// AliasCheckInput is what the checks read: the vocabulary, the census's
// stated kinds of the aliases' texts by key, the keys (tagkey.Alias) of the
// site accounts and authors the sources recorded, and the counts the owner
// answered "It is the same" at, by alias text.
type AliasCheckInput struct {
	Tags     []c.Tag
	Aliases  []c.Alias
	Stated   map[string][]c.NameKind
	Accounts map[string]bool
	Kept     map[string]int
}

// AliasChecks lists the aliases under suspicion, by tag and text: the one
// list the merge holds at Not sure and the tag manager shows. An alias the
// owner answered "It is the same" for is left out until its reason's count
// is at least double the one it was kept at.
func AliasChecks(in AliasCheckInput) []AliasCheck {
	byID := map[c.TagID]c.Tag{}
	names := map[string][]c.Tag{}
	for _, t := range in.Tags {
		byID[t.ID] = t
		key := tagkey.Alias(t.Name)
		names[key] = append(names[key], t)
	}
	out := []AliasCheck{}
	for _, a := range in.Aliases {
		t, ok := byID[a.Tag]
		if !ok {
			continue
		}
		ch, ok := checkAlias(in, a, t, names[a.Text])
		if ok && !kept(in.Kept, a, ch.Count) {
			out = append(out, ch)
		}
	}
	slices.SortFunc(out, func(x, y AliasCheck) int { return cmp.Or(cmp.Compare(x.Tag, y.Tag), cmp.Compare(x.Text, y.Text)) })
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

// checkAlias is the first reason an alias of tag t is under suspicion for;
// named are the tags whose name is its text.
func checkAlias(in AliasCheckInput, a c.Alias, t c.Tag, named []c.Tag) (AliasCheck, bool) {
	ch := AliasCheck{Text: a.Text, Tag: t.ID, Kind: c.TagArtist}
	if k, ok := Unfitting(in.Stated[a.Text], t.Type); ok {
		ch.Reason, ch.Count, ch.Kind = CheckStatedKind, k.Files, k.Kind
		if a.Origin == c.AliasLegacy && k.Kind == c.TagArtist && (t.Type == c.TagCharacter || t.Type == c.TagSeries) {
			ch.Reason = CheckLegacy
		}
		return ch, true
	}
	for _, other := range named {
		if other.ID != t.ID && other.Type != t.Type && !Roles(other.Type, t.Type) {
			ch.Reason, ch.Kind, ch.Other = CheckOtherKindName, other.Type, other.ID
			return ch, true
		}
	}
	if in.Accounts[a.Text] && t.Type != c.TagArtist && t.Type != c.TagPerson {
		ch.Reason = CheckSiteAccount
		return ch, true
	}
	return AliasCheck{}, false
}

// Descriptive says whether a kind describes the image rather than naming
// one particular thing (ADR 0049 §1).
func Descriptive(k c.TagType) bool { return descriptive[k] }

// SameFamily says whether a name stated as one kind may be an other name
// of a tag of another: the same kind, or two descriptive kinds (ADR 0049
// §3).
func SameFamily(stated, kind c.TagType) bool {
	return stated == kind || (descriptive[stated] && descriptive[kind])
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
// The rows come the most files first (c.SortNameKinds).
func Unfitting(kinds []c.NameKind, kind c.TagType) (c.NameKind, bool) {
	for _, k := range kinds {
		if k.Files > 0 && !Fits(k.Kind, kind) {
			return k, true
		}
	}
	return c.NameKind{}, false
}

// Lost lists the tags a file's evidence gives as candidates with the
// vocabulary before and not with the one after, by ID: what a split alias
// took away (ADR 0049 §7, §8).
func Lost(evidence []c.Evidence, before, after *Vocabulary, r Rules) []c.TagID {
	have := map[c.TagID]bool{}
	for _, cand := range Candidates(evidence, after, r) {
		have[cand.Tag] = true
	}
	var out []c.TagID
	for _, cand := range Candidates(evidence, before, r) {
		if cand.Tag != 0 && !have[cand.Tag] {
			out = append(out, cand.Tag)
		}
	}
	slices.Sort(out)
	return out
}

// Keys lists the keys of the names a file's evidence gives, sorted, each
// once: what the census is asked about before the file is merged. The
// tags of a Danbooru name are left out.
func Keys(evidence []c.Evidence, r Rules) []string {
	var out []string
	for _, o := range observations(evidence, r) {
		if key := tagkey.Alias(o.Text); key != "" && !o.split && o.tag == 0 {
			out = append(out, key)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// StatedKinds lists the kinds a file's evidence states its names as, each
// key and kind once with Files 1, by key and kind: one file's share of the
// name census (ADR 0049 §11). The built-in housekeeping names are left
// out.
func StatedKinds(evidence []c.Evidence, r Rules) []c.NameKind {
	var out []c.NameKind
	for _, o := range observations(evidence, r) {
		key := tagkey.Alias(o.Text)
		if o.Stated == "" || key == "" || BuiltIn(key) {
			continue
		}
		out = append(out, c.NameKind{Key: key, Kind: o.Stated, Files: 1})
	}
	slices.SortFunc(out, func(a, b c.NameKind) int { return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Kind, b.Kind)) })
	return slices.Compact(out)
}

// LabelKinds are the kinds the counted models' labels have, by key: a
// label whose namespace the model's vocabulary maps, and the series its
// labels file names; the first model by producer and model wins a key.
// Hints.Labels takes them.
func LabelKinds(models []ModelTrust) map[string]c.TagType {
	sorted := slices.Clone(models)
	slices.SortFunc(sorted, func(a, b ModelTrust) int {
		return cmp.Or(cmp.Compare(a.Producer, b.Producer), cmp.Compare(a.Model, b.Model))
	})
	out := map[string]c.TagType{}
	put := func(name string, kind c.TagType) {
		if key := tagkey.Alias(name); key != "" && kind != "" {
			if _, have := out[key]; !have {
				out[key] = kind
			}
		}
	}
	for _, m := range sorted {
		for _, l := range m.Vocabulary.Labels {
			ns := strings.ToLower(l.NS)
			if slices.Contains(m.Vocabulary.Ignored, ns) {
				continue
			}
			put(l.Name, m.Vocabulary.Namespaces[ns])
			for _, s := range l.Series {
				put(s, c.TagSeries)
			}
		}
	}
	return out
}
