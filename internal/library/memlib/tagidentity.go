package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// Tag identity (ADR 0049): a character's series, the owner's check of an
// alias, the tags a tag is confirmed with, and the name census' stated
// kinds.

// seriesKey is one series of a character, a row of character_series.
type seriesKey struct {
	character, series c.TagID
}

// seriesOf is a character's series by ID, nil if none. The lock is held.
func (l *Library) seriesOf(character c.TagID) []c.TagID {
	var out []c.TagID
	for k := range l.charSeries {
		if k.character == character {
			out = append(out, k.series)
		}
	}
	slices.Sort(out)
	return out
}

// dropUnfitSeries forgets the series rows a tag of its type cannot have.
// The lock is held.
func (l *Library) dropUnfitSeries(t c.Tag) {
	maps.DeleteFunc(l.charSeries, func(k seriesKey, _ bool) bool {
		return (k.character == t.ID && t.Type != c.TagCharacter) || (k.series == t.ID && t.Type != c.TagSeries)
	})
}

// ofType says whether every tag of ids is of type t. The lock is held.
func (l *Library) ofType(t c.TagType, ids ...c.TagID) bool {
	for _, id := range ids {
		if tag, ok := l.tags[id]; !ok || tag.Type != t {
			return false
		}
	}
	return true
}

func (l *Library) setSeries(character c.TagID, series []c.TagID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.ofType(c.TagCharacter, character) || !l.ofType(c.TagSeries, series...) {
		return c.ErrNoRow
	}
	maps.DeleteFunc(l.charSeries, func(k seriesKey, _ bool) bool { return k.character == character })
	for _, s := range series {
		l.charSeries[seriesKey{character: character, series: s}] = true
	}
	return nil
}

// Series lists the series of each character, by ID.
func (l *Library) Series(_ context.Context, characters []c.TagID) (map[c.TagID][]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.TagID][]c.TagID{}
	for _, ch := range characters {
		if s := l.seriesOf(ch); s != nil {
			out[ch] = s
		}
	}
	return out, nil
}

// Characters lists the characters of a series, by ID.
func (l *Library) Characters(_ context.Context, series c.TagID) ([]c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.TagID{}
	for k := range l.charSeries {
		if k.series == series {
			out = append(out, k.character)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (l *Library) checkAlias(text string) error {
	now := l.Clock()
	return editValue(l, l.aliases, text, func(a *c.Alias) { a.CheckedAt = now })
}

// Related counts the other tags confirmed on the library files on disk that
// have tag confirmed.
func (l *Library) Related(_ context.Context, tag c.TagID, nsfw c.NsfwChoice) ([]c.TagCooccurrence, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	counts := map[c.TagID]int{}
	for f, on := range l.assigned {
		if a, ok := on[tag]; !ok || a.State != c.TagConfirmed || !l.countedAs(f, nsfw) {
			continue
		}
		for id, b := range on {
			if id != tag && b.State == c.TagConfirmed {
				counts[id]++
			}
		}
	}
	out := make([]c.TagCooccurrence, 0, len(counts))
	for id, n := range counts {
		out = append(out, c.TagCooccurrence{Tag: id, Files: n})
	}
	slices.SortFunc(out, func(a, b c.TagCooccurrence) int {
		return cmp.Or(cmp.Compare(b.Files, a.Files), cmp.Compare(a.Tag, b.Tag))
	})
	return out, nil
}

// PutNameKinds replaces the name census' stated kinds and marks the files
// of what it changed for the merge.
func (l *Library) PutNameKinds(_ context.Context, kinds []c.NameKind, due c.NamesDue) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.nameKinds = slices.DeleteFunc(slices.Clone(kinds), func(k c.NameKind) bool { return k.Files <= 0 })
	l.markDueFor(due.Tags, due.Keys)
	return nil
}

// NameKinds reads the stated kinds of the keys.
func (l *Library) NameKinds(_ context.Context, keys []string) (map[string][]c.NameKind, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string][]c.NameKind{}
	for _, k := range l.nameKinds {
		if slices.Contains(keys, k.Key) {
			out[k.Key] = append(out[k.Key], k)
		}
	}
	for _, kinds := range out {
		c.SortNameKinds(kinds)
	}
	return out, nil
}
