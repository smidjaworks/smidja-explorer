package search

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	c "reflib/internal/contracts"
)

// Where a file matched (ADR 0045): a contentless index cannot give its
// text back, so Go reads the text of the rows on screen again, finds the
// words searched with the same folding, and gives the part that matched
// with an excerpt and the words marked in it.

// excerptRunes is the most characters an excerpt holds; excerptBefore is
// how many of them come before the first word marked.
const (
	excerptRunes  = 120
	excerptBefore = 40
)

// Span is a piece of text by its offsets, Start included, End not.
type Span struct {
	Start, End int
}

// Hit is where a file matched: the field, an excerpt of its text, and the
// words found in it, by byte offsets in Excerpt. CutStart and CutEnd say
// that text was left out before or after the excerpt.
type Hit struct {
	Field    string
	Excerpt  string
	Marks    []Span
	CutStart bool
	CutEnd   bool
}

// Where finds the part of a document the words that are not negated match
// best: the one with the most of them, then the first, the name last. A
// name matches a word as any part of it, as the search does; other text
// matches whole words, the last one of a prefix as its start. ok is false
// when no part matches.
func Where(d Document, words []c.SearchWord) (hit Hit, ok bool) {
	best, bestCount := -1, 0
	var bestSpans []Span
	for i, p := range ordered(d) {
		spans, count := partMatches(p, words)
		if count > bestCount {
			best, bestCount, bestSpans = i, count, spans
		}
	}
	if best < 0 {
		return Hit{}, false
	}
	p := ordered(d)[best]
	return excerpt(p.Field, p.Text, bestSpans), true
}

// ordered is the document with the name last: it is shown on the tile
// already, so another part that matches as well is the one worth showing.
func ordered(d Document) Document {
	out := make(Document, 0, len(d))
	for _, p := range d {
		if p.Column != ColName {
			out = append(out, p)
		}
	}
	for _, p := range d {
		if p.Column == ColName {
			out = append(out, p)
		}
	}
	return out
}

// partMatches is where the words occur in a part, sorted and joined where
// they overlap, and how many of the words do.
func partMatches(p Part, words []c.SearchWord) ([]Span, int) {
	tokens := IndexTokens(p.Text)
	var spans []Span
	count := 0
	for _, w := range words {
		if w.Negated {
			continue
		}
		terms, prefix := w.Terms()
		found := phraseSpans(tokens, Keys(terms), prefix)
		if p.Column == ColName {
			found = append(found, foldedIndexes(p.Text, w.Text)...)
		}
		if len(found) > 0 {
			count++
			spans = append(spans, found...)
		}
	}
	return joinSpans(spans), count
}

// phraseSpans finds the keys one after another among the tokens; with
// prefix, the last key need only start the last token.
func phraseSpans(tokens []Token, keys []string, prefix bool) []Span {
	var out []Span
	if len(keys) == 0 {
		return nil
	}
	for i := 0; i+len(keys) <= len(tokens); i++ {
		if phraseAt(tokens[i:i+len(keys)], keys, prefix) {
			out = append(out, Span{tokens[i].Start, phraseEnd(tokens[i+len(keys)-1], keys[len(keys)-1], prefix)})
		}
	}
	return out
}

// phraseEnd is where a phrase found ends: at its last token's end, or,
// when a lone CJK character searched starts a pair, at that character's.
func phraseEnd(last Token, key string, prefix bool) int {
	if prefix && utf8.RuneCountInString(key) == 1 && c.IsCJK([]rune(key)[0]) {
		return last.Head
	}
	return last.End
}

func phraseAt(tokens []Token, keys []string, prefix bool) bool {
	last := len(keys) - 1
	for j, k := range keys {
		switch {
		case j == last && prefix:
			if !strings.HasPrefix(tokens[j].Key, k) {
				return false
			}
		case tokens[j].Key != k:
			return false
		}
	}
	return true
}

// foldedIndexes finds needle, folded, as any part of text, compared in
// lower case as the name's key is; the spans are offsets in text.
func foldedIndexes(text, needle string) []Span {
	var lower strings.Builder
	var at []int // at[i] is the offset in text of byte i of lower
	for i, r := range text {
		l := string(unicode.ToLower(r))
		lower.WriteString(l)
		for range len(l) {
			at = append(at, i)
		}
	}
	at = append(at, len(text))
	hay := lower.String()
	var out []Span
	for from := 0; needle != ""; {
		i := strings.Index(hay[from:], needle)
		if i < 0 {
			break
		}
		start := from + i
		end := start + len(needle)
		out = append(out, Span{at[start], endOffset(text, at, end)})
		from = start + 1
	}
	return out
}

// endOffset is the offset in text that ends the rune holding byte end-1
// of the lower-case text.
func endOffset(text string, at []int, end int) int {
	if end >= len(at)-1 {
		return len(text)
	}
	start := at[end-1]
	_, size := utf8.DecodeRuneInString(text[start:])
	return start + size
}

// joinSpans sorts spans and joins those that overlap.
func joinSpans(spans []Span) []Span {
	slices.SortFunc(spans, func(a, b Span) int { return a.Start - b.Start })
	var out []Span
	for _, s := range spans {
		if n := len(out); n > 0 && s.Start <= out[n-1].End {
			out[n-1].End = max(out[n-1].End, s.End)
			continue
		}
		out = append(out, s)
	}
	return out
}

// excerpt cuts the text around its first mark to at most excerptRunes
// characters, on one line, and moves the marks into it.
func excerpt(field, text string, marks []Span) Hit {
	text = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' ' // one byte for one byte: the offsets stay
		}
		return r
	}, text)
	from, to := window(text, marks)
	h := Hit{Field: field, Excerpt: text[from:to], CutStart: from > 0, CutEnd: to < len(text)}
	for _, m := range marks {
		if m.End <= from || m.Start >= to {
			continue
		}
		h.Marks = append(h.Marks, Span{max(m.Start, from) - from, min(m.End, to) - from})
	}
	return h
}

// window is the bytes of text an excerpt takes: from a little before the
// first mark, excerptRunes characters at most.
func window(text string, marks []Span) (from, to int) {
	if utf8.RuneCountInString(text) <= excerptRunes {
		return 0, len(text)
	}
	if len(marks) > 0 {
		from = backRunes(text, marks[0].Start, excerptBefore)
	}
	to = from
	for n := 0; n < excerptRunes && to < len(text); n++ {
		_, size := utf8.DecodeRuneInString(text[to:])
		to += size
	}
	return from, to
}

// backRunes is the offset n characters before at, or 0.
func backRunes(text string, at, n int) int {
	for ; n > 0 && at > 0; n-- {
		_, size := utf8.DecodeLastRuneInString(text[:at])
		at -= size
	}
	return at
}

// UTF16 is the spans of a text by UTF-16 code units, as a JavaScript
// string counts them, from its byte offsets.
func UTF16(text string, spans []Span) []Span {
	out := make([]Span, len(spans))
	for i, s := range spans {
		out[i] = Span{utf16Len(text[:s.Start]), utf16Len(text[:s.End])}
	}
	return out
}

// Count is how often a word occurs in a text the index holds (in its
// form, contracts.IndexForm) as the index finds it: as whole words, the
// last one of a prefix as its start. The in-memory store searches with it.
func Count(text string, w c.SearchWord) int {
	terms, prefix := w.Terms()
	return len(phraseSpans(Tokens(text), Keys(terms), prefix))
}
