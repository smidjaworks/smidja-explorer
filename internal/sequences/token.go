// Package sequences finds the pictures of one folder that are the steps of
// one piece of work (ADR 0061 §2). Rules is the finder of the ADR: the
// clues between two pictures (the post and its page, the step token at the
// end of the names, the canvas, the image vectors, the perceptual hash,
// the palette, the sizes, the batch and the time) weighed by one table,
// Weights, with two hard rules (a copy, a generic name). FindAll runs
// several finders and joins what they found. It reads no picture and no
// store; it is pure and deterministic. seqtest holds the tests every
// contracts.SequenceFinder passes.
//
// Weights and Default are the table; Sure the bar; generic.go the generic
// names; RulesVersion and Explain the rules' version and the features of a
// pair the owner's answers keep. FindAll and Join report the same set once,
// naming each finder, and where two sets meet keep the earlier finder's.
// seqtest also holds Fake. The finders are listed in
// internal/shell/shell.go; the job and its service are
// internal/app/feature/sequencing.
package sequences

import (
	"regexp"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
)

// Token is what the end of a name says of its step: a number, a role
// word, or both, and the stem before them.
type Token struct {
	Stem      string // as the name spells it
	Key       string // the stem folded, to compare
	Number    int
	HasNumber bool
	// Paren says the number is in brackets, "knight (2)", as a program
	// numbers a name taken: the name without one is the step before.
	Paren bool
	Role  c.StepRole
	// Rank orders the role words in the order a drawing takes, 0 for
	// none; "wip" has a rank and no role.
	Rank int
}

// The ranks of the role words: a numbered step without one sits between
// the flat colour and the shading (rankNumbered).
const (
	rankSketch   = 1
	rankLines    = 2
	rankFlats    = 3
	rankNumbered = 4
	rankWIP      = 4
	rankShading  = 5
	rankFinal    = 6
)

// roleWords are the role words a name may end with, as Rank and role.
var roleWords = map[string]struct {
	rank int
	role c.StepRole
}{
	"sketch": {rankSketch, c.RoleSketch}, "rough": {rankSketch, c.RoleSketch},
	"lines": {rankLines, c.RoleLines}, "line": {rankLines, c.RoleLines}, "lineart": {rankLines, c.RoleLines},
	"inks": {rankLines, c.RoleLines}, "ink": {rankLines, c.RoleLines},
	"flats": {rankFlats, c.RoleFlats}, "flat": {rankFlats, c.RoleFlats}, "colour": {rankFlats, c.RoleFlats},
	"color": {rankFlats, c.RoleFlats}, "colours": {rankFlats, c.RoleFlats}, "colors": {rankFlats, c.RoleFlats},
	"wip":     {rankWIP, c.RoleNone},
	"shading": {rankShading, c.RoleShading}, "shade": {rankShading, c.RoleShading}, "render": {rankShading, c.RoleShading},
	"final": {rankFinal, c.RoleFinal}, "fin": {rankFinal, c.RoleFinal}, "done": {rankFinal, c.RoleFinal},
}

var (
	// "knight (2)"
	reParen = regexp.MustCompile(`^(.*?)\s*\((\d{1,4})\)$`)
	// "knight_01", "knight-v3", "knight_step2", "123456789_p0"
	reNumber = regexp.MustCompile(`(?i)^(.*?)[ _.\-]+(?:step|stage|ver|v|p|part|page|pg)?[ _.\-]?(\d{1,4})$`)
	// "knight_final", "knight lineart"
	reRole = regexp.MustCompile(`^(.*?)[ _.\-]+([a-zA-Z]+)$`)
)

// StepOf reads the step token at the end of a file name, its extension
// taken off; ok is false when the name ends with none or nothing is left
// before it.
func StepOf(name string) (Token, bool) {
	base := name
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	var tok Token
	stem, n, paren, ok := numberOf(base)
	if ok {
		tok.Number, tok.HasNumber, tok.Paren = n, true, paren
		base = stem
	}
	if stem, word, ok := roleOf(base); ok {
		tok.Rank, tok.Role = roleWords[word].rank, roleWords[word].role
		base = stem
	}
	if !tok.HasNumber && tok.Rank == 0 {
		return Token{}, false
	}
	tok.Stem = strings.Trim(base, " _.-")
	tok.Key = strings.ToLower(tok.Stem)
	if tok.Key == "" {
		return Token{}, false
	}
	return tok, true
}

// numberOf takes a step number off the end of a name; paren says it was
// in brackets.
func numberOf(base string) (stem string, n int, paren, ok bool) {
	for _, re := range []*regexp.Regexp{reParen, reNumber} {
		if m := re.FindStringSubmatch(base); m != nil {
			n, err := strconv.Atoi(m[2])
			return m[1], n, re == reParen, err == nil
		}
	}
	return base, 0, false, false
}

// bareStep is the token of a name with no step token beside one of the
// same stem with a number in brackets: "knight.png" beside "knight
// (1).png" is step 0.
func bareStep(name string) Token {
	base := name
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	stem := strings.Trim(base, " _.-")
	return Token{Stem: stem, Key: strings.ToLower(stem), HasNumber: true, Paren: true}
}

// roleOf takes a role word off the end of a name.
func roleOf(base string) (stem, word string, ok bool) {
	m := reRole.FindStringSubmatch(base)
	if m == nil {
		return base, "", false
	}
	word = strings.ToLower(m[2])
	if _, known := roleWords[word]; !known {
		return base, "", false
	}
	return m[1], word, true
}

// orderKey is where a token puts its step among others of one stem.
func (t Token) orderKey() (rank, number int) {
	rank = t.Rank
	if rank == 0 {
		rank = rankNumbered
	}
	return rank, t.Number
}
