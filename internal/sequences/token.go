// Package sequences finds the pictures of one folder that are the steps of
// one piece of work (ADR 0061 §2). Rules is the finder of the ADR: by the
// post and its page, the step token at the end of the names, the batch or
// the time saved, and the likeness of the image vectors. FindAll runs
// several finders and joins what they found. It reads no picture and no
// store; it is pure and deterministic. seqtest holds the tests every
// contracts.SequenceFinder passes.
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
	Role      c.StepRole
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
	stem, n, ok := numberOf(base)
	if ok {
		tok.Number, tok.HasNumber = n, true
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

// numberOf takes a step number off the end of a name.
func numberOf(base string) (stem string, n int, ok bool) {
	for _, re := range []*regexp.Regexp{reParen, reNumber} {
		if m := re.FindStringSubmatch(base); m != nil {
			n, err := strconv.Atoi(m[2])
			return m[1], n, err == nil
		}
	}
	return base, 0, false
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
