package userguide

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"

	"golang.org/x/text/unicode/norm"
)

// Query is a search of the guide (board 141, D6): the words typed, in lower case without diacritics. A word
// matches the start of a word of the text ("undo" finds "Undo and redo", "kos" finds "koš"); a word of one
// letter or digit matches only a whole word, so the Z of "ctrl+z" finds the key Z and not every word with z.
type Query struct {
	words [][]rune
}

// Span is a match in a text: from Start up to but not including End, in UTF-16 units as the UI counts them;
// Words are the query's words it matched, in the query's order: "tags" matches both of "tag tags". The span is as
// long as the longest.
type Span struct {
	Start, End int
	Words      []int
}

// ParseQuery reads what was typed: its words, runs of letters and digits, folded, each once.
func ParseQuery(typed string) Query {
	var q Query
	for _, w := range strings.FieldsFunc(typed, func(r rune) bool { return !isWordRune(r) }) {
		folded := foldAll(w)
		if !slices.ContainsFunc(q.words, func(have []rune) bool { return slices.Equal(have, folded) }) {
			q.words = append(q.words, folded)
		}
	}
	return q
}

// Empty reports whether nothing searchable was typed.
func (q Query) Empty() bool { return len(q.words) == 0 }

// Words is how many words the query has.
func (q Query) Words() int { return len(q.words) }

// Spans finds the query's words at the starts of the text's words.
func (q Query) Spans(text string) []Span {
	runes := []rune(text)
	spans := q.runeSpans(runes)
	if len(spans) == 0 {
		return nil
	}
	at := make([]int, len(runes)+1) // the UTF-16 offset of each rune
	for i, r := range runes {
		at[i+1] = at[i] + utf16.RuneLen(r)
	}
	for i, s := range spans {
		spans[i].Start, spans[i].End = at[s.Start], at[s.End]
	}
	return spans
}

// Phrases counts the places where the query's words stand in their order with nothing but spaces and signs
// between them, as "Ctrl+Z" holds ctrl z: what ranks the article that is about them over one that only has
// them apart.
func (q Query) Phrases(text string) int {
	if len(q.words) < 2 {
		return 0
	}
	runes := []rune(text)
	n, next, end := 0, 0, 0
	for _, s := range q.runeSpans(runes) {
		if next > 0 && (!slices.Contains(s.Words, next) || !onlySigns(runes[end:s.Start])) {
			next = 0
		}
		if !slices.Contains(s.Words, next) {
			continue
		}
		next, end = next+1, s.Start+len(q.words[next])
		if next == len(q.words) {
			n, next = n+1, 0
		}
	}
	return n
}

func onlySigns(rs []rune) bool {
	for _, r := range rs {
		if isWordRune(r) {
			return false
		}
	}
	return true
}

// runeSpans finds the query's words in runes, by rune offsets.
func (q Query) runeSpans(runes []rune) []Span {
	if q.Empty() {
		return nil
	}
	var out []Span
	for i := 0; i < len(runes); {
		if !isWordRune(runes[i]) {
			i++
			continue
		}
		end := i
		for end < len(runes) && isWordRune(runes[end]) {
			end++
		}
		if words, long := q.wordsAt(runes[i:end]); len(words) > 0 {
			out = append(out, Span{Start: i, End: i + long, Words: words})
		}
		i = end
	}
	return out
}

// wordsAt are the query words a word of the text starts with, by their indexes, and the length of the longest.
func (q Query) wordsAt(word []rune) (words []int, long int) {
	folded := foldRunes(word)
	for n, w := range q.words {
		if len(w) > len(folded) || (len(w) == 1 && len(folded) != 1) || string(folded[:len(w)]) != string(w) {
			continue
		}
		words, long = append(words, n), max(long, len(w))
	}
	return words, long
}

// foldAll folds a word typed in the search.
func foldAll(s string) []rune { return foldRunes([]rune(s)) }

// foldRunes folds each rune on its own, so the folded word has as many runes as the text's.
func foldRunes(rs []rune) []rune {
	out := make([]rune, len(rs))
	for i, r := range rs {
		out[i] = fold(r)
	}
	return out
}

// fold is a rune in lower case without its diacritics: ž is z, Š is s.
func fold(r rune) rune {
	for _, d := range norm.NFD.String(string(unicode.ToLower(r))) {
		if !unicode.Is(unicode.Mn, d) {
			return d
		}
	}
	return r
}
