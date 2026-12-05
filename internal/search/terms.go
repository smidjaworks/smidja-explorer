package contracts

import (
	"slices"
	"strings"
	"unicode"
)

// Japanese, Chinese and Korean in the index (ADR 0045): these scripts set
// no spaces between words, so the tokenizer would keep a whole run as one
// word. The index holds each run as its overlapping pairs of characters
// and its last character alone ("初音ミク" as "初音 音ミ ミク ク"), and a
// search turns a run into the same pairs, one after another: a phrase. No
// dictionary is needed, and a run is found from any part of it. The one
// definition of the pieces is here, read by the text the indexer writes
// (search.Document) and by the value a search matches (SearchWord.Match).

// IsCJK says whether r is a letter or digit of a script the index holds in
// pairs: Han (kanji, hanzi, hanja), hiragana, katakana with its prolonged
// sound mark, Hangul.
func IsCJK(r rune) bool {
	if r == 'ー' {
		return true
	}
	return (unicode.IsLetter(r) || unicode.IsNumber(r)) &&
		unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// CJKPieces is the pieces a run of n such characters is held as, each by
// its first character and the one after its last, counted in the run:
// every pair of neighbours, then the last character alone. With open the
// run may go on past its end in the text searched (it ends what was typed):
// its last character alone is left out, unless it is the only one.
func CJKPieces(n int, open bool) [][2]int {
	out := make([][2]int, 0, n)
	for i := 0; i+1 < n; i++ {
		out = append(out, [2]int{i, i + 2})
	}
	if n > 0 && (!open || n == 1) {
		out = append(out, [2]int{n - 1, n})
	}
	return out
}

// IndexForm is folded text as the index's tokenizer is given it: each run
// of CJK characters written as its pieces, set apart by spaces from each
// other and from what is around them. Other text stays as it is.
func IndexForm(text string) string { return cjkForm(text, false) }

// cjkForm writes the runs of text as their pieces. With open, a run that
// nothing of a word follows may go on in the text searched.
func cjkForm(text string, open bool) string {
	if !strings.ContainsFunc(text, IsCJK) {
		return text
	}
	runes := []rune(text)
	var b strings.Builder
	for i := 0; i < len(runes); {
		if !IsCJK(runes[i]) {
			b.WriteRune(runes[i])
			i++
			continue
		}
		j := i + 1
		for j < len(runes) && IsCJK(runes[j]) {
			j++
		}
		writePieces(&b, runes[i:j], open && !slices.ContainsFunc(runes[j:], isTokenRune))
		i = j
	}
	return b.String()
}

// writePieces writes a run's pieces with a space before each and after
// the last.
func writePieces(b *strings.Builder, run []rune, open bool) {
	for _, p := range CJKPieces(len(run), open) {
		b.WriteByte(' ')
		b.WriteString(string(run[p[0]:p[1]]))
	}
	b.WriteByte(' ')
}

// Terms is the word as the index holds it, the pieces of its runs one
// after another, and whether its last term is a prefix: arm*, or a lone
// CJK character that ends what was typed, which the index holds at the
// start of the pairs it begins, or alone at the end of a run.
func (w SearchWord) Terms() (text string, prefix bool) {
	return cjkForm(w.Text, true), w.Prefix || endsWithLoneCJK(w.Text)
}

// endsWithLoneCJK says whether the last letter or digit of text is a CJK
// character with none before it.
func endsWithLoneCJK(text string) bool {
	runes := []rune(text)
	for i := len(runes) - 1; i >= 0; i-- {
		if !isTokenRune(runes[i]) {
			continue
		}
		return IsCJK(runes[i]) && (i == 0 || !IsCJK(runes[i-1]))
	}
	return false
}
