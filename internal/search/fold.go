// Package search is the Go side of full-text search (ADR 0045): the syntax
// of the search field, the text of a file the index holds, and where a
// file matched. It folds and splits text as the index's tokenizer does
// (unicode61 with remove_diacritics 2, over text folded to NFKC and lower
// case, its runs of CJK characters written as pairs: IndexForm),
// so what Go finds is what SQLite finds. It is pure: the stores and
// the indexer feed it.
//
// The syntax: words, phrases, arm*, tag: and the kind keys (TagKind, the one
// table of them, also read by the UI's tag field), site:, batch:, kind: and
// minus; a typed line becomes one FTS5 match value and query filters.
// terms.go holds IndexForm, Terms, Match and RankMatch.
package search

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"reflib/internal/tags/tagkey"
)

// Version names the columns, the tokenizer and the way the text of a file
// is made. When it changes, the whole index is made again.
const Version = "3:name,note,tags,source,meta,sidecar,caption;unicode61 remove_diacritics 2;nfkc-lower;cjk-pairs;shipped-names"

// Fold is text as the index stores it: NFKC (full-width Latin and digits
// to their usual form, half-width katakana to full-width), then lower case. It is
// tagkey.Fold, so search and tags fold alike.
func Fold(s string) string { return tagkey.Fold(s) }

// Token is one word of a text: where it is, in bytes, and the form it is
// compared in.
type Token struct {
	Start, End int
	Head       int // where its first character ends: a pair of CJK characters marks only that for a lone one searched
	Key        string
}

// Tokens splits text into words as unicode61 does: a word is a run of
// letters, digits and private-use characters; anything else separates
// them. Each word's Key is folded and without the diacritics of Latin,
// Greek and Cyrillic letters. A run of kanji or kana is one word.
func Tokens(text string) []Token {
	var out []Token
	start := -1
	for i, r := range text {
		inWord := isWordRune(r)
		switch {
		case inWord && start < 0:
			start = i
		case !inWord && start >= 0:
			out = append(out, newToken(text, start, i))
			start = -1
		}
	}
	if start >= 0 {
		out = append(out, newToken(text, start, len(text)))
	}
	return out
}

func newToken(text string, start, end int) Token {
	return Token{Start: start, End: end, Head: end, Key: Key(text[start:end])}
}

// isWordRune is a character unicode61 keeps in a word. Combining marks
// count too: NFKC joins most of them to their letter, and Key drops those
// of Latin letters.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Co, r) || unicode.Is(unicode.Mn, r)
}

// Key is one word as it is compared: folded, and without the diacritics
// of letters of the Latin, Greek and Cyrillic scripts ("Ärmor" is
// "armor"). Other scripts keep their marks: "が" is not "か".
func Key(word string) string {
	decomposed := norm.NFD.String(Fold(word))
	var b strings.Builder
	var base rune
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) && hasRemovableMarks(base) {
			continue
		}
		if !unicode.Is(unicode.Mn, r) {
			base = r
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// hasRemovableMarks says whether unicode61 takes the diacritics off a
// letter: Latin, Greek and Cyrillic.
func hasRemovableMarks(r rune) bool {
	return r < 0x0530 || (r >= 0x1E00 && r <= 0x1FFF)
}

// Keys is the keys of the words of a text, in order.
func Keys(text string) []string {
	tokens := Tokens(text)
	out := make([]string, len(tokens))
	for i, t := range tokens {
		out[i] = t.Key
	}
	return out
}

// utf16Len is how many UTF-16 code units s takes, as a JavaScript string
// counts it.
func utf16Len(s string) int {
	n := 0
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		n++
		if r >= 0x10000 {
			n++
		}
		s = s[size:]
	}
	return n
}
