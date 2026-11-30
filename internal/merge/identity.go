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

// Why an alias is under suspicion (ADR 0049 §7).
const (
	CheckStatedKind    = "stated_kind"     // sources state its text as another kind on library files
	CheckOtherKindName = "other_kind_name" // its text is the name of a tag of another kind
	CheckLegacy        = "legacy"          // made before ADR 0049, of a character or series, stated as an artist
)

// AliasCheck is an alias under suspicion: its text, its tag, the reason,
// and on how many files the reason holds (0 for a name of another kind).
type AliasCheck struct {
	Text   string
	Tag    c.TagID
	Reason string
	Count  int
}

// AliasChecks lists the aliases under suspicion, by text, from the tags,
// the aliases and the census's stated kinds of the aliases' texts. An alias
// the owner answered "It is the same" for is not listed. A site account
// the sources recorded is not known here; the tag manager adds that reason.
func AliasChecks(tags []c.Tag, aliases []c.Alias, stated map[string][]c.NameKind) []AliasCheck {
	byID := map[c.TagID]c.Tag{}
	names := map[string][]c.Tag{}
	for _, t := range tags {
		byID[t.ID] = t
		key := tagkey.Alias(t.Name)
		names[key] = append(names[key], t)
	}
	var out []AliasCheck
	for _, a := range aliases {
		t, ok := byID[a.Tag]
		if !ok || !a.CheckedAt.IsZero() {
			continue
		}
		if ch, ok := checkAlias(a, t, names[a.Text], stated[a.Text]); ok {
			out = append(out, ch)
		}
	}
	slices.SortFunc(out, func(x, y AliasCheck) int { return cmp.Compare(x.Text, y.Text) })
	return out
}

// checkAlias is why one alias of tag t is under suspicion: the stated kind
// the census counts most of another kind, else a tag of another kind with
// its text as name.
func checkAlias(a c.Alias, t c.Tag, named []c.Tag, stated []c.NameKind) (AliasCheck, bool) {
	for _, k := range stated {
		if k.Files <= 0 || sameKind(k.Kind, t.Type) {
			continue
		}
		reason := CheckStatedKind
		if a.Origin == c.AliasLegacy && k.Kind == c.TagArtist && (t.Type == c.TagCharacter || t.Type == c.TagSeries) {
			reason = CheckLegacy
		}
		return AliasCheck{Text: a.Text, Tag: t.ID, Reason: reason, Count: k.Files}, true
	}
	for _, other := range named {
		if other.ID != t.ID && other.Type != t.Type && !rolesOfOne(other.Type, t.Type) {
			return AliasCheck{Text: a.Text, Tag: t.ID, Reason: CheckOtherKindName}, true
		}
	}
	return AliasCheck{}, false
}

// sameKind says whether a name stated as one kind may be an alias of a tag
// of the other: the same kind, or two descriptive kinds (ADR 0049 §3).
func sameKind(stated, tag c.TagType) bool {
	return stated == tag || (descriptive[stated] && descriptive[tag])
}

// rolesOfOne says whether two kinds may be one human's: a person and an
// artist (ADR 0049 §1).
func rolesOfOne(a, b c.TagType) bool {
	return (a == c.TagPerson && b == c.TagArtist) || (a == c.TagArtist && b == c.TagPerson)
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
