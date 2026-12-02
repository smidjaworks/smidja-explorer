package search

import (
	"strings"

	"golang.org/x/text/unicode/norm"

	c "reflib/internal/contracts"
)

// IndexTokens is the tokens the index holds for a text as written. Text
// without CJK characters has its words (Tokens). Text with them is read
// as the index has it, folded, then split as contracts.IndexForm splits
// it: each run of CJK characters into its pieces, the letters and digits
// between them into words. The offsets stay in the text as written, so an
// excerpt marks the characters the owner sees, whatever folding made of
// them.
func IndexTokens(text string) []Token {
	if !strings.ContainsFunc(Fold(text), c.IsCJK) {
		return Tokens(text)
	}
	return splitFolded(folded(text, 0, len(text)))
}

// foldedRune is one character of folded text with the bytes of the text as
// written it came from.
type foldedRune struct {
	r          rune
	start, end int
}

// folded is text[start:end] folded, character by character. NFKC folds
// each piece between its boundaries on its own; every character a piece
// folds to ("㍿" is four) keeps the whole piece's bytes.
func folded(text string, start, end int) []foldedRune {
	var out []foldedRune
	for i := start; i < end; {
		n := norm.NFKC.NextBoundaryInString(text[i:end], true)
		if n <= 0 {
			n = end - i
		}
		for _, r := range Fold(text[i : i+n]) {
			out = append(out, foldedRune{r: r, start: i, end: i + n})
		}
		i += n
	}
	return out
}

// splitFolded is the tokens of folded text: each run of CJK characters as
// its pieces, each stretch of other letters and digits as one word.
func splitFolded(rs []foldedRune) []Token {
	var out []Token
	for i := 0; i < len(rs); {
		class := classOf(rs[i].r)
		j := i + 1
		for j < len(rs) && classOf(rs[j].r) == class {
			j++
		}
		switch class {
		case classCJK:
			out = append(out, pieceTokens(rs[i:j])...)
		case classWord:
			out = append(out, Token{Start: rs[i].start, End: rs[j-1].end, Head: rs[j-1].end, Key: Key(runesOf(rs[i:j]))})
		}
		i = j
	}
	return out
}

// The classes of a folded character.
const (
	classApart = iota // between words
	classCJK
	classWord
)

func classOf(r rune) int {
	switch {
	case c.IsCJK(r):
		return classCJK
	case isWordRune(r):
		return classWord
	}
	return classApart
}

// pieceTokens is a run's pieces as tokens.
func pieceTokens(run []foldedRune) []Token {
	pieces := c.CJKPieces(len(run), false)
	out := make([]Token, len(pieces))
	for i, p := range pieces {
		first, last := run[p[0]], run[p[1]-1]
		out[i] = Token{Start: first.start, End: last.end, Head: first.end, Key: Key(runesOf(run[p[0]:p[1]]))}
	}
	return out
}

func runesOf(rs []foldedRune) string {
	var b strings.Builder
	for _, r := range rs {
		b.WriteRune(r.r)
	}
	return b.String()
}
